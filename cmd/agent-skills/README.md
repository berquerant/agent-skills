# `cmd/agent-skills`

Unified standalone host CLI binary combining the MCP server (`mcp`), the skill linter (`lint`), and offline extraction of all embedded distributable skills (`install`). No container image is published for this binary; users who prefer isolated rootless distroless containers should continue using `agent-skills-mcp` and `agent-skills-lint`.

## Responsibilities

- Provide a single-binary installation and runtime workflow with zero external downloads (`gh skill` not required).
- Compose `mcp` from [`internal/mcpcli`](../../internal/mcpcli/README.md) (`NewCommand`) with identical flags, `AGENT_SKILLS_MCP_*` environment variables, and strict `stdout` JSON-RPC isolation.
- Compose `lint` from [`internal/lintcli`](../../internal/lintcli/README.md) (`NewCommand`) so `CommandPath()` resolves cleanly to `agent-skills lint`.
- Bind `install` flags (`--dry-run`, `--list`) via [`internal/cliflag`](../../internal/cliflag/README.md) (`structconfig`) and configure the root Cobra command with `SilenceUsage`, `SilenceErrors`, and disabled default `completion`.
- Extract embedded distributable skills (`skills/*`, excluding `.agent/skills/*`) via [`internal/skillinstall`](../../internal/skillinstall/README.md) with rewritten `agent-skills lint` invocations.
- Display integrated help (including MCP host configuration and the canonical agent startup prompt) when invoked with no arguments or `help`.

## Subcommands

| Subcommand | Behavior |
|---|---|
| `help` (default) / `--help` / `-h` | Prints usage, MCP config example, and the embedded startup prompt from `internal/skillinstall/startup_prompt.txt` (drift-checked against root `README.md`). |
| `install [--dry-run] <dir>` / `install --list` | Lists bundled skills (`--list`), previews actions (`--dry-run`), or atomically installs all distributable skills under `<dir>`. |
| `mcp [serve\|version\|help] [flags]` | Runs the `agent-skills-mcp` server over stdio (default) or Streamable HTTP (`--transport=http`). |
| `lint [flags\|version\|help] [path...]` | Runs Agent Skills Specification checks (A–K, plus opt-in Check L). |
| `prompt` | Prints the canonical 2-line agent startup prompt only. |
| `version` | Prints `agent-skills` version and build metadata. |

## Invariants & Security Boundaries

- **No-arg safe default**: Running `agent-skills` without arguments prints help instead of blocking on stdio MCP input.
- **Stdio isolation**: `agent-skills mcp` keeps `stdout` strictly reserved for MCP JSON-RPC frames.
- **Containment & symlink safety**: `agent-skills install` delegates all target validation and directory swaps to `internal/skillinstall` (`guard.CheckPathAllowed` + `os.OpenRoot`).

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`help.go`](help.go) | Unified help text rendering including MCP config and startup prompt. |
| [`main.go`](main.go) | Signal handling, Cobra root composition (`mcp`, `lint`, `install`, `prompt`, `version`, `help`), and `structconfig`-backed `install` flag handling. |
| [`main_test.go`](main_test.go) | Tests for all subcommands, dry-run/list/install, lint, help, prompt, and in-memory MCP transport. |

## Testing

[`main_test.go`](main_test.go) invokes `run` directly with injected `io.Writer` buffers, temporary directories, and `mcp.NewInMemoryTransports()`.
