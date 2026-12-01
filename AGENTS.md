# AGENTS.md

Operational guidelines and conventions for AI agents operating within this repository.

## Repository Purpose

This repository hosts agent skills following the [Agent Skills Specification](skills/skill-creator/references/agent-skills-spec.md).
Each skill defines clear triggers, procedures, step-by-step verification methods, and guidelines.

Additionally, the [`agent-skills-setup`](skills/agent-skills-setup/SKILL.md) skill bootstraps portable, general-purpose operational guidelines for AI agents in any project or global agent environment without bloating startup prompts.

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
- **Cache and Reference Locally**: Fetch potentially needed contents or query results up front into a local file or temporary cache via the API, and reference that local file for subsequent analysis rather than repeatedly invoking the high-cost API.
- **Prioritize Dedicated Caching Mechanisms**: When caching command or tool (including MCP) execution results, if a dedicated caching or memoization skill, tool, or MCP server is available in the environment, prioritize using it over manual caching mechanisms.
- **Dynamic Command Caching & Idempotency Evaluation**:
  - If no dedicated caching skill, tool, or MCP server is available, evaluate whether the command is **idempotent and stable** (e.g. finished CI logs, fixed metadata) and fall back to the file-based caching protocol. Do NOT cache time-varying/polling operations, transient failures awaiting retry, or state-mutating actions.
  - **Time-To-Live (TTL)**: Default cache validity is **5 minutes** from execution, adjustable based on volatility (extended for immutable logs/releases, shortened for mutable lists).
  - **Filename Specification**: Encode repository path, branch, sanitized command, execution timestamp, and expiration timestamp: `<escaped_repo>__<escaped_branch>__<escaped_cmd>__<executed_at>__<expires_at>.cache`.
  - **Execution Protocol**: Before running a cacheable command, check for existing non-expired cache entries. If valid, reuse cached output directly (`grep ... cache_file`, `jq ... cache_file`, or pipe where appropriate); if absent or expired, execute the command, refresh the cache, and delete expired entries.
  - **Lifecycle Cleanup**: Delete associated cache files when branches or worktrees are deleted, or when remote conditions change. Refer to [command-cache-protocol.md](skills/explore-plan-execute/references/command-cache-protocol.md) for detailed workflows.

### 6. Offline & Self-Contained References (No Autonomous External Access)
Skills and agent operations in this repository are strictly self-contained and offline-capable:
- **No Autonomous URL Fetching**: AI agents MUST NOT autonomously fetch, crawl, or query external HTTP/HTTPS URLs to retrieve guidelines, schemas, or instructions.
- **Local References as Single Source of Truth**: All specifications, checklists, and conventions originally derived from external sources are maintained locally under `skills/<skill>/references/`. Agents must strictly rely on these local files.
- **Human-Only Citation Links**: Any external URLs retained in references are strictly for human reference and citation purposes only.

### 7. Companion Go MCP Server (`mcp/`)
- The companion single-binary MCP server (`agent-skills-mcp`) resides in the standalone Go module under `mcp/` (`github.com/berquerant/agent-skills/mcp`, Go `1.27.4`). See [`mcp/references/architecture.md`](mcp/references/architecture.md) for architectural design and component diagrams.
- **Optional Dependency Principle**: Skills under `skills/` must remain portable and usable without the MCP server; when MCP tools are available in the host environment, skills prioritize calling them. Non-MCP fallbacks must follow the 3-pattern classification enforced by [`skill-review`](skills/skill-review/references/skill-review-checklist.md):
  - **Pattern A (Multi-step manual fallback)**: Offload procedures, state tracking, and templates to `references/`, leaving only a 1–2 line pointer in `SKILL.md`.
  - **Pattern B (Trivial standard-CLI fallback)**: Keep inline in `SKILL.md` only when portable standard CLI commands (`git`, `find`, etc.) substitute in ≤ 3 lines per step.
  - **Pattern C (Deterministic analysis / strict verification)**: Do not maintain parallel full manual re-implementations of AST, cryptographic, or lint checks; require or recommend the MCP/CLI tool and limit fallbacks to a minimal manual checklist (≤ 5 bullets) or a `references/` pointer.
- **Domain & Adapter Separation**: Keep feature logic under `mcp/internal/<feature>` decoupled from MCP transport concerns, manage flags and environment variables via `github.com/berquerant/structconfig`, regenerate `mcp/README.md` via `mise run mcp:readme-gen`, and verify changes with `mise run mcp:test` (`go test -cover -race ./...`) and `mise run mcp:lint` (`mcp:fix`, `mcp:vet`, `mcp:golangci-lint`, `mcp:readme-diff`, `mcp:file-lines`, `lizard`, `scc`).

### 8. Approvable Snippet Catalog Operation via `agent-retrospective`
The production-ready reference snippets under [`skills/command-snippet/references/examples/`](skills/command-snippet/references/examples/) (and recurring approvable patterns in `approvable-patterns.md`) must be operated, evolved, and maintained through [`agent-retrospective`](skills/agent-retrospective/SKILL.md):
- **Log-Driven Evolution**: Do not invent speculative or unvetted snippet templates ad hoc. Extract candidate templates by analyzing repetitive scratch files, command patterns, and approval friction across multi-day interaction logs using `agent-retrospective` (Mode 1: Friction & Repetition Mining).
- **Sanitization & Anonymization Invariant**: Snippet examples added to the catalog must never retain real repository names, internal paths, active PR numbers, or commit SHAs observed in source logs. All examples must be thoroughly generalized with abstract placeholders (`a1b2c3d`, `42`, `feature/sample-update`).
- **Audit & Review Gate**: Any new catalog addition or refinement must pass `snippet-review` (evaluating SLOC, nesting depth, and parameter guards) and `doc-review` before being incorporated into the repository.

## Skill Interoperability & Architecture

Skills in this repository follow a **loosely coupled, sequential hand-off architecture**. Skills operate independently and do not hard-depend on or invoke each other as mandatory subroutines. Instead, they produce clear outputs and recommend the next appropriate skill upon user approval.

For detailed domain-specific flowcharts and interaction patterns, see [docs/skill-interoperability.md](docs/skill-interoperability.md).

```mermaid
flowchart TD
    subgraph Dispatch ["1. Dispatch & Routing"]
        SR["skill-router"]
    end

    subgraph Planning ["2. Planning & Isolation"]
        PLAN["explore-plan-execute<br/>scrutinize-plan-execute<br/>task-dependency-pipeline<br/>git-worktree<br/>cross-repo-worktree"]
    end

    subgraph Execution ["3. Execution, Pacing & Presentation"]
        EXEC["agent-skills-setup<br/>step-gate<br/>edit-paced-execution<br/>checkpoint-log<br/>command-snippet<br/>cli-command-splitter<br/>output-presentation<br/>user-notification"]
    end

    subgraph Audit ["4. Audit & Verification (Read-Only)"]
        AUD["doctor<br/>evidentiary-inquiry<br/>code-review<br/>doc-review<br/>sandbox-review<br/>project-audit<br/>project-status<br/>snippet-review"]
    end

    subgraph Remediation ["5. Remediation & PR Lifecycle"]
        REM["refactor<br/>doc-refactor<br/>structured-writing<br/>diff-continue<br/>resolve-dependency-prs<br/>resolve-recent-dependency-prs<br/>multi-repo-change<br/>change-message<br/>review-discussion"]
    end

    subgraph Meta ["6. Meta & Lifecycle"]
        META["skill-creator<br/>skill-review<br/>skill-modernize<br/>mcp-creator<br/>agent-retrospective"]
    end

    %% High-level hand-offs
    Dispatch -->|"Routes complex intent"| Planning
    Dispatch -->|"Routes audit/review intent"| Audit
    Dispatch -->|"Routes PR/dep triage"| Remediation
    Audit -->|"Diagnoses suggest planned fix"| Planning
    Audit -->|"Targeted cleanups"| Remediation
    Planning -->|"Approved step-by-step plan"| Execution
    Execution -->|"Executes code mutations"| Remediation
    Remediation -->|"Verifies post-change state"| Audit
    Meta -->|"Evaluates and updates skills"| Execution
```

| Category | Skills | Workflow Details & Diagrams |
|---|---|---|
| **Dispatch & Routing** | `skill-router` | [High-Level Category Architecture](docs/skill-interoperability.md#1-high-level-category-architecture) |
| **Planning & Isolation** | `explore-plan-execute`, `scrutinize-plan-execute`, `task-dependency-pipeline`, `git-worktree`, `cross-repo-worktree` | [Planning & Step-Gated Execution Workflow](docs/skill-interoperability.md#2-planning--step-gated-execution-workflow) |
| **Execution & Pacing** | `agent-skills-setup`, `step-gate`, `edit-paced-execution`, `checkpoint-log`, `command-snippet`, `cli-command-splitter`, `output-presentation`, `user-notification` | [Planning & Step-Gated Execution Workflow](docs/skill-interoperability.md#2-planning--step-gated-execution-workflow) |
| **Audit & Inquiry (Read-Only)** | `doctor`, `evidentiary-inquiry`, `code-review`, `doc-review`, `sandbox-review`, `project-audit`, `project-status`, `snippet-review` | [Audit, Diagnostics & Remediation Workflow](docs/skill-interoperability.md#3-audit-diagnostics--remediation-workflow) |
| **Remediation & PR Lifecycle** | `refactor`, `doc-refactor`, `structured-writing`, `diff-continue`, `resolve-dependency-prs`, `resolve-recent-dependency-prs`, `multi-repo-change`, `change-message`, `review-discussion` | [Multi-Repository & Dependency PR Triage Workflow](docs/skill-interoperability.md#4-multi-repository--dependency-pr-triage-workflow) |
| **Meta & Lifecycle** | `skill-creator`, `skill-review`, `skill-modernize`, `mcp-creator`, `agent-retrospective` | [Skill Meta & Modernization Lifecycle](docs/skill-interoperability.md#5-skill-meta--modernization-lifecycle) |

### Interoperability Principles
- **Intent-Driven Dispatch & Pipeline Routing**: For ambiguous, broad, or multi-skill goals, `skill-router` acts as a read-only entrypoint dispatcher to analyze context, map user intent, and present an explicit sequential pipeline for user sign-off before executing any skill.
- **Read-Only vs. Mutation Separation**: Audit and investigation skills (`project-audit`, `project-status`, `code-review`, `doc-review`, `sandbox-review`, `skill-review`, `evidentiary-inquiry`, `doctor`, `snippet-review`, `skill-router`, `agent-retrospective`) are strictly read-only and never mutate files. When changes are required, they suggest mutation skills (`refactor`, `doc-refactor`, `step-gate`, `diff-continue`).
- **Sequential Hand-off (User-in-the-Loop)**: Rather than calling other skills directly in a deep nested chain, skills present findings and recommend the next skill for the user to approve.
- **Self-Contained References (No Cross-Skill File Links)**: Skills must never link to another skill's `references/`, `scripts/`, `examples/`, `resources/`, or internal files via relative paths (`../<sibling>/references/...`), because each skill must remain independently distributable and self-contained. When criteria overlap across skills, summarize the essential rules locally (or maintain a local `references/` file) and refer to sibling skills by name for sequential hand-off.
- **Gate Ownership**: When a skill's guidance or artifact is used inside another workflow, the calling workflow owns the approval gates; avoid introducing duplicate or redundant approval checkpoints.


