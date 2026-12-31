# `internal/lintcli`

Shared command-line runner for static Agent Skills Specification conformance checks (A through L), shared by `cmd/agent-skills-lint` and `cmd/agent-skills lint`.

## Responsibilities

- Build a reusable Cobra command tree (`NewCommand`) binding CLI flags (`--strict`, `--format=markdown|json`, repeatable `--registration-doc=<path>`, optional `--protocol-rules=<path>`) via [`internal/cliflag`](../cliflag/README.md) (`structconfig`) and utility subcommands (`version`, `help`).
- Delegate static inspection and output rendering to [`internal/skilllint`](../skilllint/README.md) (`LintTargetsWithOptions`, `RenderOutput`).
- Parameterize the displayed CLI name so standalone `agent-skills-lint` and `agent-skills lint` emit accurate usage and error messages without duplicating flag definitions.

## Key Exported API

| Symbol | Behavior |
|---|---|
| `DefaultCLIName` | Canonical standalone linter binary name (`"agent-skills-lint"`). |
| `CommandOptions` | Configures `Use` and optional multi-word `DisplayName` for `NewCommand`. |
| `NewCommand(opts)` | Builds the reusable Cobra command tree for mounting in standalone or unified binaries. |
| `Run(args, out)` | Executes the linter runner using `DefaultCLIName`. |
| `RunWithName(cliName, args, out)` | Executes the linter runner with a custom display name (e.g., `"agent-skills lint"`). |

## Invariants & Security Boundaries

- **Decoupled from MCP server & embedded skills**: Imports only [`internal/buildinfo`](../buildinfo/README.md), [`internal/cliflag`](../cliflag/README.md), and [`internal/skilllint`](../skilllint/README.md) so external-repo standalone builds stay minimal and portable.
- **Read-only static inspection**: Never executes target scripts or modifies workspace files.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`lintcli.go`](lintcli.go) | Flag set construction, subcommand dispatch, and report rendering. |
| [`lintcli_test.go`](lintcli_test.go) | Tests for default/custom CLI names, `version`, `help`, Markdown/JSON output, and validation errors. |

## Testing

[`lintcli_test.go`](lintcli_test.go) invokes `Run` and `RunWithName` with injected `bytes.Buffer` writers against synthetic temporary skill directories and repository skills.
