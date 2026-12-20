package worktree_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/worktree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorktreeHardening(t *testing.T) {
	t.Run("invalid staging_mode rejected", func(t *testing.T) {
		_, err := worktree.PlanCommands(worktree.PlanCommandsInput{
			Skill:       worktree.SkillCrossRepoWorktree,
			Action:      worktree.ActionSetup,
			AnchorRoot:  "/workspace/anchor",
			StagingMode: worktree.StagingMode("bogus"),
			Targets: []worktree.TargetSpec{
				{TargetPath: "/workspace/target", MountPath: "/workspace/anchor/.git-worktree/_external/target/main"},
			},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid staging_mode")
	})

	t.Run("empty porcelain output returns non-nil entries slice", func(t *testing.T) {
		out, err := worktree.ParseWorktreeList(worktree.ParseListInput{PorcelainOutput: ""})
		require.NoError(t, err)
		assert.NotNil(t, out.Entries)
		assert.Empty(t, out.Entries)
	})

	t.Run("approval summary sanitizes table cell pipes and newlines", func(t *testing.T) {
		out, err := worktree.PlanCommands(worktree.PlanCommandsInput{
			Skill:  worktree.SkillGitWorktree,
			Action: worktree.ActionPreflight,
			Targets: []worktree.TargetSpec{
				{TargetPath: "/workspace/repo|pipe\nline"},
			},
		})
		require.NoError(t, err)
		assert.NotContains(t, out.ApprovalSummary, "repo|pipe")
		assert.Contains(t, out.ApprovalSummary, `repo\|pipe line`)
	})
}
