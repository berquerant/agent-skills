//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/taskdag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runTaskDAGE2E exercises all 7 task-dag tools:
//   - Create a 2-step dependency DAG (step-1 -> step-2), schedule next, transition
//     step-1 through RUNNING -> COMPLETED (promoting step-2), inspect status, and render Mermaid.
//   - Create a second DAG to remain persisted across restart, list both, and delete the temporary DAG.
func runTaskDAGE2E(t *testing.T, h *mcpHarness) string {
	t.Helper()

	// Step 1: Create a temporary 2-node DAG where step-2 depends on step-1.
	tempDAG := callToolJSON[taskdag.CreateOutput](t, h, "dag_create", map[string]any{
		"dag_id": "dag-e2e-temp",
		"name":   "Temporary E2E Pipeline",
		"tasks": []map[string]any{
			{"id": "step-1", "title": "Build"},
			{"id": "step-2", "title": "Test", "depends_on": []string{"step-1"}},
		},
	})
	require.True(t, tempDAG.OK)
	assert.Equal(t, 2, tempDAG.TotalTasks)
	assert.Equal(t, []string{"step-1"}, tempDAG.ReadyTasks)

	// Step 2: Query next runnable task and advance step-1 through RUNNING -> COMPLETED to promote step-2.
	nextOut := callToolJSON[taskdag.NextOutput](t, h, "dag_next", map[string]any{
		"dag_id": "dag-e2e-temp",
	})
	assert.True(t, nextOut.OK)
	require.NotNil(t, nextOut.Task)
	assert.Equal(t, "step-1", nextOut.Task.ID)

	runOut := callToolJSON[taskdag.TransitionOutput](t, h, "dag_transition", map[string]any{
		"dag_id":  "dag-e2e-temp",
		"task_id": "step-1",
		"to":      "RUNNING",
		"note":    "started",
	})
	assert.True(t, runOut.OK)
	assert.Equal(t, taskdag.StateRunning, runOut.Task.State)

	doneOut := callToolJSON[taskdag.TransitionOutput](t, h, "dag_transition", map[string]any{
		"dag_id":  "dag-e2e-temp",
		"task_id": "step-1",
		"to":      "COMPLETED",
		"note":    "finished",
	})
	assert.True(t, doneOut.OK)
	assert.Equal(t, []string{"step-2"}, doneOut.PromotedTasks)

	// Step 3: Verify aggregate state counts and Mermaid diagram rendering.
	statusOut := callToolJSON[taskdag.StatusOutput](t, h, "dag_status", map[string]any{
		"dag_id": "dag-e2e-temp",
	})
	assert.True(t, statusOut.OK)
	assert.Equal(t, 1, statusOut.Counts[taskdag.StateCompleted])
	assert.Equal(t, 1, statusOut.Counts[taskdag.StateReady])

	renderOut := callToolJSON[taskdag.RenderOutput](t, h, "dag_render", map[string]any{
		"dag_id": "dag-e2e-temp",
	})
	assert.True(t, renderOut.OK)
	assert.Contains(t, renderOut.Mermaid, "step-1")
	assert.Contains(t, renderOut.Mermaid, "step-2")

	// Step 4: Create a second DAG kept for restart persistence, list all DAGs, and delete the temporary one.
	persistDAG := callToolJSON[taskdag.CreateOutput](t, h, "dag_create", map[string]any{
		"dag_id": "dag-e2e-persist",
		"name":   "Persisted E2E Pipeline",
		"tasks": []map[string]any{
			{"id": "init", "title": "Initialize"},
		},
	})
	require.True(t, persistDAG.OK)

	listOut := callToolJSON[taskdag.ListOutput](t, h, "dag_list", map[string]any{})
	assert.True(t, listOut.OK)
	idsBefore := dagIDs(listOut.DAGs)
	assert.Contains(t, idsBefore, "dag-e2e-temp")
	assert.Contains(t, idsBefore, "dag-e2e-persist")

	delOut := callToolJSON[taskdag.DeleteOutput](t, h, "dag_delete", map[string]any{
		"dag_id": "dag-e2e-temp",
	})
	assert.True(t, delOut.OK)
	assert.True(t, delOut.Deleted)

	// Confirm the deleted DAG is absent from subsequent listings while the persisted DAG remains.
	listAfter := callToolJSON[taskdag.ListOutput](t, h, "dag_list", map[string]any{})
	assert.True(t, listAfter.OK)
	idsAfter := dagIDs(listAfter.DAGs)
	assert.NotContains(t, idsAfter, "dag-e2e-temp")
	assert.Contains(t, idsAfter, "dag-e2e-persist")

	return persistDAG.DAGID
}

func dagIDs(dags []taskdag.DAGSummary) []string {
	ids := make([]string, 0, len(dags))
	for _, d := range dags {
		ids = append(ids, d.DAGID)
	}
	return ids
}
