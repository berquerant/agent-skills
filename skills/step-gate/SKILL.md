---
name: step-gate
description: >-
  Use this skill when the user wants reliable, incremental task execution with
  explicit checkpoints. Decomposes a task into appropriately-sized steps,
  generates an execution plan with verification and completion criteria for each
  step, then executes one step at a time — reporting results and requesting user
  approval before proceeding to the next.
license: MIT
---

# Step Gate

Use this skill to execute tasks with maximum reliability by breaking work into
small, independently verifiable steps and gating each one on explicit user
approval before continuing.

---

## Step 1: Understand and Decompose the Task

Read the task carefully and decompose it into subtasks.

**Decomposition guidelines:**

- Each subtask must be **independently verifiable** — success or failure can be
  confirmed without completing later steps.
- Each subtask should be **easy to roll back** if it fails.
- Prefer smaller steps over larger ones when in doubt.
- Order steps by dependency (prerequisite steps come first). If the task structure contains multiple independent branches or asynchronous idle wait states (e.g. CI or remote builds) that can be interleaved, consider structuring the execution via `task-dependency-pipeline`.

**Avoid these pitfalls:**

- Do not bundle multiple concerns into one step.
- Do not create steps so small they add no value (e.g., "open a file").

Verify: Every subtask has a single, clear responsibility.

---

## Step 2: Build the Execution Plan

For **each** subtask, define the following three elements:

1. **How to execute** — concrete commands, file edits, or actions to perform.
2. **How to verify** — specific commands or observations that confirm the step
   worked (e.g., `go test ./...`, `curl -s http://...`, `grep ... file`).
3. **Completion criteria** — a precise, observable condition that declares this
   step done (e.g., "all tests pass", "file contains the expected line",
   "command exits with code 0").

Present the plan in this format:

```markdown
## Execution Plan

### Step 1: <title>
- **Execute**: <what to do>
- **Verify**: <how to check>
- **Done when**: <completion criterion>

### Step 2: <title>
...
```

Include a final review verification step matching changed artifacts (`code-review` for code/config/scripts, `doc-review` for docs/comments, `skill-review` for skills) targeting zero **actionable findings** (opt-out). If persistent milestone tracking is desired, initialize an opaque UUIDv7 `checkpoint-log` entry (`checkpoint_init` with explicit `project`, `branch`, `context`) up front before starting work. If investigation stalls between file edits are a risk, consider pairing with `edit-paced-execution`.

Verify: Every step has all three elements defined and each completion criterion
is measurable.


---

## Step 3: Get Plan Approval

Present the full execution plan to the user and ask:

> "Does this plan look right? Should I proceed with Step 1, or would you like
> to adjust anything?"

Do **not** start executing until the user approves the plan.

Verify: The user has explicitly approved the plan (or requested revisions).

---

## Step 4: Execute Steps One at a Time

For each step in the approved plan, repeat this loop:

1. **Align & Pre-Check (Pre-Execution Alignment)**:
   - Extract and display the relevant portion of the approved plan/procedure (the `Execute`, `Verify`, and `Done when` criteria for this step) before taking action.
   - Check whether the current workspace or environment state aligns with the assumptions in the procedure.
   - If discrepancies or drift (Plan Drift) are detected, stop and adjust the plan or procedure to match reality, confirming revisions with the user before proceeding.
2. **Execute** the step as defined in the plan.
   - **Shell gate**: Before running shell commands in this step, call `snippet_list` (reuse matching helpers) and `snippet_check_inline` on the intended command; when it returns `should_extract: true` or approval friction applies, follow `command-snippet` (read-only local inspection may instead be split into short commands).
   - **Fetch gate**: Before high-cost or remote fetches in this step (platform APIs, `gh`/`glab`, registry or remote queries), follow `command-cache`: call `cache_get` first and `cache_set` only idempotent, successful raw upstream fetch results (before local filters such as `grep`/`jq`).
3. **Verify** using the defined verification method.
4. **Evaluate** against the completion criterion:
   - ✅ **Pass**: proceed to logging and reporting.
   - ❌ **Fail**: stop, diagnose the issue, propose a fix, and ask the user how
     to proceed. Do **not** continue to the next step.
5. **Log & Report**:
   - Maintain execution history by recording what was done, what verification showed, whether completion criteria were met, and key decisions.
   - If `checkpoint-log` is enabled, append the completed step entry via `checkpoint_append` using the active `checkpoint_id`.
   - Present the concise report to the user (notifying via `user-notification` when appropriate).
6. **Ask for approval** to continue:
   > "Step N complete. Shall I proceed to Step N+1: `<title>`?"


Wait for explicit approval before moving on.

Verify: Each step's completion criterion is satisfied before the next step begins.

---

## Step 5: Final Summary

After all steps are complete, report:

- A summary of all steps completed.
- Any deviations from the original plan and the reasons.
- The overall outcome.
- Propose appropriate follow-up skills (Sequential Hand-off):
  - **For crafting commit messages and PR/MR descriptions**: Recommend `change-message`.
  - **For inspecting post-execution working tree state and diff drift**: Recommend `project-status`.
  - **For comprehensive quality and security audit of the final diff**: Recommend `code-review` / `doc-review` / `skill-review` (omit any review already satisfied with zero actionable findings during execution).

Verify: All completion criteria from the plan are satisfied.

---

## Guidelines

- **Execute one step at a time with explicit approval**: Pause after each step and wait for user sign-off so errors are caught before they compound across subsequent steps.
- **Align with workspace state before each step**: Display the current step's `Execute`, `Verify`, and `Done when` criteria and verify workspace assumptions before acting to prevent plan drift.
- **Maintain a clear execution history**: Record progress, verification evidence, and rationale at every step to support rapid recovery and review.
- **Halt immediately on verification failure**: Diagnose failures and consult the user rather than working around broken preconditions.
- **Define measurable completion criteria**: Express every `Done when` condition as an observable exit code, file state, or test outcome rather than subjective impressions.
- **Prefer reversible actions**: Choose the approach that is easiest to roll back when multiple valid options exist.
- **Keep shell commands concise**: Check intended shell commands via `snippet_check_inline` and follow `command-snippet` whenever extraction or approval-friction thresholds apply.
