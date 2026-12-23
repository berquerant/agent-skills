# Scope, Modes, and Safe Gate Reference

Mode definitions, domain path mappings, and read-only safe gate commands for `repo-health-audit`.

---

## 1. Mode Axes

### Target Axis

| Value | Scope | Notes |
|---|---|---|
| `changed` *(default)* | Files modified in a git range (default: `<latest-tag>..HEAD`, plus any uncommitted working-tree changes) | Automatically includes coupled invariant counterparts from `consistency-invariants.md` when a tracked boundary changes. |
| `all` | All four repository domains and invariants I1–I8 | Full repository health audit. |
| `skills` | `skills/*`, `.agent/skills/*`, and skill registration indexes | Focuses on catalog quality and invariants I1, I2, I3, I6. |
| `mcp` | `cmd/agent-skills-mcp`, `internal/*` (except `skilllint`), `e2e`, `docs/architecture.md`, `docs/security-rules.md`, `Dockerfile` | Focuses on server robustness and invariants I1, I2, I4, I5, I7, I8. |
| `lint` | `cmd/agent-skills-lint`, `internal/skilllint`, `bin/check-skills.sh` | Focuses on linter fidelity, edge-case resilience, and invariant I3. |
| `guidelines` | `AGENTS.md`, `docs/mcp-guidelines.md`, `README.md`, `docs/*`, `.mise.toml`, `.github/workflows/*`, `bin/*` | Focuses on rule consistency, enforcement coverage, and invariants I1–I8. |

### Depth Axis

| Value | Static Inspection | Mechanical Gates | Typical Cost |
|---|---|---|---|
| `quick` *(default)* | Read in-scope files and verify applicable invariants I1–I8 | None (read-only git metadata only) | Low |
| `standard` | Same as `quick` | Lightweight read-only gates (`lint`, `check-skills`, `mcp:test`, non-mutating README diff) | Medium |
| `thorough` | Exhaustive reading of all in-scope files and tests | `standard` + full `mcp:lint` checks (`fmt-check`, `vet`, `fix`, `golangci-lint`, `file-lines`, `package-docs`, `lizard`) + optional `docker:e2e-test` (requires explicit user approval) | High |

---

## 2. Read-Only Safe Gate Commands

Run only commands that leave all tracked files untouched. Building gitignored binaries (`bin/agent-skills-mcp`, `bin/agent-skills-lint`) is permitted.

| Gate | Depth | Safe Command | Read-Only Notes |
|---|---|---|---|
| Shell lint | `standard` | `./bin/lint.sh check` | Runs `shellcheck` and `shfmt -d` without modifying scripts. |
| Skill lint | `standard` | `./bin/check-skills.sh` | Builds `bin/agent-skills-lint` (gitignored) and runs `--strict`. |
| MCP unit tests | `standard` | `mise run mcp:test` | Runs `go test -cover -race ./...` at the repository root. |
| MCP README drift | `standard` | `./bin/mcp-readme.sh \| diff -u docs/mcp.md -` | Compares generated output in memory; **do not** run `mise run mcp:readme-diff`, which overwrites tracked `docs/mcp.md` via `mcp:readme-gen`. |
| Go formatting | `thorough` | `mise run mcp:fmt-check` | Checks `gofmt` without rewriting files. |
| Go vet & fix diff | `thorough` | `mise run mcp:vet` / `mise run mcp:fix` | Both are read-only (`go fix -diff` only prints diffs). |
| Go linters | `thorough` | `mise run mcp:golangci-lint` | Includes `-build-tags=e2e`. |
| File & doc guards | `thorough` | `mise run mcp:file-lines` / `mise run mcp:package-docs` | Enforces 400-line cap and `doc.go` + `README.md` pairing. |
| Complexity metrics | `thorough` | `mise run lizard` | Read-only CCN (`<= 15`) and function length (`<= 100`) reports. |
| Publish dry-run | `thorough` | `mise run check-skill-publish` | Dry-run validation via `gh skill publish --dry-run` (network/auth may be required; mark `SKIPPED` if offline). |
| Container E2E | `thorough` | `mise run docker:e2e-test` | Requires Docker daemon and explicit user approval before running. |

---

## 3. Excluded Mutating Tasks

Never invoke the following tasks during `repo-health-audit`:
- `mise run fmt` / `mise run mcp:fmt` (rewrites tracked files)
- `mise run mcp:readme-gen` / `mise run mcp:readme-diff` (overwrites tracked `docs/mcp.md`)
- `./bin/lint.sh fmt` (rewrites tracked shell scripts)
