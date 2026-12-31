# `internal/cliflag`

Shared Cobra, `pflag`, and `structconfig` integration helpers for all repository command-line entry points (`cmd/agent-skills`, `cmd/agent-skills-mcp`, `cmd/agent-skills-lint`, `cmd/gen-diagrams`, and `cmd/gen-docs`).

## Responsibilities

- Separate `structconfig` flag registration (`RegisterFlags`, called during Cobra command construction) from value population (`FromFlags` / `ResolveWithEnv`, called inside `RunE` on Cobra's pre-parsed `*pflag.FlagSet`).
- Resolve `default < env < explicitly changed CLI flag` precedence via `fs.Changed`, ensuring explicit CLI values equal to the struct tag default still override non-default environment variables.
- Standardize root Cobra configuration (`SilenceUsage`, `SilenceErrors`, disabled default `completion` command, explicit output writers), `version` subcommand construction using `CommandPath()`, and unknown-subcommand validation.

## Key Exported API

| Symbol | Behavior |
|---|---|
| `RegisterFlags[T](fs, opts...)` | Registers `T`'s `structconfig`-tagged fields onto `fs`. |
| `FromFlags[T](fs, opts...)` | Populates `T` from a pre-parsed `fs` (flags only, no env lookup). |
| `ResolveWithEnv[T](fs, envPrefix)` | Resolves `T` with precedence `default < env < changed flag` from a pre-parsed `fs`. |
| `ConfigureRoot(cmd, out, errOut)` | Applies uniform `SilenceUsage`, `SilenceErrors`, disabled completion, and stream bindings. |
| `NewVersionCommand()` | Builds a `version` subcommand formatting `buildinfo.Get()` with its parent `CommandPath()`. |
| `NewVersionCommandWithName(displayName)` | Builds a `version` subcommand using `displayName` when non-empty, or the parent `CommandPath()` otherwise. |
| `NewHelpCommand()` | Builds an explicit `help [command]` subcommand for nested command trees where Cobra does not auto-register one. |
| `RejectUnknownSubcommand(supported...)` | Rejects stray positional arguments as `unknown subcommand` with the supported list. |

## Invariants & Security Boundaries

- **MCP-decoupled**: Depends only on the standard library, `cobra`, `pflag`, `structconfig`, and [`internal/buildinfo`](../buildinfo/README.md) so standalone `agent-skills-lint` builds remain completely decoupled from server packages.
- **No `NewConfigWithMerge` double-parsing**: Splitting registration from resolution guarantees Cobra owns flag parsing once per execution.
- **Stdio safety**: `ConfigureRoot` disables Cobra's automatic usage/error printing and routes output strictly through caller-supplied writers.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`cliflag.go`](cliflag.go) | Generic `structconfig` two-phase helpers and shared Cobra command builders. |
| [`cliflag_test.go`](cliflag_test.go) | Table-driven tests for `FromFlags`, `ResolveWithEnv`, and Cobra helper behavior. |

## Testing

[`cliflag_test.go`](cliflag_test.go) verifies default-tag flag overrides over non-default env vars, repeatable `[]string` arrays without comma splitting, narrow integer overflow errors, `CommandPath()` version formatting, and unknown-subcommand errors.
