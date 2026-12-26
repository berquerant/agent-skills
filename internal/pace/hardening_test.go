package pace_test

import (
	"context"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/pace"
	"github.com/berquerant/agent-skills/internal/testutil"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaceValidationAndMonotonicProbes(t *testing.T) {
	t.Parallel()
	_, err := pace.NewTracker("")
	require.ErrorContains(t, err, "required")

	tr, err := pace.NewTracker(t.TempDir())
	require.NoError(t, err)
	t0 := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)

	_, err = tr.Start(pace.StartInput{TimeLimitSec: -1}, t0)
	require.ErrorContains(t, err, "time_limit_sec")

	_, err = tr.Watch(pace.WatchInput{PID: -1, LogPath: "/tmp/a.log"}, t0)
	require.ErrorContains(t, err, "pid must be >= 0")

	_, err = tr.Watch(pace.WatchInput{
		WatchID:    "log-watch",
		LogPath:    "/tmp/a.log",
		Mode:       pace.ExecModeCritical,
		InitialLog: &pace.FileObservation{Exists: true, SizeBytes: 200, ModTime: "2026-12-10T08:00:00Z"},
	}, t0)
	require.NoError(t, err)

	// Missing required log observation fails fast.
	_, err = tr.CheckLiveness(pace.LivenessInput{WatchID: "log-watch"}, t0.Add(10*time.Second))
	require.ErrorContains(t, err, "log observation is required")

	// Negative / NaN metrics rejected.
	_, err = tr.CheckLiveness(pace.LivenessInput{
		WatchID: "log-watch",
		Log:     &pace.FileObservation{Exists: true, SizeBytes: -5},
	}, t0.Add(10*time.Second))
	require.ErrorContains(t, err, "size_bytes")

	_, err = tr.CheckLiveness(pace.LivenessInput{
		WatchID: "log-watch",
		Log:     &pace.FileObservation{Exists: true, SizeBytes: 200},
		Process: &pace.ProcessObservation{Alive: true, CPUPercent: math.NaN()},
	}, t0.Add(10*time.Second))
	require.ErrorContains(t, err, "cpu_percent")

	// Stale/replayed smaller size + older mtime must NOT falsely reset STALLED to ACTIVE,
	// and PID == 0 ignores Process.Zombie.
	stalled, err := tr.CheckLiveness(pace.LivenessInput{
		WatchID: "log-watch",
		Log:     &pace.FileObservation{Exists: true, SizeBytes: 100, ModTime: "2026-12-10T07:59:00Z"},
		Process: &pace.ProcessObservation{Alive: true, Zombie: true},
	}, t0.Add(70*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.LivenessStalled, stalled.State)
	assert.False(t, stalled.LogAdvanced)

	// Growth with empty ModTime preserves LastLogMod.
	grown, err := tr.CheckLiveness(pace.LivenessInput{
		WatchID: "log-watch",
		Log:     &pace.FileObservation{Exists: true, SizeBytes: 300, ModTime: ""},
	}, t0.Add(75*time.Second))
	require.NoError(t, err)
	assert.Equal(t, pace.LivenessActive, grown.State)
	assert.Equal(t, "2026-12-10T08:00:00Z", grown.Watch.LastLogMod)
}

func TestPaceLastEditedFileSanitizationAndMCP(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0.0.1"}, nil)
	env := feature.Env{
		StateDir:      dir,
		MaxOutputSize: 32768,
		Clock:         testutil.NewManualClock(time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)),
	}
	require.NoError(t, pace.NewFeature().Register(srv, env))
	client := testutil.ConnectInMemory(t, srv)

	startRes, err := client.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "pace_start",
		Arguments: map[string]any{"pace_id": "mcp-race", "call_limit": 2},
	})
	require.NoError(t, err)
	require.False(t, startRes.IsError)

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			res, callErr := client.CallTool(context.Background(), &mcp.CallToolParams{
				Name:      "pace_tick",
				Arguments: map[string]any{"pace_id": "mcp-race", "kind": "non_edit", "note": "step"},
			})
			assert.NoError(t, callErr)
			if res != nil {
				assert.False(t, res.IsError)
			}
		})
	}
	wg.Wait()

	statusRes, err := client.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "pace_status",
		Arguments: map[string]any{"pace_id": "mcp-race"},
	})
	require.NoError(t, err)
	require.False(t, statusRes.IsError)
	assert.Contains(t, statusRes.Content[0].(*mcp.TextContent).Text, `"non_edit_calls":4`)

	tr, err := pace.NewTracker(dir)
	require.NoError(t, err)
	t0 := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	_, err = tr.Start(pace.StartInput{PaceID: "file-inj", TimeLimitSec: 10}, t0)
	require.NoError(t, err)
	_, err = tr.Tick(pace.TickInput{PaceID: "file-inj", Kind: pace.TickKindEdit, FilePath: "a.go\n## Injected"}, t0.Add(time.Second))
	require.NoError(t, err)
	ev, err := tr.Status(pace.StatusInput{PaceID: "file-inj"}, t0.Add(20*time.Second))
	require.NoError(t, err)
	assert.NotContains(t, ev.CheckpointReport, "\n## Injected")
}
