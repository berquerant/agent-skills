# `cmd/gen-docs`

Repository-internal CLI that generates [`docs/reference-graph/`](../../docs/reference-graph/README.md) and synchronizes generated Mermaid diagram blocks in [`docs/architecture.md`](../../docs/architecture.md) and [`docs/skill-interoperability.md`](../../docs/skill-interoperability.md) from live MCP feature registrations (`server.DefaultRegistry()`) and `AGENTS.md`.

## Usage

```bash
# Run all generators (default)
go run ./cmd/gen-docs

# Run only reference graph generation or existing-doc block sync
go run ./cmd/gen-docs --target=refgraph
go run ./cmd/gen-docs --target=sync

# Or via mise
mise run docs:gen
mise run docs:diff
```

## Flags

| Flag | Default | Description |
|---|---|---|
| `--repo-root` | `.` | Path to the repository root directory. |
| `--out-dir` | `docs/reference-graph` | Output directory (relative to `--repo-root`) for reference graph pages. |
| `--target` | `all` | Generation target: `all`, `refgraph`, or `sync`. |

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`main.go`](main.go) | CLI flag parsing, `server.DefaultRegistry()` wiring, multi-file writing, and marker-block syncing. |
| [`main_test.go`](main_test.go) | Unit tests for feature collection, multi-file generation, marker sync, and flag error handling. |

## Testing

Core scanning, graph analysis, rendering, and marker replacement are covered by [`internal/refgraph`](../../internal/refgraph/README.md) and [`main_test.go`](main_test.go). Freshness is enforced by `mise run docs:diff`.
