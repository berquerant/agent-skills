# `internal/mcpcli`

Shared command-line runner for starting the `agent-skills-mcp` Model Context Protocol server from both standalone and unified CLI binaries.

## Responsibilities

- Parse MCP CLI subcommands (`serve`, `version`, `help`), treating leading `-` flags as implicit `serve` flags.
- Delegate flag and `AGENT_SKILLS_MCP_*` environment resolution to [`internal/feature`](../feature/README.md) (`ParseConfig`, `UsageFor`).
- Parameterize the displayed CLI name (`CLIName`, defaulting to `server.ServerName`) for `help` and `version` output while keeping the MCP protocol server name unchanged.
- Construct the server instance via [`internal/server`](../server/README.md) (`New`) and run it over `mcp.StdioTransport` (default), Streamable HTTP (`--transport=http`), or an injected `mcp.Transport`.
- Print build metadata via [`internal/buildinfo`](../buildinfo/README.md) (`Get().Format`).

## Key Exported API

| Symbol | Behavior |
|---|---|
| `RunOptions` | Configures `Args`, `HomeDir`, `Out`, `ErrOut`, and optional `Transport` for `Run`. |
| `Run(ctx, opts)` | Dispatches `serve`, `version`, and `help` subcommands and manages server lifecycle cleanup. |

## Invariants & Security Boundaries

- **Stdio isolation**: In `serve` mode, `opts.Out` (`stdout`) is strictly reserved for JSON-RPC protocol frames. All startup summaries, logs, and errors go to `opts.ErrOut` (`stderr`) or `--log-file`.
- **Offline execution**: Performs zero outbound network calls; HTTP mode binds to loopback by default via `internal/feature`.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`mcpcli.go`](mcpcli.go) | `RunOptions` and `Run` subcommand dispatcher. |
| [`mcpcli_test.go`](mcpcli_test.go) | Unit tests for `version`, `help`, `--help`, unknown subcommand, and in-memory transport execution. |

## Testing

[`mcpcli_test.go`](mcpcli_test.go) exercises `Run` directly with injected buffers and `mcp.NewInMemoryTransports()`.
