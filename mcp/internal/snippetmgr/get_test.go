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

func seedThreeSnippetVersions(t *testing.T, mgr *snippetmgr.Manager, t0 time.Time) {
	t.Helper()
	for idx, code := range []string{sampleBashV1, sampleBashV2} {
		_, err := mgr.Create(snippetmgr.CreateInput{
			Name: "inspect_repo_status", Code: code, Scope: snippetmgr.ScopeReusable,
			Project: "agent-skills", Branch: "feat/snippet-get-body",
		}, t0.Add(time.Duration(idx)*time.Minute))
		require.NoError(t, err)
	}
	_, err := mgr.Cleanup(snippetmgr.CleanupInput{Project: "agent-skills"}, t0.Add(2*time.Minute))
	require.NoError(t, err)
	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "inspect_repo_status", Code: sampleBashV1, Scope: snippetmgr.ScopeReusable,
		Project: "agent-skills", Branch: "feat/snippet-get-body",
	}, t0.Add(3*time.Minute))
	require.NoError(t, err)
}

func TestManagerGetBodyAndVerification(t *testing.T) {
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)
	seedThreeSnippetVersions(t, mgr, time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC))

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
			if !tt.wantValid {
				assert.Empty(t, got.TempScriptPath)
				assert.NotContains(t, got.PreExecutionNotice, "file://")
			} else {
				assert.NotEmpty(t, got.TempScriptPath)
				assert.Contains(t, got.PreExecutionNotice, "file://"+got.TempScriptPath)
			}
			rawJSON, err := json.Marshal(got)
			require.NoError(t, err)
			assert.NotContains(t, string(rawJSON), root)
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
	assert.NotContains(t, string(gotJSON), "file:///a")
	assert.Contains(t, got.PreExecutionNotice, "file://"+got.TempScriptPath)

	// Simulate legacy unsupported-language snippet metadata on disk: List stays healthy, Get marks invalid.
	rbDir := filepath.Join(root, "demo", "main", "one-off")
	require.NoError(t, os.MkdirAll(rbDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(rbDir, "old_rb_v1.rb"), []byte("#!/usr/bin/env ruby\nputs 1\n"), 0o400))
	rbMeta := `{"name":"old_rb","project":"demo","branch":"main","scope":"one-off","language":"ruby","extension":".rb","latest_version":1,"versions":[{"version":1,"filename":"old_rb_v1.rb","sha256":"abc","status":"active"}]}`
	require.NoError(t, os.WriteFile(filepath.Join(rbDir, "old_rb.meta.json"), []byte(rbMeta), 0o600))
	_ = os.Remove(filepath.Join(root, "index.json.zst"))

	listOut, err := mgr.List(snippetmgr.ListInput{Project: "demo"})
	require.NoError(t, err)
	assert.Equal(t, 2, listOut.Total)

	rbGot, err := mgr.Get(snippetmgr.GetInput{
		Name:    "old_rb",
		Scope:   snippetmgr.ScopeOneOff,
		Project: "demo",
		Branch:  "main",
	})
	require.NoError(t, err)
	assert.False(t, rbGot.Valid)
	assert.Empty(t, rbGot.TempScriptPath)
	assert.Contains(t, strings.Join(rbGot.Issues, " "), "unsupported language")
}

func TestManagerTamperedAndSecretGuards(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "tamper_check", Code: sampleBashV1, Scope: snippetmgr.ScopeReusable,
		Project: "demo", Branch: "main",
	}, now)
	require.NoError(t, err)

	diskPath := filepath.Join(root, "demo", "main", "reusable", "tamper_check_v1.sh")
	require.NoError(t, os.Chmod(diskPath, 0o600))
	require.NoError(t, os.WriteFile(diskPath, []byte(sampleBashV1+"\necho tampered\n"), 0o600))

	got, err := mgr.Get(snippetmgr.GetInput{
		Name: "tamper_check", Scope: snippetmgr.ScopeReusable, Project: "demo", Branch: "main",
	})
	require.NoError(t, err)
	assert.False(t, got.Valid)
	assert.False(t, got.BodyAvailable)
	assert.Empty(t, got.Body)
	assert.Empty(t, got.TempScriptPath)

	secretToken := "gh" + "p_123456789012345678901234567890123456"
	for _, tc := range []struct {
		name string
		in   snippetmgr.CreateInput
	}{
		{name: "tool secret", in: snippetmgr.CreateInput{Name: "s1", Code: sampleBashV1, Project: "demo", Branch: "main", Tools: []string{secretToken}}},
		{name: "tag value secret", in: snippetmgr.CreateInput{Name: "s2", Code: sampleBashV1, Project: "demo", Branch: "main", Tags: []snippetmgr.Tag{{Key: "k", Value: secretToken}}}},
		{name: "arg name secret", in: snippetmgr.CreateInput{Name: "s3", Code: sampleBashV1, Project: "demo", Branch: "main", Args: []snippetmgr.ArgSpec{{Name: secretToken}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, createErr := mgr.Create(tc.in, now)
			require.ErrorContains(t, createErr, "secret")
		})
	}

	_, err = mgr.Cleanup(snippetmgr.CleanupInput{AllProjects: true, Project: "demo"}, now)
	require.ErrorContains(t, err, "all_projects")
}
