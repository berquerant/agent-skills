# AGENTS.md

Operational guidelines and conventions for AI agents operating within this repository.

## Repository Purpose

This repository hosts agent skills following the [Agent Skills Specification](skills/skill-creator/references/agent-skills-spec.md).
For repository overview, skill catalog, installation, and `mise` development commands, see [README.md](README.md).

## Development & Maintenance Rules

### 1. Skill Directory Conventions
- Every distributable skill lives under `skills/<skill-name>/`; repository-specific maintenance skills live under `.agent/skills/<skill-name>/`.
- Must contain a valid `SKILL.md` with required frontmatter (`name`, `description`).
- Keep `SKILL.md` concise. Move extensive technical references or specifications to `references/` within the skill directory.
- `name` must be lowercase, alphanumeric with hyphens (e.g. `explore-plan-execute`).
- `description` must be written in the third person and clearly state **when to use** and **what it does**.

### 2. Standard SKILL.md Structure
All skills should adhere to the following section ordering:
1. **Frontmatter** (`name`, `description`)
2. **Title & Summary** (`# <Skill Title>`)
3. **Prerequisites** (if applicable)
4. **Step-by-Step Instructions** (`## Step 1: ...` with explicit `Verify:` checkpoints)
5. **Guidelines** (`## Guidelines` summarizing non-negotiable operational principles)

### 3. Universal & Platform-Agnostic Design Principles
Skills in this repository must be portable across different AI agent platforms (e.g., Antigravity, Claude Code, Cursor, Codex) and project structures.
- **Platform Agnostic**: Avoid hardcoding platform-specific tool names, built-in features, or proprietary commands unless providing them as non-exclusive examples.
- **Project Structure Agnostic**: Do not assume fixed directory layouts, toolchains, package managers, or tech stacks (e.g., provide language-neutral workflows or multi-language examples like Go, Rust, Python, Node).
- **Environment & Tool Adaptability**: Prefer standard shell commands (`git`, `grep`, `find`) and generic terminology (e.g., "run tests with the project's toolchain") over vendor-locked tooling.
- **Relative Path References (Self-Contained Skills)**: Keep all internal file and reference links strictly relative within each skill's own directory (e.g., `[references/spec.md](references/spec.md)`). Never link across skill boundaries to another skill's `references/`, `scripts/`, `examples/`, or `resources/` directories (`../<sibling>/references/...`).
- **Sanitization & Placeholder Hygiene**: Never commit real user or machine names, host-specific absolute paths (e.g. user home directories), internal server addresses, or actual configurations/credentials—even as illustrative examples, code snippets, or test fixtures. Always use generic placeholders (`<placeholder>`, `/path/to/...`), RFC-standard dummy domains (`example.com`), and synthetic test data.

### 4. File Modification & Git Protocol
- When adding or editing skills, write changes directly to `skills/<name>/`.
- Verify that markdown files are cleanly formatted and links use relative paths where appropriate.

### 5. Cost-Aware Investigation & Resource Efficiency
When conducting investigations or gathering information using high-cost methods (e.g. APIs, remote queries, heavy execution tools):
- **Minimize Total Cost**: Strive to minimize overall cost across execution time, local/client resource usage, and server-side resource consumption.
- **Cache via `agent-skills-mcp`**: Fetch potentially needed raw upstream contents or query results up front (before local pipes such as `grep`/`jq`/`tail`) and cache idempotent, stable outputs via `agent-skills-mcp` (`cache_get`, `cache_search`, `cache_set`, `cache_exist`, `cache_delete`, `cache_purge`, `cache_version`). Treat the MCP cache directory as opaque—never inspect or modify it directly.
- **Idempotency & TTL Policy**: Do NOT cache time-varying/polling operations, transient failures awaiting retry, or state-mutating actions. Default TTL is **5 minutes (300s)**, adjustable up to **60 minutes (3600s)** for immutable logs/releases or shortened to **1–2 minutes** for mutable lists. Refer to [command-cache-protocol.md](skills/command-cache/references/command-cache-protocol.md) (and the `command-cache` skill) for cacheability and invalidation guidelines.

### 6. Offline & Self-Contained References (No Autonomous External Access)
Skills and agent operations in this repository are strictly self-contained and offline-capable:
- **No Autonomous URL Fetching**: AI agents MUST NOT autonomously fetch, crawl, or query external HTTP/HTTPS URLs to retrieve guidelines, schemas, or instructions.
- **Local References as Single Source of Truth**: All specifications, checklists, and conventions originally derived from external sources are maintained locally under `skills/<skill>/references/`. Agents must strictly rely on these local files.
- **Human-Only Citation Links**: Any external URLs retained in references are strictly for human reference and citation purposes only.

### 7. Companion Go MCP Server (`cmd/`, `internal/`, `e2e/`)
- The companion single-binary MCP server (`agent-skills-mcp`) resides in the root Go module (`github.com/berquerant/agent-skills`, Go `1.27.5`). Running `agent-skills-mcp` as its rootless distroless container image is recommended (standalone binary also supported); `agent-skills-lint` supports either container or standalone binary equally. See [`docs/architecture.md`](docs/architecture.md) for architectural design and component diagrams.
- **MCP Dependency Classification**: Skills that integrate with `agent-skills-mcp` follow one of three explicit contracts enforced by [`skill-review`](skills/skill-review/references/skill-review-checklist.md):
  - **Required MCP (Fail-Fast)**: Stateful, atomic, or deterministic skills (`command-snippet`, `command-cache`, `cli-command-splitter`, `snippet-review`, `checkpoint-log`, `task-dependency-pipeline`, `edit-paced-execution`) **require** `agent-skills-mcp`. They do not maintain parallel manual fallback procedures; if the required MCP toolset is unavailable, the agent must halt and instruct the user to install or connect `agent-skills-mcp`. Their `references/` directories hold domain rubrics, policies, and templates rather than manual re-implementations.
  - **Standalone CLI (`agent-skills-lint`)**: `skill-review` executes the standalone `agent-skills-lint` binary (`cmd/agent-skills-lint`) for static Agent Skills Specification checks (A through L), keeping `agent-skills-mcp` free of workspace filesystem dependencies for distroless container execution. `agent-skills-lint` is designed to lint skills **outside this repository as well**; never couple its default checks to `agent-skills-mcp` or repository-specific skill/tool names. Keep repository-specific rules opt-in via external declarative files or CLI flags (e.g., `--registration-doc`, `--protocol-rules=.agent/protocol-rules.json`).
  - **Optional Standard-CLI Wrapper**: Thin path/command planners over portable standard CLIs (`git-worktree`, `cross-repo-worktree`) prefer `agent-skills-mcp` (`worktree_*`) when available and may retain concise inline standard-CLI commands (≤ 3 lines per step).
- **Domain & Adapter Separation**: Keep feature logic under `internal/<feature>` decoupled from MCP transport concerns, manage flags and environment variables via `github.com/berquerant/structconfig`, and run MCP doc-generation, test, and lint tasks via `mise` (see [README.md](README.md#development)).
- **Go Code Quality, Documentation & Testing Standards**: Keep `.go` files concise, use table-driven tests by default ([`docs/mcp-guidelines.md`](docs/mcp-guidelines.md#2-table-driven-design--catalog-separation)), document constant meanings/rationales, avoid unjustified hardcoding (or comment why it is intentional), comment non-obvious identifiers (beyond tiny scope) and non-obvious logic, refactor high-arity or ambiguous signatures with `struct` types or doc comments, and follow all complexity and unit-naming rules in [`docs/mcp-guidelines.md`](docs/mcp-guidelines.md#5-code-quality--complexity-constraints).
- **Package Documentation (`doc.go` & `README.md`)**: Every Go package (`cmd/*`, `internal/*`, and `e2e`) must contain a `doc.go` file holding only the package doc comment (`// Package <name> ...` and `package <name>`) and an English `README.md` with deeper architectural, API/tool, and operational details, enforced via `mise run mcp:package-docs` (see [`docs/mcp-guidelines.md`](docs/mcp-guidelines.md#6-package-documentation-convention)).

### 8. Approvable Snippet Catalog Operation via `agent-retrospective`
The production-ready reference snippets under [`skills/command-snippet/references/examples/`](skills/command-snippet/references/examples/) (and recurring approvable patterns in `approvable-patterns.md`) must be operated, evolved, and maintained through [`agent-retrospective`](skills/agent-retrospective/SKILL.md):
- **Log-Driven Evolution**: Do not invent speculative or unvetted snippet templates ad hoc. Extract candidate templates by analyzing repetitive scratch files, command patterns, and approval friction across multi-day interaction logs using `agent-retrospective` (Mode 1: Friction & Repetition Mining).
- **Sanitization & Anonymization Invariant**: Snippet examples added to the catalog must never retain real repository names, internal paths, active PR numbers, or commit SHAs observed in source logs. All examples must be thoroughly generalized with abstract placeholders (`a1b2c3d`, `42`, `feature/sample-update`).
- **Audit & Review Gate**: Any new catalog addition or refinement must pass `snippet-review` (evaluating SLOC, nesting depth, and parameter guards) and `doc-review` before being incorporated into the repository.

## Skill Interoperability & Architecture

Skills in this repository follow a **loosely coupled, sequential hand-off architecture**. Skills operate independently and do not hard-depend on or invoke each other as mandatory subroutines. Instead, they produce clear outputs and recommend the next appropriate skill upon user approval.

For domain-specific flowcharts, category diagrams, and interaction patterns, see [docs/skill-interoperability.md](docs/skill-interoperability.md):

| Category | Skills | Workflow Details & Diagrams |
|---|---|---|
| **Dispatch & Routing** | `skill-router` | [High-Level Category Architecture](docs/skill-interoperability.md#1-high-level-category-architecture) |
| **Planning & Isolation** | `explore-plan-execute`, `scrutinize-plan-execute`, `task-dependency-pipeline`, `git-worktree`, `cross-repo-worktree` | [Planning & Step-Gated Execution Workflow](docs/skill-interoperability.md#2-planning--step-gated-execution-workflow) |
| **Execution & Pacing** | `agent-skills-setup`, `step-gate`, `edit-paced-execution`, `checkpoint-log`, `command-snippet`, `command-cache`, `cli-command-splitter`, `user-notification` | [Planning & Step-Gated Execution Workflow](docs/skill-interoperability.md#2-planning--step-gated-execution-workflow) |
| **Audit & Inquiry (Read-Only)** | `doctor`, `evidentiary-inquiry`, `oss-evaluation`, `code-review`, `doc-review`, `sandbox-review`, `project-audit`, `project-status`, `snippet-review` | [Audit, Diagnostics & Remediation Workflow](docs/skill-interoperability.md#3-audit-diagnostics--remediation-workflow) |
| **Remediation & PR Lifecycle** | `refactor`, `doc-refactor`, `structured-writing`, `diff-continue`, `review-remediation`, `resolve-dependency-prs`, `resolve-recent-dependency-prs`, `multi-repo-change`, `change-message`, `review-discussion` | [Multi-Repository & Dependency PR Triage Workflow](docs/skill-interoperability.md#4-multi-repository--dependency-pr-triage-workflow) |
| **Meta & Lifecycle** | `skill-creator`, `skill-review`, `skill-modernize`, `repo-health-audit`, `mcp-creator`, `agent-retrospective` | [Skill Meta & Modernization Lifecycle](docs/skill-interoperability.md#5-skill-meta--modernization-lifecycle) |

### Interoperability Principles
- **Intent-Driven Dispatch & Pipeline Routing**: For ambiguous, broad, or multi-skill goals, `skill-router` acts as a read-only entrypoint dispatcher to analyze context, map user intent, and present an explicit sequential pipeline for user sign-off before executing any skill.
- **Read-Only vs. Mutation Separation**: Audit and investigation skills (`project-audit`, `project-status`, `code-review`, `doc-review`, `sandbox-review`, `skill-review`, `repo-health-audit`, `evidentiary-inquiry`, `oss-evaluation`, `doctor`, `snippet-review`, `skill-router`, `agent-retrospective`) are strictly read-only and never mutate files. When changes are required, they suggest mutation skills (`review-remediation`, `refactor`, `doc-refactor`, `step-gate`, `diff-continue`).
- **Sequential Hand-off (User-in-the-Loop)**: Rather than calling other skills directly in a deep nested chain, skills present findings and recommend the next skill for the user to approve.
- **Self-Contained References (No Cross-Skill File Links)**: Skills must never link to another skill's `references/`, `scripts/`, `examples/`, `resources/`, or internal files via relative paths (`../<sibling>/references/...`), because each skill must remain independently distributable and self-contained. When criteria overlap across skills, summarize the essential rules locally (or maintain a local `references/` file) and refer to sibling skills by name for sequential hand-off.
- **Gate Ownership**: When a skill's guidance or artifact is used inside another workflow, the calling workflow owns the approval gates; avoid introducing duplicate or redundant approval checkpoints.
- **Cross-Cutting Protocol Gates (Point-of-Use Exception)**: Lightweight MCP tool-call gates referencing `command-snippet` or `command-cache` by name inside action steps are an explicit exception to the prohibition on mandatory nested subroutine calls. Keep numeric shell thresholds exclusively in `command-snippet` (and `snippet_check_inline`)—never duplicate them into sibling skills. Writing to opaque `agent-skills-mcp` storage (`snippet_create`, `cache_set`) does not mutate the workspace and is compatible with strictly read-only audit/investigation skills. Use these canonical step-level gate lines:
  - **Shell gate**: Before running shell commands in this step, call `snippet_list` (reuse matching helpers) and `snippet_check_inline` on the intended command; when it returns `should_extract: true` or approval friction applies, follow `command-snippet` (read-only local inspection may instead be split into short commands).
  - **Fetch gate**: Before high-cost or remote fetches in this step (platform APIs, `gh`/`glab`, registry or remote queries), follow `command-cache`: call `cache_get` first and `cache_set` only idempotent, successful raw upstream fetch results (before local filters such as `grep`/`jq`).

### 9. Guideline Evolution & Token Economy
When updating these guidelines or repository rules, enforce three invariants (mechanically checked via `mise run check-guidelines`):
- **Prevent Recurrence**: Capture root-cause invariants for confirmed security or robustness defects and prefer automated checks (`agent-skills-lint`, `bin/check-guidelines.sh`, tests) over prose reminders.
- **No Regression of Existing Guards**: Preserve established defenses (`os.OpenRoot`, externalized `rules.json`/`hazard_rules.json`, `SafeTool`, 400-line/CCN≤15 limits, `doc.go`+`README.md`, offline self-containment, sanitization, Fail-Fast MCP contract, and standalone `agent-skills-lint` portability).
- **Maintainability, Functionality & Token Economy**: Keep `AGENTS.md` concise (≤ **120 lines**) since it loads every session; place detailed Go/security specs in [`docs/mcp-guidelines.md`](docs/mcp-guidelines.md) and [`docs/security-rules.md`](docs/security-rules.md) as single sources of truth without duplication.


