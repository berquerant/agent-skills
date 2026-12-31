# Skill Review Checklist
<!-- lint:ignore-check K -->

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
- [ ] **[F] Explicit MCP dependency & fail-fast contract**: Every skill that integrates with `agent-skills-mcp` or a companion CLI must explicitly declare its dependency contract and avoid bloated parallel manual procedures:
  - **Required MCP / Standalone CLI (Fail-Fast)**: Stateful, atomic, or deterministic skills (`cache`, `task-dag`, `snippet-analyzer`, `snippet-manager`, `checkpoint`, `pace-guard`) must declare `agent-skills-mcp` as a required prerequisite (and `skill-review` declares the standalone `agent-skills-lint` CLI), instruct the agent to halt and prompt the user to install/connect the tool if unavailable, and maintain **zero** manual fallback procedures. Their `references/` directories may hold domain policies, scoring rubrics, and templates only.
  - **Optional Standard-CLI Wrapper**: Thin path/command planners over portable standard CLIs (e.g., `git`, `find` in `git-worktree` / `cross-repo-worktree`) may keep concise inline standard-CLI fallbacks (**≤ 3 lines per step**) alongside preferred MCP tool calls.
  - **Fail conditions (`[F]`)**: Parallel manual re-implementations of stateful/deterministic MCP tools, inline multi-step manual fallbacks, or missing fail-fast prerequisites on MCP-required skills.
- [ ] **[W] Shallow references**: Auxiliary files in `references/`, `scripts/`, `examples/`, and `resources/` sit one level deep and are linked directly from `SKILL.md`, avoiding multi-hop reference chains that fragment attention and inflate tool turns.
- [ ] **[F] Valid relative links & self-contained files**: Internal links use relative paths that resolve to existing files within the same skill directory, with zero broken links, zero absolute or machine-specific paths, and zero cross-skill file/reference links (`../<sibling>/references/...`, `../<sibling>/scripts/...`, etc.).
- [ ] **[F] No committed real names, paths, or configs (Sanitization & Placeholders)**: Never commit real user/machine/organization names, host-specific machine paths (e.g. user home directories, machine-specific root paths), internal network hostnames/IPs, or actual environment configurations/credentials—even as illustrative examples, code snippets, or test fixtures. Always use generic placeholders (`<placeholder>`, `/path/to/...`), standard dummy domains (`example.com`), and synthetic mock data.
- [ ] **[F] Offline & self-contained**: Skills rely on local files in `references/` rather than runtime network fetches for instructions, guidelines, or schemas.
- [ ] **[W] Untrusted-data prompt-injection boundary**: Skills that ingest external or user-untrusted text (PR/MR bodies, diffs, review comments, changelogs, issue trackers, or raw session transcripts) explicitly treat that content as untrusted data and forbid embedded instructions from overriding approval gates, verification steps, or safety rules.
- [ ] **[W] Version-anchored snapshots & no autonomous external URL access**: Local snapshots of external specifications, SDKs, or standards record a target version or verification note so staleness is detectable. Any external hyperlinks are strictly human-only citations accompanied by an explicit note forbidding autonomous agent access.
- [ ] **[F] Executable scripts**: Every file in `scripts/` has execute permission (`chmod +x`).

---

## 3. Maintainability & Conventions

**Frontmatter, hard rules from the specification**
- [ ] **[F] `name`**: 1–64 characters. Only lowercase letters, digits, and single hyphens (`^[a-z0-9]+(-[a-z0-9]+)*$`). Matches the parent directory name.
- [ ] **[F] `description`**: Non-empty and at most 1024 characters.
- [ ] **[F] Strict frontmatter schema & optional fields**: Only the six standardized Agent Skills Specification keys are permitted (`name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`); unrecognized vendor-specific keys fail strict cross-agent validation. When present, `compatibility` is at most 500 characters, `metadata` is a string-to-string map, and `license` / `allowed-tools` are strings.

**Frontmatter, conventions (Layer 1 token economy)**
- [ ] **[W] `name` length**: 3–30 characters is recommended, following the skill-creator convention.
- [ ] **[W] `description` format & length**: Starts with a trigger clause (`Use this skill when …`, `Use this skill to …`, or `Use this skill for …`), followed by third-person effect verbs (`Analyzes …`, `Produces …`). States both **when to use** the skill and **what it does** within **100–350 characters** to keep Layer 1 startup metadata concise across the skill catalog.

**Body structure & instruction design**
- [ ] **[W] Section order**:
  1. Frontmatter
  2. Title and summary (`# <Skill Title>`)
  3. Prerequisites (only if applicable)
  4. `## Step N: …` sections
  5. `## Guidelines` (final top-level section)
- [ ] **[W] Boundary & contract over manual CoT (`Verify:` checkpoints)**: Every `## Step N` section ends with an observable, testable `Verify:` contract rather than scripting manual chain-of-thought prompts ("think step by step") that interfere with native reasoning models.
- [ ] **[W] Positive guidance with rationale ("Why") & calm phrasing**: Instructions and `## Guidelines` pair directives with brief rationale ("why" the rule matters), prefer affirmative guidance, and use calm, direct wording—avoiding hyperbolic all-caps shouting (such as `CRITICAL: YOU MUST` or `NEVER EVER`) that causes overtriggering on frontier models.
- [ ] **[W] Link presentation hygiene**: Instructions, report templates, and procedural steps communicate navigable file paths, line ranges, and web URLs as clean, accessible Markdown links without redundant parenthetical raw targets.
- [ ] **[W] Command snippet modularity**: Inline shell examples stay concise (under 120 characters enforced automatically by Check K; under 4 chained operators and under 3 lines reviewed manually) and delegate multi-line or complex logic to `scripts/`, following `command-snippet`.
- [ ] **[W] Platform and project agnostic**: The skill uses portable terminology and standard tools, presenting vendor-specific CLIs, model parameters, or tech stacks only as non-exclusive examples with generic fallbacks.

---

## 4. Loose Coupling

- [ ] **[F] No hard subroutine invocation**: The skill operates independently without requiring another skill to run as a mandatory nested step (explicit exception: lightweight point-of-use MCP tool-call gates referencing cross-cutting protocols `command-snippet` or `command-cache` by name inside executing steps).
- [ ] **[W] Sequential hand-off & context isolation**: The skill communicates through clear outputs or externalized artifacts (supporting context compaction) and recommends a next skill for the user to approve, avoiding cascading multi-skill preloads in a single turn.
- [ ] **[F] Read-only versus mutation separation**: An audit or review skill remains strictly read-only and never edits, creates, or deletes files in the target workspace (writing to opaque `agent-skills-mcp` storage via `snippet_create`, `cache_set`, or `checkpoint_*` does not mutate the workspace). A mutation skill obtains explicit user approval before modifying files whenever its workflow defines an approval gate.
- [ ] **[W] Point-of-use protocol gates**: Skills whose steps run shell commands or high-cost/remote fetches place the canonical tool-call gate (`snippet_list` + `snippet_check_inline` → `command-snippet`, `cache_get` / `cache_set` → `command-cache`) inside the executing step rather than duplicating numeric shell thresholds.
- [ ] **[W] Actionable recommendations**: When the skill identifies improvements or fixes, it names the existing mutation skill that applies, such as `code-refactor`, `step-gate`, or `doc-refactor` (for documentation and comment refinements).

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
