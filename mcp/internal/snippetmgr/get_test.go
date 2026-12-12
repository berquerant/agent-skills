package snippetmgr_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/snippetmgr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManagerGetBody(t *testing.T) {
	mgr, err := snippetmgr.NewManager(t.TempDir())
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

	// Clean up deprecated v1 so v1 becomes StatusCleaned while v2 remains StatusActive.
	_, err = mgr.Cleanup(snippetmgr.CleanupInput{
		Project: "agent-skills",
	}, t0.Add(2*time.Minute))
	require.NoError(t, err)

	// Create a third version so v2 becomes StatusDeprecated (file still exists as 0400).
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
	}{
		{
			name: "latest active version returns body by default",
			in: snippetmgr.GetInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable,
				Project: "agent-skills", Branch: "feat/snippet-get-body",
			},
			wantVersion:       3,
			wantStatus:        snippetmgr.StatusActive,
			wantBody:          sampleBashV1,
			wantBodyAvailable: true,
		},
		{
			name: "deprecated version still returns body by default",
			in: snippetmgr.GetInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable, Version: 2,
				Project: "agent-skills", Branch: "feat/snippet-get-body",
			},
			wantVersion:       2,
			wantStatus:        snippetmgr.StatusDeprecated,
			wantBody:          sampleBashV2,
			wantBodyAvailable: true,
		},
		{
			name: "exclude_body omits body",
			in: snippetmgr.GetInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable, ExcludeBody: true,
				Project: "agent-skills", Branch: "feat/snippet-get-body",
			},
			wantVersion:       3,
			wantStatus:        snippetmgr.StatusActive,
			wantBody:          "",
			wantBodyAvailable: false,
		},
		{
			name: "cleaned version marks body_available false",
			in: snippetmgr.GetInput{
				Name: "inspect_repo_status", Scope: snippetmgr.ScopeReusable, Version: 1,
				Project: "agent-skills", Branch: "feat/snippet-get-body",
			},
			wantVersion:       1,
			wantStatus:        snippetmgr.StatusCleaned,
			wantBody:          "",
			wantBodyAvailable: false,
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
		})
	}
}

func TestManagerLegacyMetaMarkdownLinkFallback(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)

	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	created, err := mgr.Create(snippetmgr.CreateInput{
		Name:     "legacy_link_check",
		Scope:    snippetmgr.ScopeReusable,
		Language: "bash",
		Project:  "demo",
		Branch:   "main",
		Purpose:  "Verify legacy metadata fallback",
		Code:     sampleBashV1,
	}, now)
	require.NoError(t, err)

	// Simulate pre-migration meta.json that used "dual_path" instead of "markdown_link".
	metaPath := filepath.Join(root, "demo", "main", "reusable", "legacy_link_check.meta.json")
	raw, err := os.ReadFile(metaPath)
	require.NoError(t, err)
	legacy := strings.ReplaceAll(string(raw), `"markdown_link"`, `"dual_path"`)
	require.NoError(t, os.WriteFile(metaPath, []byte(legacy), 0o600))

	got, err := mgr.Get(snippetmgr.GetInput{
		Name:    "legacy_link_check",
		Scope:   snippetmgr.ScopeReusable,
		Project: "demo",
		Branch:  "main",
	})
	require.NoError(t, err)
	require.NotNil(t, got.SelectedVersion)
	assert.Equal(t, created.MarkdownLink, got.SelectedVersion.MarkdownLink)
	require.Len(t, got.Meta.Versions, 1)
	assert.Equal(t, created.MarkdownLink, got.Meta.Versions[0].MarkdownLink)

	verOut, err := mgr.Verify(snippetmgr.VerifyInput{
		Name:    "legacy_link_check",
		Scope:   snippetmgr.ScopeReusable,
		Project: "demo",
		Branch:  "main",
	})
	require.NoError(t, err)
	assert.True(t, verOut.Valid)
	assert.Equal(t, created.MarkdownLink, verOut.MarkdownLink)

	listOut, err := mgr.List(snippetmgr.ListInput{Project: "demo"})
	require.NoError(t, err)
	require.Len(t, listOut.Snippets, 1)
	assert.Equal(t, created.MarkdownLink, listOut.Snippets[0].LatestMarkdownLink)
}
