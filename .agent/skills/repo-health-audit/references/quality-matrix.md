# Four-Domain × Four-Pillar Quality Matrix

Repository-specific evaluation criteria for `repo-health-audit`. For generic single-artifact rules, apply the named sibling review skill's criteria (`skill-review`, `code-review`, `doc-review`) rather than duplicating them here.

---

## 1. Domain: Agent Skills (`skills/*`, `.agent/skills/*`)

- **Authoritative Sources**: `AGENTS.md`, `skill-review` criteria (6 dimensions + checks A–L).
- **Maintainability**:
  - `SKILL.md` stays concise (80–250 lines recommended, `< 500` hard cap) with `## Step 1` starting at or before line 100.
  - Deep rubrics and templates live 1-hop away in `references/` with zero orphan files and zero cross-skill relative links.
  - Terminology, step structure, and hand-off targets stay DRY and consistent across sibling skills.
- **Functionality**:
  - Frontmatter `description` (100–350 chars) defines crisp activation boundaries that avoid overlap with sibling skills.
  - Every `## Step N` ends with an observable, verifiable `Verify:` checkpoint.
  - Distributable skills (`skills/*`) remain platform- and project-agnostic; repository-local skills live under `.agent/skills/*` and are registered across repository indexes.
- **Robustness**:
  - MCP dependency classification matches `AGENTS.md` and `docs/mcp-guidelines.md` §4: Required MCP skills fail fast with zero parallel manual fallbacks; Optional wrappers keep concise (`<= 3` lines) standard-CLI fallbacks.
  - Read-only skills contain zero file-mutating steps; mutation skills enforce explicit approval gates proportional to operational risk.
  - Zero committed real names, host-specific paths, internal hostnames, or secrets; zero autonomous external URL fetching.
- **Efficiency (Token Economy & On-Demand Loading)**:
  - Layer 1 `description` stays within 100–350 Unicode chars; Layer 2 `SKILL.md` stays concise in both lines AND bytes/chars.
  - Reference links explicitly state the step/condition for on-demand loading rather than encouraging eager pre-loading.
  - Repeated cross-skill gate lines and catalog boilerplate stay compact and DRY.

---

## 2. Domain: MCP Server (`cmd/agent-skills-mcp`, `internal/*`, `e2e`)

- **Authoritative Sources**: `docs/mcp-guidelines.md` (§1–§6), `docs/architecture.md`, `docs/security-rules.md`, `code-review` criteria.
- **Maintainability**:
  - Every `.go` file stays `<= 400` lines; functions stay `<= 100` lines with CCN `<= 15`.
  - High-arity (`>= 5` params or `>= 4` returns) or ambiguous signatures use dedicated parameter/result structs or explicit doc comments; quantity constants encode units.
  - Every Go package (`cmd/*`, `internal/*`, `e2e`) maintains paired `doc.go` (package comment only) and English `README.md` following the canonical section order.
  - Unit tests and classification rules follow table-driven patterns (`tests := []struct{ ... }`); declarative rules live in tables or embedded catalogs rather than ad-hoc `if-else` chains.
- **Functionality**:
  - Tool input (`In`) structs use strictly typed Go fields (no `any` or untyped interfaces that break strict MCP client schema validation); output (`Out`) structs retain concrete Go types at compile time while intentionally omitting wire `outputSchema` via `feature.AddSafeToolWithMax` (Invariant I10).
  - Registered MCP tools, parameter names, and behaviors match their corresponding skills and domain references 100%.
  - Generated `docs/mcp.md` matches live CLI help output (`./bin/mcp-readme.sh`).
- **Robustness**:
  - All tool handlers register via `feature.AddSafeTool` or `feature.AddSafeToolWithMax` (panic recovery + output cap).
  - `stdout` is strictly reserved for JSON-RPC frames; all logs go to `stderr`; zero network calls and zero `os/exec` dependencies (distroless-safe).
  - File access uses `os.OpenRoot`, `guard.CheckPathAllowed`, `guard.CheckNoSecrets`, atomic writes (`store.WriteAtomicRoot` / `WriteJSONAtomicRoot`), cross-process file locks, and bounded decompression memory.
  - Directory scans and rule outputs are deterministically sorted; container E2E tests (`e2e/`) cover registered features and guard boundaries.
- **Efficiency (Wire Schema & Runtime Payloads)**:
  - `tools/list` wire payload stays lean (avoid bloated `outputSchema` / repeated nested prose).
  - List/get/resume tools default to compact representations with opt-in flags for full history, raw bodies, or verbose descriptions.

---

## 3. Domain: Skill Lint Binary (`cmd/agent-skills-lint`, `internal/skilllint`)

- **Authoritative Sources**: `AGENTS.md`, `docs/mcp-guidelines.md` (§1–§2, §5–§6), `skill-review` automated checks A–L, `code-review` criteria.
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
- **Efficiency (Generated Output Compactness)**:
  - Generated docs (`docs/reference-graph/*.md`) stay compact and readable without duplicated sibling-tool rows or runaway single-line tables.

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
- **Efficiency (Always-Loaded Budget & CI Build Reuse)**:
  - `AGENTS.md` enforces both line (`<= 120`) and byte budgets since it loads every session.
  - Verification scripts and CI jobs reuse built binaries (`--no-build`) rather than recompiling redundantly.
