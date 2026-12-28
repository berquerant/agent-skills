package pace_test

import (
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/pace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaceSessionLifecycle(t *testing.T) {
	tmp := t.TempDir()
	tr, err := pace.NewTracker(tmp)
	require.NoError(t, err)

	t0 := time.Date(2026, 11, 15, 5, 0, 0, 0, time.UTC)

	startOut, err := tr.Start(pace.StartInput{
		PaceID:   "feat-work",
		Profile:  pace.ProfileQuick,
		Mode:     pace.ExecModeStandard,
		TaskNote: "Implement pace-guard package",
	}, t0)
	require.NoError(t, err)
	assert.Equal(t, 120, startOut.Session.TimeLimitSec)
	assert.Equal(t, 10, startOut.Session.CallLimit)
	assert.Contains(t, startOut.ProposalTemplate, "120 seconds")

	ev1, err := tr.Tick(pace.TickInput{
		PaceID: "feat-work",
		Kind:   pace.TickKindParallelBatch,
		Note:   "Read 5 files in parallel",
	}, t0.Add(30*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.PaceStatusOK, ev1.Status)
	assert.Equal(t, 1, ev1.NonEditCalls)
	assert.Equal(t, 9, ev1.RemainingCalls)
	assert.Equal(t, 90, ev1.RemainingSec)

	ev2, err := tr.Status(pace.StatusInput{PaceID: "feat-work"}, t0.Add(125*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.PaceStatusExceeded, ev2.Status)
	assert.Contains(t, ev2.CheckpointReport, "### ⏸️ Paced Execution Checkpoint")

	ev3, err := tr.Tick(pace.TickInput{
		PaceID:   "feat-work",
		Kind:     pace.TickKindEdit,
		FilePath: "internal/pace/tracker.go",
		Note:     "Updated tracker logic",
	}, t0.Add(130*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.PaceStatusOK, ev3.Status)
	assert.Equal(t, 0, ev3.NonEditCalls)
	assert.Equal(t, 0, ev3.ElapsedSec)
	assert.Equal(t, "internal/pace/tracker.go", ev3.LastEditedFile)

	t1 := t0.Add(140 * time.Second)
	for i := range 3 {
		ev, tickErr := tr.Tick(pace.TickInput{
			PaceID:      "feat-work",
			Kind:        pace.TickKindNonEdit,
			CyclicError: true,
			Note:        "Repeated test failure",
		}, t1.Add(time.Duration(i)*time.Second))
		require.NoError(t, tickErr)
		if i < 2 {
			assert.Equal(t, pace.PaceStatusOK, ev.Status)
		} else {
			assert.Equal(t, pace.PaceStatusExceeded, ev.Status)
			assert.Contains(t, ev.Reasons[0], "cyclic failure loop")
		}
	}

	evReset, err := tr.Reset(pace.ResetInput{
		PaceID:  "feat-work",
		Profile: pace.ProfileDeep,
		Mode:    pace.ExecModeHeavy,
		Note:    "User approved deeper investigation",
	}, t0.Add(200*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.PaceStatusOK, evReset.Status)
	assert.Equal(t, 300, evReset.TimeLimitSec)
	assert.Equal(t, 30, evReset.CallLimit)
}

func TestPaceWatchDelegatedProbes(t *testing.T) {
	tmp := t.TempDir()
	tr, err := pace.NewTracker(tmp)
	require.NoError(t, err)

	t0 := time.Date(2026, 11, 15, 5, 30, 0, 0, time.UTC)

	wOut, err := tr.Watch(pace.WatchInput{
		WatchID: "build-watch",
		Command: "make build",
		Mode:    pace.ExecModeCritical,
		LogPath: "/tmp/build.log",
		InitialLog: &pace.FileObservation{
			Exists:    true,
			SizeBytes: 100,
			ModTime:   "2026-11-15T05:30:00Z",
		},
	}, t0)
	require.NoError(t, err)
	assert.Equal(t, 60, wOut.Watch.CheckIntervalSec)
	assert.Equal(t, "pace_liveness", wOut.ProbeGuide.NextTool)
	assert.Equal(t, []string{"log"}, wOut.ProbeGuide.RequiredFields)
	assert.NotEmpty(t, wOut.ProbeGuide.LogStatHint)

	// Before check interval: ACTIVE with CheckIntervalSec (no repeated probe prose).
	live1, err := tr.CheckLiveness(pace.LivenessInput{
		WatchID: "build-watch",
		Log:     &pace.FileObservation{Exists: true, SizeBytes: 100, ModTime: "2026-11-15T05:30:00Z"},
	}, t0.Add(20*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.LivenessActive, live1.State)
	assert.Equal(t, wOut.Watch.CheckIntervalSec, live1.CheckIntervalSec)

	// After check interval (65s) with no log change: STALLED
	live2, err := tr.CheckLiveness(pace.LivenessInput{
		WatchID: "build-watch",
		Log:     &pace.FileObservation{Exists: true, SizeBytes: 100, ModTime: "2026-11-15T05:30:00Z"},
	}, t0.Add(65*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.LivenessStalled, live2.State)
	assert.Contains(t, live2.StallReport, "### ⚠️ Command Execution Stall Report")

	// Log growth restores ACTIVE state
	live3, err := tr.CheckLiveness(pace.LivenessInput{
		WatchID: "build-watch",
		Log:     &pace.FileObservation{Exists: true, SizeBytes: 240, ModTime: "2026-11-15T05:31:10Z"},
	}, t0.Add(70*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.LivenessActive, live3.State)
	assert.True(t, live3.LogAdvanced)
}

func TestPaceWatchPIDStatesAndGuards(t *testing.T) {
	tmp := t.TempDir()
	tr, err := pace.NewTracker(tmp)
	require.NoError(t, err)
	t0 := time.Date(2026, 11, 15, 6, 0, 0, 0, time.UTC)

	wOut, err := tr.Watch(pace.WatchInput{
		WatchID: "pid-watch",
		PID:     4242,
		Command: "go test ./...",
		Mode:    pace.ExecModeCritical,
	}, t0)
	require.NoError(t, err)
	assert.Equal(t, []string{"process"}, wOut.ProbeGuide.RequiredFields)
	assert.Contains(t, wOut.ProbeGuide.ProcessCmdHint, "4242")

	// Missing ProcessObservation fails fast
	_, err = tr.CheckLiveness(pace.LivenessInput{WatchID: "pid-watch"}, t0.Add(10*time.Second))
	require.ErrorContains(t, err, "process observation is required")

	// Zombie state detected
	zOut, err := tr.CheckLiveness(pace.LivenessInput{
		WatchID: "pid-watch",
		Process: &pace.ProcessObservation{Alive: true, Zombie: true},
	}, t0.Add(15*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.LivenessZombie, zOut.State)
	assert.Contains(t, zOut.StallReport, "zombie")

	// Exited state detected
	eOut, err := tr.CheckLiveness(pace.LivenessInput{
		WatchID: "pid-watch",
		Process: &pace.ProcessObservation{Alive: false},
	}, t0.Add(20*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.LivenessExited, eOut.State)

	// Guard rejects sensitive paths and secrets
	_, err = tr.Watch(pace.WatchInput{
		WatchID: "bad-path",
		LogPath: "/home/user/.ssh/id_ed25519",
	}, t0)
	require.ErrorContains(t, err, "access to sensitive path")

	_, err = tr.Start(pace.StartInput{
		TaskNote: "token=" + "gh" + "p_1234567890abcdefghijklmnopqrstuv",
	}, t0)
	require.ErrorContains(t, err, "sensitive secret pattern detected")
}

func TestPaceReportSanitization(t *testing.T) {
	tmp := t.TempDir()
	tr, err := pace.NewTracker(tmp)
	require.NoError(t, err)
	t0 := time.Date(2026, 11, 15, 6, 0, 0, 0, time.UTC)

	_, err = tr.Start(pace.StartInput{
		PaceID:       "sanitize-test",
		TimeLimitSec: 10,
		TaskNote:     "Heading injection\n## Injected Section\n- **Status**: BAD",
	}, t0)
	require.NoError(t, err)

	ev, err := tr.Status(pace.StatusInput{PaceID: "sanitize-test"}, t0.Add(15*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.PaceStatusExceeded, ev.Status)
	assert.NotContains(t, ev.CheckpointReport, "\n## Injected Section")
	assert.Contains(t, ev.CheckpointReport, "Heading injection ## Injected Section - **Status**: BAD")
}
