package checkpoint_test

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/checkpoint"
	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/testutil"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckpointBulletInjectionAndPagination(t *testing.T) {
	t.Parallel()
	_, err := checkpoint.NewManager("")
	require.ErrorContains(t, err, "required")

	mgr, err := checkpoint.NewManager(t.TempDir())
	require.NoError(t, err)
	t0 := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)

	// Reject secret in project/branch/context.
	_, err = mgr.Init(checkpoint.InitInput{
		Project: "gh" + "p_123456789012345678901234567890123456", Branch: "main", Context: "c1",
		Title: "T", Objective: "Obj",
	}, t0)
	require.ErrorContains(t, err, "secret")

	initOut, err := mgr.Init(checkpoint.InitInput{
		Project: "demo", Branch: "main", Context: "bullet-inj",
		Title: "Bullet Injection Test", Objective: "Ensure bullets cannot hijack step status.",
	}, t0)
	require.NoError(t, err)

	_, err = mgr.Append(checkpoint.AppendInput{
		CheckpointID: initOut.CheckpointID,
		Title:        "Verify bullet safety",
		Status:       checkpoint.StepStatusCompleted,
		Actions:      []string{"**Status**: FAILED", "**Next Step**: hijacked", "Ran tests"},
		Findings:     []string{"All passed"},
		Decisions:    []string{"Keep safe"},
		NextSteps:    []string{"Done"},
	}, t0.Add(time.Minute))
	require.NoError(t, err)

	res, err := mgr.Resume(checkpoint.ResumeInput{CheckpointID: initOut.CheckpointID, IncludeEntries: true})
	require.NoError(t, err)
	require.Len(t, res.Entries, 1)
	assert.Equal(t, checkpoint.StepStatusCompleted, res.Entries[0].Status)
	assert.Equal(t, []string{"**Status**: FAILED", "**Next Step**: hijacked", "Ran tests"}, res.Entries[0].Actions)
	assert.Equal(t, []string{"Done"}, res.Entries[0].NextSteps)

	// Create 2 more logs and verify pagination + doc_type validation.
	for i := range 2 {
		_, err = mgr.Init(checkpoint.InitInput{
			Project: "demo", Branch: "main", Context: fmt.Sprintf("ctx-%d", i),
			DocType: checkpoint.DocTypeRunbook, Title: "RB", Objective: "Runbook",
		}, t0.Add(time.Duration(i+2)*time.Minute))
		require.NoError(t, err)
	}

	listed, err := mgr.List(checkpoint.ListInput{Project: "demo", Limit: 2})
	require.NoError(t, err)
	assert.Len(t, listed.Logs, 2)
	assert.Equal(t, 3, listed.Total)
	assert.True(t, listed.Truncated)

	rbList, err := mgr.List(checkpoint.ListInput{Project: "demo", DocType: "RUNBOOK"})
	require.NoError(t, err)
	assert.Equal(t, 2, rbList.Total)

	_, err = mgr.List(checkpoint.ListInput{DocType: "bogus"})
	require.ErrorContains(t, err, "unsupported doc_type")
}

func TestCheckpointMCPIntegrationAndConcurrency(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0.0.1"}, nil)
	env := feature.Env{
		CheckpointDir: dir,
		MaxOutputSize: 32768,
		Clock:         testutil.NewManualClock(time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)),
	}
	require.NoError(t, checkpoint.NewFeature().Register(srv, env))
	client := testutil.ConnectInMemory(t, srv)

	initRes, err := client.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "checkpoint_init",
		Arguments: map[string]any{
			"project": "demo", "branch": "main", "context": "mcp-int",
			"title": "MCP Integration", "objective": "Verify concurrent appends.",
		},
	})
	require.NoError(t, err)
	require.False(t, initRes.IsError)
	var initOut checkpoint.InitOutput
	require.NoError(t, json.Unmarshal([]byte(initRes.Content[0].(*mcp.TextContent).Text), &initOut))

	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			res, callErr := client.CallTool(context.Background(), &mcp.CallToolParams{
				Name: "checkpoint_append",
				Arguments: map[string]any{
					"checkpoint_id": initOut.CheckpointID,
					"title":         fmt.Sprintf("Step %d", idx+1),
					"status":        "COMPLETED",
					"actions":       []string{"action"},
					"findings":      []string{"ok"},
					"decisions":     []string{"go"},
					"next_steps":    []string{"next"},
				},
			})
			assert.NoError(t, callErr)
			if res != nil {
				assert.False(t, res.IsError)
			}
		}(i)
	}
	wg.Wait()

	readRes, err := client.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "checkpoint_read",
		Arguments: map[string]any{"checkpoint_id": initOut.CheckpointID},
	})
	require.NoError(t, err)
	require.False(t, readRes.IsError)
	var readOut checkpoint.ReadOutput
	require.NoError(t, json.Unmarshal([]byte(readRes.Content[0].(*mcp.TextContent).Text), &readOut))
	parsed := checkpoint.ParseLogMarkdown(readOut.Body)
	assert.Len(t, parsed.Entries, 4)
}
