# `internal/worktree`

Implements the stateless `worktree` MCP feature providing deterministic path resolution, shell-safe command planning, and porcelain output parsing for the [`git-worktree`](../../skills/git-worktree/SKILL.md) and [`cross-repo-worktree`](../../skills/cross-repo-worktree/SKILL.md) skills.

## Responsibilities

- Parse SSH and HTTPS git remote URLs, normalize branch/ref slugs, and compute deterministic worktree target paths for `shared`, `local`, and `external` layout modes.
- Synthesize shell-quoted `preflight`, `setup`, and `teardown` command sequences with sandbox boundary annotations (`TouchesExternalGit`, `RequiresConfirmIfDirty`) and git `info/exclude` snippets (resolved via `git rev-parse --git-path info/exclude`).
- Parse `git worktree list --porcelain` stdout into structured JSON entries, flagging detached, bare, locked, prunable, and externally staged mounts.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `worktree_resolve_path` | Read-only | Compute deterministic worktree paths and normalized owner/repo/branch metadata without invoking `git`. |
| `worktree_plan_commands` | Read-only | Generate shell-safe preflight, setup, and teardown command plans with approval summaries and sandbox boundary flags. |
| `worktree_parse_list` | Read-only | Parse `git worktree list --porcelain` text into structured entries with staleness/staging flags. |

## Invariants & Security Boundaries

- **Pure & side-effect-free**: Never spawns `git`, touches external repositories, or mutates the filesystem. All planned commands are returned as data for the host agent and user to review and approve.
- **Path validation**: Inputs are checked against [`internal/guard`](../guard/README.md) (`CheckPathAllowed`) and path traversal rules before synthesizing paths or commands.
- **Shell safety**: Synthesized arguments are quoted safely to prevent shell injection from branch names or directory paths.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | Stateless `Feature` implementation (`NewFeature`) and registration of the 3 `worktree_*` tools. |
| [`models.go`](models.go) | Layout, skill, action, and staging enums (`PathMode`, `SkillName`, `PlanAction`, `StagingMode`) and path/plan structs. |
| [`path.go`](path.go) | `ResolvePath`, remote URL parsing, and branch/ref slug normalization. |
| [`plan.go`](plan.go) | `PlanCommands` for `git-worktree` and `cross-repo-worktree` (`worktree_detach`, `worktree_branch`, `local_clone`). |
| [`parse.go`](parse.go) | `ParseWorktreeList` parser for `git worktree list --porcelain` output. |
| [`worktree_test.go`](worktree_test.go) / [`hardening_test.go`](hardening_test.go) | Table-driven tests covering URL parsing, path layouts, shell quoting, staging mode validation, table cell sanitization, and porcelain parsing. |

## Testing

[`worktree_test.go`](worktree_test.go) and [`hardening_test.go`](hardening_test.go) verify SSH/HTTPS remote parsing, all three `PathMode` layouts, `cross-repo-worktree` staging modes (including shallow vs. full `local_clone`), containment guards, and porcelain edge cases.
