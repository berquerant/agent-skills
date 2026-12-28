# Workflow Coordination Matrix

Guidelines, decision signals, and plan integration templates for coordinating specialized execution, pacing, milestone logging, and task scheduling skills during the Plan phase of `explore-plan-execute`.

---

## 1. Skill Selection Matrix

When formulating the execution plan in Step 3, evaluate whether the task requires any of the following specialized workflow skills:

| Mode / Target Skill | Primary Purpose | Trigger Signals | Key Prerequisites / Setup |
|---|---|---|---|
| `explore-plan-execute` (`scrutinize` mode) | Upfront obstacle review, risk scrutiny, and interactive refinement | Ambiguous premises, unclear verification criteria, high architectural risk, multi-approach trade-offs | Runs `scrutiny-checklist.md` audit, iterative refinement, and optional archiving |
| `task-dependency-pipeline` | DAG modeling with cooperative idle-wait context switching | Multiple independent branches, long-running CI/build wait states | Separate git worktrees or resource isolation |
| `step-gate` | Reliable, gated step-by-step execution with explicit checkpoints | Low reversibility (DB, prod deploy), ≥5 sequential steps, high cost of mid-task failure | Independent verification & completion criterion per step |
| `checkpoint-log` | Persistent opaque MCP milestone progress and context tracking | Default for all non-trivial explore-plan-execute tasks (skip only if user opts out) | Initialize UUIDv7 ledger in Step 1 via `checkpoint_init` with explicit `project`/`branch`/`context` |
| `edit-paced-execution` | Liveness pacing and threshold monitoring between file edits | High debugging uncertainty, long external commands, risk of long silent loops | Configured timeout / non-edit tool call thresholds |

---

## 2. Decision Criteria & Plan Integration

### 2.1 Switch to `scrutinize` Mode
Enable `scrutinize` mode inside `explore-plan-execute` (using [scrutiny-checklist.md](scrutiny-checklist.md)) when:
- **Ambiguous premises or conditions**: Unverified environment behavior, missing API contracts, or incomplete requirements.
- **Unclear success criteria**: Subjective goals ("make code cleaner", "improve performance") without observable pass/fail checks.
- **High-impact obstacles**: Breaking API changes, database schema alterations, or multi-component race conditions.
- **Deep user consultation needed**: Multiple viable architectures where trade-offs must be evaluated collaboratively.
- **Plan Archiving**: Extensive plans (≥ 300 lines) requiring iterative user sign-off and permanent disk archiving.

**Plan Declaration**:
> **Planning mode**: `scrutinize` (obstacle audit via `scrutiny-checklist.md` and interactive refinement)

---

### 2.2 Adopt `task-dependency-pipeline`
Adopt `task-dependency-pipeline` when the task decomposes into a Directed Acyclic Graph (DAG) with concurrency or wait-state interleaving opportunities:
- **Multiple independent branches**: Work spanning decoupled modules, independent PRs, or multiple repositories.
- **Asynchronous idle wait states**: Operations triggering remote CI pipelines, large builds, or rate-limit cooldowns.
- **Cooperative interleaving**: Progressing local verification or setup on Task B while Task A waits for remote completion.

**Plan Declaration**:
> **Scheduling mode**: `task-dependency-pipeline` (cooperative idle-wait DAG execution)

---

### 2.3 Adopt `step-gate`
Adopt `step-gate` when the execution requires fine-grained user checkpoint gates between individual steps:
- **Low reversibility**: Destructive operations, data deletion, remote migrations, production pushes.
- **High failure blast-radius**: Long multi-phase refactoring where downstream steps depend strictly on upstream invariants.
- **Step count**: 5 or more sequential steps with tight dependencies.
- **User instruction**: User explicitly requested "step by step", "ask before every step", or "proceed with caution".

**Plan Declaration**:
> **Execution mode**: `step-gate` (per-step verification + user approval before continuing)

*Note: Skip `step-gate` for read-only tasks, trivial 1–2 step edits, or easily reversible changes.*

---

### 2.4 Initialize `checkpoint-log` Up Front
Initialize an opaque UUIDv7 `checkpoint-log` entry in Step 1 before exploration starts (unless the user explicitly opts out) so investigation findings, plans, decisions, and verification outcomes are persisted without a follow-up round-trip:
- Call `checkpoint_init` with explicit `project`, `branch`, and `context` (confirm a file path only when exporting a copy to the workspace).

**Step 1 Proposal / Plan Declaration**:
> **Milestone logging**: Recording findings and execution milestones via `checkpoint-log` (`checkpoint_id`: `<uuidv7>`, initialized in Step 1).

---

### 2.5 Propose `edit-paced-execution`
Propose `edit-paced-execution` when execution risks long periods of non-editing activity or silent loops:
- Trial-and-error exploration or troubleshooting unfamiliar toolchains before editing files.
- Executing long-running external processes or remote builds.

**Plan Declaration**:
> **Pacing guard**: Recommend `edit-paced-execution` (threshold: <X minutes / Y non-edit calls>, command mode: `standard` / `heavy` / `critical` / `unmonitored`) to monitor liveness and halt if progress stalls.
