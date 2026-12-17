package pace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/guard"
	"github.com/berquerant/agent-skills/mcp/internal/store"
)

const (
	defaultPaceID         = "default"
	maxCyclicFailureCount = 3
	paceLockTimeout       = 10 * time.Second
)

var safePaceIDRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

// Tracker manages edit-pacing sessions and process watch entries under stateDir.
type Tracker struct {
	stateDir string
	locks    *store.LockPool
}

// NewTracker creates a Tracker rooted at stateDir.
func NewTracker(stateDir string) (*Tracker, error) {
	trimmed := strings.TrimSpace(stateDir)
	if trimmed == "" {
		return nil, fmt.Errorf("pace state directory is required")
	}
	if err := guard.CheckPathAllowed(trimmed); err != nil {
		return nil, err
	}
	absDir, err := filepath.Abs(trimmed)
	if err != nil {
		return nil, fmt.Errorf("resolve pace state dir: %w", err)
	}
	if err := os.MkdirAll(absDir, 0o700); err != nil {
		return nil, fmt.Errorf("create pace state dir: %w", err)
	}
	return &Tracker{
		stateDir: absDir,
		locks:    store.NewLockPool(absDir, paceLockTimeout),
	}, nil
}

func sessionKey(paceID string) string {
	return "session_" + paceID
}

func (t *Tracker) withSessionLock(paceID string, fn func() error) error {
	return t.locks.WithLock(sessionKey(paceID), fn)
}

func (t *Tracker) withSessionRLock(paceID string, fn func() error) error {
	return t.locks.WithRLock(sessionKey(paceID), fn)
}

func normalizePaceID(id string) (string, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return defaultPaceID, nil
	}
	if !safePaceIDRe.MatchString(trimmed) {
		return "", fmt.Errorf("invalid identifier %q", id)
	}
	return trimmed, nil
}

// ResolvedPreset holds normalized pacing profile thresholds.
type ResolvedPreset struct {
	Profile      Profile
	TimeLimitSec int
	CallLimit    int
}

// ResolvePreset normalizes a pacing profile and applies any positive custom overrides.
// customTimeSec is the elapsed time threshold in seconds (0 keeps profile default; negative is rejected).
// customCalls is the non-edit tool call threshold count (0 keeps profile default; negative is rejected).
func ResolvePreset(p Profile, customTimeSec, customCalls int) (ResolvedPreset, error) {
	if customTimeSec < 0 {
		return ResolvedPreset{}, fmt.Errorf("time_limit_sec must be >= 0 (got %d)", customTimeSec)
	}
	if customCalls < 0 {
		return ResolvedPreset{}, fmt.Errorf("call_limit must be >= 0 (got %d)", customCalls)
	}
	prof := Profile(strings.ToLower(strings.TrimSpace(string(p))))
	if prof == "" {
		prof = ProfileStandard
	}
	var timeSec, calls int
	switch prof {
	case ProfileQuick:
		timeSec, calls = 120, 10
	case ProfileStandard:
		timeSec, calls = 180, 20
	case ProfileDeep:
		timeSec, calls = 300, 30
	default:
		return ResolvedPreset{}, fmt.Errorf("unsupported profile %q (expected quick, standard, or deep)", p)
	}
	if customTimeSec > 0 {
		timeSec = customTimeSec
	}
	if customCalls > 0 {
		calls = customCalls
	}
	return ResolvedPreset{
		Profile:      prof,
		TimeLimitSec: timeSec,
		CallLimit:    calls,
	}, nil
}

// ResolveExecMode returns (ExecMode, checkIntervalSec, error).
func ResolveExecMode(m ExecMode) (ExecMode, int, error) {
	mode := ExecMode(strings.ToLower(strings.TrimSpace(string(m))))
	if mode == "" {
		mode = ExecModeStandard
	}
	switch mode {
	case ExecModeStandard:
		return mode, 180, nil
	case ExecModeHeavy:
		return mode, 300, nil
	case ExecModeCritical:
		return mode, 60, nil
	case ExecModeUnmonitored:
		return mode, 3600, nil
	default:
		return "", 0, fmt.Errorf("unsupported mode %q (expected standard, heavy, critical, or unmonitored)", m)
	}
}

// Start initializes and persists a pacing session.
func (t *Tracker) Start(in StartInput, now time.Time) (StartOutput, error) {
	if err := guard.CheckNoSecrets(in.PaceID, in.TaskNote); err != nil {
		return StartOutput{}, err
	}
	paceID, err := normalizePaceID(in.PaceID)
	if err != nil {
		return StartOutput{}, err
	}
	preset, err := ResolvePreset(in.Profile, in.TimeLimitSec, in.CallLimit)
	if err != nil {
		return StartOutput{}, err
	}
	mode, intervalSec, err := ResolveExecMode(in.Mode)
	if err != nil {
		return StartOutput{}, err
	}

	nowStr := now.UTC().Format(time.RFC3339)
	sess := Session{
		PaceID:           paceID,
		Profile:          preset.Profile,
		Mode:             mode,
		TimeLimitSec:     preset.TimeLimitSec,
		CallLimit:        preset.CallLimit,
		CheckIntervalSec: intervalSec,
		StartedAt:        nowStr,
		LastEditAt:       nowStr,
		LastNote:         strings.TrimSpace(in.TaskNote),
	}
	if err := t.saveSession(sess); err != nil {
		return StartOutput{}, err
	}

	proposal := fmt.Sprintf(
		"For this task, I propose an edit-pacing threshold of %d seconds (%.1f minutes) or %d non-edit tool calls (profile: %s). Long-running commands will run in `%s` mode (check interval: %d seconds).",
		preset.TimeLimitSec, float64(preset.TimeLimitSec)/60.0, preset.CallLimit, preset.Profile, mode, intervalSec,
	)
	return StartOutput{
		OK:               true,
		Session:          sess,
		ProposalTemplate: proposal,
	}, nil
}

// Tick records an edit or non-edit step and evaluates pacing thresholds.
func (t *Tracker) Tick(in TickInput, now time.Time) (PaceEvaluation, error) {
	if err := guard.CheckPathAllowed(in.FilePath); err != nil {
		return PaceEvaluation{}, err
	}
	if err := guard.CheckNoSecrets(in.PaceID, in.FilePath, in.Note); err != nil {
		return PaceEvaluation{}, err
	}
	paceID, err := normalizePaceID(in.PaceID)
	if err != nil {
		return PaceEvaluation{}, err
	}

	var eval PaceEvaluation
	err = t.withSessionLock(paceID, func() error {
		sess, err := t.loadSessionUnlocked(paceID)
		if err != nil {
			return err
		}
		if err := applyStepToSession(&sess, in, now); err != nil {
			return err
		}
		if err := t.saveSessionUnlocked(sess); err != nil {
			return err
		}
		eval = evaluateSession(sess, now)
		return nil
	})
	return eval, err
}

func applyStepToSession(sess *Session, in TickInput, now time.Time) error {
	nowStr := now.UTC().Format(time.RFC3339)
	switch in.Kind {
	case TickKindEdit:
		sess.NonEditCalls = 0
		sess.ConsecutiveFailures = 0
		sess.TotalEdits++
		sess.LastEditAt = nowStr
		if strings.TrimSpace(in.FilePath) != "" {
			sess.LastEditedFile = strings.TrimSpace(in.FilePath)
		}
	case TickKindNonEdit, TickKindParallelBatch:
		sess.NonEditCalls++
		if in.CyclicError {
			sess.ConsecutiveFailures++
		} else {
			sess.ConsecutiveFailures = 0
		}
	default:
		return fmt.Errorf("invalid tick kind %q (expected edit, non_edit, or parallel_batch)", in.Kind)
	}
	if strings.TrimSpace(in.Note) != "" {
		sess.LastNote = strings.TrimSpace(in.Note)
	}
	return nil
}

// Status evaluates the current session against real elapsed time without modifying counters.
func (t *Tracker) Status(in StatusInput, now time.Time) (PaceEvaluation, error) {
	paceID, err := normalizePaceID(in.PaceID)
	if err != nil {
		return PaceEvaluation{}, err
	}
	var eval PaceEvaluation
	err = t.withSessionRLock(paceID, func() error {
		sess, err := t.loadSessionUnlocked(paceID)
		if err != nil {
			return err
		}
		eval = evaluateSession(sess, now)
		return nil
	})
	return eval, err
}

// Reset resets the session timer and counters after user direction, optionally updating thresholds.
func (t *Tracker) Reset(in ResetInput, now time.Time) (PaceEvaluation, error) {
	if err := guard.CheckNoSecrets(in.PaceID, in.Note); err != nil {
		return PaceEvaluation{}, err
	}
	paceID, err := normalizePaceID(in.PaceID)
	if err != nil {
		return PaceEvaluation{}, err
	}

	var eval PaceEvaluation
	err = t.withSessionLock(paceID, func() error {
		sess, err := t.loadSessionUnlocked(paceID)
		if err != nil {
			return err
		}
		if err := updateSessionThresholds(&sess, in); err != nil {
			return err
		}
		sess.NonEditCalls = 0
		sess.ConsecutiveFailures = 0
		sess.LastEditAt = now.UTC().Format(time.RFC3339)
		if strings.TrimSpace(in.Note) != "" {
			sess.LastNote = strings.TrimSpace(in.Note)
		}
		if err := t.saveSessionUnlocked(sess); err != nil {
			return err
		}
		eval = evaluateSession(sess, now)
		return nil
	})
	return eval, err
}

func updateSessionThresholds(sess *Session, in ResetInput) error {
	if in.Profile != "" || in.TimeLimitSec != 0 || in.CallLimit != 0 {
		p := in.Profile
		if p == "" {
			p = sess.Profile
		}
		preset, err := ResolvePreset(p, in.TimeLimitSec, in.CallLimit)
		if err != nil {
			return err
		}
		sess.Profile = preset.Profile
		if in.Profile != "" || in.TimeLimitSec > 0 {
			sess.TimeLimitSec = preset.TimeLimitSec
		}
		if in.Profile != "" || in.CallLimit > 0 {
			sess.CallLimit = preset.CallLimit
		}
	}
	if in.Mode != "" {
		mode, intervalSec, err := ResolveExecMode(in.Mode)
		if err != nil {
			return err
		}
		sess.Mode = mode
		sess.CheckIntervalSec = intervalSec
	}
	return nil
}

func (t *Tracker) saveSession(sess Session) error {
	return t.withSessionLock(sess.PaceID, func() error {
		return t.saveSessionUnlocked(sess)
	})
}

func (t *Tracker) saveSessionUnlocked(sess Session) error {
	return store.WriteJSONAtomicRoot(t.stateDir, sessionKey(sess.PaceID)+".json", sess, 0o600)
}

func (t *Tracker) loadSessionUnlocked(paceID string) (Session, error) {
	sess, err := store.ReadJSONRoot[Session](t.stateDir, sessionKey(paceID)+".json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Session{}, fmt.Errorf("pacing session %q not found (call pace_start first): %w", paceID, err)
		}
		return Session{}, fmt.Errorf("load pacing session %q: %w", paceID, err)
	}
	return sess, nil
}
