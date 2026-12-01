package snippetmgr

import (
	"strings"
	"testing"
	"time"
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
	if err := validateCreateMetadata(valid); err != nil {
		t.Fatalf("expected valid input, got: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*CreateInput)
	}{
		{
			name:   "code too large",
			mutate: func(in *CreateInput) { in.Code = strings.Repeat("a", MaxCodeBytes+1) },
		},
		{
			name:   "invalid access_mode",
			mutate: func(in *CreateInput) { in.AccessMode = "admin" },
		},
		{
			name:   "invalid category",
			mutate: func(in *CreateInput) { in.Categories = []Category{"unknown"} },
		},
		{
			name:   "tool contains regex metachar dot",
			mutate: func(in *CreateInput) { in.Tools = []string{"gh.cli"} },
		},
		{
			name:   "tag value contains regex metachar",
			mutate: func(in *CreateInput) { in.Tags = []Tag{{Key: "sub", Value: "pr.*"}} },
		},
		{
			name: "too many tags",
			mutate: func(in *CreateInput) {
				in.Tags = make([]Tag, MaxArrayItems+1)
				for i := range in.Tags {
					in.Tags[i] = Tag{Key: "k", Value: "v"}
				}
			},
		},
		{
			name:   "purpose too long",
			mutate: func(in *CreateInput) { in.Purpose = strings.Repeat("x", MaxTextFieldBytes+1) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := valid
			tc.mutate(&in)
			if err := validateCreateMetadata(in); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestExprFilterAndManagerList(t *testing.T) {
	root := t.TempDir()
	mgr, err := NewManager(root)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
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
	if err != nil {
		t.Fatalf("create ro_gh_pr_view: %v", err)
	}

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
	if err != nil {
		t.Fatalf("create rw_gh_pr_create: %v", err)
	}

	// Filter by access_mode, tools, and categories
	out, err := mgr.List(ListInput{
		Project: "demo",
		Filter:  `access_mode == "readonly" && "gh" in tools && "ci" in categories`,
	})
	if err != nil {
		t.Fatalf("list with expr filter: %v", err)
	}
	if out.Total != 1 || out.Snippets[0].Name != "ro_gh_pr_view" {
		t.Fatalf("unexpected filter result: %+v", out)
	}

	// Filter by tags regex and body
	out, err = mgr.List(ListInput{
		Project: "demo",
		Filter:  `any(tags, .key == "subcommand" && .value matches "^pr-c") && body contains "pr create"`,
	})
	if err != nil {
		t.Fatalf("list with tag+body filter: %v", err)
	}
	if out.Total != 1 || out.Snippets[0].Name != "rw_gh_pr_create" {
		t.Fatalf("unexpected tag+body result: %+v", out)
	}

	// Limit test
	out, err = mgr.List(ListInput{Project: "demo", Limit: 1})
	if err != nil {
		t.Fatalf("list with limit: %v", err)
	}
	if out.Total != 2 || len(out.Snippets) != 1 {
		t.Fatalf("expected Total=2 and len=1, got Total=%d len=%d", out.Total, len(out.Snippets))
	}

	// Invalid expr syntax
	if _, err := mgr.List(ListInput{Filter: `access_mode ==`}); err == nil {
		t.Fatalf("expected error for invalid expr syntax")
	}

	// Filter too long
	if _, err := mgr.List(ListInput{Filter: strings.Repeat("a", MaxFilterBytes+1)}); err == nil {
		t.Fatalf("expected error for oversized filter")
	}
}
