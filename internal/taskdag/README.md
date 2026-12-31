# `internal/taskdag`

Implements the `task-dag` MCP feature providing persistent Directed Acyclic Graph (DAG) task modeling, cycle detection, cooperative idle-wait scheduling, state transition journaling, and Mermaid visualization backing the [`task-dependency-pipeline`](../../skills/task-dependency-pipeline/SKILL.md) skill.

## Responsibilities

- Validate task graphs (unique IDs, valid upstream references, acyclicity via topological sort) and compute critical paths and independent stream counts.
- Manage task lifecycle states (`BLOCKED`, `READY`, `RUNNING`, `WAITING`, `COMPLETED`, `HALTED`) with automatic downstream unblocking when upstream tasks complete.
- Schedule the next optimal `READY` task (`dag_next`) by prioritizing unblockers, preferring `local` tasks over `async` tasks during external waits, breaking ties by shorter `estimate_sec`, and enforcing resource exclusivity.
- Guard `WAITING` tasks with `next_poll_at` cooldown timestamps to prevent tight polling loops against external CI/build APIs.
- Persist DAG state and append-only transition journals under `<state-dir>/task-dag` and render graphs as Mermaid `flowchart TD` diagrams.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `dag_create` | Write (non-idempotent) | Validate and persist a new task DAG, returning initial `READY`/`BLOCKED` sets and critical path. |
| `dag_next` | Write (non-idempotent) | Select the highest-priority `READY` task using cooperative idle-wait scheduling. |
| `dag_transition` | Write (non-idempotent) | Transition a task between lifecycle states with resource-lock and cooldown enforcement. |
| `dag_status` | Read-only | Inspect all task states, counts, critical path, and independent branches for a DAG. |
| `dag_render` | Read-only | Render the DAG as a Mermaid `flowchart TD` diagram. |
| `dag_list` | Read-only | List persisted DAGs under the state directory. |
| `dag_delete` | Destructive (idempotent) | Remove a persisted DAG snapshot and its transition journal file. |

## Architecture & Storage

<!-- BEGIN GENERATED: diagram:taskdag-state -->
```mermaid
stateDiagram-v2
    [*] --> BLOCKED : upstream pending
    [*] --> READY : no pending upstream
    BLOCKED --> READY : all upstream COMPLETED
    READY --> RUNNING : dag_transition
    RUNNING --> WAITING : async wait (next_poll_at)
    WAITING --> READY : cooldown elapsed / retry
    WAITING --> RUNNING : resume poll / execute
    WAITING --> COMPLETED : external check passed
    RUNNING --> COMPLETED : finished
    READY --> HALTED : error / blocker
    RUNNING --> HALTED : error / blocker
    WAITING --> HALTED : external failure
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### States

| State | Description |
| --- | --- |
| `BLOCKED` | Waiting on one or more incomplete upstream dependency tasks. |
| `READY` | All upstream tasks completed; eligible for execution. |
| `RUNNING` | Currently executing (holds exclusive lock on its resource key, if any). |
| `WAITING` | Paused on an external asynchronous condition (e.g., CI/build) with next_poll_at. |
| `COMPLETED` | Successfully finished; unblocks downstream dependents. |
| `HALTED` | Stopped due to an error, blocker, or external failure. |

#### Transitions

| From | To | Trigger & Description |
| --- | --- | --- |
| `[*]` | `BLOCKED` | Initial state when a task has incomplete upstream dependencies. |
| `[*]` | `READY` | Initial state when a task has no pending upstream dependencies. |
| `BLOCKED` | `READY` | Promotes task once every upstream dependency completes. |
| `READY` | `RUNNING` | Starts executing the task and acquires any declared resource lock. |
| `RUNNING` | `WAITING` | Transitions to non-blocking wait while external work runs. |
| `WAITING` | `READY` | Returns task to READY queue for retry or re-scheduling. |
| `WAITING` | `RUNNING` | Resumes polling or execution after wait condition. |
| `WAITING` | `COMPLETED` | Marks task completed directly when the external check succeeds. |
| `RUNNING` | `COMPLETED` | Completes task after finishing execution. |
| `READY` | `HALTED` | Halts task due to a precondition blocker or error. |
| `RUNNING` | `HALTED` | Halts task due to an execution error or blocker. |
| `WAITING` | `HALTED` | Halts task when an external async check fails. |

</details>
<!-- END GENERATED: diagram:taskdag-state -->

## Invariants & Security Boundaries

- **Strict acyclicity**: `dag_create` rejects cyclic dependencies or unknown upstream task IDs before writing state.
- **Resource mutual exclusion**: Two tasks sharing the same `resource` key cannot be `RUNNING` simultaneously.
- **Secret & persistence safety**: Task notes and metadata are checked with [`internal/guard`](../guard/README.md) (`CheckNoSecrets` and `CheckPathAllowed` on `resource`); all mutations use [`internal/store`](../store/README.md) atomic writes and `LockPool`.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | `Feature` implementation (`NewFeature`, `NewFeatureWithDir`) and registration of the 7 `dag_*` tools. |
| [`service.go`](service.go) | Tool handler orchestration (`handleCreate`, `handleNext`, `handleTransition`, `handleStatus`). |
| [`models.go`](models.go) | `TaskState`, `WaitProfile`, `Task`, `DAG`, `JournalEntry`, and MCP tool input/output structs. |
| [`graph.go`](graph.go) | Acyclicity validation, topological sorting, critical path computation, and independent stream counting. |
| [`scheduler.go`](scheduler.go) | State transition validation, resource exclusivity checks, downstream unblocking, and anti-polling cooldowns. |
| [`selector.go`](selector.go) | Priority selection algorithm for `dag_next` cooperative scheduling. |
| [`storage.go`](storage.go) | `Storage` atomic JSON persistence, per-DAG file locking via `store.LockPool`, and transition journal writes. |
| [`render.go`](render.go) | Mermaid `flowchart TD` rendering for `dag_render`. |
| [`taskdag_test.go`](taskdag_test.go), [`feature_test.go`](feature_test.go) | Unit and MCP integration tests covering cycles, scheduling order, resource collisions, cooldowns, and rendering. |

## Testing

[`taskdag_test.go`](taskdag_test.go) and [`feature_test.go`](feature_test.go) use [`internal/testutil`](../testutil/README.md) (`ManualClock`) to verify cycle detection, critical path computation, cooperative interleaving, cooldown enforcement, and end-to-end MCP tool flows.
