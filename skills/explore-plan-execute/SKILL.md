---
name: explore-plan-execute
description: >-
  Use this skill when a non-trivial task requires structured exploration, concrete
  planning with verification criteria, and user approval before execution. For
  high-risk or architecturally ambiguous tasks, prefer scrutinize-plan-execute.
license: MIT
---

# Explore → Plan → Execute

This skill enforces a structured workflow that reduces errors and misalignment
on any non-trivial user request: explore first, make a plan with clear success
criteria, get user sign-off, then execute.

It embodies two key best practices:
- **Explore, plan, then execute** — read before writing; think before acting.
- **Establish verification loops** — define what "done" looks like up front so
  correctness can be confirmed at each step.

---

## Step 1: Understand the Request

Read the user's request carefully.

- Identify the **core goal** (what the user ultimately wants to achieve).
- Identify **constraints** (language, framework, style, existing conventions).
- Identify **ambiguities** that would block planning.

If the intent is unclear, ask the user **one focused clarifying question** at a
time. Do not ask multiple questions in one turn.

- **Upfront Checkpoint Path Confirmation**: Before entering Step 2 (exploration), propose a context-scoped checkpoint path via `checkpoint-log` (`checkpoint_init` with `propose_only: true`, or manual path convention if MCP is unavailable) and obtain user confirmation so investigation findings, plans, and execution progress are saved without a follow-up round-trip. Combine this confirmation with any clarifying question in the same turn (skip only if the user explicitly opts out).

Verify: You can articulate the goal in a single sentence without hedging, and the `checkpoint-log` path is confirmed (or explicitly opted out by the user).

---

## Step 2: Explore and Gather Information

Before writing any code or making any changes, explore the relevant context.

- Read related source files, configs, tests, and docs.
- Run read-only commands (e.g. `grep`, `find`, `git log`) to understand the
  current state.
- **Proactive snippet reuse & batching**: Before running exploratory shell commands, check existing project and `project: "global"` snippets (e.g. via `snippet_list` when `agent-skills-mcp` is available, per `command-snippet`) and reuse matching read-only helpers. Encapsulate repetitive or multi-target read-only inspections into an atomic read-only snippet rather than issuing fragmented ad-hoc commands.
- Check for existing patterns, naming conventions, and abstractions to follow.
- Identify potential side-effects or impacted areas.
- **Minimize investigation cost**: When using high-cost exploration methods (e.g. APIs, remote queries, heavy tool executions), minimize total cost across latency, local compute, and server-side resource consumption. Fetch potentially needed content into a local file or temporary cache up front and query the local file for subsequent exploration instead of making repetitive API calls. For caching command or tool execution results, use the companion MCP server's caching tools (`cache_get`, `cache_set`, `cache_exist`, `cache_delete`, `cache_purge`, `cache_version`). If the MCP server is unavailable, evaluate idempotency and follow the file-based caching and TTL fallback protocol in [command-cache-protocol.md](references/command-cache-protocol.md) (references/command-cache-protocol.md).
- **Evidence-backed inquiry**: If exploration requires diagnosing ambiguous bugs, investigating root causes, or establishing verifiable evidence before planning, adopt the source scoping and fact verification guidelines from `evidentiary-inquiry`.
- **Analytical frameworks for complex exploration**:
  - **Multi-perspective history & dependency inquiry**: When evaluating legacy code, unexplained workarounds, or external libraries/tools before modifying or replacing them, apply Tinbergen's Four Questions (*Mechanism, Ontogeny, Function, Phylogeny*) in [tinbergen-four-questions.md](references/tinbergen-four-questions.md) (references/tinbergen-four-questions.md).
  - **Systemic root-cause & leverage analysis**: When investigating recurring bugs, chronic technical debt, or ineffective quick fixes, apply the Systems Thinking Iceberg Model (*Events → Patterns → Structures → Mental Models*) in [iceberg-model.md](references/iceberg-model.md) (references/iceberg-model.md).

Do **not** modify any files during this step.

Verify: You have enough information to write a concrete, step-by-step plan.

---

## Step 3: Build a Plan

Construct a plan that includes:

1. **Objective** — one-sentence restatement of the goal.
2. **Scope** — what will and will not be changed.
3. **Steps** — an ordered list of concrete actions (files to edit, commands to
   run, tests to add, etc.).
4. **Success criteria** — specific, observable conditions that confirm the
   request is satisfied (e.g. "all existing tests pass", "the new endpoint
   returns 200 for valid input", "the output matches the expected format").
   - **Default artifact-matched review criteria (opt-out)**: Automatically include zero **actionable findings** (required fixes; minor/info notes may be reported without blocking) from the matching read-only review skill(s) based on changed artifacts, and include a final review-and-fix verification step in the plan:
     - Source code, configs, or scripts → `code-review`
     - Documentation, READMEs, or comments → `doc-review`
     - Agent skills (`SKILL.md` / `references/`) → `skill-review` (plus `doc-review` when prose/docs change)
   - Note in the plan that these review criteria are included by default and can be excluded if the user opts out.
5. **Risks / open questions** — any assumptions made or decisions that may need
   user input.

Keep the plan concise enough to present clearly in one message.

### Execution Safeguards & Pre-Confirmations

Incorporate mandatory environment and safety protocols per [execution-safeguards.md](references/execution-safeguards.md) (references/execution-safeguards.md):
- **Git Commits & PRs/MRs**: Pre-confirm commit author identity, SSH configuration, assignee, and draft messages following `change-message`.
- **Git Worktree Isolation**: Plan work inside an isolated worktree created from the remote default branch per `git-worktree`.
- **File Archiving**: Propose and confirm file paths for extensive documents (≥300 lines) instead of outputting directly to chat.
- **Command Snippets**: Plan complex shell commands as parameterized snippet files per `command-snippet`.

### Workflow Coordination and Secondary Skills

Evaluate whether the task requires specialized workflow, scheduling, gating, or logging skills during execution. Refer to [workflow-coordination-matrix.md](references/workflow-coordination-matrix.md) (references/workflow-coordination-matrix.md) for full decision signals, prerequisites, and plan declaration templates.

| Need / Signal | Candidate Skill | Action in Plan |
|---|---|---|
| Ambiguous premises, high risk, multi-approach trade-offs | `scrutinize-plan-execute` | Hand off planning, scrutiny, and execution |
| Independent task branches, asynchronous idle waits (CI/builds) | `task-dependency-pipeline` | Declare `task-dependency-pipeline` scheduling mode |
| Low reversibility, ≥5 steps, user asked for step-by-step caution | `step-gate` | Declare `step-gate` execution mode |
| Extended multi-turn work, complex refactors, or investigation/plan persistence | `checkpoint-log` | Confirm path in Step 1 before exploring; record findings, plan, and execution milestones (skip only if user opts out) |
| High uncertainty, slow commands, risk of silent stalls | `edit-paced-execution` | Propose pacing guard thresholds and command mode |

Declare the selected execution mode, scheduling mode, milestone log proposal, and pacing guard in the plan presented to the user.

Verify: Each step is actionable. Each success criterion is testable.
Execution mode, any milestone logging proposal, and any recommended pacing guard are explicitly stated in the plan (or delegated to `scrutinize-plan-execute`).


---

## Step 4: Present the Plan to the User

Share the plan with the user before taking any action.

Format the plan clearly (use numbered lists, code spans, or a markdown table as
appropriate). Highlight the success criteria explicitly.

If the plan, report, or procedure exceeds 300 lines or is intended for repeated reference in subsequent tasks, propose saving it to a local file and confirm the target path with the user before proceeding.

When git commits, remotes, or PRs/MRs are involved, explicitly present the following for confirmation:
- Commit author `name` and `email` to be used for the commits (if unspecified, ask: "May I reference your global `$HOME/.gitconfig`?")
- Git `sshCommand` for remote operations (e.g. SSH key or options)
- MR / PR `assignee`

Ask the user (notifying via `user-notification` when appropriate):
> "Does this plan look right? Should I proceed, or would you like to adjust
> anything?"

Do **not** start executing until the user confirms.

Verify: The user has read the plan and given explicit approval (or requested
changes), including author, sshCommand, and assignee confirmations if git operations are planned.

---

## Step 5: Execute

Execute the approved plan according to the execution mode decided in Step 3.

### Mode: `step-gate`

Follow the `step-gate` skill protocol:

- Execute one step at a time.
- Verify the completion criterion after each step.
- Report results to the user and **request explicit approval** before
  proceeding to the next step.
- Stop and diagnose on any failure; do not continue unilaterally.

### Mode: standard

Execute the plan step by step with internal verification loops:

- Run the relevant verification after each meaningful step (tests, linters,
  type-checkers, dry-runs, etc.).
- Confirm the success criterion for that step is met before continuing.
- If `checkpoint-log` is enabled, append a checkpoint entry recording actions, verification outcomes, decisions, and next steps to the user-confirmed log file.
- If a step fails, diagnose the issue and propose a fix — do **not** silently
  skip or work around it.


### Execution Safeguards Enforcement

Strictly apply the protocols detailed in [execution-safeguards.md](references/execution-safeguards.md) (references/execution-safeguards.md) during execution:
- **Worktree Isolation**: Begin work in the designated git worktree directory to keep the primary working tree clean per `git-worktree`.
- **Command Snippets**: Route complex shell commands through versioned snippet files following `command-snippet` and `snippet-review`.
- **Git Pre-Confirmations**: Verify that commit author identity, SSH configuration, and PR/MR assignee have been explicitly confirmed before committing, pushing, or opening PRs/MRs.

### Completion (both modes)

At the end:
- Verify **all** success criteria from the plan.
- Report the outcome to the user, including any deviations from the original
  plan and why they were made.
- Propose appropriate follow-up skills (Sequential Hand-off):
  - **For drafting commit messages and PR/MR descriptions**: Recommend `change-message`.
  - **For inspecting post-execution working tree and git drift**: Recommend `project-status`.
  - **For conducting a comprehensive diff review**: Recommend `code-review` / `doc-review` / `skill-review` (omit any review already satisfied with zero actionable findings during execution).

Verify: All success criteria are satisfied. No regressions introduced.

---

## Guidelines

- **Confirm checkpoint paths before exploring**: Propose and confirm the `checkpoint-log` path in Step 1 (unless the user explicitly opts out) so exploration findings, plans, and execution milestones are persisted without a post-report round-trip.
- **Explore before editing**: Complete read-only exploration (Step 2) before modifying files so plans are grounded in actual repository conventions and architecture.
- **Include artifact-matched review criteria by default**: Add zero actionable findings from `code-review`, `doc-review`, and/or `skill-review` to the plan's success criteria based on changed artifact types (opt-out) so quality and accuracy issues are caught before completion.
- **Secure explicit approval at Step 4**: Present the plan and wait for user sign-off before executing changes so scope and verification criteria are aligned up front.
- **Declare execution mode with rationale**: State whether `step-gate` or `standard` mode will be used, and why, before the user approves the plan.
- **Decompose into verifiable checkpoints**: Structure steps with observable completion criteria so regressions are caught immediately.
- **Surface unexpected findings immediately**: Pause and inform the user when surprises arise during execution rather than improvising unapproved changes.
- **Prefer reversible actions**: Select the approach easiest to roll back when multiple valid implementation paths exist.
- **Isolate branch work in a Git Worktree**: Fetch the latest remote default branch and create an isolated worktree per `git-worktree` when modifying repository code.
- **Pre-confirm git identity, `sshCommand`, and assignee**: Verify commit author `name` and `email`, git `sshCommand`, and MR/PR `assignee` with the user before committing or pushing.
- **Archive extensive documents**: Save reports ≥ 300 lines or reusable procedure manuals to a user-confirmed file path rather than outputting massive blocks in chat.
- **Keep shell commands concise**: Follow `command-snippet` to convert long (≥120 chars), chained (≥4 operators), or multi-line (≥3 lines) commands into documented snippet files with explicit CLI arguments.
- **Cache high-cost exploration results**: Fetch expensive API or query outputs once into a dedicated cache tool or local file following [command-cache-protocol.md](references/command-cache-protocol.md) (references/command-cache-protocol.md) to minimize latency and resource consumption.
