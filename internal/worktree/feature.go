package worktree

import (
	"context"
	"slices"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const featureName = "worktree"

var toolNames = []string{
	"worktree_resolve_path",
	"worktree_plan_commands",
	"worktree_parse_list",
}

// Feature registers the worktree MCP tools.
type Feature struct{}

// NewFeature creates a worktree Feature.
func NewFeature() *Feature {
	return &Feature{}
}

// Name returns the canonical feature name ("worktree").
func (f *Feature) Name() string {
	return featureName
}

// Tools returns the registered tool names for worktree.
func (f *Feature) Tools() []string {
	return slices.Clone(toolNames)
}

// Register adds the worktree tools to the MCP server.
func (f *Feature) Register(s *mcp.Server, env feature.Env) error {
	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "worktree_resolve_path",
			Description: "Deterministically parse git remote URLs, normalize branch/ref slugs, and compute worktree paths for shared, local, or external layouts without executing git.",
			Annotations: feature.ReadOnlyAnnotations(),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, in ResolvePathInput) (ResolvePathOutput, error) {
			return ResolvePath(in)
		},
	)

	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "worktree_plan_commands",
			Description: "Synthesize shell-safe preflight, setup, and teardown commands with sandbox boundary metadata for git-worktree and cross-repo-worktree without executing git.",
			Annotations: feature.ReadOnlyAnnotations(),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, in PlanCommandsInput) (PlanCommandsOutput, error) {
			return PlanCommands(in)
		},
	)

	feature.AddSafeTool(
		s,
		env,
		&mcp.Tool{
			Name:        "worktree_parse_list",
			Description: "Parse 'git worktree list --porcelain' output into structured JSON entries, flagging stale prunable worktrees and externally staged mounts.",
			Annotations: feature.ReadOnlyAnnotations(),
		},
		func(_ context.Context, _ *mcp.CallToolRequest, in ParseListInput) (ParseListOutput, error) {
			return ParseWorktreeList(in)
		},
	)

	return nil
}

// Close is a no-op for stateless worktree helpers.
func (f *Feature) Close() error {
	return nil
}
