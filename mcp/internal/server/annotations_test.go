package server_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/feature"
	"github.com/berquerant/agent-skills/mcp/internal/server"
	"github.com/berquerant/agent-skills/mcp/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToolAnnotations(t *testing.T) {
	ctx := t.Context()
	tmp := t.TempDir()

	args := []string{
		"--state-dir=" + tmp + "/state",
		"--cache-dir=" + tmp + "/cache",
		"--checkpoint-root=" + tmp + "/checkpoints",
		"--snippet-root=" + tmp + "/snippets",
	}
	cfg, err := feature.ParseConfig(args, tmp)
	require.NoError(t, err)

	var stderrBuf bytes.Buffer
	inst, err := server.New(cfg, nil, testutil.NewManualClock(time.Date(2026, 11, 15, 2, 0, 0, 0, time.UTC)), &stderrBuf)
	require.NoError(t, err)
	t.Cleanup(func() { _ = inst.Close() })

	session := testutil.ConnectInMemory(t, inst.MCPServer)
	listRes, err := session.ListTools(ctx, nil)
	require.NoError(t, err)

	type wantAnn struct {
		readOnly    bool
		destructive bool
		idempotent  bool
	}
	expected := map[string]wantAnn{
		// cache
		"cache_get":     {readOnly: true, idempotent: true},
		"cache_set":     {readOnly: false, destructive: false, idempotent: false},
		"cache_exist":   {readOnly: true, idempotent: true},
		"cache_delete":  {readOnly: false, destructive: true, idempotent: true},
		"cache_version": {readOnly: true, idempotent: true},
		"cache_purge":   {readOnly: false, destructive: true, idempotent: true},
		// checkpoint
		"checkpoint_init":       {readOnly: false, destructive: false, idempotent: false},
		"checkpoint_append":     {readOnly: false, destructive: false, idempotent: false},
		"checkpoint_resume":     {readOnly: true, idempotent: true},
		"checkpoint_set_status": {readOnly: false, destructive: false, idempotent: true},
		"checkpoint_list":       {readOnly: true, idempotent: true},
		// pace
		"pace_start":    {readOnly: false, destructive: false, idempotent: false},
		"pace_tick":     {readOnly: false, destructive: false, idempotent: false},
		"pace_status":   {readOnly: true, idempotent: true},
		"pace_reset":    {readOnly: false, destructive: false, idempotent: true},
		"pace_watch":    {readOnly: false, destructive: false, idempotent: false},
		"pace_liveness": {readOnly: false, destructive: false, idempotent: false},
		// prtriage
		"pr_classify_files":    {readOnly: true, idempotent: true},
		"pr_filter_candidates": {readOnly: true, idempotent: true},
		"pr_detect_tasks":      {readOnly: true, idempotent: true},
		"pr_match_failure":     {readOnly: true, idempotent: true},
		// skilllint
		"lint_skill": {readOnly: true, idempotent: true},
		"lint_all":   {readOnly: true, idempotent: true},
		// snippet
		"snippet_audit": {readOnly: true, idempotent: true},
		// snippetmgr
		"snippet_check_inline":      {readOnly: true, idempotent: true},
		"snippet_create":            {readOnly: false, destructive: false, idempotent: false},
		"snippet_get":               {readOnly: true, idempotent: true},
		"snippet_list":              {readOnly: true, idempotent: true},
		"snippet_verify":            {readOnly: true, idempotent: true},
		"snippet_record_invocation": {readOnly: false, destructive: false, idempotent: false},
		"snippet_deprecate":         {readOnly: false, destructive: false, idempotent: true},
		"snippet_cleanup":           {readOnly: false, destructive: true, idempotent: true},
		// taskdag
		"dag_create":     {readOnly: false, destructive: false, idempotent: false},
		"dag_next":       {readOnly: false, destructive: false, idempotent: false},
		"dag_transition": {readOnly: false, destructive: false, idempotent: false},
		"dag_status":     {readOnly: true, idempotent: true},
		"dag_render":     {readOnly: true, idempotent: true},
		"dag_list":       {readOnly: true, idempotent: true},
		"dag_delete":     {readOnly: false, destructive: true, idempotent: true},
		// worktree
		"worktree_resolve_path":  {readOnly: true, idempotent: true},
		"worktree_plan_commands": {readOnly: true, idempotent: true},
		"worktree_parse_list":    {readOnly: true, idempotent: true},
	}

	assert.Len(t, listRes.Tools, len(expected))
	for _, tool := range listRes.Tools {
		want, ok := expected[tool.Name]
		require.True(t, ok, "unexpected tool %q in expected map", tool.Name)
		require.NotNil(t, tool.Annotations, "tool %q must have Annotations", tool.Name)
		require.NotNil(t, tool.Annotations.OpenWorldHint, "tool %q must have OpenWorldHint", tool.Name)
		assert.False(t, *tool.Annotations.OpenWorldHint, "tool %q OpenWorldHint", tool.Name)
		assert.Equal(t, want.readOnly, tool.Annotations.ReadOnlyHint, "tool %q ReadOnlyHint", tool.Name)
		assert.Equal(t, want.idempotent, tool.Annotations.IdempotentHint, "tool %q IdempotentHint", tool.Name)
		if !want.readOnly {
			require.NotNil(t, tool.Annotations.DestructiveHint, "write tool %q must have DestructiveHint", tool.Name)
			assert.Equal(t, want.destructive, *tool.Annotations.DestructiveHint, "tool %q DestructiveHint", tool.Name)
		}
	}
}
