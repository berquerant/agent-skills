# `cmd/agent-skills-mcp`

Command-line entry point for the single-binary `agent-skills-mcp` server and standalone CLI utilities.

## Responsibilities

- Parse CLI subcommands (`serve`, `skill-lint`, `version`, `help`), defaulting to `serve` when no subcommand or only flags are supplied.
- Bind OS signals (`SIGINT`, `SIGTERM`) via `signal.NotifyContext` for graceful shutdown.
- Delegate flag and environment variable parsing to [`internal/feature`](../../internal/feature/README.md) (`ParseConfig`, `Usage`) and server assembly to [`internal/server`](../../internal/server/README.md) (`New`).
- Connect the MCP server to `mcp.StdioTransport` (or an injected `mcp.Transport` in tests).
- Run standalone skill specification linting via `skill-lint` without starting the MCP stdio server.

## Subcommands

| Subcommand | Behavior |
|---|---|
| `serve` (default) | Parses `AGENT_SKILLS_MCP_*` env vars and CLI flags, initializes `server.Instance`, and serves JSON-RPC over stdio until context cancellation. |
| `skill-lint [--strict] [--format=markdown\|json] [path...]` | Runs static Agent Skills Specification checks (`skilllint.LintTargets`) via [`internal/skilllint`](../../internal/skilllint/README.md) and renders the report to `stdout`. Returns exit code `1` when checks fail. |
| `version` | Prints `<ServerName> <BuildVersion>` to `stdout`. |
| `help` | Prints rendered usage markdown and flag documentation (`feature.Usage()`) to `stdout`. |

## Invariants & Security Boundaries

- **Stdio isolation**: In `serve` mode, `stdout` is strictly reserved for MCP JSON-RPC frames. Startup summaries, structured logs, and fatal errors are written exclusively to `stderr` or `--log-file`.
- **Offline execution**: No outbound network calls are performed by any subcommand.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`main.go`](main.go) | `main`, `mainExit` (signal handling and exit codes), and `run` (subcommand dispatch). |
| [`skilllint_cmd.go`](skilllint_cmd.go) | `skill-lint` subcommand flag parsing (`--strict`, `--format=markdown\|json`) and output rendering via [`internal/skilllint`](../../internal/skilllint/README.md). |
| [`main_test.go`](main_test.go) | Subcommand dispatch, flag parsing, and in-memory transport tests. |

## Testing

[`main_test.go`](main_test.go) exercises `run` directly with injected `io.Writer` buffers and `mcp.NewInMemoryTransports()` so stdio handling, signal cancellation, and subcommand exit paths are verified without spawning subprocesses.
