# Cross-Artifact Consistency Invariants (I1–I11)

These eleven repository-specific invariants form the core of `repo-health-audit`. Evaluate every applicable invariant against actual repository files and record a verdict (`PASS`, `FAIL`, `WARN`, or `N/A`) with `file:line` evidence.

---

## Invariant Catalog

| ID | Invariant | Artifacts to Cross-Check | Default Severity on Drift | Mechanizable |
|---|---|---|---|---|
| **I1** | **Tool–Skill–Reference Mapping**: Every registered MCP tool, its primary skill, and its domain reference match in name, parameters, and contract. | `docs/mcp-guidelines.md` (§4 table) ↔ `internal/server/` & `internal/*` tool registrations ↔ `skills/*/SKILL.md` & `skills/*/references/*` | `[F]` (missing/renamed tool or param mismatch) / `[W]` (minor wording drift) | `yes` (tool name set diff) |
| **I2** | **MCP Dependency Classification**: Required (fail-fast), Standalone CLI, and Optional wrapper skill lists agree across all policy docs and prerequisites. | `AGENTS.md` ↔ `docs/mcp-guidelines.md` (§4) ↔ `skills/agent-skills-setup/SKILL.md` (Prerequisites) ↔ each integrated skill's `SKILL.md` | `[F]` (fail-fast contract mismatch or undocumented fallback) | `yes` (frontmatter/prereq check) |
| **I3** | **Lint Spec ↔ Implementation Sync**: Checks A–L definitions, severities (`[F]`/`[W]`), and flags (including opt-in `--protocol-rules`) match between `skill-review` docs and `skilllint` Go code/tests. | `skills/skill-review/references/automated-checks.md`, `skill-review-checklist.md`, `report-template.md` ↔ `internal/skilllint/*.go`, `.agent/protocol-rules.json`, & `cmd/agent-skills-lint/main.go` | `[F]` (documented check missing or inverted severity) / `[W]` (doc lag) | `partial` (check ID & flag parity) |
| **I4** | **Verification Gate Parity**: Every documented verification gate in guidelines is wired into `.mise.toml` (`check` task) and `.github/workflows/ci.yml`. | `docs/mcp-guidelines.md` (§5 Verification Gate) ↔ `.mise.toml` (`[tasks.check]` and subtasks) ↔ `.github/workflows/ci.yml` | `[W]` (gate missing from `check` or CI) / `[F]` (broken or unrunnable gate) | `yes` (task/CI cross-check) |
| **I5** | **Pinned Version Alignment**: Go toolchain and key tool versions match across module files, mise config, guidelines, and container definitions. | `go.mod` ↔ `.mise.toml` ↔ `AGENTS.md` ↔ `docs/mcp-guidelines.md` (§1) ↔ `Dockerfile` | `[W]` (doc version lag) / `[F]` (build/Go version conflict) | `yes` (version parity script) |
| **I6** | **Skill Index Registration**: Every skill under `skills/*` and `.agent/skills/*` is listed accurately across all repository indexes and diagrams. | `skills/*` + `.agent/skills/*` ↔ `README.md` (tables + tree) ↔ `AGENTS.md` (category table) ↔ `docs/skill-interoperability.md` ↔ `skills/skill-router/references/intent-matrix.md` | `[W]` (missing index entry or stale hand-off) | `yes` (already partial in Check H; expandable to `docs/` & tree) |
| **I7** | **MCP Package Documentation Map**: Every Go package (`cmd/*`, `internal/*`, `e2e`) has paired `doc.go` + `README.md` and is linked in the architecture package table. | `cmd/*` + `internal/*` + `e2e` ↔ `docs/architecture.md` (package table) ↔ `bin/check-mcp-package-docs.sh` | `[W]` (missing link in `architecture.md`) / `[F]` (missing `doc.go` or `README.md`) | `yes` (expand `check-mcp-package-docs.sh`) |
| **I8** | **Security & Hazard Rule Spec ↔ Implementation**: Documented path blocks, secret patterns, containment rules, and static-analysis hazard catalogs align with embedded JSON catalogs and tests. | `docs/security-rules.md`, `docs/mcp-guidelines.md` (§2) ↔ `internal/guard/*` (`rules.json`), `internal/snippet/*` (`hazard_rules.json`), & `e2e/guard_test.go` | `[F]` (documented guard rule unenforced in code) / `[W]` (new rule undocumented or hardcoded) | `partial` (rule ID parity) |
| **I9** | **Token & Progressive-Disclosure Budgets**: Always-loaded docs, `SKILL.md` files, and generated Markdown enforce both line and byte/char budgets, with on-demand reference loading cues. | `AGENTS.md`, `bin/check-guidelines.sh`, `internal/skilllint/checks_meta.go`, `docs/reference-graph/*` | `[W]` (budget pressure or eager-load phrasing) / `[F]` (hard cap exceeded) | `yes` |
| **I10** | **MCP Schema & Runtime Output Compactness**: Serialized `tools/list` size stays within budget and list/get/resume tools default to compact payloads without duplicated history or static prose. | `internal/feature/safetool.go`, `internal/server/schema_test.go`, `internal/snippetmgr/`, `internal/checkpoint/`, `internal/pace/` | `[W]` (payload bloat) / `[F]` (wire budget exceeded) | `yes` (`tools/list` byte test) |
| **I11** | **Non-Mutating Verification Gates & Dynamic Parity**: Every `*diff*` / `check*` task leaves tracked files untouched and I4 task lists derive dynamically from `.mise.toml`. | `.mise.toml`, `bin/check-guidelines.sh`, `cmd/gen-docs` (`--check`), `bin/mcp-readme.sh` | `[F]` (check/diff mutates tracked files) / `[W]` (hardcoded task list) | `yes` |

---

## Mechanization Eligibility Rules

Tag every finding in the audit report with `mechanizable: yes` or `mechanizable: no`:

- **`mechanizable: yes`**: The condition can be verified deterministically from repository files without subjective judgment (e.g., set equality of tool names, Go version string parity, missing index rows, missing package links in `architecture.md`, unguarded tool registration). Route these candidates to `skill-modernize` so they can be promoted into `agent-skills-lint` or `bin/` checks.
- **`mechanizable: no`**: The condition requires semantic, architectural, or prose judgment (e.g., trigger overlap nuance, test boundary adequacy, clarity of architectural rationale). Route directly to the appropriate remediation skill (`review-remediation`, `refactor`, `doc-refactor`, or `step-gate`).
