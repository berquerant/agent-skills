//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/checkpoint"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runCheckpointE2E exercises all 6 checkpoint tools in lifecycle order:
// init -> append -> read -> resume -> set_status(COMPLETED) -> list,
// returning the checkpoint ID for cross-restart persistence verification.
func runCheckpointE2E(t *testing.T, h *mcpHarness) string {
	t.Helper()

	// Step 1: Initialize a new UUIDv7 checkpoint log and append a milestone step.
	initOut := callToolJSON[checkpoint.InitOutput](t, h, "checkpoint_init", map[string]any{
		"project":   "e2e-proj",
		"branch":    "main",
		"context":   "container-e2e",
		"title":     "Container E2E Checkpoint",
		"objective": "Verify all checkpoint tools over container stdio",
	})
	require.True(t, initOut.OK)
	require.NotEmpty(t, initOut.CheckpointID)
	assert.True(t, initOut.Created)

	appendOut := callToolJSON[checkpoint.AppendOutput](t, h, "checkpoint_append", map[string]any{
		"checkpoint_id": initOut.CheckpointID,
		"title":         "Verify write path",
		"status":        "COMPLETED",
		"actions":       []string{"Ran container checkpoint append"},
		"findings":      []string{"Persisted to /data/checkpoints"},
		"decisions":     []string{"Continue E2E suite"},
		"next_steps":    []string{"Read and resume checkpoint"},
	})
	assert.True(t, appendOut.OK)
	assert.Equal(t, 1, appendOut.Step)

	// Step 2: Verify raw Markdown reading and structured context recovery by project/branch/context.
	readOut := callToolJSON[checkpoint.ReadOutput](t, h, "checkpoint_read", map[string]any{
		"checkpoint_id": initOut.CheckpointID,
	})
	assert.True(t, readOut.OK)
	assert.Contains(t, readOut.Body, "Verify write path")

	resumeOut := callToolJSON[checkpoint.ResumeOutput](t, h, "checkpoint_resume", map[string]any{
		"project":         "e2e-proj",
		"branch":          "main",
		"context":         "container-e2e",
		"include_entries": true,
	})
	assert.True(t, resumeOut.OK)
	assert.Equal(t, initOut.CheckpointID, resumeOut.CheckpointID)
	assert.Equal(t, "Container E2E Checkpoint", resumeOut.Header.Title)
	assert.Equal(t, 1, resumeOut.TotalSteps)
	require.Len(t, resumeOut.Entries, 1)
	assert.Equal(t, "Verify write path", resumeOut.Entries[0].Title)

	// Step 3: Mark the checkpoint completed and confirm it appears in filtered listings.
	statusOut := callToolJSON[checkpoint.SetStatusOutput](t, h, "checkpoint_set_status", map[string]any{
		"checkpoint_id": initOut.CheckpointID,
		"status":        "COMPLETED",
	})
	assert.True(t, statusOut.OK)
	assert.Equal(t, checkpoint.LogStatusCompleted, statusOut.Status)

	listOut := callToolJSON[checkpoint.ListOutput](t, h, "checkpoint_list", map[string]any{
		"project": "e2e-proj",
	})
	assert.True(t, listOut.OK)
	assert.GreaterOrEqual(t, listOut.Total, 1)
	require.NotEmpty(t, listOut.Logs)
	assert.Equal(t, initOut.CheckpointID, listOut.Logs[0].CheckpointID)
	assert.Equal(t, checkpoint.LogStatusCompleted, listOut.Logs[0].Status)

	return initOut.CheckpointID
}
