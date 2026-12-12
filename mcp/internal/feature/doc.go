// Package feature defines the modular architecture for agent-skills-mcp capabilities.
// Each functional area (cache, task-dag, skill-lint, snippet-analyzer, snippet-manager,
// checkpoint, pace-guard, and worktree) implements the Feature interface and can be
// independently enabled or disabled via command-line flags or environment variables.
package feature
