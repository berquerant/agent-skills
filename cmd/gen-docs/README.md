# `cmd/gen-docs`

Repository-internal CLI that generates [`docs/reference-graph/`](../../docs/reference-graph/README.md) and synchronizes generated Mermaid diagram blocks in [`docs/architecture.md`](../../docs/architecture.md) and [`docs/skill-interoperability.md`](../../docs/skill-interoperability.md) from live MCP feature registrations (`server.DefaultRegistry()`) and `AGENTS.md`.

## Responsibilities

- Collect live MCP feature/tool definitions from [`internal/server`](../../internal/server/README.md) (`DefaultRegistry()`) and detect the standalone `agent-skills-lint` CLI.
- Invoke [`internal/refgraph`](../../internal/refgraph/README.md) to scan skills, references, and repository docs, then write the five split reference-graph pages under `--out-dir`.
- Synchronize marked Mermaid blocks in `docs/architecture.md` and `docs/skill-interoperability.md` without altering surrounding prose.

## Flags & Usage

```bash
# Run all generators (default)
go run ./cmd/gen-docs

# Run only reference graph generation or existing-doc block sync
go run ./cmd/gen-docs --target=refgraph
go run ./cmd/gen-docs --target=sync

# Verify without modifying any files (non-mutating)
go run ./cmd/gen-docs --check

# Or via mise
mise run docs:gen
mise run docs:diff
```

| Flag | Default | Description |
|---|---|---|
| `--repo-root` | `.` | Path to the repository root directory. |
| `--out-dir` | `docs/reference-graph` | Output directory (relative to `--repo-root`) for reference graph pages. |
| `--target` | `all` | Generation target: `all`, `refgraph`, or `sync`. |
| `--check` | `false` | Compare rendered outputs in memory against disk and fail on drift without writing files. |

## Invariants & Security Boundaries

- **Containment (`os.OpenRoot`)**: All writes to `--out-dir` and synced `docs/` files are performed through `os.OpenRoot(repoRoot)` to prevent symlink escapes outside `--repo-root`.
- **Relative Output Directory Validation**: `--out-dir` rejects empty values, root `.`, absolute paths, and `..` parent traversal segments before scanning or writing.
- **Offline & Deterministic**: Zero network calls and zero `os/exec` subprocesses; output files are written in deterministic sorted order with mode `0644`.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`main.go`](main.go) | Cobra + `structconfig` CLI flag parsing via [`internal/cliflag`](../../internal/cliflag/README.md), `server.DefaultRegistry()` wiring, multi-file writing, and marker-block syncing. |
| [`main_test.go`](main_test.go) | Unit tests for feature collection, multi-file generation, marker sync, and flag error handling. |

## Testing

Core scanning, graph analysis, rendering, and marker replacement are covered by [`internal/refgraph`](../../internal/refgraph/README.md) and [`main_test.go`](main_test.go). Freshness is enforced by `mise run docs:diff`.
