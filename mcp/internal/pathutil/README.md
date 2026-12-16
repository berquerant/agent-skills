# `internal/pathutil`

Shared path formatting, identifier slug sanitization, and explicit project/branch slug resolution utilities used across `agent-skills-mcp` features.

## Responsibilities

- Format paths into clickable Markdown links (`[<basename>](file://<abs_path>)`).
- Sanitize arbitrary project, branch, or context strings into filesystem-safe slugs.
- Validate and sanitize explicitly supplied project and branch identifiers without invoking external commands (`git`).

## Key Exported API

- `func FormatMarkdownLink(absPath string) string` — Normalizes path separators with `filepath.ToSlash` and emits `[basename](file://absPath)`.
- `func SanitizeSlug(raw string) (string, error)` — Replaces characters outside `[a-zA-Z0-9_-]` with `-`, trims leading/trailing `-` and `_`, rejects empty results, and truncates to `128` bytes (`maxSlugBytes`).
- `type ProjectBranchInput` / `type ProjectBranch` / `func ResolveProjectBranch(in ProjectBranchInput) (ProjectBranch, error)` — Requires non-empty explicit `Project` and `Branch` inputs and returns sanitized slugs.

## Invariants & Security Boundaries

- **Zero subprocess execution**: Never invokes `git` or any external binary, preserving distroless and offline compatibility.
- **Filesystem-safe identifiers**: Output slugs contain only `[a-zA-Z0-9_-]` and are capped at 128 bytes.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`format.go`](format.go) | `FormatMarkdownLink`. |
| [`project.go`](project.go) | `SanitizeSlug`, `ProjectBranchInput`, `ProjectBranch`, and `ResolveProjectBranch`. |
| [`format_test.go`](format_test.go) / [`project_test.go`](project_test.go) | Table-driven tests for Markdown link formatting, slug sanitization limits, and explicit project/branch validation. |

## Testing

Tests verify cross-platform slash normalization, slug edge cases (empty, punctuation-only, over-length), and explicit project/branch validation errors.
