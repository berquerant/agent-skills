# `cmd/gen-refgraph`

Repository-internal CLI that generates [`docs/reference-graph.md`](../../docs/reference-graph.md) from live MCP feature registrations (`server.DefaultRegistry()`), `AGENTS.md` skill categories, and repository Markdown files.

## Usage

```bash
# Write to stdout
go run ./cmd/gen-refgraph

# Write directly to docs/reference-graph.md
go run ./cmd/gen-refgraph --output docs/reference-graph.md

# Or via mise
mise run docs:reference-graph-gen
mise run docs:reference-graph-diff
```

## Flags

| Flag | Default | Description |
|---|---|---|
| `--repo-root` | `.` | Path to the repository root directory. |
| `--output` | `""` (stdout) | Optional output file path for the rendered Markdown document. |

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`main.go`](main.go) | CLI flag parsing, `server.DefaultRegistry()` wiring, and invocation of [`internal/refgraph`](../../internal/refgraph/README.md). |
| [`main_test.go`](main_test.go) | Unit tests for `collectFeatures` and `run` (file output and error handling). |

## Testing

Core scanning, graph analysis, and rendering logic is covered by unit tests in [`internal/refgraph`](../../internal/refgraph/README.md), and freshness is enforced by `mise run docs:reference-graph-diff`.
