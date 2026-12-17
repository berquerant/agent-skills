package pace

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/guard"
	"github.com/berquerant/agent-skills/mcp/internal/store"
)

const (
	activeCPUPercentThreshold = 0.1
	maxModTimeBytes           = 128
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

func validateWatchInput(in WatchInput) error {
	if in.PID < 0 {
		return fmt.Errorf("pid must be >= 0 (got %d)", in.PID)
	}
	if err := guard.CheckPathAllowed(in.LogPath); err != nil {
		return err
	}
	if err := guard.CheckPathAllowed(in.ArtifactPath); err != nil {
		return err
	}
	if err := guard.CheckNoSecrets(in.WatchID, in.Command, in.LogPath, in.ArtifactPath); err != nil {
		return err
	}
	if err := validateFileObservation("initial_log", in.InitialLog); err != nil {
		return err
	}
	if err := validateFileObservation("initial_artifact", in.InitialArtifact); err != nil {
		return err
	}
	if in.PID <= 0 && strings.TrimSpace(in.LogPath) == "" && strings.TrimSpace(in.ArtifactPath) == "" {
		return fmt.Errorf("at least one of pid (> 0), log_path, or artifact_path is required")
	}
	return nil
}

func validateFileObservation(field string, obs *FileObservation) error {
	if obs == nil {
		return nil
	}
	if obs.SizeBytes < 0 {
		return fmt.Errorf("%s.size_bytes must be >= 0 (got %d)", field, obs.SizeBytes)
	}
	if len(obs.ModTime) > maxModTimeBytes {
		return fmt.Errorf("%s.mod_time exceeds max length %d bytes", field, maxModTimeBytes)
	}
	if obs.ModTime != "" {
		if err := guard.CheckNoSecrets(obs.ModTime); err != nil {
			return fmt.Errorf("%s.mod_time failed secret check: %w", field, err)
		}
	}
	return nil
}

func validateProcessObservation(obs *ProcessObservation) error {
	if obs == nil {
		return nil
	}
	if obs.CPUPercent < 0 || math.IsNaN(obs.CPUPercent) || math.IsInf(obs.CPUPercent, 0) {
		return fmt.Errorf("process.cpu_percent must be a finite number >= 0")
	}
	if obs.RSSKB < 0 {
		return fmt.Errorf("process.rss_kb must be >= 0 (got %d)", obs.RSSKB)
	}
	return nil
}

func resolveWatchID(raw string) (string, error) {
	watchID := strings.TrimSpace(raw)
	if watchID == "" {
		return "watch-" + store.GenerateID(), nil
	}
	if !safePaceIDRe.MatchString(watchID) {
		return "", fmt.Errorf("invalid watch_id %q", raw)
	}
	return watchID, nil
}

func buildProbeGuide(entry WatchEntry) ProbeGuide {
	var required []string
	guide := ProbeGuide{
		NextTool:         "pace_liveness",
		CheckIntervalSec: entry.CheckIntervalSec,
	}
	if entry.PID > 0 {
		required = append(required, "process")
		guide.ProcessCmdHint = fmt.Sprintf("ps -o state=,pcpu=,rss= -p %d", entry.PID)
	}
	if entry.LogPath != "" {
		required = append(required, "log")
		guide.LogStatHint = "Inspect log file existence, byte size, and mtime (e.g. stat -f '%z %m' on macOS or stat -c '%s %Y' on Linux)"
	}
	if entry.ArtifactPath != "" {
		required = append(required, "artifact")
		guide.ArtifactStatHint = "Inspect artifact file existence and mtime (e.g. stat -f '%m' on macOS or stat -c '%Y' on Linux)"
	}
	if required == nil {
		required = []string{}
	}
	guide.RequiredFields = required
	guide.Instructions = fmt.Sprintf(
		"Collect host observations for [%s] after %ds and submit them to pace_liveness with watch_id=%q.",
		strings.Join(required, ", "),
		entry.CheckIntervalSec,
		entry.WatchID,
	)
	return guide
}

// CheckLiveness evaluates agent-submitted host observations for a registered watch entry
// and classifies its state as ACTIVE, STALLED, ZOMBIE, or EXITED.
func (t *Tracker) CheckLiveness(in LivenessInput, now time.Time) (LivenessOutput, error) {
	watchID := strings.TrimSpace(in.WatchID)
	if !safePaceIDRe.MatchString(watchID) {
		return LivenessOutput{}, fmt.Errorf("invalid watch_id %q", in.WatchID)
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
		if err := validateProcessObservation(in.Process); err != nil {
			return err
		}
		if err := validateFileObservation("log", in.Log); err != nil {
			return err
		}
		if err := validateFileObservation("artifact", in.Artifact); err != nil {
			return err
		}
		sampled := evaluateLiveness(&entry, in, now)
		out = sampled
		return t.saveWatchUnlocked(entry)
	})
	return out, err
}

func evaluateLiveness(entry *WatchEntry, in LivenessInput, now time.Time) LivenessOutput {
	nowStr := now.UTC().Format(time.RFC3339)
	elapsedSec := secondsBetween(entry.StartedAt, now)

	logAdvanced, artChanged := applyFileObservations(entry, in)
	if logAdvanced || artChanged {
		entry.LastActivityAt = nowStr
		entry.StallChecks = 0
	}

	idleSec := secondsBetween(entry.LastActivityAt, now)
	proc := processStatus{alive: true}
	if entry.PID > 0 && in.Process != nil {
		proc = processStatus{
			alive:  in.Process.Alive,
			zombie: in.Process.Zombie,
			cpuPct: in.Process.CPUPercent,
			rssKB:  in.Process.RSSKB,
		}
		if proc.alive && !proc.zombie && proc.cpuPct > activeCPUPercentThreshold {
			entry.LastActivityAt = nowStr
			idleSec = 0
			entry.StallChecks = 0
		}
	}

	state, reasons := classifyLiveness(entry, livenessObservation{
		proc:        proc,
		logAdvanced: logAdvanced,
		artChanged:  artChanged,
		idleSec:     idleSec,
	})
	report := ""
	if state == LivenessStalled || state == LivenessZombie {
		report = renderStallReport(stallReportInput{
			entry:      *entry,
			elapsedSec: elapsedSec,
			idleSec:    idleSec,
			cpuPct:     proc.cpuPct,
			rssKB:      proc.rssKB,
			reasons:    reasons,
		})
	}
	var nextProbe *ProbeGuide
	if state == LivenessActive {
		g := buildProbeGuide(*entry)
		nextProbe = &g
	}

	return LivenessOutput{
		OK:          true,
		WatchID:     entry.WatchID,
		State:       state,
		ElapsedSec:  elapsedSec,
		IdleSec:     idleSec,
		CPU:         proc.cpuPct,
		RSSKB:       proc.rssKB,
		LogAdvanced: logAdvanced,
		Reasons:     reasons,
		StallReport: report,
		NextProbe:   nextProbe,
		Watch:       *entry,
	}
}

func applyFileObservations(entry *WatchEntry, in LivenessInput) (logAdvanced, artChanged bool) {
	if entry.LogPath != "" && in.Log != nil && in.Log.Exists {
		mod := strings.TrimSpace(in.Log.ModTime)
		modNewer := isModTimeNewer(mod, entry.LastLogMod)
		sizeGrew := in.Log.SizeBytes > entry.LastLogSize
		if sizeGrew || modNewer {
			logAdvanced = true
			entry.LastLogSize = in.Log.SizeBytes
			if modNewer {
				entry.LastLogMod = mod
			}
		}
	}
	if entry.ArtifactPath != "" && in.Artifact != nil && in.Artifact.Exists {
		mod := strings.TrimSpace(in.Artifact.ModTime)
		if isModTimeNewer(mod, entry.LastArtifactMod) {
			artChanged = true
			entry.LastArtifactMod = mod
		}
	}
	return logAdvanced, artChanged
}

func isModTimeNewer(newMod, oldMod string) bool {
	if newMod == "" || newMod == oldMod {
		return false
	}
	if oldMod == "" {
		return true
	}
	newTS, newOK := parseModTime(newMod)
	oldTS, oldOK := parseModTime(oldMod)
	if newOK && oldOK {
		return newTS.After(oldTS)
	}
	return true
}

func parseModTime(raw string) (time.Time, bool) {
	if ts, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return ts, true
	}
	if sec, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return time.Unix(sec, 0).UTC(), true
	}
	return time.Time{}, false
}

type livenessObservation struct {
	proc        processStatus
	logAdvanced bool
	artChanged  bool
	idleSec     int
}

func classifyLiveness(entry *WatchEntry, obs livenessObservation) (LivenessState, []string) {
	if entry.PID > 0 && !obs.proc.alive {
		return LivenessExited, []string{fmt.Sprintf("process %d has exited", entry.PID)}
	}
	if entry.PID > 0 && obs.proc.zombie {
		return LivenessZombie, []string{fmt.Sprintf("process %d is in zombie (Z) state", entry.PID)}
	}
	if !obs.logAdvanced && !obs.artChanged && obs.proc.cpuPct <= activeCPUPercentThreshold && obs.idleSec >= entry.CheckIntervalSec {
		entry.StallChecks++
		msg := fmt.Sprintf("no log/artifact activity for %ds (>= check interval %ds)", obs.idleSec, entry.CheckIntervalSec)
		if entry.PID > 0 {
			msg = fmt.Sprintf("no log/artifact activity and CPU %.1f%% for %ds (>= check interval %ds)", obs.proc.cpuPct, obs.idleSec, entry.CheckIntervalSec)
		}
		return LivenessStalled, []string{msg}
	}
	return LivenessActive, []string{"process/artifacts showing normal liveness"}
}

type processStatus struct {
	alive  bool
	zombie bool
	cpuPct float64
	rssKB  int64
}

func secondsBetween(startRFC3339 string, now time.Time) int {
	ts, err := time.Parse(time.RFC3339, startRFC3339)
	if err != nil || !now.After(ts) {
		return 0
	}
	return int(math.Floor(now.Sub(ts).Seconds()))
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
