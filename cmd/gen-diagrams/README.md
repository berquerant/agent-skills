# `cmd/gen-diagrams`

Standalone CLI that validates declarative JSON diagram specs under `docs/diagrams/`, renders Mermaid diagrams paired with collapsible legend tables via [`internal/diagram`](../../internal/diagram/README.md), updates `BEGIN/END GENERATED` blocks in target Markdown files, and verifies zero raw ` ```mermaid ` fences outside generated markers.

## Responsibilities

- Discover and strictly decode `*.json` diagram specifications under `--spec-dir` using `os.OpenRoot`.
- Reject duplicate `(target, marker)` pairs, invalid paths, budget violations, and malformed markers fail-fast.
- Render and synchronize multiple diagram markers targeting the same Markdown file deterministically.
- In `--check` mode, verify generated outputs match disk without modifying files and report any raw Mermaid blocks outside generated markers.

## Subcommands & Flags

- `--repo-root` (default `.`): Path to the repository root.
- `--spec-dir` (default `docs/diagrams`): Relative directory containing JSON diagram specs.
- `--check`: Non-mutating verification mode used by `mise run diagrams:diff`.

## Invariants & Security Boundaries

- **Directory containment**: Uses `os.OpenRoot` plus `filepath.IsLocal` validation for `--spec-dir`, JSON spec files, and target Markdown paths.
- **No raw Mermaid**: `--check` fails if any in-scope Markdown file (excluding `skills/`, `.agent/skills/`, `.agents/skills/`, `.git/`, `.git-worktree/`, and `docs/reference-graph/`) contains a ` ```mermaid ` block outside `BEGIN/END GENERATED` markers.
- **Zero dependency on MCP server**: Depends solely on `internal/diagram`, [`internal/cliflag`](../../internal/cliflag/README.md) (Cobra/`pflag`/`structconfig`), and the Go standard library.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`main.go`](main.go) | CLI flags, spec loading, marker sync, and `--check` verification. |
| [`main_test.go`](main_test.go) | Table-driven tests for generate, `--check`, raw Mermaid detection, and duplicate-marker rejection. |

## Testing

```sh
go test -race -cover ./cmd/gen-diagrams/...
```
