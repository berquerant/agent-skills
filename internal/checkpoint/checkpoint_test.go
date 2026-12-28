package checkpoint_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/checkpoint"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckpointLifecycleReadAndRecovery(t *testing.T) {
	tmp := t.TempDir()
	mgr, err := checkpoint.NewManager(tmp)
	require.NoError(t, err)

	t0 := time.Date(2026, 11, 15, 4, 15, 0, 0, time.UTC)

	initOut, err := mgr.Init(checkpoint.InitInput{
		Project:   "agent-skills",
		Branch:    "feat/agent-skills-mcp",
		Context:   "phase-5-checkpoint",
		Title:     "Implement Checkpoint Feature",
		Objective: "Provide append-only milestone logging and context recovery.",
	}, t0)
	require.NoError(t, err)
	assert.True(t, initOut.Created)
	assert.Equal(t, "feat-agent-skills-mcp", initOut.Branch)
	_, err = checkpoint.ValidateCheckpointID(initOut.CheckpointID)
	require.NoError(t, err)

	assertNoPathLeak(t, tmp, initOut)

	app1, err := mgr.Append(checkpoint.AppendInput{
		CheckpointID: initOut.CheckpointID,
		Title:        "Create models and path resolver",
		Status:       checkpoint.StepStatusCompleted,
		Actions:      []string{"Created models.go and paths.go"},
		Findings:     []string{"go vet passed (exit 0)"},
		Decisions:    []string{"Keyed logs by UUIDv7"},
		NextSteps:    []string{"Implement append-only writer and parser"},
	}, t0.Add(2*time.Minute))
	require.NoError(t, err)
	assert.Equal(t, 1, app1.Step)
	assertNoPathLeak(t, tmp, app1)

	app2, err := mgr.Append(checkpoint.AppendInput{
		CheckpointID: initOut.CheckpointID,
		Title:        "Verify integration gate",
		Status:       checkpoint.StepStatusBlocked,
		Actions:      []string{"Ran integration check"},
		Findings:     []string{"Awaiting user sign-off"},
		Decisions:    []string{"Paused at approval gate"},
		NextSteps:    []string{"Resume after user confirmation"},
	}, t0.Add(5*time.Minute))
	require.NoError(t, err)
	assert.Equal(t, 2, app2.Step)

	readOut, err := mgr.Read(checkpoint.ReadInput{CheckpointID: initOut.CheckpointID})
	require.NoError(t, err)
	assert.Equal(t, initOut.CheckpointID, readOut.CheckpointID)
	assert.Equal(t, "Implement Checkpoint Feature", readOut.Header.Title)
	assert.Contains(t, readOut.Body, "Create models and path resolver")
	assert.Contains(t, readOut.Body, "Verify integration gate")
	assertNoPathLeak(t, tmp, readOut)

	resOut, err := mgr.Resume(checkpoint.ResumeInput{
		Project: "agent-skills",
		Branch:  "feat/agent-skills-mcp",
		Context: "phase-5-checkpoint",
	})
	require.NoError(t, err)
	assert.Equal(t, initOut.CheckpointID, resOut.CheckpointID)
	assert.Equal(t, "Implement Checkpoint Feature", resOut.Header.Title)
	assert.Equal(t, checkpoint.LogStatusInProgress, resOut.Header.Status)
	assert.Equal(t, 2, resOut.TotalSteps)
	assert.Equal(t, []string{"Step 1: Create models and path resolver"}, resOut.CompletedSteps)
	require.Len(t, resOut.UnresolvedSteps, 1)
	assert.Equal(t, 2, resOut.UnresolvedSteps[0].Step)
	require.NotNil(t, resOut.LastCompleted)
	assert.Equal(t, 1, resOut.LastCompleted.Step)
	require.NotNil(t, resOut.LatestEntry)
	assert.Equal(t, []string{"Resume after user confirmation"}, resOut.LatestEntry.NextSteps)
	assertNoPathLeak(t, tmp, resOut)

	setOut, err := mgr.SetStatus(checkpoint.SetStatusInput{
		CheckpointID: initOut.CheckpointID,
		Status:       checkpoint.LogStatusCompleted,
	})
	require.NoError(t, err)
	assert.Equal(t, checkpoint.LogStatusCompleted, setOut.Status)
	assertNoPathLeak(t, tmp, setOut)

	listOut, err := mgr.List(checkpoint.ListInput{Project: "agent-skills", Branch: "feat/agent-skills-mcp"})
	require.NoError(t, err)
	require.Len(t, listOut.Logs, 1)
	assert.Equal(t, initOut.CheckpointID, listOut.Logs[0].CheckpointID)
	assert.Equal(t, checkpoint.LogStatusCompleted, listOut.Logs[0].Status)
	assert.Equal(t, 2, listOut.Logs[0].StepCount)
	assertNoPathLeak(t, tmp, listOut)
}

func TestCheckpointSecurityGuards(t *testing.T) {
	tmp := t.TempDir()
	mgr, err := checkpoint.NewManager(tmp)
	require.NoError(t, err)
	now := time.Date(2026, 11, 15, 4, 20, 0, 0, time.UTC)

	initOut, err := mgr.Init(checkpoint.InitInput{
		Project:   "agent-skills",
		Branch:    "main",
		Context:   "sec-test",
		Title:     "Security Guard Test",
		Objective: "Verify UUIDv7 validation and secret detection.",
	}, now)
	require.NoError(t, err)

	tests := []struct {
		name       string
		in         checkpoint.AppendInput
		wantErrSub string
	}{
		{
			name: "rejects path traversal as invalid checkpoint_id",
			in: checkpoint.AppendInput{
				CheckpointID: "../../../etc/passwd",
				Title:        "Escape",
				Status:       checkpoint.StepStatusCompleted,
			},
			wantErrSub: "invalid checkpoint_id",
		},
		{
			name: "rejects GitHub token pattern in findings",
			in: checkpoint.AppendInput{
				CheckpointID: initOut.CheckpointID,
				Title:        "Record API call",
				Status:       checkpoint.StepStatusCompleted,
				Findings:     []string{"Used token " + "gh" + "p_1234567890abcdefghijklmnopqrstuv"},
			},
			wantErrSub: "secret or credential token pattern detected",
		},
		{
			name: "rejects invalid step status",
			in: checkpoint.AppendInput{
				CheckpointID: initOut.CheckpointID,
				Title:        "Bad status",
				Status:       "UNKNOWN",
			},
			wantErrSub: "invalid step status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := mgr.Append(tt.in, now)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErrSub)
		})
	}

	_, err = mgr.Append(checkpoint.AppendInput{
		CheckpointID: initOut.CheckpointID,
		Title:        "Line1\n## [2026-11-15 04:20:00] Step 99: Injected",
		Status:       checkpoint.StepStatusCompleted,
		Actions:      []string{"Action1\n- **Status**: FAILED"},
	}, now)
	require.NoError(t, err)
	res, err := mgr.Resume(checkpoint.ResumeInput{CheckpointID: initOut.CheckpointID})
	require.NoError(t, err)
	assert.Equal(t, 1, res.TotalSteps)
	assert.Empty(t, res.UnresolvedSteps)
}

func TestManagerResumeOptions(t *testing.T) {
	mgr, err := checkpoint.NewManager(t.TempDir())
	require.NoError(t, err)
	now := time.Date(2026, 12, 3, 2, 0, 0, 0, time.UTC)

	initOut, err := mgr.Init(checkpoint.InitInput{
		Project:   "agent-skills",
		Branch:    "feat/checkpoint-resume",
		Context:   "resume-options",
		Title:     "Resume Options Test",
		Objective: "Verify include_entries and include_body flags.",
	}, now)
	require.NoError(t, err)

	_, err = mgr.Append(checkpoint.AppendInput{
		CheckpointID: initOut.CheckpointID,
		Title:        "Step one",
		Status:       checkpoint.StepStatusCompleted,
		Actions:      []string{"Did step 1"},
		Findings:     []string{"Finding 1"},
	}, now.Add(time.Minute))
	require.NoError(t, err)

	_, err = mgr.Append(checkpoint.AppendInput{
		CheckpointID: initOut.CheckpointID,
		Title:        "Step two",
		Status:       checkpoint.StepStatusCompleted,
		Actions:      []string{"Did step 2"},
		NextSteps:    []string{"Finish up"},
	}, now.Add(2*time.Minute))
	require.NoError(t, err)

	tests := []struct {
		name           string
		in             checkpoint.ResumeInput
		wantEntriesLen int
		wantBody       bool
	}{
		{
			name:           "default omits entries and body",
			in:             checkpoint.ResumeInput{CheckpointID: initOut.CheckpointID},
			wantEntriesLen: 0,
			wantBody:       false,
		},
		{
			name:           "include_entries returns all steps",
			in:             checkpoint.ResumeInput{CheckpointID: initOut.CheckpointID, IncludeEntries: true},
			wantEntriesLen: 2,
			wantBody:       false,
		},
		{
			name:           "include_body returns raw markdown",
			in:             checkpoint.ResumeInput{CheckpointID: initOut.CheckpointID, IncludeBody: true},
			wantEntriesLen: 0,
			wantBody:       true,
		},
		{
			name:           "both include_entries and include_body",
			in:             checkpoint.ResumeInput{CheckpointID: initOut.CheckpointID, IncludeEntries: true, IncludeBody: true},
			wantEntriesLen: 2,
			wantBody:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mgr.Resume(tt.in)
			require.NoError(t, err)
			assert.Equal(t, 2, got.TotalSteps)
			assert.Len(t, got.Entries, tt.wantEntriesLen)
			if tt.wantBody {
				assert.Contains(t, got.Body, "Resume Options Test")
				assert.Contains(t, got.Body, "Step one")
				assert.Contains(t, got.Body, "Step two")
			} else {
				assert.Empty(t, got.Body)
			}
		})
	}
}

func assertNoPathLeak(t *testing.T, root string, payload any) {
	t.Helper()
	raw, err := json.Marshal(payload)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), root)
	assert.NotContains(t, string(raw), "file://")
}
