# `internal/pathutil`

Shared path formatting, identifier slug sanitization, and git-backed project/branch resolution utilities used across `agent-skills-mcp` features.

## Responsibilities

- Format absolute paths into clickable Markdown links paired with unadorned raw paths (`[<basename>](file://<abs_path>) (<abs_path>)`) per the [`output-presentation`](../../../skills/output-presentation/SKILL.md) convention.
- Sanitize arbitrary project, branch, or context strings into filesystem-safe slugs.
- Resolve project and branch identifiers from explicit overrides or local `git` repository metadata (`rev-parse --show-toplevel`, `branch --show-current`, detached `HEAD` short SHA).

## Key Exported API

- `func FormatDualPath(absPath string) string` — Normalizes path separators with `filepath.ToSlash` and emits `[basename](file://absPath) (absPath)`.
- `func SanitizeSlug(raw string) (string, error)` — Replaces characters outside `[a-zA-Z0-9_-]` with `-`, trims leading/trailing `-` and `_`, rejects empty results, and truncates to `128` bytes (`maxSlugBytes`).
- `type ProjectBranchInput` / `type ProjectBranch` / `func ResolveProjectBranch(in ProjectBranchInput) (ProjectBranch, error)` — Validates `WorkDir` with [`internal/guard`](../guard/README.md) (`CheckPathAllowed`), derives missing `Project`/`Branch` via bounded `git` invocations (`3s` timeout), and returns sanitized slugs.

## Invariants & Security Boundaries

- **Path guard**: Explicit `WorkDir` inputs are validated through `guard.CheckPathAllowed` before invoking `git`.
- **Bounded subprocess execution**: Local `git` queries run with `context.WithTimeout` (`3s`) and never make network calls.
- **Filesystem-safe identifiers**: Output slugs contain only `[a-zA-Z0-9_-]` and are capped at 128 bytes.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`format.go`](format.go) | `FormatDualPath`. |
| [`project.go`](project.go) | `SanitizeSlug`, `ProjectBranchInput`, `ProjectBranch`, and `ResolveProjectBranch`. |
| [`format_test.go`](format_test.go) / [`project_test.go`](project_test.go) | Table-driven tests for dual-path formatting, slug sanitization limits, and git resolution. |

## Testing

Tests verify cross-platform slash normalization, slug edge cases (empty, punctuation-only, over-length), and git fallback behavior (including detached HEAD).
