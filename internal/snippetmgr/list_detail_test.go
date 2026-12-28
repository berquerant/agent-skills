package snippetmgr_test

import (
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/snippetmgr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListDetailCompactVsFull(t *testing.T) {
	mgr, err := snippetmgr.NewManager(t.TempDir())
	require.NoError(t, err)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name:       "check_demo",
		Project:    snippetmgr.GlobalProject,
		Branch:     snippetmgr.GlobalBranch,
		Scope:      snippetmgr.ScopeReusable,
		Purpose:    "Check demo status",
		Tools:      []string{"git"},
		AccessMode: snippetmgr.AccessModeReadOnly,
		Categories: []snippetmgr.Category{snippetmgr.CategoryVCS},
		Args:       []snippetmgr.ArgSpec{{Name: "repo_dir", Description: "Very verbose description text for arg", Required: true}},
		Output:     "Status JSON",
		Tags:       []snippetmgr.Tag{{Key: "k", Value: "v"}},
		Code:       "#!/usr/bin/env bash\n# Description: Check demo status\n# Usage: check_demo <repo_dir>\nset -euo pipefail\ngit status\n",
	}, time.Now())
	require.NoError(t, err)

	compact, err := mgr.List(snippetmgr.ListInput{})
	require.NoError(t, err)
	require.Len(t, compact.Snippets, 1)
	assert.Equal(t, []string{"repo_dir"}, compact.Snippets[0].ArgNames)
	assert.Empty(t, compact.Snippets[0].Args)
	assert.Empty(t, compact.Snippets[0].Tags)
	assert.Empty(t, compact.Snippets[0].Tools)
	assert.Empty(t, compact.Snippets[0].Branch)
	assert.Empty(t, compact.Snippets[0].LatestFilename)

	full, err := mgr.List(snippetmgr.ListInput{Detail: snippetmgr.ListDetailFull})
	require.NoError(t, err)
	require.Len(t, full.Snippets, 1)
	assert.Len(t, full.Snippets[0].Args, 1)
	assert.Equal(t, "main", full.Snippets[0].Branch)
	assert.NotEmpty(t, full.Snippets[0].LatestFilename)

	_, err = mgr.List(snippetmgr.ListInput{Detail: "invalid"})
	require.ErrorContains(t, err, "invalid detail")
}
