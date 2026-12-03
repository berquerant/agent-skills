package snippetmgr_test

import (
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
