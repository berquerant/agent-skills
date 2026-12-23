# Four-Domain × Three-Pillar Quality Matrix

Repository-specific evaluation criteria for `repo-health-audit`. For generic single-artifact rules, apply the named sibling review skill's criteria (`skill-review`, `code-review`, `doc-review`) rather than duplicating them here.

---

## 1. Domain: Agent Skills (`skills/*`, `.agent/skills/*`)

- **Authoritative Sources**: `AGENTS.md` (§1–§3, §6–§8), `skill-review` criteria (6 dimensions + checks A–L).
- **Maintainability**:
  - `SKILL.md` stays concise (80–250 lines recommended, `< 500` hard cap) with `## Step 1` starting at or before line 100.
  - Deep rubrics and templates live 1-hop away in `references/` with zero orphan files and zero cross-skill relative links.
  - Terminology, step structure, and hand-off targets stay DRY and consistent across sibling skills.
- **Functionality**:
  - Frontmatter `description` (100–350 chars) defines crisp activation boundaries that avoid overlap with sibling skills.
  - Every `## Step N` ends with an observable, verifiable `Verify:` checkpoint.
  - Distributable skills (`skills/*`) remain platform- and project-agnostic; repository-local skills live under `.agent/skills/*` and are registered across repository indexes.
- **Robustness**:
  - MCP dependency classification matches `AGENTS.md` §7: Required MCP skills fail fast with zero parallel manual fallbacks; Optional wrappers keep concise (`<= 3` lines) standard-CLI fallbacks.
  - Read-only skills contain zero file-mutating steps; mutation skills enforce explicit approval gates proportional to operational risk.
  - Zero committed real names, host-specific paths, internal hostnames, or secrets; zero autonomous external URL fetching.

---

## 2. Domain: MCP Server (`cmd/agent-skills-mcp`, `internal/*`, `e2e`)

- **Authoritative Sources**: `docs/mcp-guidelines.md` (§1–§6), `docs/architecture.md`, `docs/security-rules.md`, `code-review` criteria.
- **Maintainability**:
  - Every `.go` file stays `<= 400` lines; functions stay `<= 100` lines with CCN `<= 15`.
  - High-arity (`>= 5` params or `>= 4` returns) or ambiguous signatures use dedicated parameter/result structs or explicit doc comments; quantity constants encode units.
  - Every Go package (`cmd/*`, `internal/*`, `e2e`) maintains paired `doc.go` (package comment only) and English `README.md` following the canonical section order.
  - Unit tests and classification rules follow table-driven patterns (`tests := []struct{ ... }`); declarative rules live in tables or embedded catalogs rather than ad-hoc `if-else` chains.
- **Functionality**:
  - Tool input (`In`) and output (`Out`) structs use strictly typed Go fields (no `any` or untyped interfaces that break strict MCP client schema validation).
  - Registered MCP tools, parameter names, and behaviors match their corresponding skills and domain references 100%.
  - Generated `docs/mcp.md` matches live CLI help output (`./bin/mcp-readme.sh`).
- **Robustness**:
  - All tool handlers register via `feature.AddSafeTool` or `feature.AddSafeToolWithMax` (panic recovery + output cap).
  - `stdout` is strictly reserved for JSON-RPC frames; all logs go to `stderr`; zero network calls and zero `os/exec` dependencies (distroless-safe).
  - File access uses `os.OpenRoot`, `guard.CheckPathAllowed`, `guard.CheckNoSecrets`, atomic writes (`store.WriteAtomicRoot` / `WriteJSONAtomicRoot`), cross-process file locks, and bounded decompression memory.
  - Directory scans and rule outputs are deterministically sorted; container E2E tests (`e2e/`) cover registered features and guard boundaries.

---

## 3. Domain: Skill Lint Binary (`cmd/agent-skills-lint`, `internal/skilllint`)

- **Authoritative Sources**: `AGENTS.md` (§7), `docs/mcp-guidelines.md` (§1–§2, §5–§6), `skill-review` automated checks A–L, `code-review` criteria.
- **Maintainability**:
  - Checks A–L remain cleanly decomposed across `checks_meta.go`, `checks_links.go`, `checks_repo.go`, `checks_protocol.go`, `parser.go`, `repo_index.go`, and `render.go` within the 400-line / CCN `<= 15` caps.
  - Check identifiers, descriptions, and severity tags (`[F]`/`[W]`) stay synchronized between Go implementation, unit tests, and `skill-review` references.
- **Functionality**:
  - Mechanical criteria marked `[F]` or `[W]` in `skill-review` are accurately enforced by `skilllint` (or explicitly documented as qualitative-only).
  - Default target discovery and opt-in flags (`--registration-doc`, `--protocol-rules`) cover both `skills/*` and `.agent/skills/*` without coupling default checks (A–K) to `agent-skills-mcp` for external repositories.
  - Both `--format=markdown` and `--format=json` outputs preserve complete finding metadata and consistent exit codes (`0` vs. `1`, including `--strict`).
- **Robustness**:
  - Resilient handling of malformed YAML frontmatter, broken or escaping relative links, symlinks, empty directories, and large or binary files without panics.
  - Deterministic ordering of discovered skills, checks, and findings across runs and platforms.
  - Safe path containment (`os.OpenRoot` or equivalent boundary checks) when resolving links and repository roots.

---

## 4. Domain: Development Guidelines & CI (`AGENTS.md`, `docs/mcp-guidelines.md`, `README.md`, `docs/*`, `.mise.toml`, `.github/workflows/*`)

- **Authoritative Sources**: `AGENTS.md`, `docs/mcp-guidelines.md`, `.mise.toml`, `.github/workflows/ci.yml`, `doc-review` criteria.
- **Maintainability**:
  - Responsibilities across root `AGENTS.md`, `docs/mcp-guidelines.md`, `README.md`, and `docs/skill-interoperability.md` remain clearly partitioned without stale duplicated tables.
  - All internal document links resolve cleanly and reflect the current directory structure and skill catalog.
- **Functionality**:
  - Every mandatory verification gate documented in `AGENTS.md` and `docs/mcp-guidelines.md` maps to an active `mise` task and CI job.
  - Tool versions (`go`, `golangci-lint`, `shellcheck`, `shfmt`, `lizard`) and workflow actions remain pinned and mutually consistent.
- **Robustness**:
  - Zero contradictions between root guidelines, `docs/mcp-guidelines.md`, skill prerequisites, and CI workflow enforcement.
  - CI workflows enforce least-privilege `permissions:`, pinned action digests (`actions.lock`), and deterministic offline-safe test steps.
