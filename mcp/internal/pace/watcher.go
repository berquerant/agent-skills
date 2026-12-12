package pace

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/guard"
	"github.com/berquerant/agent-skills/mcp/internal/store"
)

// Watch registers a background process/command and records its initial log/artifact state.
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
	logSize, logMod, _, err := statFileMeta(in.LogPath)
	if err != nil {
		return WatchOutput{}, err
	}
	_, artMod, _, err := statFileMeta(in.ArtifactPath)
	if err != nil {
		return WatchOutput{}, err
	}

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
		LastLogSize:      logSize,
		LastLogMod:       logMod,
		LastArtifactMod:  artMod,
	}
	if err := t.saveWatch(entry); err != nil {
		return WatchOutput{}, err
	}
	return WatchOutput{OK: true, Watch: entry}, nil
}

func validateWatchInput(in WatchInput) error {
	if err := guard.CheckPathAllowed(in.LogPath); err != nil {
		return err
	}
	if err := guard.CheckPathAllowed(in.ArtifactPath); err != nil {
		return err
	}
	if err := guard.CheckNoSecrets(in.WatchID, in.Command, in.LogPath, in.ArtifactPath); err != nil {
		return err
	}
	if in.PID <= 0 && strings.TrimSpace(in.LogPath) == "" && strings.TrimSpace(in.ArtifactPath) == "" {
		return fmt.Errorf("at least one of pid (> 0), log_path, or artifact_path is required")
	}
	if in.PID > 0 {
		if _, _, _, _, err := inspectProcess(in.PID); err != nil {
			return err
		}
	}
	return nil
}

func resolveWatchID(raw string) (string, error) {
	watchID := strings.TrimSpace(raw)
	if watchID == "" {
		id, err := store.GenerateID()
		if err != nil {
			return "", err
		}
		return "watch-" + id[:12], nil
	}
	if !safePaceIDRe.MatchString(watchID) {
		return "", fmt.Errorf("invalid watch_id %q", raw)
	}
	return watchID, nil
}

// CheckLiveness samples a registered watch entry's process and log/artifact activity.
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
		sampled, err := sampleWatchState(&entry, now)
		if err != nil {
			return err
		}
		out = sampled
		return t.saveWatchUnlocked(entry)
	})
	return out, err
}

func sampleWatchState(entry *WatchEntry, now time.Time) (LivenessOutput, error) {
	nowStr := now.UTC().Format(time.RFC3339)
	elapsedSec := secondsBetween(entry.StartedAt, now)

	logAdvanced, artChanged, err := refreshWatchArtifacts(entry)
	if err != nil {
		return LivenessOutput{}, err
	}
	if logAdvanced || artChanged {
		entry.LastActivityAt = nowStr
		entry.StallChecks = 0
	}

	idleSec := secondsBetween(entry.LastActivityAt, now)
	procAlive, isZombie, cpuPct, rssKB, err := inspectProcess(entry.PID)
	if err != nil {
		return LivenessOutput{}, err
	}
	if cpuPct > 0.1 {
		entry.LastActivityAt = nowStr
		idleSec = 0
		entry.StallChecks = 0
	}

	state, reasons := classifyLiveness(entry, procAlive, isZombie, cpuPct, logAdvanced, artChanged, idleSec)
	report := ""
	if state == LivenessStalled || state == LivenessZombie {
		report = renderStallReport(*entry, elapsedSec, idleSec, cpuPct, rssKB, reasons)
	}

	return LivenessOutput{
		OK:          true,
		WatchID:     entry.WatchID,
		State:       state,
		ElapsedSec:  elapsedSec,
		IdleSec:     idleSec,
		CPU:         cpuPct,
		RSSKB:       rssKB,
		LogAdvanced: logAdvanced,
		Reasons:     reasons,
		StallReport: report,
		Watch:       *entry,
	}, nil
}

func refreshWatchArtifacts(entry *WatchEntry) (logAdvanced, artChanged bool, err error) {
	if entry.LogPath != "" {
		sz, mod, ok, statErr := statFileMeta(entry.LogPath)
		if statErr != nil {
			return false, false, statErr
		}
		if (ok && sz != entry.LastLogSize) || (mod != "" && mod != entry.LastLogMod) {
			logAdvanced = true
			entry.LastLogSize = sz
			entry.LastLogMod = mod
		}
	}
	if entry.ArtifactPath != "" {
		_, mod, _, statErr := statFileMeta(entry.ArtifactPath)
		if statErr != nil {
			return false, false, statErr
		}
		if mod != "" && mod != entry.LastArtifactMod {
			artChanged = true
			entry.LastArtifactMod = mod
		}
	}
	return logAdvanced, artChanged, nil
}

func classifyLiveness(
	entry *WatchEntry,
	procAlive, isZombie bool,
	cpuPct float64,
	logAdvanced, artChanged bool,
	idleSec int,
) (LivenessState, []string) {
	if entry.PID > 0 && !procAlive {
		return LivenessExited, []string{fmt.Sprintf("process %d has exited", entry.PID)}
	}
	if isZombie {
		return LivenessZombie, []string{fmt.Sprintf("process %d is in zombie (Z) state", entry.PID)}
	}
	if !logAdvanced && !artChanged && cpuPct <= 0.1 && idleSec >= entry.CheckIntervalSec {
		entry.StallChecks++
		msg := fmt.Sprintf("no log/artifact activity for %ds (>= check interval %ds)", idleSec, entry.CheckIntervalSec)
		if entry.PID > 0 {
			msg = fmt.Sprintf("no log/artifact activity and CPU %.1f%% for %ds (>= check interval %ds)", cpuPct, idleSec, entry.CheckIntervalSec)
		}
		return LivenessStalled, []string{msg}
	}
	return LivenessActive, []string{"process/artifacts showing normal liveness"}
}

func inspectProcess(pid int) (alive, zombie bool, cpuPct float64, rssKB int64, err error) {
	if pid <= 0 {
		return true, false, 0, 0, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, psErr := exec.CommandContext(ctx, "ps", "-o", "uid=,state=,pcpu=,rss=", "-p", strconv.Itoa(pid)).Output()
	if psErr == nil {
		fields := strings.Fields(strings.TrimSpace(string(out)))
		if len(fields) >= 4 {
			if uid, uErr := strconv.Atoi(fields[0]); uErr == nil && uid != os.Getuid() {
				return false, false, 0, 0, fmt.Errorf("process %d is owned by another user (uid %d); monitoring foreign processes is denied", pid, uid)
			}
			st := strings.ToUpper(fields[1])
			cpu, _ := strconv.ParseFloat(fields[2], 64)
			rss, _ := strconv.ParseInt(fields[3], 10, 64)
			return true, strings.HasPrefix(st, "Z"), cpu, rss, nil
		}
	}

	killErr := syscall.Kill(pid, 0)
	if killErr == nil {
		return true, false, 0, 0, nil
	}
	if errors.Is(killErr, syscall.EPERM) {
		return false, false, 0, 0, fmt.Errorf("process %d is owned by another user; monitoring foreign processes is denied", pid)
	}
	return false, false, 0, 0, nil
}

func statFileMeta(path string) (int64, string, bool, error) {
	if strings.TrimSpace(path) == "" {
		return 0, "", false, nil
	}
	if err := guard.CheckPathAllowed(path); err != nil {
		return 0, "", false, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return 0, "", false, nil
	}
	return info.Size(), info.ModTime().UTC().Format(time.RFC3339Nano), true, nil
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
