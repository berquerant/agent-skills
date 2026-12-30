# `cmd/agent-skills-lint`

Standalone CLI binary (and rootless distroless container image) for automated Agent Skills Specification conformance checks (A through L), decoupled from the `agent-skills-mcp` server. Either the standalone binary or the container image (`ghcr.io/berquerant/agent-skills/agent-skills-lint:<version>`) may be used interchangeably.

## Responsibilities

- Parse CLI flags (`--strict`, `--format=markdown|json`, repeatable `--registration-doc=<path>`, optional `--protocol-rules=<path>`) and utility subcommands (`version`, `help`).
- Execute static conformance checks across target skill directories or repository roots via [`internal/skilllint`](../../internal/skilllint/README.md) (`skilllint.LintTargetsWithOptions`).
- Render Markdown or JSON reports to `stdout` via `skilllint.RenderOutput` and exit with status `1` when checks fail.

## Subcommands & Usage

| Invocation | Behavior |
|---|---|
| `agent-skills-lint [--strict] [--format=markdown\|json] [--registration-doc=<path>...] [--protocol-rules=<path>] [path...]` | Runs static Agent Skills Specification checks (A through K, plus opt-in Check L when `--protocol-rules` is given) across target paths (defaulting to current directory) and renders the report to `stdout`. |
| `agent-skills-lint version` | Prints `agent-skills-lint <version> (commit: <commit>, built: <built>, go: <go>)` to `stdout`. |
| `agent-skills-lint help` / `--help` | Prints CLI usage including the repository URL and flag documentation to `stdout`. |

## Invariants & Security Boundaries

- **Read-only static inspection**: Never executes scripts inside target skill directories and never modifies repository files.
- **Offline execution**: Performs zero outbound network calls.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`main.go`](main.go) | `main`, `mainExit`, `run`, and flag/subcommand dispatch. |
| [`main_test.go`](main_test.go) | CLI flag parsing, Markdown/JSON output, strict failure, `version`, and `help` tests. |

## Testing

[`main_test.go`](main_test.go) invokes `run` directly with injected `io.Writer` buffers against repository skills and synthetic temporary skill directories.
