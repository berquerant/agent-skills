package snippetmgr_test

import (
	"testing"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/snippet"
	"github.com/berquerant/agent-skills/mcp/internal/snippetmgr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleDynamicWrapperBash = `#!/usr/bin/env bash
#
# Description:
#   Unsafe generic git wrapper taking arbitrary subcommands.
#
# Usage:
#   ./generic_git_wrapper.sh /path/to/repo status
#
set -euo pipefail

git -C "${1:?repo required}" "${2:?subcommand required}"
`

func TestGlobalProjectEnforcesMainBranch(t *testing.T) {
	mgr, err := snippetmgr.NewManager(t.TempDir())
	require.NoError(t, err)
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

	created, err := mgr.Create(snippetmgr.CreateInput{
		Name:       "ro_git_status_shared",
		Code:       sampleBashV1,
		Scope:      snippetmgr.ScopeReusable,
		AccessMode: snippetmgr.AccessModeReadOnly,
		Project:    "global",
		Branch:     "feat/some-other-branch",
		Purpose:    "Inspect git status across repositories",
	}, now)
	require.NoError(t, err)
	require.True(t, created.Saved)
	assert.Equal(t, snippetmgr.GlobalProject, created.Project)
	assert.Equal(t, snippetmgr.GlobalBranch, created.Branch)
	assert.Equal(t, snippetmgr.FormatTempScriptPath(snippetmgr.TempScriptPathParams{
		Project: snippetmgr.GlobalProject,
		Branch:  snippetmgr.GlobalBranch,
		Scope:   snippetmgr.ScopeReusable,
		Name:    "ro_git_status_shared",
		Version: 1,
		SHA256:  created.SHA256,
	}), created.TempScriptPath)

	// Subsequent operations with a different or omitted branch resolve to global/main.
	got, err := mgr.Get(snippetmgr.GetInput{
		Name:    "ro_git_status_shared",
		Scope:   snippetmgr.ScopeReusable,
		Project: "global",
		Branch:  "fix/another-branch",
	})
	require.NoError(t, err)
	assert.Equal(t, snippetmgr.GlobalProject, got.Meta.Project)
	assert.Equal(t, snippetmgr.GlobalBranch, got.Meta.Branch)
	assert.True(t, got.BodyAvailable)
	assert.True(t, got.Valid)

	rec, err := mgr.RecordInvocation(snippetmgr.RecordInvocationInput{
		Name:     "ro_git_status_shared",
		Scope:    snippetmgr.ScopeReusable,
		Project:  "global",
		Branch:   "topic/ignored",
		Args:     []string{"/path/to/repo"},
		ExitCode: 0,
	}, now.Add(time.Minute))
	require.NoError(t, err)
	assert.True(t, rec.Recorded)
	assert.Equal(t, 1, rec.TotalRecorded)

	// Global project continues to allow write/destructive snippets (not restricted to readonly).
	writeCreated, err := mgr.Create(snippetmgr.CreateInput{
		Name:       "rw_git_status_shared",
		Code:       sampleBashV1,
		Scope:      snippetmgr.ScopeReusable,
		AccessMode: snippetmgr.AccessModeWrite,
		Project:    "global",
		Purpose:    "Write-mode shared snippet remains allowed",
	}, now.Add(2*time.Minute))
	require.NoError(t, err)
	require.True(t, writeCreated.Saved)
	assert.Equal(t, snippetmgr.GlobalBranch, writeCreated.Branch)
}

func TestGlobalProjectCaseInsensitiveListAndCleanup(t *testing.T) {
	mgr, err := snippetmgr.NewManager(t.TempDir())
	require.NoError(t, err)
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

	created, err := mgr.Create(snippetmgr.CreateInput{
		Name:       "ro_git_status_shared",
		Code:       sampleBashV1,
		Scope:      snippetmgr.ScopeReusable,
		AccessMode: snippetmgr.AccessModeReadOnly,
		Project:    "GLOBAL",
		Branch:     "feat/upper",
		Purpose:    "Inspect git status across repositories",
	}, now)
	require.NoError(t, err)
	require.True(t, created.Saved)
	assert.Equal(t, snippetmgr.GlobalProject, created.Project)
	assert.Equal(t, snippetmgr.GlobalBranch, created.Branch)

	gotUpper, err := mgr.Get(snippetmgr.GetInput{
		Name:    "ro_git_status_shared",
		Scope:   snippetmgr.ScopeReusable,
		Project: "GLOBAL",
		Branch:  "feat/other",
	})
	require.NoError(t, err)
	assert.Equal(t, snippetmgr.GlobalProject, gotUpper.Meta.Project)
	assert.Equal(t, snippetmgr.GlobalBranch, gotUpper.Meta.Branch)

	listed, err := mgr.List(snippetmgr.ListInput{
		Project: "GLOBAL",
		Branch:  "feat/other",
	})
	require.NoError(t, err)
	assert.Equal(t, 1, listed.Total)

	listedEmptyBranch, err := mgr.List(snippetmgr.ListInput{
		Project: "global",
	})
	require.NoError(t, err)
	assert.Equal(t, 1, listedEmptyBranch.Total)

	dep, err := mgr.Deprecate(snippetmgr.DeprecateInput{
		Name:    "ro_git_status_shared",
		Scope:   snippetmgr.ScopeReusable,
		Project: "global",
		Branch:  "other-branch",
	}, now.Add(time.Minute))
	require.NoError(t, err)
	assert.Equal(t, []int{1}, dep.DeprecatedVersions)

	cleaned, err := mgr.Cleanup(snippetmgr.CleanupInput{
		Project: "global",
	}, now.Add(2*time.Minute))
	require.NoError(t, err)
	assert.Len(t, cleaned.RemovedFiles, 1)
}

func TestCreateRejectsDynamicCommandWrapper(t *testing.T) {
	mgr, err := snippetmgr.NewManager(t.TempDir())
	require.NoError(t, err)
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

	out, err := mgr.Create(snippetmgr.CreateInput{
		Name:    "generic_git_wrapper",
		Code:    sampleDynamicWrapperBash,
		Scope:   snippetmgr.ScopeReusable,
		Project: "global",
		Purpose: "Attempt to save a generic multi-action git wrapper",
	}, now)
	require.NoError(t, err)
	assert.False(t, out.Saved)
	assert.Equal(t, "simplify_or_consult", out.ActionRequired)
	assert.Equal(t, snippetmgr.GlobalBranch, out.Branch)
	assert.Equal(t, snippet.LevelOpaque, out.Audit.Level)

	var kinds []snippet.HazardKind
	for _, h := range out.Audit.Hazards {
		kinds = append(kinds, h.Kind)
	}
	assert.Contains(t, kinds, snippet.HazardDynamicCommand)

	// CheckInline also flags dynamic subcommand wrappers as requiring extraction.
	inlineOut, err := snippetmgr.CheckInline(snippetmgr.CheckInlineInput{
		Command: `git -C "$1" "$2"`,
	})
	require.NoError(t, err)
	assert.True(t, inlineOut.ShouldExtract)
	assert.Equal(t, snippet.LevelOpaque, inlineOut.Audit.Level)
}
