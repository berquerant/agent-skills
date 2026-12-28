package snippetmgr_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/snippetmgr"
	"github.com/berquerant/agent-skills/internal/testutil"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleBashV1 = `#!/usr/bin/env bash
#
# Description:
#   Prints repository status for a target directory.
#
# Usage:
#   ./inspect_repo_status.sh /path/to/repo
#
set -euo pipefail

target_dir="${1:?target directory required}"
cd "${target_dir}"
git status -sb
`

const sampleBashV2 = `#!/usr/bin/env bash
#
# Description:
#   Prints repository status and current branch for a target directory.
#
# Usage:
#   ./inspect_repo_status.sh /path/to/repo
#
set -euo pipefail

target_dir="${1:?target directory required}"
cd "${target_dir}"
git status -sb
git branch --show-current
`

const sampleComplexBash = `#!/usr/bin/env bash
#
# Description:
#   Complex multi-function snippet triggering Level 3+.
#
# Usage:
#   ./complex_workflow.sh
#
set -euo pipefail

fn_a() { echo "a"; }
fn_b() { echo "b"; }
fn_c() { echo "c"; }

if true; then
  if true; then
    if true; then
      fn_a
      fn_b
      fn_c
    fi
  fi
fi
`

func TestManagerComplexityGate(t *testing.T) {
	t0 := time.Date(2026, 11, 23, 1, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		allowComplex bool
		wantSaved    bool
		wantAction   string
		wantVersion  int
	}{
		{
			name:         "blocks Level 3+ snippet when allow_complex is false",
			allowComplex: false,
			wantSaved:    false,
			wantAction:   "simplify_or_consult",
		},
		{
			name:         "saves Level 3+ snippet when allow_complex is true",
			allowComplex: true,
			wantSaved:    true,
			wantVersion:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr, err := snippetmgr.NewManager(t.TempDir())
			require.NoError(t, err)

			out, err := mgr.Create(snippetmgr.CreateInput{
				Name:         "complex_workflow",
				Code:         sampleComplexBash,
				Project:      "agent-skills",
				Branch:       "feat/snippet-mgr",
				AllowComplex: tt.allowComplex,
			}, t0)
			require.NoError(t, err)
			assert.Equal(t, tt.wantSaved, out.Saved)
			assert.Equal(t, tt.wantAction, out.ActionRequired)
			assert.Equal(t, tt.wantVersion, out.Version)
			assert.GreaterOrEqual(t, out.Audit.Level, 3)
		})
	}
}

func TestManagerVersioningAndGetVerify(t *testing.T) {
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)
	t0 := time.Date(2026, 11, 23, 1, 0, 0, 0, time.UTC)

	v1, err := mgr.Create(snippetmgr.CreateInput{
		Name:    "inspect_repo_status",
		Code:    sampleBashV1,
		Scope:   snippetmgr.ScopeReusable,
		Purpose: "Inspect repository git status",
		Project: "agent-skills",
		Branch:  "feat/snippet-mgr",
	}, t0)
	require.NoError(t, err)
	assert.True(t, v1.Saved)
	assert.Equal(t, 1, v1.Version)
	wantV1Path := snippetmgr.FormatTempScriptPath(snippetmgr.TempScriptPathParams{Project: "agent-skills", Branch: "feat-snippet-mgr", Scope: snippetmgr.ScopeReusable, Name: "inspect_repo_status", Version: 1, SHA256: v1.SHA256})
	assert.Equal(t, wantV1Path, v1.TempScriptPath)
	assert.Contains(t, v1.PreExecutionNotice, "### 📋 Snippet Pre-Execution Notice")
	assert.Contains(t, v1.PreExecutionNotice, "- **Script**: [agent-skills/feat-snippet-mgr/reusable/inspect_repo_status v1](file://"+wantV1Path+")")
	assert.NotContains(t, v1.PreExecutionNotice, root)
	assert.NotEmpty(t, v1.TempScriptPath)

	v1DiskPath := filepath.Join(root, "agent-skills", "feat-snippet-mgr", "reusable", "inspect_repo_status_v1.sh")
	infoV1, err := os.Stat(v1DiskPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o400), infoV1.Mode().Perm())

	v2, err := mgr.Create(snippetmgr.CreateInput{
		Name:    "inspect_repo_status",
		Code:    sampleBashV2,
		Scope:   snippetmgr.ScopeReusable,
		Project: "agent-skills",
		Branch:  "feat/snippet-mgr",
	}, t0.Add(time.Minute))
	require.NoError(t, err)
	assert.True(t, v2.Saved)
	assert.Equal(t, 2, v2.Version)
	assert.Equal(t, []int{1}, v2.DeprecatedVersions)

	got2, err := mgr.Get(snippetmgr.GetInput{
		Name:    "inspect_repo_status",
		Scope:   snippetmgr.ScopeReusable,
		Project: "agent-skills",
		Branch:  "feat/snippet-mgr",
	})
	require.NoError(t, err)
	assert.True(t, got2.Valid)
	assert.Equal(t, sampleBashV2, got2.Body)
	assert.Contains(t, got2.PreExecutionNotice, "### 📋 Snippet Pre-Execution Notice")
	wantV2Path := snippetmgr.FormatTempScriptPath(snippetmgr.TempScriptPathParams{Project: "agent-skills", Branch: "feat-snippet-mgr", Scope: snippetmgr.ScopeReusable, Name: "inspect_repo_status", Version: 2, SHA256: v2.SHA256})
	assert.Equal(t, wantV2Path, got2.TempScriptPath)
	assert.NotEmpty(t, got2.TempScriptPath)

	got1, err := mgr.Get(snippetmgr.GetInput{
		Name:    "inspect_repo_status",
		Scope:   snippetmgr.ScopeReusable,
		Version: 1,
		Project: "agent-skills",
		Branch:  "feat/snippet-mgr",
	})
	require.NoError(t, err)
	assert.False(t, got1.Valid)
	assert.Empty(t, got1.PreExecutionNotice)
	assert.Empty(t, got1.TempScriptPath)
	assert.Equal(t, snippetmgr.StatusDeprecated, got1.Status)

	// Tamper detection on v2 (content modified outside snippet-manager)
	v2DiskPath := filepath.Join(root, "agent-skills", "feat-snippet-mgr", "reusable", "inspect_repo_status_v2.sh")
	require.NoError(t, os.Remove(v2DiskPath))
	require.NoError(t, os.WriteFile(v2DiskPath, []byte(sampleBashV2+"\n# tampered\n"), 0o400))

	tampered, err := mgr.Get(snippetmgr.GetInput{
		Name:    "inspect_repo_status",
		Scope:   snippetmgr.ScopeReusable,
		Project: "agent-skills",
		Branch:  "feat/snippet-mgr",
	})
	require.NoError(t, err)
	assert.False(t, tampered.Valid)
	assert.Contains(t, strings.Join(tampered.Issues, " "), "SHA-256 digest mismatch")
}

func TestManagerInvocationAndListing(t *testing.T) {
	mgr, err := snippetmgr.NewManager(t.TempDir())
	require.NoError(t, err)
	t0 := time.Date(2026, 11, 23, 1, 0, 0, 0, time.UTC)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name:    "inspect_repo_status",
		Code:    sampleBashV1,
		Scope:   snippetmgr.ScopeReusable,
		Project: "agent-skills",
		Branch:  "feat/snippet-mgr",
	}, t0)
	require.NoError(t, err)

	recOut, err := mgr.RecordInvocation(snippetmgr.RecordInvocationInput{
		Name:       "inspect_repo_status",
		Scope:      snippetmgr.ScopeReusable,
		Args:       []string{"/path/to/repo"},
		ExitCode:   0,
		DurationMs: 42,
		Note:       "clean status",
		Project:    "agent-skills",
		Branch:     "feat/snippet-mgr",
	}, t0.Add(time.Minute))
	require.NoError(t, err)
	assert.True(t, recOut.Recorded)
	assert.Equal(t, 1, recOut.TotalRecorded)

	errTests := []struct {
		name    string
		in      snippetmgr.RecordInvocationInput
		wantErr string
	}{
		{
			name: "negative duration_ms rejected",
			in: snippetmgr.RecordInvocationInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable,
				DurationMs: -1, Project: "agent-skills", Branch: "feat/snippet-mgr",
			},
			wantErr: "duration_ms",
		},
		{
			name: "secret in args rejected",
			in: snippetmgr.RecordInvocationInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable,
				Args: []string{"ghp_123456789012345678901234567890123456"}, Project: "agent-skills", Branch: "feat/snippet-mgr",
			},
			wantErr: "secret",
		},
		{
			name: "secret in note rejected",
			in: snippetmgr.RecordInvocationInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable,
				Note: "leaked ghp_123456789012345678901234567890123456", Project: "agent-skills", Branch: "feat/snippet-mgr",
			},
			wantErr: "secret",
		},
	}
	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			_, recErr := mgr.RecordInvocation(tt.in, t0.Add(2*time.Minute))
			require.ErrorContains(t, recErr, tt.wantErr)
		})
	}

	got, err := mgr.Get(snippetmgr.GetInput{
		Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable,
		Project: "agent-skills", Branch: "feat/snippet-mgr",
	})
	require.NoError(t, err)
	assert.Equal(t, 1, got.LatestVersion)
	assert.Empty(t, got.Invocations, "invocations omitted unless include_invocations is true")
	gotWithInv, err := mgr.Get(snippetmgr.GetInput{
		Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable,
		Project: "agent-skills", Branch: "feat/snippet-mgr",
		IncludeInvocations: true,
	})
	require.NoError(t, err)
	assert.Len(t, gotWithInv.Invocations, 1)

	listed, err := mgr.List(snippetmgr.ListInput{
		Project: "agent-skills", Scope: snippetmgr.ScopeReusable, Status: snippetmgr.StatusActive,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, listed.Total)
}

func TestManagerDeprecateAndCleanup(t *testing.T) {
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)
	t0 := time.Date(2026, 11, 23, 1, 0, 0, 0, time.UTC)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "one_off_check", Code: sampleBashV1, Scope: snippetmgr.ScopeOneOff,
		Project: "agent-skills", Branch: "feat/snippet-mgr",
	}, t0)
	require.NoError(t, err)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "inspect_repo_status", Code: sampleBashV1, Scope: snippetmgr.ScopeReusable,
		Project: "agent-skills", Branch: "feat/snippet-mgr",
	}, t0)
	require.NoError(t, err)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "inspect_repo_status", Code: sampleBashV2, Scope: snippetmgr.ScopeReusable,
		Project: "agent-skills", Branch: "feat/snippet-mgr",
	}, t0.Add(time.Minute))
	require.NoError(t, err)

	dry, err := mgr.Cleanup(snippetmgr.CleanupInput{
		Project: "agent-skills", IncludeActiveOneOff: true, DryRun: true,
	}, t0.Add(3*time.Minute))
	require.NoError(t, err)
	assert.True(t, dry.DryRun)
	assert.Equal(t, 2, dry.RemovedCount)

	realClean, err := mgr.Cleanup(snippetmgr.CleanupInput{
		Project: "agent-skills", IncludeActiveOneOff: true, DryRun: false,
	}, t0.Add(4*time.Minute))
	require.NoError(t, err)
	assert.Equal(t, 2, realClean.RemovedCount)
	for _, rf := range realClean.RemovedFiles {
		assert.NotContains(t, rf, root)
	}
	v1DiskPath := filepath.Join(root, "agent-skills", "feat-snippet-mgr", "reusable", "inspect_repo_status_v1.sh")
	v2DiskPath := filepath.Join(root, "agent-skills", "feat-snippet-mgr", "reusable", "inspect_repo_status_v2.sh")
	_, statErr := os.Stat(v1DiskPath)
	assert.True(t, os.IsNotExist(statErr))
	_, statErr2 := os.Stat(v2DiskPath)
	assert.NoError(t, statErr2, "active reusable snippet must not be removed")

	dep, err := mgr.Deprecate(snippetmgr.DeprecateInput{
		Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable,
		Project: "agent-skills", Branch: "feat/snippet-mgr",
	}, t0.Add(5*time.Minute))
	require.NoError(t, err)
	assert.Equal(t, []int{2}, dep.DeprecatedVersions)
}

func TestFeatureMCPIntegration(t *testing.T) {
	ctx := t.Context()
	tmp := t.TempDir()
	now := time.Date(2026, 11, 23, 2, 0, 0, 0, time.UTC)

	srv := mcp.NewServer(&mcp.Implementation{Name: "test-snippetmgr", Version: "1"}, nil)
	f := snippetmgr.NewFeature()
	require.Equal(t, "snippet-manager", f.Name())
	require.Len(t, f.Tools(), 7)
	require.NoError(t, f.Register(srv, feature.Env{
		SnippetDir:    tmp,
		Clock:         testutil.NewManualClock(now),
		MaxOutputSize: feature.DefaultMaxOutputBytes,
	}))
	t.Cleanup(func() { _ = f.Close() })

	session := testutil.ConnectInMemory(t, srv)

	checkRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "snippet_check_inline",
		Arguments: map[string]any{"command": "ls | grep foo | sort | uniq"},
	})
	require.NoError(t, err)
	require.False(t, checkRes.IsError)
	var checkOut snippetmgr.CheckInlineOutput
	require.NoError(t, json.Unmarshal([]byte(checkRes.Content[0].(*mcp.TextContent).Text), &checkOut))
	assert.True(t, checkOut.ShouldExtract)

	createRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "snippet_create",
		Arguments: map[string]any{
			"name":     "summarize_args",
			"code":     sampleBashV1,
			"language": "bash",
			"project":  "agent-skills",
			"branch":   "main",
		},
	})
	require.NoError(t, err)
	require.False(t, createRes.IsError)
	rawCreate := createRes.Content[0].(*mcp.TextContent).Text
	assert.NotContains(t, rawCreate, tmp)
	var createOut snippetmgr.CreateOutput
	require.NoError(t, json.Unmarshal([]byte(rawCreate), &createOut))
	assert.True(t, createOut.Saved)
	assert.Equal(t, "bash", createOut.Language)
	wantOutPath := snippetmgr.FormatTempScriptPath(snippetmgr.TempScriptPathParams{Project: "agent-skills", Branch: "main", Scope: snippetmgr.ScopeOneOff, Name: "summarize_args", Version: 1, SHA256: createOut.SHA256})
	assert.Equal(t, wantOutPath, createOut.TempScriptPath)
	assert.Contains(t, createOut.PreExecutionNotice, "file://"+wantOutPath)
}
