# AGENTS.md

Operational guidelines for AI agents in `agent-skills` (Go `1.27.5`). For catalog/usage see [README.md](README.md); for Go/MCP rules see [docs/mcp-guidelines.md](docs/mcp-guidelines.md); for diagrams see [docs/diagram-guidelines.md](docs/diagram-guidelines.md); for security catalogs see [docs/security-rules.md](docs/security-rules.md); for architecture see [docs/architecture.md](docs/architecture.md).

## Skill Conventions
- Distributable skills live in `skills/<name>/`; repo-local skills live in `.agent/skills/<name>/`.
- Each skill requires `SKILL.md` with strict 6-field `agentskills.io` frontmatter (`name`, third-person `description` **when** + **what**, optional `license`/`compatibility`/`metadata`/`allowed-tools`).
- Section order: Frontmatter → `# Title` → Prerequisites (optional) → `## Step N` (with `Verify:`) → `## Guidelines`.
- Keep skills platform-agnostic, offline-only (no autonomous URL fetches), self-contained (relative links inside the skill dir only—never `../<sibling>/...`), and sanitized (`<placeholder>`, `/path/to/...`, `example.com`).
- Edit skills directly under `skills/<name>/` (or `.agent/skills/<name>/`); move extensive specs to `references/`.

## Companion Go Binaries & Verification
- Unified `agent-skills` (`cmd/agent-skills`, binary-only: bundles `mcp`, `lint`, and offline `install` with embedded `skills/`), `agent-skills-mcp` (`cmd/agent-skills-mcp`, distroless container recommended), and standalone `agent-skills-lint` (`cmd/agent-skills-lint`, external-repo portable: never couple default Checks A–K to `agent-skills-mcp`; use opt-in flags like `--registration-doc`, `--protocol-rules=.agent/protocol-rules.json`).
- **MCP contracts**: Required fail-fast (`command-snippet`, `command-cache`, `cli-command-splitter`, `snippet-review`, `checkpoint-log`, `task-dependency-pipeline`, `edit-paced-execution`, `.agent/skills/repo-health-audit`, `.agent/skills/skill-modernize`); Standalone CLI (`skill-review`); Optional `git` CLI wrapper (`git-worktree`, `cross-repo-worktree`).
- **Go standards**: See [docs/mcp-guidelines.md](docs/mcp-guidelines.md) (`os.OpenRoot`, externalized JSON rules, `AddSafeTool*`, table-driven tests, ≤400 lines/file, CCN≤15, paired `doc.go` + `README.md`, compact wire/runtime payloads).
- **Catalog evolution**: Operate `skills/command-snippet/references/examples/` via `agent-retrospective` with full anonymization, `snippet-review`, and `doc-review`.
- **Verification**: Run `mise run check` (or `mise run check:offline` without network). Never mutate tracked files during read-only audits (`docs:diff` and `mcp:readme-diff` are non-mutating).

## Skill Interoperability & Architecture

Skills coordinate via loosely coupled sequential hand-offs (user-in-the-loop). Diagrams: [docs/skill-interoperability.md](docs/skill-interoperability.md).

| Category | Skills | Workflow Details & Diagrams |
|---|---|---|
| **Dispatch & Routing** | `skill-router` | [Category Architecture](docs/skill-interoperability.md#1-high-level-category-architecture) |
| **Planning & Isolation** | `explore-plan-execute`, `task-dependency-pipeline`, `git-worktree`, `cross-repo-worktree` | [Planning Workflow](docs/skill-interoperability.md#2-planning--step-gated-execution-workflow) |
| **Execution & Pacing** | `agent-skills-setup`, `step-gate`, `edit-paced-execution`, `checkpoint-log`, `command-snippet`, `command-cache`, `cli-command-splitter`, `user-notification` | [Execution Workflow](docs/skill-interoperability.md#2-planning--step-gated-execution-workflow) |
| **Audit & Inquiry (Read-Only)** | `doctor`, `evidentiary-inquiry`, `oss-evaluation`, `code-review`, `doc-review`, `sandbox-review`, `project-audit`, `partitioned-review`, `project-status`, `snippet-review` | [Audit Workflow](docs/skill-interoperability.md#3-audit-diagnostics--remediation-workflow) |
| **Remediation & PR Lifecycle** | `code-refactor`, `doc-refactor`, `structured-writing`, `diff-continue`, `review-remediation`, `resolve-dependency-prs`, `resolve-recent-dependency-prs`, `multi-repo-change`, `change-message`, `review-discussion` | [PR Lifecycle Workflow](docs/skill-interoperability.md#4-multi-repository--dependency-pr-triage-workflow) |
| **Meta & Lifecycle** | `skill-creator`, `skill-review`, `skill-modernize`, `repo-health-audit`, `mcp-creator`, `agent-retrospective` | [Meta Lifecycle](docs/skill-interoperability.md#5-skill-meta--modernization-lifecycle) |

### Key Protocol Rules
- **Read-only separation**: Audit/inquiry skills never mutate workspace files (opaque `agent-skills-mcp` writes are permitted); hand off edits to mutation skills.
- **Point-of-use gates** (exception to no-nested-subroutine rule; keep shell thresholds strictly in `command-snippet` / `snippet_check_inline`):
  - **Shell gate**: Run `snippet_list` and `snippet_check_inline`; follow `command-snippet` when flagged.
  - **Fetch gate**: Follow `command-cache` (`cache_get` before remote fetch; `cache_set` raw exit-`0` output before filtering).
- **Guideline invariants** (checked by `mise run check-guidelines`): Prevent recurrence via automated checks, preserve existing security/quality guards (`os.OpenRoot`, `rules.json`, `SafeTool`, 400L/CCN≤15, `doc.go`+`README.md`), and keep `AGENTS.md` ≤ **120 lines & ≤ 8 KiB**.
