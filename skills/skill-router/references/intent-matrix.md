# Intent Matrix & Dispatch Routing Reference

This reference provides the intent classification criteria, recommended entry skills, and sequential hand-off pipelines for agent tasks.

---

## 1. Primary Intent Classification Matrix

| Category | Typical User Prompts / Signals | Recommended Entry Skill | Typical Follow-up Pipeline |
|---|---|---|---|
| **Feature Work & Non-Trivial Implementation** | "Add a new feature...", "Implement XYZ", "Create new component" | `explore-plan-execute` | `step-gate` (if complex) → `change-message` |
| **High-Risk / Ambiguous Tasks** | "Redesign architecture", "Major migration", unclear trade-offs | `explore-plan-execute` (`scrutinize` mode) | `step-gate` → `checkpoint-log` → `change-message` |
| **Stepwise Critical Execution** | "Execute this plan step by step", destructive operations, DB changes | `step-gate` | `checkpoint-log` → `project-status` → `change-message` |
| **Holistic Health Check & Triage** | "Check the project", "Diagnose repository", "Find issues" | `doctor` | `review-remediation` / `code-refactor` / `doc-refactor` / `step-gate` |
| **Code Review & Security Audit** | "Review this PR", "Review recent commits", "Security check" | `code-review` | `review-remediation` / `review-discussion` / `code-refactor` / `doc-refactor` |
| **Deep Project & Debt Audit** | "Analyze maintainability", "Audit tech debt & exposure" | `project-audit` | `review-remediation` / `code-refactor` / `step-gate` |
| **Partitioned Multi-Domain Repo Review** | "Review the whole repository thoroughly", "Partition and review all domains in parallel", "Exhaustive cross-cluster review with fact-checking" | `partitioned-review` | `review-remediation` / `code-refactor` / `doc-refactor` / `explore-plan-execute` / `step-gate` |
| **Working Tree & Diff Drift** | "Check current git status", "Did tests pass?", "Any uncommitted changes?" | `project-status` | `diff-continue` / `code-refactor` |
| **Behavior-Preserving Refactoring** | "Clean up this module without changing behavior", "DRY this code" | `code-refactor` | `code-review` → `change-message` |
| **Documentation & Comment Clarification** | "Improve docstrings", "Clarify comments without touching code" | `doc-refactor` | `project-status` → `change-message` |
| **Technical Documentation Review** | "Review this documentation", "Review README/docs", "Check doc accuracy", "Audit doc drift" | `doc-review` | `review-remediation` / `doc-refactor` / `review-discussion` / `change-message` |
| **Sandbox & Harness Policy Review** | "Audit sandbox config", "Review harness policy", "Triage sandbox violation logs", "Check agent isolation boundaries" | `sandbox-review` | `review-remediation` / `explore-plan-execute` / `step-gate` / `doc-refactor` / `code-review` |
| **Structured Document & Proposal Drafting** | "Write an RFC/ADR/design doc", "Draft a proposal or report", "Structure this explanation" | `structured-writing` | `doc-review` / `doc-refactor` / `change-message` |
| **Continuing Partial Diffs** | "Apply this WIP pattern to the rest of the codebase" | `diff-continue` | `code-refactor` → `change-message` |
| **Parallel Branch / Isolated Work** | "Work in a separate branch/worktree", "Isolate changes" | `git-worktree` | `explore-plan-execute` / `multi-repo-change` |
| **Cross-Repo Staging in Anchor Workspace** | "Investigate/edit related repos from this workspace", "Mount external repo worktrees here" | `cross-repo-worktree` | `explore-plan-execute` / `evidentiary-inquiry` / `multi-repo-change` |
| **Multi-Repository Coordination** | "Update across multiple repos", "Coordinate linked PRs" | `multi-repo-change` | `git-worktree` → `change-message` |
| **Dependency & Security PR Resolution** | "Merge dependabot PRs", "Update vulnerable dependencies" | `resolve-dependency-prs` | `project-status` → `change-message` |
| **Cross-Repo Dependency Discovery** | "Check open dependency PRs across all repositories" | `resolve-recent-dependency-prs` | `resolve-dependency-prs` |
| **Commit & PR Message Crafting** | "Write a commit message", "Describe this PR" | `change-message` | — |
| **PR Comment Discussion & Resolution** | "Reply to review comments", "Resolve PR discussion" | `review-discussion` | `code-refactor` / `change-message` |
| **Phased Review-Finding Remediation** | "Fix review findings", "Address critical/warning/suggestion items in phases", "Plan and apply review fixes" | `review-remediation` | `project-status` / `change-message` / `review-discussion` |
| **Evidence-Backed Investigation** | "Investigate root cause with evidence", "Verify facts across versions", "Diagnose internal behavior" | `evidentiary-inquiry` | `explore-plan-execute` / `code-refactor` |
| **External Tool & OSS Evaluation** | "Evaluate OSS/library before adoption", "Compare tool versions & breaking changes", "Audit external tool safety & health" | `oss-evaluation` | `explore-plan-execute` / `structured-writing` / `code-review` |
| **Creating New Skills** | "Create a new agent skill", "Add a skill for XYZ" | `skill-creator` | `skill-review` |
| **Auditing Skills** | "Review this skill against specs", "Check skills consistency" | `skill-review` | `review-remediation` / `step-gate` / `code-refactor` / `doc-refactor` |
| **Modernizing Skills for New Models / SDKs** | "Update skills for new model capabilities", "Align skill criteria with harness/SDK changes" | `skill-modernize` | `skill-review` → `step-gate` → `code-refactor` → `doc-refactor` |
| **Repo-Local Cross-Cutting Health Audit** | "Audit this repo's skills, MCP, lint & guidelines", "Check cross-artifact invariants", "Run repo health audit" | `repo-health-audit` | `review-remediation` / `step-gate` / `code-refactor` / `doc-refactor` / `skill-modernize` |
| **Task Dependency & Idle Wait Scheduling** | "Schedule dependent tasks as DAG", "Parallel tasks with CI wait", "Interleave tasks when waiting" | `task-dependency-pipeline` | `step-gate` → `change-message` |
| **Checkpoint Logging & Context Recovery** | "Initialize checkpoint log", "Read/resume checkpoint ledger", "Record milestone decision" | `checkpoint-log` | — |
| **Edit-Paced Execution & Stall Monitoring** | "Pace long-running edits", "Watch stalled background task", "Pause when tool loop grows" | `edit-paced-execution` | `checkpoint-log` / `user-notification` |
| **Creating MCP Servers** | "Build an MCP server", "Scaffold MCP tools" | `mcp-creator` | `explore-plan-execute` |
| **Command Scripting & Snippet Parameterization** | "Save command as script", "Format complex command into snippet", "Parameterize command" | `command-snippet` | `snippet-review` → `step-gate` / `explore-plan-execute` |
| **High-Cost & Remote Fetch Caching** | "Cache API/gh query results", "Avoid redundant remote fetches", "Set cache TTL or invalidate cache" | `command-cache` | `explore-plan-execute` / `evidentiary-inquiry` / `oss-evaluation` |
| **CLI Subcommand Splitting** | "Split CLI into safe snippets", "Separate readonly and write subcommands", "Reduce approval friction for gh/docker" | `cli-command-splitter` | `command-snippet` → `snippet-review` |
| **Snippet Intelligibility & Complexity Review** | "Audit this snippet", "Is this script too complex?", "Check snippet readability" | `snippet-review` | `command-snippet` |
| **Agent Log Retrospective & Workflow Mining** | "Reflect on this session", "Mine patterns from logs", "Suggest snippets/skills from history", "Turn repeated actions into snippets" | `agent-retrospective` | `command-snippet` / `skill-creator` / `doc-refactor` |
| **User Alerts & Approval Gate Notifications** | "Notify me when done", "Alert before elevated permissions or approval gates" | `user-notification` | `explore-plan-execute` / `step-gate` |
| **Session Setup & Operational Protocols** | "Initialize agent setup", "Load core protocols", "Start agent session", "Setup agent skills" | `agent-skills-setup` | `explore-plan-execute` / `doctor` |

---

## 2. Dispatch Decision Flow

```text
User Request / Query
       │
       ▼
Is the request clear and targeted at a single skill?
       ├─ YES ──> Hand off directly to target skill
       └─ NO  ──> Analyze Context:
                   ├─ Workspace state: git status, diffs, open PRs
                   ├─ Task complexity: multi-step, high-risk, multi-repo
                   └─ Match against Intent Matrix above
                           │
                           ▼
                  Formulate Pipeline Proposal
                  (Entry Skill -> Hand-off Skills)
                           │
                           ▼
                  Present to User & Await Approval
                           │
                           ▼
                  Hand Off to Initial Skill
```

---

## 3. Pipeline Synthesis Patterns

### Pattern A: Diagnostic & Remediation
1. Entry: `doctor` (or `partitioned-review` / `project-audit` / `code-review` / `doc-review` / `sandbox-review` / `skill-review`)
2. Remediation Gate:
   - For phased multi-finding remediation with convergence & holistic review: `review-remediation`
   - For code cleanup: `code-refactor`
   - For doc/comment polish: `doc-refactor`
   - For architecture/bug fixes: `explore-plan-execute` + `step-gate`
3. Finalization: `project-status` → `change-message`

### Pattern B: High-Risk Feature / Bug Fix
1. Entry: `explore-plan-execute` (`scrutinize` mode)
2. Isolation: `git-worktree`
3. Incremental Execution: `step-gate` (with optional `checkpoint-log` and `edit-paced-execution`)
4. Finalization: `code-review` → `change-message`

### Pattern C: Dependency Upgrades
1. Discovery (multi-repo): `resolve-recent-dependency-prs`
2. Execution (single-repo): `resolve-dependency-prs`
3. Complex fix hand-off: `code-refactor` (if API breaking changes occur)
4. Finalization: `project-status` → `change-message`
