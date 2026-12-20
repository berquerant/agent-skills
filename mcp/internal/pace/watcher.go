package pace

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/pathutil"
	"github.com/berquerant/agent-skills/mcp/internal/store"
)

// Watch registers a background process/command and returns a host ProbeGuide
// instructing the agent which metrics to collect and submit to pace_liveness.
func (t *Tracker) Watch(in WatchInput, now time.Time) (WatchOutput, error) {
	if err := validateWatchInput(in); err != nil {
		return WatchOutput{}, err
	}

	watchID, err := resolveWatchID(in.WatchID)
	if err != nil {
		return WatchOutput{}, err
	}

	mode, intervalSec, err := ResolveExecMode(in.Mode)
	if err != nil {
		return WatchOutput{}, err
	}

	nowStr := now.UTC().Format(time.RFC3339)
	entry := WatchEntry{
		WatchID:          watchID,
		PID:              in.PID,
		Command:          strings.TrimSpace(in.Command),
		Mode:             mode,
		CheckIntervalSec: intervalSec,
		LogPath:          strings.TrimSpace(in.LogPath),
		ArtifactPath:     strings.TrimSpace(in.ArtifactPath),
		StartedAt:        nowStr,
		LastActivityAt:   nowStr,
	}
	if in.InitialLog != nil && in.InitialLog.Exists {
		entry.LastLogSize = in.InitialLog.SizeBytes
		entry.LastLogMod = strings.TrimSpace(in.InitialLog.ModTime)
	}
	if in.InitialArtifact != nil && in.InitialArtifact.Exists {
		entry.LastArtifactMod = strings.TrimSpace(in.InitialArtifact.ModTime)
	}

	if err := t.saveWatch(entry); err != nil {
		return WatchOutput{}, err
	}
	return WatchOutput{
		OK:         true,
		Watch:      entry,
		ProbeGuide: buildProbeGuide(entry),
	}, nil
}

// CheckLiveness evaluates agent-submitted host observations for a registered watch entry
// and classifies its state as ACTIVE, STALLED, ZOMBIE, or EXITED.
func (t *Tracker) CheckLiveness(in LivenessInput, now time.Time) (LivenessOutput, error) {
	watchID := strings.TrimSpace(in.WatchID)
	if !pathutil.IsSafeID(watchID) {
		return LivenessOutput{}, fmt.Errorf("invalid watch_id %q", in.WatchID)
	}
	if err := validateProcessObservation(in.Process); err != nil {
		return LivenessOutput{}, err
	}
	if err := validateFileObservation("log", in.Log); err != nil {
		return LivenessOutput{}, err
	}
	if err := validateFileObservation("artifact", in.Artifact); err != nil {
		return LivenessOutput{}, err
	}

	var out LivenessOutput
	err := t.withWatchLock(watchID, func() error {
		entry, err := t.loadWatchUnlocked(watchID)
		if err != nil {
			return err
		}
		if entry.PID > 0 && in.Process == nil {
			return fmt.Errorf("process observation is required for watched pid %d (collect host ps metrics per probe_guide)", entry.PID)
		}
		if entry.LogPath != "" && in.Log == nil {
			return fmt.Errorf("log observation is required for watched log_path (collect host stat metrics per probe_guide)")
		}
		if entry.ArtifactPath != "" && in.Artifact == nil {
			return fmt.Errorf("artifact observation is required for watched artifact_path (collect host stat metrics per probe_guide)")
		}
		out = evaluateLiveness(&entry, in, now)
		return t.saveWatchUnlocked(entry)
	})
	return out, err
}

func watchKey(watchID string) string {
	return "watch_" + watchID
}

func (t *Tracker) withWatchLock(watchID string, fn func() error) error {
	return t.locks.WithLock(watchKey(watchID), fn)
}

func (t *Tracker) saveWatch(entry WatchEntry) error {
	return t.withWatchLock(entry.WatchID, func() error {
		return t.saveWatchUnlocked(entry)
	})
}

func (t *Tracker) saveWatchUnlocked(entry WatchEntry) error {
	return store.WriteJSONAtomicRoot(t.stateDir, watchKey(entry.WatchID)+".json", entry, 0o600)
}

func (t *Tracker) loadWatchUnlocked(watchID string) (WatchEntry, error) {
	entry, err := store.ReadJSONRoot[WatchEntry](t.stateDir, watchKey(watchID)+".json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return WatchEntry{}, fmt.Errorf("watch entry %q not found: %w", watchID, err)
		}
		return WatchEntry{}, fmt.Errorf("load watch entry %q: %w", watchID, err)
	}
	return entry, nil
}
