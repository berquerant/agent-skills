package pathutil_test

import (
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/pathutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSanitizeSlug(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr string
	}{
		{
			name:  "replaces slashes and spaces with hyphens",
			input: "feat/my branch name",
			want:  "feat-my-branch-name",
		},
		{
			name:  "trims leading and trailing hyphens and underscores",
			input: " _-hello_world-_ ",
			want:  "hello_world",
		},
		{
			name:  "truncates slugs longer than 128 characters",
			input: strings.Repeat("a", 150),
			want:  strings.Repeat("a", 128),
		},
		{
			name:    "rejects empty after sanitization",
			input:   "///---___",
			wantErr: "invalid empty identifier",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pathutil.SanitizeSlug(tt.input)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestResolveProjectBranch(t *testing.T) {
	tests := []struct {
		name    string
		in      pathutil.ProjectBranchInput
		want    pathutil.ProjectBranch
		wantErr string
	}{
		{
			name: "explicit project and branch are sanitized",
			in: pathutil.ProjectBranchInput{
				Project: "my/repo",
				Branch:  "feat/snippet-mgr",
			},
			want: pathutil.ProjectBranch{
				Project: "my-repo",
				Branch:  "feat-snippet-mgr",
			},
		},
		{
			name: "missing project fails",
			in: pathutil.ProjectBranchInput{
				Branch: "main",
			},
			wantErr: "project is required",
		},
		{
			name: "missing branch fails",
			in: pathutil.ProjectBranchInput{
				Project: "my-repo",
			},
			wantErr: "branch is required",
		},
		{
			name: "invalid project slug fails",
			in: pathutil.ProjectBranchInput{
				Project: "///",
				Branch:  "main",
			},
			wantErr: "invalid project",
		},
		{
			name: "invalid branch slug fails",
			in: pathutil.ProjectBranchInput{
				Project: "my-repo",
				Branch:  "---",
			},
			wantErr: "invalid branch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pathutil.ResolveProjectBranch(tt.in)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
