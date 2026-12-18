//go:build e2e

package e2e_test

import (
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/worktree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runWorktreeE2E exercises all 3 stateless worktree tools (zero git execution):
//   - Resolve a deterministic shared worktree path from a remote URL and branch.
//   - Synthesize shell-safe git-worktree setup commands using the resolved path.
//   - Parse porcelain worktree list output and detect an externally staged mount.
func runWorktreeE2E(t *testing.T, h *mcpHarness) {
	t.Helper()

	// Step 1: Compute a deterministic shared worktree path from remote URL and branch name.
	resolveOut := callToolJSON[worktree.ResolvePathOutput](t, h, "worktree_resolve_path", map[string]any{
		"mode":          "shared",
		"root_dir":      "/workspace/worktrees",
		"remote_url":    "https://example.com/sample-org/sample-repo.git",
		"branch_or_ref": "feat/e2e-test",
	})
	assert.Equal(t, "/workspace/worktrees/sample-org/sample-repo/feat-e2e-test", resolveOut.Path)
	assert.Equal(t, "feat-e2e-test", resolveOut.SanitizedBranch)

	// Step 2: Plan shell-safe setup commands targeting the resolved mount path.
	planOut := callToolJSON[worktree.PlanCommandsOutput](t, h, "worktree_plan_commands", map[string]any{
		"skill":  "git-worktree",
		"action": "setup",
		"targets": []map[string]any{
			{
				"target_path": "/workspace/sample-repo",
				"mount_path":  resolveOut.Path,
				"base_ref":    "origin/main",
				"branch_name": "feat/e2e-test",
			},
		},
	})
	require.NotEmpty(t, planOut.Commands)
	assert.NotEmpty(t, planOut.ApprovalSummary)
	joinedCmds := joinPlannedCommands(planOut.Commands)
	assert.Contains(t, joinedCmds, "worktree add")
	assert.Contains(t, joinedCmds, "/workspace/sample-repo")
	assert.Contains(t, joinedCmds, resolveOut.Path)
	assert.Contains(t, joinedCmds, "feat/e2e-test")
	assert.Contains(t, joinedCmds, "origin/main")

	// Step 3: Parse 'git worktree list --porcelain' text and verify external staging classification.
	porcelain := "worktree /workspace/sample-repo\n" +
		"HEAD 0123456789abcdef0123456789abcdef01234567\n" +
		"branch refs/heads/main\n\n" +
		"worktree /workspace/sample-repo/.git-worktree/_external/lib-a\n" +
		"HEAD fedcba9876543210fedcba9876543210fedcba98\n" +
		"detached\n"

	parseOut := callToolJSON[worktree.ParseListOutput](t, h, "worktree_parse_list", map[string]any{
		"porcelain_output": porcelain,
		"anchor_root":      "/workspace/sample-repo",
	})
	require.Len(t, parseOut.Entries, 2)
	assert.Equal(t, 1, parseOut.ExternalStagedCount)
	assert.Equal(t, 0, parseOut.StaleCount)
	assert.Equal(t, "main", parseOut.Entries[0].Branch)
	assert.False(t, parseOut.Entries[0].IsExternalStaged)
	assert.True(t, parseOut.Entries[1].IsExternalStaged)
	assert.True(t, parseOut.Entries[1].Detached)
}

func joinPlannedCommands(cmds []worktree.PlannedCommand) string {
	parts := make([]string, 0, len(cmds))
	for _, c := range cmds {
		parts = append(parts, c.Command)
	}
	return strings.Join(parts, "\n")
}
