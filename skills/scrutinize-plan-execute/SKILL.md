---
name: scrutinize-plan-execute
description: >-
  Use this skill when a task carries high failure risk, ambiguous premises, or
  demands iterative plan scrutiny before execution. Audits draft plans for
  obstacles, consults on remedies, manages file archiving, and executes safely
  upon user approval.
license: MIT
---

# Scrutinize → Plan → Execute

This skill enforces a rigorous, self-critical planning and execution workflow.
Before executing non-trivial or high-risk tasks, it analyzes the request, drafts
a plan, actively searches for hidden obstacles and ambiguous criteria, consults
with the user on remedies, iterates on the plan through discussion, and executes
only after explicit user approval. It also handles file archiving for extensive
plans and post-execution reports with explicit user path confirmation.

---

## Step 1: Explore and Draft Initial Plan

Investigate the user's request and inspect relevant files, environment context,
and constraints.

1. **Confirm Checkpoint Path Up Front**: Before starting exploration, propose a context-scoped path via `checkpoint-log` (`checkpoint_init` with `propose_only: true`, or manual path convention if MCP is unavailable) and obtain user confirmation so findings, scrutinized plans, and execution progress are saved without a post-report round-trip (skip only if the user explicitly opts out).
2. **Investigate Context**: Read relevant files, configurations, documentation,
   and git history. Do not modify files in this step. Check existing project and `project: "global"` snippets (e.g. via `snippet_list` when `agent-skills-mcp` is available, per `command-snippet`) to reuse read-only helpers, and batch repetitive inspections into atomic read-only snippets. When using high-cost
   methods (such as APIs or remote queries), minimize total cost across time,
   local compute, and server load by fetching content once to a local file/cache
   and querying it locally for subsequent analysis.
3. **Draft Plan**: Formulate an initial plan containing:
   - **Objective**: Clear restatement of the goal.
   - **Scope**: What will and will not be changed.
   - **Premises & Dependencies**: Assumptions, external dependencies, tools, or
     prerequisites.
   - **Proposed Steps**: Sequenced actions to accomplish the goal.
   - **Success Criteria**: Observable conditions that define task completion. By default (opt-out), include zero **actionable findings** (required fixes; minor/info notes may be reported without blocking) from the matching review skill(s) (`code-review` for code/config/scripts, `doc-review` for docs/READMEs/comments, `skill-review` for skills) and include a final review-and-fix verification step.

Verify: The `checkpoint-log` path is confirmed (or explicitly opted out), and the draft plan outlines the objective, scope, steps, and success criteria based on contextual exploration.

---

## Step 2: Scrutinize Plan and Identify Obstacles

Perform a self-critical review of the draft plan to uncover potential failure
points and ambiguities before presenting it to the user.

Inspect the plan across the following dimensions (refer to
[scrutiny-checklist.md](references/scrutiny-checklist.md) (references/scrutiny-checklist.md) for detailed checklists and remedy patterns):

1. **Ambiguous Conditions & Premises**: Are any assumptions unverified? What
   happens if environment states or inputs differ from expectations? (When core premises lack verifiable evidence, consult `evidentiary-inquiry` to validate them before finalizing the plan.)
2. **Vague Verification Criteria**: Is any success criterion subjective or hard
   to measure? How exactly will success or failure be confirmed?
3. **Execution Obstacles & Side Effects**: What could fail during execution?
   Are there potential breaking changes, data loss risks, or roll-back issues?
4. **Missing Steps**: Are pre-checks, migrations, test updates, or cleanup steps
   missing?

For every identified obstacle or ambiguity, draft a concrete **remedy or
mitigation proposal**.

Verify: Every identified obstacle or ambiguous point has a corresponding remedy
or mitigation proposal.

---

## Step 3: Consult and Report Findings to the User

Present the draft plan, the scrutinized findings, and proposed resolutions to
the user in a structured format:

1. **Current Draft Plan**: Objective, scope, proposed steps, and success
   criteria.
2. **Identified Obstacles & Ambiguities**: Specific points that may hinder
   execution or cause uncertainty.
3. **Proposed Remedies**: Actionable options or recommendations to address each
   obstacle.
4. **Questions for Clarification**: Specific decisions or choices requiring user
   input.

Ask the user:
> "Here is the scrutinized plan and the potential obstacles identified. How would
> you like to proceed with the proposed remedies, and are there any adjustments you'd like to make?"

Verify: The plan, identified obstacles, and suggested remedies are clearly
communicated to the user.

---

## Step 4: Iteratively Refine Plan Through Discussion

Engage with the user to resolve ambiguities and refine the plan:

1. Collect the user's feedback, answers, and preferences.
2. Update the plan, premises, and mitigation steps accordingly.
3. Re-evaluate any newly introduced steps or assumptions for fresh obstacles.
4. Continue the discussion loop until the user is satisfied and consensus is
   reached on the final plan.

Verify: All identified ambiguities and obstacles are resolved, and the user has
agreed on the refined plan.

---

## Step 5: Pre-Execution Sign-Off and Plan Archiving

Before starting execution, complete the following gates:

### 1. Plan Archiving Check (if plan is extensive)
Evaluate whether the plan is extensive (e.g. substantial length, detailed
architecture, or multi-phase steps):
- If the plan is already being persisted to the `checkpoint-log` confirmed in Step 1, record the finalized plan there.
- Otherwise, if the plan is long or substantial:
  - Ask the user if they would like to save the plan to a file before execution, proposing a structured candidate path via `checkpoint-log` (`checkpoint_init` with `propose_only: true`) or asking for their preferred path.
  - **Explicit confirmation required**: Never write to an unconfirmed file path.
  - Once confirmed, write the plan to that exact file.

### 2. Companion Workflow & Execution Mode Selection
Select the execution mode and companion guardrails (following the same companion patterns as `explore-plan-execute`):

- **Execution Mode (`step-gate` vs. `standard`)**: Use `step-gate` mode for destructive/low-reversibility operations, high blast-radius refactors, multi-step dependencies, or explicit user preference; use `standard` mode when actions are easily reversible and safe to execute as a continuous batch with internal verification. State the mode explicitly (`Execution mode: step-gate / standard`).
- **Pacing Guard (`edit-paced-execution`)**: Recommend `edit-paced-execution` when unexpected investigation delays or trial-and-error loops risk stalling between file edits.
- **Milestone Logging (`checkpoint-log`)**: Continue recording to the `checkpoint-log` path confirmed in Step 1 (or propose and confirm a candidate path here if it was deferred).
- **Execution Safeguards**: Pre-confirm commit identity/SSH/assignee, isolate work in a worktree per `git-worktree`, and route complex commands through `command-snippet` (see `explore-plan-execute` for environment safeguard details).

### 3. Explicit Execution Permission
Ask the user: `"Are you ready to proceed with executing this plan in <standard/step-gate> mode?"` and wait for explicit approval before modifying any files.

Verify: The execution mode is decided, pacing guard proposals are stated if applicable, the user has given explicit permission to
execute, and if requested, the plan has been saved to the user-specified file path.

---

## Step 6: Execute the Plan

Execute the approved plan according to the mode selected in Step 5, strictly enforcing environment safeguards (worktree isolation, snippet execution, and confirmed commit identities):

### Mode: `step-gate`
Follow the `step-gate` skill protocol:
1. Execute **one step at a time**.
2. Run the defined verification check for that step.
3. Report the result to the user and **request explicit approval** before
   advancing to the next step.
4. If a step fails, stop immediately, diagnose the issue, and consult the user.

### Mode: `standard`
Execute the plan step by step with internal verification checks:
1. Follow the sequenced steps agreed upon in Step 4.
2. Apply verification checks after each step to ensure expected behavior.
3. If `checkpoint-log` is enabled, append a checkpoint entry to the user-confirmed log file after each step.
4. If an unforeseen error or roadblock arises, stop execution, diagnose the
   cause, and consult the user rather than making unilateral assumptions.


Verify: All steps of the plan are executed and each step's verification check
passes under the selected execution mode.

---

## Step 7: Post-Execution Report and Archiving

Present the results to the user (notifying via `user-notification` when appropriate):

1. **Execution Summary**: What was accomplished versus the agreed success
   criteria.
2. **Changes Made**: Files created, modified, or deleted, and commands executed.
3. **Verification Results**: Test outputs, linter checks, or manual inspection
   results confirming correctness.
4. **Deviations (if any)**: Any adjustments made during execution and why.

### Report Archiving Check (if report is extensive)
Evaluate whether the post-execution report is extensive:
- If `checkpoint-log` is active, append the completion summary there.
- Otherwise, if the report is long or detailed:
  - Ask the user if they would like to save the report to a file, proposing a structured candidate path via `checkpoint-log` (`checkpoint_init` with `propose_only: true`) or asking for their preferred path.
  - **Explicit confirmation required**: Never write to an unconfirmed file path.
  - Once confirmed, write the report to that exact file.

### Sequential Hand-off
Propose appropriate follow-up skills based on the outcome:
- **For commit messages and PR/MR descriptions**: Recommend `change-message`.
- **For post-execution state and diff verification**: Recommend `project-status`.
- **For full quality and security audit of changes**: Recommend `code-review` / `doc-review` / `skill-review` (omit any review already satisfied with zero actionable findings during execution).

Verify: The user receives the full completion report, and if requested, the
report is saved to the user-specified file path.

---

## Guidelines

- **Scrutinize plans proactively for obstacles**: Audit every draft plan for ambiguous assumptions, untestable conditions, and hidden edge cases in Step 2 so failure modes are resolved before execution.
- **Obtain explicit approval in Step 5 before mutating state**: Present scrutinized findings and remedies first so the user controls high-risk trade-offs.
- **Prefer `step-gate` mode for high-risk work**: Recommend and apply `step-gate` whenever the plan involves low reversibility, critical dependencies, or destructive operations.
- **Confirm checkpoint and archiving paths explicitly**: Propose a `checkpoint-log` path in Step 1 before exploring (unless the user opts out) and never write archived plans or reports to an unconfirmed path.
- **Include artifact-matched review criteria by default**: Add zero actionable findings from `code-review`, `doc-review`, and/or `skill-review` to the plan's success criteria based on changed artifact types (opt-out) so quality and accuracy issues are caught before completion.
- **Align iteratively in Step 4**: Resolve every open question with the user before locking the plan for execution.
- **Report deviations transparently**: Document any unexpected findings or adjustments encountered during execution.
- **Cache high-cost investigation queries**: Fetch expensive API or remote query outputs once into a dedicated cache tool or local file with TTL hygiene to minimize time and resource cost.
