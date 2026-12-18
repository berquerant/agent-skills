//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/pace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runPaceE2E exercises all 6 pace-guard tools:
//   - Edit-pacing lifecycle: start -> tick(non_edit) -> tick(edit resets counter) -> status -> reset.
//   - 2-round-trip command liveness state machine: watch (registers baseline) -> liveness (submits host probe).
//
// Returns the pace session ID for cross-restart persistence verification.
func runPaceE2E(t *testing.T, h *mcpHarness) string {
	t.Helper()

	const paceID = "e2e-pace"

	// Step 1: Start an edit-pacing session and verify non-edit increment followed by edit reset.
	startOut := callToolJSON[pace.StartOutput](t, h, "pace_start", map[string]any{
		"pace_id":   paceID,
		"profile":   "standard",
		"mode":      "standard",
		"task_note": "container E2E pace verification",
	})
	require.True(t, startOut.OK)
	assert.Equal(t, paceID, startOut.Session.PaceID)

	tickNonEdit := callToolJSON[pace.PaceEvaluation](t, h, "pace_tick", map[string]any{
		"pace_id": paceID,
		"kind":    "non_edit",
		"note":    "inspected config",
	})
	assert.True(t, tickNonEdit.OK)
	assert.Equal(t, 1, tickNonEdit.NonEditCalls)

	tickEdit := callToolJSON[pace.PaceEvaluation](t, h, "pace_tick", map[string]any{
		"pace_id":   paceID,
		"kind":      "edit",
		"file_path": "/workspace/sample/main.go",
		"note":      "updated handler",
	})
	assert.True(t, tickEdit.OK)
	assert.Equal(t, 0, tickEdit.NonEditCalls)
	assert.Equal(t, "/workspace/sample/main.go", tickEdit.LastEditedFile)

	// Step 2: Increment non-edit calls again so pace_reset proves an actual counter reset (1 -> 0).
	statusOut := callToolJSON[pace.PaceEvaluation](t, h, "pace_status", map[string]any{
		"pace_id": paceID,
	})
	assert.True(t, statusOut.OK)
	assert.Equal(t, pace.PaceStatusOK, statusOut.Status)

	tickBeforeReset := callToolJSON[pace.PaceEvaluation](t, h, "pace_tick", map[string]any{
		"pace_id": paceID,
		"kind":    "non_edit",
		"note":    "trigger counter before reset",
	})
	assert.True(t, tickBeforeReset.OK)
	assert.Equal(t, 1, tickBeforeReset.NonEditCalls)

	resetOut := callToolJSON[pace.PaceEvaluation](t, h, "pace_reset", map[string]any{
		"pace_id": paceID,
		"note":    "reset after E2E verification",
	})
	assert.True(t, resetOut.OK)
	assert.Equal(t, pace.PaceStatusOK, resetOut.Status)
	assert.Equal(t, 0, resetOut.NonEditCalls)
	assert.Equal(t, "reset after E2E verification", resetOut.Session.LastNote)

	// Step 3: Exercise the 2-round-trip host-delegated liveness workflow (pace_watch -> pace_liveness).
	verifyPaceWatchAndLiveness(t, h)

	return paceID
}

func verifyPaceWatchAndLiveness(t *testing.T, h *mcpHarness) {
	t.Helper()

	watchOut := callToolJSON[pace.WatchOutput](t, h, "pace_watch", map[string]any{
		"watch_id": "e2e-watch",
		"pid":      42424,
		"command":  "go test ./...",
		"mode":     "standard",
		"log_path": "/tmp/e2e-build.log",
		"initial_log": map[string]any{
			"exists":     true,
			"size_bytes": 128,
			"mod_time":   "2026-12-18T00:00:00Z",
		},
	})
	require.True(t, watchOut.OK)
	assert.Equal(t, "e2e-watch", watchOut.Watch.WatchID)
	assert.Equal(t, "pace_liveness", watchOut.ProbeGuide.NextTool)

	liveOut := callToolJSON[pace.LivenessOutput](t, h, "pace_liveness", map[string]any{
		"watch_id": "e2e-watch",
		"process": map[string]any{
			"alive":       true,
			"cpu_percent": 15.0,
			"rss_kb":      65536,
		},
		"log": map[string]any{
			"exists":     true,
			"size_bytes": 512,
			"mod_time":   "2026-12-18T00:00:10Z",
		},
	})
	assert.True(t, liveOut.OK)
	assert.Equal(t, pace.LivenessActive, liveOut.State)
	assert.True(t, liveOut.LogAdvanced)
}
