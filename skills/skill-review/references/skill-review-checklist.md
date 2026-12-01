# Skill Review Checklist

This file is the single source of truth for skill review criteria. Each item is tagged with the severity it carries when violated:

- **[F]**: violating it makes the dimension **Fail**. These are hard specification rules or rules that affect operational safety.
- **[W]**: violating it makes the dimension at worst **Warn**. These are conventions, model-alignment best practices, and maintainability rules.

Authoritative sources:
- Agent Skills Specification (`skill-creator` skill's `references/agent-skills-spec.md`).
- Authoring conventions (`skill-creator` skill's `references/skill-spec.md`).
- The repository's own agent guidelines, such as `AGENTS.md`, if present.

When a criterion requires interpretation for a specific skill, record that interpretation in the report's **Review Basis** line.

---

## Verdict Rules

**Dimension status**
- **Fail**: at least one [F] item is violated.
- **Warn**: no [F] violations, but at least one [W] item is violated.
- **Pass**: no violations.

**Overall verdict**
- 🔴 **FAIL**: any dimension is Fail.
- 🟡 **NEEDS IMPROVEMENT**: no Fail, but at least one Warn.
- 🟢 **PASS**: every dimension is Pass.

---

## 1. Scope & Granularity

- [ ] **[W] Single responsibility**: The skill covers one focused, coherent operational domain instead of bundling unrelated workflows, keeping active context lean.
- [ ] **[W] Reasonable step count**: The core workflow has 3–8 steps. A workflow that needs 10 or more detailed phases splits into focused skills or delegates execution through a sequential hand-off.
- [ ] **[W] Distinct & evaluable trigger**: The trigger in `description` defines clear activation boundaries ("should-trigger" vs. "should-not-trigger" scenarios) without overlapping sibling skills or using vague catch-all phrasing. Where two skills are close, the boundary is stated explicitly.
- [ ] **[W] Risk-proportional guardrails**: Approval gates, snippet extraction rules, and pacing thresholds scale with operational blast radius—allowing low-friction execution and parallel tool calls during read-only or reversible exploration while enforcing strict gates on state-mutating, destructive, or high-cost operations.

---

## 2. Modularity & File Split

- [ ] **[F] Size limit**: `SKILL.md` is under 500 lines, as the specification requires.
- [ ] **[W] Concise & top-loaded `SKILL.md`**: `SKILL.md` stays within roughly 80–250 lines as the orchestrator, and places the start of its core workflow (`## Step 1`) and critical routing boundaries within the **first 100 lines** so models immediately attend to primary execution logic.
- [ ] **[W] Offloaded deep content (3-level progressive disclosure)**:
  - Detailed specifications, checklists, and schemas live in `references/` and are loaded on demand (just-in-time) rather than preloaded unconditionally.
  - Executable helpers live in `scripts/`.
  - Templates and assets live in `resources/` or `assets/`.
  - Reference implementations live in `examples/`.
- [ ] **[F] Strict MCP fallback classification & offloading**: Every skill that uses an optional MCP server or companion CLI must classify its non-MCP fallback behavior into one of three patterns and strictly obey its boundary so `SKILL.md` never bloats with duplicated manual procedures:
  - **Pattern A — Multi-step manual fallback (offload to `references/`)**: When fallback requires multi-step procedures, state tracking, templates, or multi-rule decision trees, `SKILL.md` must contain **only a concise 1–2 line pointer** to a dedicated file in `references/` with zero inline step-by-step fallback blocks.
  - **Pattern B — Trivial standard-CLI fallback (concise inline allowed)**: When portable standard CLI commands (e.g., `git`, `find`) naturally substitute for the MCP tool in **≤ 3 lines per step** without duplicating complex logic, keeping the concise inline fallback in `SKILL.md` is permitted.
  - **Pattern C — Deterministic analysis / strict verification (no full manual re-implementation)**: When the MCP tool or companion CLI performs deterministic verification, AST/static analysis, cryptographic integrity checks, or OS-level enforcement that cannot be faithfully reproduced manually, `SKILL.md` must **not** maintain a parallel full manual re-implementation; require or recommend the MCP/CLI tool and limit any fallback to a minimal manual checklist (≤ 5 bullets) or a pointer to `references/`.
  - **Fail conditions (`[F]`)**: Inline multi-step manual fallbacks duplicated across `SKILL.md` steps, full manual re-implementations of deterministic MCP checks, or complete omission of fallback handling when an optional MCP tool is referenced.
- [ ] **[W] Shallow references**: Auxiliary files in `references/`, `scripts/`, `examples/`, and `resources/` sit one level deep and are linked directly from `SKILL.md`, avoiding multi-hop reference chains that fragment attention and inflate tool turns.
- [ ] **[F] Valid relative links & self-contained files**: Internal links use relative paths that resolve to existing files within the same skill directory, with zero broken links, zero absolute or machine-specific paths, and zero cross-skill file/reference links (`../<sibling>/references/...`, `../<sibling>/scripts/...`, etc.).
- [ ] **[F] No committed real names, paths, or configs (Sanitization & Placeholders)**: Never commit real user/machine/organization names, host-specific machine paths (e.g. user home directories, machine-specific root paths), internal network hostnames/IPs, or actual environment configurations/credentials—even as illustrative examples, code snippets, or test fixtures. Always use generic placeholders (`<placeholder>`, `/path/to/...`), standard dummy domains (`example.com`), and synthetic mock data.
- [ ] **[F] Offline & self-contained**: Skills rely on local files in `references/` rather than runtime network fetches for instructions, guidelines, or schemas.
- [ ] **[W] Version-anchored snapshots & no autonomous external URL access**: Local snapshots of external specifications, SDKs, or standards record a target version or verification note so staleness is detectable. Any external hyperlinks are strictly human-only citations accompanied by an explicit note forbidding autonomous agent access.
- [ ] **[W] Executable scripts**: Every file in `scripts/` has execute permission (`chmod +x`).

---

## 3. Maintainability & Conventions

**Frontmatter, hard rules from the specification**
- [ ] **[F] `name`**: 1–64 characters. Only lowercase letters, digits, and single hyphens (`^[a-z0-9]+(-[a-z0-9]+)*$`). Matches the parent directory name.
- [ ] **[F] `description`**: Non-empty and at most 1024 characters.

**Frontmatter, conventions (Layer 1 token economy)**
- [ ] **[W] `name` length**: 3–30 characters is recommended, following the skill-creator convention.
- [ ] **[W] `description` format & length**: Starts with a trigger clause (`Use this skill when …` or `Use this skill to …`), followed by third-person effect verbs (`Analyzes …`, `Produces …`). States both **when to use** the skill and **what it does** within **100–350 characters** to keep Layer 1 startup metadata concise across the skill catalog.

**Body structure & instruction design**
- [ ] **[W] Section order**:
  1. Frontmatter
  2. Title and summary (`# <Skill Title>`)
  3. Prerequisites (only if applicable)
  4. `## Step N: …` sections
  5. `## Guidelines` (final top-level section)
- [ ] **[W] Boundary & contract over manual CoT (`Verify:` checkpoints)**: Every `## Step N` section ends with an observable, testable `Verify:` contract rather than scripting manual chain-of-thought prompts ("think step by step") that interfere with native reasoning models.
- [ ] **[W] Positive guidance with rationale ("Why")**: Instructions and `## Guidelines` pair directives with brief rationale ("why" the rule matters) and prefer affirmative guidance so models generalize accurately across edge cases, rather than listing unexplained negative prohibitions.
- [ ] **[W] Output presentation compliance**: Instructions, report templates, and procedural steps communicate file paths, line ranges, and web URLs by co-presenting accessible Markdown links and unadorned raw strings in parentheses without inline backticks on raw targets, following [output-presentation](../../output-presentation/SKILL.md) (../../output-presentation/SKILL.md).
- [ ] **[W] Command snippet modularity**: Inline shell examples stay concise (under 4 chained operators, under 120 characters, and under 3 lines) and delegate multi-line or complex logic to `scripts/`, following [command-snippet](../../command-snippet/SKILL.md) (../../command-snippet/SKILL.md).
- [ ] **[W] Platform and project agnostic**: The skill uses portable terminology and standard tools, presenting vendor-specific CLIs, model parameters, or tech stacks only as non-exclusive examples with generic fallbacks.

---

## 4. Loose Coupling

- [ ] **[F] No hard subroutine invocation**: The skill operates independently without requiring another skill to run as a mandatory nested step.
- [ ] **[W] Sequential hand-off & context isolation**: The skill communicates through clear outputs or externalized artifacts (supporting context compaction) and recommends a next skill for the user to approve, avoiding cascading multi-skill preloads in a single turn.
- [ ] **[F] Read-only versus mutation separation**: An audit or review skill remains strictly read-only and never edits, creates, or deletes files in the target workspace. A mutation skill obtains explicit user approval before modifying files whenever its workflow defines an approval gate.
- [ ] **[W] Actionable recommendations**: When the skill identifies improvements or fixes, it names the existing mutation skill that applies, such as `refactor`, `step-gate`, or `doc-refactor` (for documentation and comment refinements).

---

## 5. DRY & Interoperability

- [ ] **[W] Minimal repetition**: The skill links to its own `references/` rather than restating long checklists, specifications, or generic coding knowledge the model already possesses.
- [ ] **[F] Self-contained references (no cross-skill reference links)**: The skill never links to another skill's `references/`, `scripts/`, `examples/`, or `resources/` via relative paths (`../<sibling>/references/...`). Overlapping criteria are summarized concisely or maintained in the skill's own `references/` so each skill remains independently distributable; sibling hand-offs reference the sibling skill by name.
- [ ] **[W] Consistent terminology**: Terms, step names, and status labels match their usage in sibling skills that cover the same concepts.
- [ ] **[W] Repository registration**: The skill is listed across repository-level docs—such as the `README.md` skill tables, the architecture diagram in `AGENTS.md`, and the `skill-router` routing matrix (`intent-matrix.md`) where present—and hand-off relationships match across all listings.

---

## 6. Self-Consistency

This dimension checks that the target skill is internally coherent across all of its files.

- [ ] **[W] Description matches body**: Every trigger and effect claimed in `description` and in the summary is implemented by the steps, and no major step goes unmentioned there.
- [ ] **[F] Principles honored**: The steps honor the skill's own `## Guidelines` and declared constraints (for example, a read-only skill contains zero file-mutating steps).
- [ ] **[W] Coherent flow & API/version consistency**: Inputs, outputs, terms, CLI flags, SDK imports, and version assumptions carry over consistently across `SKILL.md`, `references/`, `examples/`, and `scripts/` without internal contradictions or version mismatches.
- [ ] **[W] References match usage & zero orphan files**: Every referenced file exists and contains what `SKILL.md` says it contains, and every file in the skill directory (`references/`, `scripts/`, `examples/`, `resources/`) is directly referenced from `SKILL.md`.
