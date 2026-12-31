# Scope, Modes, and Safe Gate Reference

Mode definitions, domain path mappings, and read-only safe gate commands for `repo-health-audit`.

---

## 1. Mode Axes

### Target Axis

| Value | Scope | Notes |
|---|---|---|
| `changed` *(default)* | Files modified in a git range (default: `<latest-tag>..HEAD`, plus any uncommitted working-tree changes) | Automatically includes coupled invariant counterparts from `consistency-invariants.md` when a tracked boundary changes. |
| `all` | All four repository domains and invariants I1–I12 | Full repository health audit. |
| `skills` | `skills/*`, `.agent/skills/*`, and skill registration indexes | Focuses on catalog quality and invariants I1, I2, I3, I6, I9. |
| `mcp` | `cmd/agent-skills`, `cmd/agent-skills-mcp`, `skills_embed*.go`, `internal/*` (except `skilllint`, `lintcli`, `skillinstall`, `refgraph`), `e2e`, `docs/architecture.md`, `docs/security-rules.md`, `Dockerfile` | Focuses on server robustness, efficiency, and invariants I1, I2, I4, I5, I7, I8, I10. |
| `lint` | `cmd/agent-skills-lint`, `internal/lintcli`, `internal/skilllint`, `internal/skillinstall`, `cmd/gen-docs`, `internal/refgraph`, `docs/reference-graph/*`, `bin/check-skills.sh` | Focuses on linter fidelity, offline skill installation, doc generation non-mutating checks, graph compactness, and invariants I3, I9, I11. |
| `guidelines` | `AGENTS.md`, `docs/mcp-guidelines.md`, `docs/diagram-guidelines.md`, `README.md`, `docs/*`, `.mise.toml`, `.github/workflows/*`, `bin/*` | Focuses on rule consistency, token budgets, enforcement coverage, and invariants I1–I12. |

### Depth Axis

| Value | Static Inspection | Mechanical Gates | Typical Cost |
|---|---|---|---|
| `quick` *(default)* | Read in-scope files and verify applicable invariants I1–I12 | None (read-only git metadata only) | Low |
| `standard` | Same as `quick` | Lightweight read-only gates (`lint`, `check-skills`, `check-guidelines`, `docs:diff`, `mcp:test`, `mcp:readme-diff`) | Medium |
| `thorough` | Exhaustive reading of all in-scope files and tests | `standard` + full `mcp:lint` checks (`fmt-check`, `vet`, `fix`, `golangci-lint`, `file-lines`, `package-docs`, `inspector-lint`, `check-licenses`, `lizard`) + optional `docker:e2e-test` (requires explicit user approval) | High |

---

## 2. Read-Only Safe Gate Commands

Run only commands that leave all tracked files untouched. Building gitignored binaries (`bin/agent-skills`, `bin/agent-skills-mcp`, `bin/agent-skills-lint`) is permitted.

| Gate | Depth | Safe Command | Read-Only Notes |
|---|---|---|---|
| Shell lint | `standard` | `./bin/lint.sh check` | Runs `shellcheck` and `shfmt -d` without modifying scripts. |
| Skill lint | `standard` | `./bin/check-skills.sh` | Builds `bin/agent-skills-lint` (gitignored) if needed and runs `--strict`. |
| Guidelines & parity | `standard` | `./bin/check-guidelines.sh` | Checks `AGENTS.md` budgets, Go version (I5), dynamic `.mise.toml` parity (I4), non-mutating check/diff tasks (I11), and SHA-pinned reusable workflows. |
| MCP unit tests | `standard` | `mise run mcp:test` | Runs `go test -cover -race ./...` at the repository root. |
| MCP README drift | `standard` | `mise run mcp:readme-diff` | Compares `./bin/mcp-readme.sh --no-build` output against `docs/mcp.md` without modifying it. |
| Generated docs drift | `standard` | `mise run docs:diff` | Runs `go run ./cmd/gen-docs --check` and `mcp:readme-diff` without modifying tracked files. |
| Go formatting | `thorough` | `mise run mcp:fmt-check` | Checks `gofmt` without rewriting files. |
| Go vet & fix diff | `thorough` | `mise run mcp:vet` / `mise run mcp:fix` | Both are read-only (`go fix -diff` only prints diffs). |
| Go linters | `thorough` | `mise run mcp:golangci-lint` | Includes `-build-tags=e2e`. |
| File & doc guards | `thorough` | `mise run mcp:file-lines` / `mise run mcp:package-docs` | Enforces 400-line cap, `doc.go` + `README.md` pairing, and `docs/architecture.md` links (I7). |
| MCP schema check | `thorough` | `mise run mcp:inspector-lint` | Validates live `tools/list` schemas via `@modelcontextprotocol/inspector`. |
| License report check | `thorough` | `mise run mcp:check-licenses` | Compares `NOTICE` against a temp file (requires network for HTTP license URL discovery; mark `SKIPPED` offline). |
| Complexity metrics | `thorough` | `mise run lizard` | Read-only CCN (`<= 15`) and function length (`<= 100`) reports. |
| Publish dry-run | `thorough` | `mise run check-skill-publish` | Dry-run validation via `gh skill publish --dry-run` (network/auth may be required; mark `SKIPPED` if offline). |
| Container E2E | `thorough` | `mise run docker:e2e-test` | Requires Docker daemon and explicit user approval before running. |

---

## 3. Excluded Mutating Tasks

Never invoke the following tasks during `repo-health-audit`:
- `mise run fmt` / `mise run mcp:fmt` (rewrites tracked files)
- `mise run mcp:readme-gen` / `mise run docs:gen` / `mise run mcp:notice` (overwrites tracked generated docs/`NOTICE`)
- `./bin/lint.sh fmt` (rewrites tracked shell scripts)
