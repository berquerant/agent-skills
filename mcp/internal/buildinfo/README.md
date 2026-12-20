# `internal/buildinfo`

Zero-dependency package exposing the link-time or VCS-derived build version shared by `agent-skills-mcp` and `agent-skills-lint`.

## Responsibilities

- Provide a single `-ldflags` injection target (`github.com/berquerant/agent-skills/mcp/internal/buildinfo.version`) shared across all binaries in the module.
- Allow standalone CLIs such as [`cmd/agent-skills-lint`](../../cmd/agent-skills-lint/README.md) to report their build version without importing [`internal/server`](../server/README.md) or the MCP server dependency tree.

## Key Exported API

- `func Version() string` — Returns the link-time stamped version, Go module version, `dev-<short-sha>`, or `"dev"`.

## Invariants & Security Boundaries

- Must remain strictly zero-dependency (standard library `runtime/debug` only) so lightweight CLIs do not pull in server packages.

## File Layout

| File | Purpose |
|---|---|
| [`doc.go`](doc.go) | Package doc comment. |
| [`buildinfo.go`](buildinfo.go) | `version` ldflags target and `Version()` resolver. |
| [`buildinfo_test.go`](buildinfo_test.go) | Unit tests for link-time and fallback version resolution. |

## Testing

```bash
cd mcp && go test -v -race ./internal/buildinfo/...
```
