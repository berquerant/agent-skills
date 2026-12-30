# `cmd/agent-skills-mcp`

Command-line entry point for the single-binary `agent-skills-mcp` server.

## Responsibilities

- Parse CLI subcommands (`serve`, `version`, `help`), defaulting to `serve` when no subcommand or only flags are supplied.
- Bind OS signals (`SIGINT`, `SIGTERM`) via `signal.NotifyContext` for graceful shutdown.
- Delegate flag and environment variable parsing to [`internal/feature`](../../internal/feature/README.md) (`ParseConfig`, `Usage`) and server assembly to [`internal/server`](../../internal/server/README.md) (`New`).
- Connect the MCP server to `mcp.StdioTransport` (default), Streamable HTTP (`--transport=http`, default `http://127.0.0.1:7999/mcp` with `GET /healthz`), or an injected `mcp.Transport` in tests.

## Subcommands

| Subcommand | Behavior |
|---|---|
| `serve` (default) | Parses `AGENT_SKILLS_MCP_*` env vars and CLI flags, initializes `server.Instance`, and serves MCP over stdio or Streamable HTTP (`--transport=http`) until context cancellation. |
| `version` | Prints `<ServerName> <version> (commit: <commit>, built: <built>, go: <go>)` (`buildinfo.Get().Format(server.ServerName)`) to `stdout`. |
| `help` | Prints rendered usage markdown including the repository URL and flag documentation (`feature.Usage()`) to `stdout`. |

## Invariants & Security Boundaries

- **Stdio isolation**: In `serve` mode, `stdout` is strictly reserved for MCP JSON-RPC frames. Startup summaries, structured logs, and fatal errors are written exclusively to `stderr` or `--log-file`.
- **Offline execution**: No outbound network calls are performed by any subcommand.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`main.go`](main.go) | `main`, `mainExit` (signal handling and exit codes), and `run` (subcommand dispatch). |
| [`main_test.go`](main_test.go) | Subcommand dispatch, flag parsing, and in-memory transport tests. |

## Testing

[`main_test.go`](main_test.go) exercises `run` directly with injected `io.Writer` buffers and `mcp.NewInMemoryTransports()` so stdio handling, signal cancellation, and subcommand exit paths are verified without spawning subprocesses.
