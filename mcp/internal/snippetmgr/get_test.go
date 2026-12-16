package snippetmgr_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/snippetmgr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManagerGetBodyAndVerification(t *testing.T) {
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)
	t0 := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "inspect_repo_status", Code: sampleBashV1, Scope: snippetmgr.ScopeReusable,
		Project: "agent-skills", Branch: "feat/snippet-get-body",
	}, t0)
	require.NoError(t, err)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "inspect_repo_status", Code: sampleBashV2, Scope: snippetmgr.ScopeReusable,
		Project: "agent-skills", Branch: "feat/snippet-get-body",
	}, t0.Add(time.Minute))
	require.NoError(t, err)

	_, err = mgr.Cleanup(snippetmgr.CleanupInput{
		Project: "agent-skills",
	}, t0.Add(2*time.Minute))
	require.NoError(t, err)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "inspect_repo_status", Code: sampleBashV1, Scope: snippetmgr.ScopeReusable,
		Project: "agent-skills", Branch: "feat/snippet-get-body",
	}, t0.Add(3*time.Minute))
	require.NoError(t, err)

	tests := []struct {
		name              string
		in                snippetmgr.GetInput
		wantVersion       int
		wantStatus        snippetmgr.VersionStatus
		wantBody          string
		wantBodyAvailable bool
		wantValid         bool
	}{
		{
			name: "latest active version returns verified body by default",
			in: snippetmgr.GetInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable,
				Project: "agent-skills", Branch: "feat/snippet-get-body",
			},
			wantVersion:       3,
			wantStatus:        snippetmgr.StatusActive,
			wantBody:          sampleBashV1,
			wantBodyAvailable: true,
			wantValid:         true,
		},
		{
			name: "deprecated version returns body but valid is false",
			in: snippetmgr.GetInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable, Version: 2,
				Project: "agent-skills", Branch: "feat/snippet-get-body",
			},
			wantVersion:       2,
			wantStatus:        snippetmgr.StatusDeprecated,
			wantBody:          sampleBashV2,
			wantBodyAvailable: true,
			wantValid:         false,
		},
		{
			name: "exclude_body omits body while preserving verification",
			in: snippetmgr.GetInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable, ExcludeBody: true,
				Project: "agent-skills", Branch: "feat/snippet-get-body",
			},
			wantVersion:       3,
			wantStatus:        snippetmgr.StatusActive,
			wantBody:          "",
			wantBodyAvailable: true,
			wantValid:         true,
		},
		{
			name: "cleaned version marks body_available false and valid false",
			in: snippetmgr.GetInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable, Version: 1,
				Project: "agent-skills", Branch: "feat/snippet-get-body",
			},
			wantVersion:       1,
			wantStatus:        snippetmgr.StatusCleaned,
			wantBody:          "",
			wantBodyAvailable: false,
			wantValid:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mgr.Get(tt.in)
			require.NoError(t, err)
			require.NotNil(t, got.SelectedVersion)
			assert.Equal(t, tt.wantVersion, got.SelectedVersion.Version)
			assert.Equal(t, tt.wantStatus, got.SelectedVersion.Status)
			assert.Equal(t, tt.wantBody, got.Body)
			assert.Equal(t, tt.wantBodyAvailable, got.BodyAvailable)
			assert.Equal(t, tt.wantValid, got.Valid)
			rawJSON, err := json.Marshal(got)
			require.NoError(t, err)
			assert.NotContains(t, string(rawJSON), root)
			assert.NotContains(t, string(rawJSON), "file://")
		})
	}
}

func TestManagerLegacyMetaAndPythonTolerance(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)

	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	_, err = mgr.Create(snippetmgr.CreateInput{
		Name:     "legacy_meta_check",
		Scope:    snippetmgr.ScopeReusable,
		Language: "bash",
		Project:  "demo",
		Branch:   "main",
		Purpose:  "Verify legacy metadata tolerance",
		Code:     sampleBashV1,
	}, now)
	require.NoError(t, err)

	// Inject legacy fields (path, markdown_link, inode) and verify Get/List ignore them without leaking paths.
	metaPath := filepath.Join(root, "demo", "main", "reusable", "legacy_meta_check.meta.json")
	raw, err := os.ReadFile(metaPath)
	require.NoError(t, err)
	injected := strings.Replace(string(raw), `"filename":`, `"path":"/legacy/abs/path","markdown_link":"[a](file:///a)","inode":999,"filename":`, 1)
	require.NoError(t, os.WriteFile(metaPath, []byte(injected), 0o600))

	got, err := mgr.Get(snippetmgr.GetInput{
		Name:    "legacy_meta_check",
		Scope:   snippetmgr.ScopeReusable,
		Project: "demo",
		Branch:  "main",
	})
	require.NoError(t, err)
	assert.True(t, got.Valid)
	gotJSON, err := json.Marshal(got)
	require.NoError(t, err)
	assert.NotContains(t, string(gotJSON), "/legacy/abs/path")
	assert.NotContains(t, string(gotJSON), "file://")

	// Simulate legacy python snippet metadata on disk: List stays healthy, Get marks invalid.
	pyDir := filepath.Join(root, "demo", "main", "one-off")
	require.NoError(t, os.MkdirAll(pyDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(pyDir, "old_py_v1.py"), []byte("#!/usr/bin/env python3\nprint(1)\n"), 0o400))
	pyMeta := `{"name":"old_py","project":"demo","branch":"main","scope":"one-off","language":"python","extension":".py","latest_version":1,"versions":[{"version":1,"filename":"old_py_v1.py","sha256":"abc","status":"active"}]}`
	require.NoError(t, os.WriteFile(filepath.Join(pyDir, "old_py.meta.json"), []byte(pyMeta), 0o600))
	_ = os.Remove(filepath.Join(root, "index.json.zst"))

	listOut, err := mgr.List(snippetmgr.ListInput{Project: "demo"})
	require.NoError(t, err)
	assert.Equal(t, 2, listOut.Total)

	pyGot, err := mgr.Get(snippetmgr.GetInput{
		Name:    "old_py",
		Scope:   snippetmgr.ScopeOneOff,
		Project: "demo",
		Branch:  "main",
	})
	require.NoError(t, err)
	assert.False(t, pyGot.Valid)
	assert.Contains(t, strings.Join(pyGot.Issues, " "), "unsupported legacy language")
}
