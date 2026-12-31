# `internal/mcpcli`

Shared command-line runner for starting the `agent-skills-mcp` Model Context Protocol server from both standalone and unified CLI binaries.

## Responsibilities

- Build a reusable Cobra command tree (`NewCommand`) supporting `serve` (default), `version`, and `help` subcommands, registering server flags locally on both the parent and `serve` commands so flags do not leak onto `version`.
- Delegate flag and `AGENT_SKILLS_MCP_*` environment resolution to [`internal/feature`](../feature/README.md) (`SetFlags`, `ResolveConfig`, `UsageFor`) and shared Cobra setup to [`internal/cliflag`](../cliflag/README.md).
- Parameterize the Cobra `Use` name and optional multi-word `DisplayName` (`CLIName`, defaulting to `server.ServerName`) for `help` and `version` output while keeping the MCP protocol server name unchanged.
- Construct the server instance via [`internal/server`](../server/README.md) (`New`) and run it over `mcp.StdioTransport` (default), Streamable HTTP (`--transport=http`), or an injected `mcp.Transport`.
- Print build metadata via [`internal/buildinfo`](../buildinfo/README.md) (`Get().Format`).

## Key Exported API

| Symbol | Behavior |
|---|---|
| `CommandOptions` | Configures `Use`, optional `DisplayName`, `HomeDir`, `ErrOut`, and optional `Transport` for `NewCommand`. |
| `NewCommand(opts)` | Builds the reusable Cobra command tree (`serve`, `version`, `help`) for mounting in standalone or unified binaries. |
| `RunOptions` | Configures `CLIName`, `Args`, `HomeDir`, `Out`, `ErrOut`, and optional `Transport` for `Run`. |
| `Run(ctx, opts)` | Dispatches `serve`, `version`, and `help` subcommands via `NewCommand` and manages server lifecycle cleanup. |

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
