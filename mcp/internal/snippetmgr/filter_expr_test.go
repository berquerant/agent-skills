package snippetmgr

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateCreateMetadata(t *testing.T) {
	valid := CreateInput{
		Name:       "ro_gh_pr_view",
		Code:       "#!/usr/bin/env bash\nset -euo pipefail\ngh pr view \"$1\"\n",
		Tools:      []string{"gh"},
		AccessMode: AccessModeReadOnly,
		Categories: []Category{CategoryVCS, CategoryCI},
		Args:       []ArgSpec{{Name: "pr_number", Description: "PR number", Required: true}},
		Output:     "PR details",
		Tags:       []Tag{{Key: "subcommand", Value: "pr-view"}},
	}

	cases := []struct {
		name    string
		mutate  func(*CreateInput)
		wantErr bool
	}{
		{
			name:    "valid metadata",
			mutate:  func(*CreateInput) {},
			wantErr: false,
		},
		{
			name:    "code too large",
			mutate:  func(in *CreateInput) { in.Code = strings.Repeat("a", MaxCodeBytes+1) },
			wantErr: true,
		},
		{
			name:    "invalid access_mode",
			mutate:  func(in *CreateInput) { in.AccessMode = "admin" },
			wantErr: true,
		},
		{
			name:    "invalid category",
			mutate:  func(in *CreateInput) { in.Categories = []Category{"unknown"} },
			wantErr: true,
		},
		{
			name:    "tool contains regex metachar dot",
			mutate:  func(in *CreateInput) { in.Tools = []string{"gh.cli"} },
			wantErr: true,
		},
		{
			name:    "tag value contains regex metachar",
			mutate:  func(in *CreateInput) { in.Tags = []Tag{{Key: "sub", Value: "pr.*"}} },
			wantErr: true,
		},
		{
			name: "too many tags",
			mutate: func(in *CreateInput) {
				in.Tags = make([]Tag, MaxArrayItems+1)
				for i := range in.Tags {
					in.Tags[i] = Tag{Key: "k", Value: "v"}
				}
			},
			wantErr: true,
		},
		{
			name:    "purpose too long",
			mutate:  func(in *CreateInput) { in.Purpose = strings.Repeat("x", MaxTextFieldBytes+1) },
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := valid
			tc.mutate(&in)
			err := validateCreateMetadata(in)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func setupExprFilterTestManager(t *testing.T) *Manager {
	t.Helper()
	root := t.TempDir()
	mgr, err := NewManager(root)
	require.NoError(t, err)
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	_, err = mgr.Create(CreateInput{
		Name:       "ro_gh_pr_view",
		Project:    "demo",
		Branch:     "main",
		Scope:      ScopeReusable,
		Purpose:    "View pull request details",
		Tools:      []string{"gh"},
		AccessMode: AccessModeReadOnly,
		Categories: []Category{CategoryVCS, CategoryCI},
		Args:       []ArgSpec{{Name: "pr_number", Required: true}},
		Output:     "PR summary text",
		Tags:       []Tag{{Key: "subcommand", Value: "pr-view"}},
		Code:       "#!/usr/bin/env bash\n# Description: View PR\n# Usage: ro_gh_pr_view <pr>\nset -euo pipefail\ngh pr view -- \"$1\"\n",
	}, now)
	require.NoError(t, err)

	_, err = mgr.Create(CreateInput{
		Name:       "rw_gh_pr_create",
		Project:    "demo",
		Branch:     "main",
		Scope:      ScopeReusable,
		Purpose:    "Create a pull request",
		Tools:      []string{"gh"},
		AccessMode: AccessModeWrite,
		Categories: []Category{CategoryVCS},
		Tags:       []Tag{{Key: "subcommand", Value: "pr-create"}},
		Code:       "#!/usr/bin/env bash\n# Description: Create PR\n# Usage: rw_gh_pr_create <title>\nset -euo pipefail\ngh pr create --title \"$1\"\n",
	}, now.Add(time.Minute))
	require.NoError(t, err)
	return mgr
}

func TestExprFilterAndManagerList(t *testing.T) {
	mgr := setupExprFilterTestManager(t)

	cases := []struct {
		name          string
		input         ListInput
		wantTotal     int
		wantTruncated bool
		wantNames     []string
		wantErr       bool
	}{
		{
			name: "filter by access_mode, tools, and categories",
			input: ListInput{
				Project: "demo",
				Filter:  `access_mode == "readonly" && "gh" in tools && "ci" in categories`,
			},
			wantTotal: 1,
			wantNames: []string{"ro_gh_pr_view"},
		},
		{
			name: "filter by tags regex and body",
			input: ListInput{
				Project: "demo",
				Filter:  `any(tags, .key == "subcommand" && .value matches "^pr-c") && body contains "pr create"`,
			},
			wantTotal: 1,
			wantNames: []string{"rw_gh_pr_create"},
		},
		{
			name: "runtime eval error on empty args skips non-matching snippet",
			input: ListInput{
				Project: "demo",
				Filter:  `args[0].name == "pr_number"`,
			},
			wantTotal: 1,
			wantNames: []string{"ro_gh_pr_view"},
		},
		{
			name:          "limit caps returned slice while preserving total",
			input:         ListInput{Project: "demo", Limit: 1},
			wantTotal:     2,
			wantTruncated: true,
			wantNames:     []string{"rw_gh_pr_create"},
		},
		{
			name:    "invalid expr syntax returns error",
			input:   ListInput{Filter: `access_mode ==`},
			wantErr: true,
		},
		{
			name:    "oversized filter returns error",
			input:   ListInput{Filter: strings.Repeat("a", MaxFilterBytes+1)},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := mgr.List(tc.input)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantTotal, out.Total)
			assert.Equal(t, tc.wantTruncated, out.Truncated)
			gotNames := make([]string, len(out.Snippets))
			for i, s := range out.Snippets {
				gotNames[i] = s.Name
			}
			assert.Equal(t, tc.wantNames, gotNames)
		})
	}
}

func TestCreateMetadataSecretCheck(t *testing.T) {
	root := t.TempDir()
	mgr, err := NewManager(root)
	require.NoError(t, err)
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	base := CreateInput{
		Name:    "ro_gh_pr_view",
		Project: "demo",
		Branch:  "main",
		Scope:   ScopeReusable,
		Code:    "#!/usr/bin/env bash\n# Description: View PR\n# Usage: ro_gh_pr_view\nset -euo pipefail\ngh pr view\n",
	}

	const fakeSecret = "ghp_123456789012345678901234567890123456"
	cases := []struct {
		name   string
		mutate func(*CreateInput)
	}{
		{
			name:   "secret in purpose",
			mutate: func(in *CreateInput) { in.Purpose = "uses " + fakeSecret },
		},
		{
			name:   "secret in output",
			mutate: func(in *CreateInput) { in.Output = "token=" + fakeSecret },
		},
		{
			name:   "secret in arg description",
			mutate: func(in *CreateInput) { in.Args = []ArgSpec{{Name: "token", Description: fakeSecret}} },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			tc.mutate(&in)
			_, createErr := mgr.Create(in, now)
			assert.Error(t, createErr)
			assert.Contains(t, createErr.Error(), "secret")
		})
	}
}
