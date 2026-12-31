# `internal/pace`

Implements the `pace-guard` MCP feature for edit-paced execution tracking, non-edit tool call budgets, cyclic failure detection, and agent-delegated command liveness classification backing the [`edit-paced-execution`](../../skills/edit-paced-execution/SKILL.md) skill.

## Responsibilities

- Persist per-session pacing state (`Session`) under `<state-dir>/pace-guard` using atomic JSON storage and file locking via [`internal/store`](../store/README.md).
- Enforce complexity presets (`quick`, `standard`, `deep`) and execution modes (`standard`, `heavy`, `critical`, `unmonitored`) with configurable time and non-edit call limits.
- Track `edit`, `non_edit`, and `parallel_batch` ticks, resetting pacing baselines on edits and flagging `EXCEEDED` when wall-clock time, non-edit call counts, or consecutive cyclic failures (limit: 3) breach thresholds.
- Generate formatted user proposal statements and structured checkpoint reports when thresholds are exceeded.
- Coordinate 2-round-trip background command liveness monitoring: `pace_watch` persists the watch baseline and returns a host `ProbeGuide`, and `pace_liveness` classifies agent-submitted host observations (`ACTIVE`, `STALLED`, `ZOMBIE`, `EXITED`) without invoking `ps` or reading host files.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `pace_start` | Write (non-idempotent) | Initialize a pacing session with profile/mode thresholds and return a user proposal template. |
| `pace_tick` | Write (non-idempotent) | Record an `edit`, `non_edit`, or `parallel_batch` step and evaluate threshold compliance. |
| `pace_status` | Read-only | Inspect elapsed time and remaining budget without mutating counters. |
| `pace_reset` | Write (idempotent) | Reset timers and counters after user direction, optionally updating thresholds or mode. |
| `pace_watch` | Write (non-idempotent) | Register a watched background command and return host `ProbeGuide` instructions for the agent. |
| `pace_liveness` | Write (non-idempotent) | Evaluate agent-submitted host process/log/artifact observations and classify `ACTIVE`, `STALLED`, `ZOMBIE`, or `EXITED`. |

## Architecture & Storage

<!-- BEGIN GENERATED: diagram:pace-state -->
```mermaid
stateDiagram-v2
    [*] --> OK : pace_start
    OK --> OK : pace_tick (edit resets baseline)
    OK --> EXCEEDED : time / call limit or 3 cyclic failures
    EXCEEDED --> OK : pace_reset (after user direction)
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### States

| State | Description |
| --- | --- |
| `OK` | Execution is within configured time, call, and cyclic-failure budgets. |
| `EXCEEDED` | Execution is paused after exceeding time/call limits or 3 consecutive cyclic failures. |

#### Transitions

| From | To | Trigger & Description |
| --- | --- | --- |
| `[*]` | `OK` | Initializes a new pacing session in the OK state. |
| `OK` | `OK` | Records progress; edit ticks reset the non-edit call and timer baseline. |
| `OK` | `EXCEEDED` | Halts autonomous execution until the user provides direction. |
| `EXCEEDED` | `OK` | Resets timers and counters after explicit user direction. |

</details>
<!-- END GENERATED: diagram:pace-state -->

## Invariants & Security Boundaries

- **Zero host process/FS probing**: Never executes `ps`, `syscall.Kill`, or `os.Stat` on host paths, preserving full distroless and PID-namespace compatibility.
- **Session isolation**: Sessions and watches are keyed by sanitized IDs and stored atomically under `<state-dir>/pace-guard` via [`internal/store`](../store/README.md) (`WriteJSONAtomicRoot`).
- **Path & secret guarding**: `log_path`, `artifact_path`, `command`, and notes are screened with [`internal/guard`](../guard/README.md) (`CheckPathAllowed`, `CheckNoSecrets`).
- **Cyclic failure guard**: Three consecutive cyclic failures trigger an immediate `EXCEEDED` halt regardless of remaining call/time budgets.
- **Deterministic time**: All elapsed-time calculations use [`feature.Clock`](../feature/README.md) for reproducible testing.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | `Feature` implementation (`NewFeature`, `NewFeatureWithDir`) and registration of the 6 `pace_*` tools. |
| [`models.go`](models.go) | Enums (`Profile`, `ExecMode`, `TickKind`, `PaceStatus`, `LivenessState`), `Session`, `ProbeGuide`, observation structs, and tool input/output types. |
| [`tracker.go`](tracker.go) | `Tracker` session persistence, threshold evaluation, cyclic failure tracking, and reset logic. |
| [`report.go`](report.go) | Proposal template and threshold-exceeded/stall report formatting. |
| [`watcher.go`](watcher.go) | Watch baseline persistence (`Watch`, `CheckLiveness`) and locked JSON storage helpers. |
| [`liveness.go`](liveness.go) | Input validation, `ProbeGuide` generation, and pure agent-observation liveness state machine. |
| [`pace_test.go`](pace_test.go) / [`hardening_test.go`](hardening_test.go) | Unit, concurrency, and integration tests covering profiles, ticks, cyclic failures, resets, and 2-round-trip liveness classification. |

## Testing

[`pace_test.go`](pace_test.go) and [`hardening_test.go`](hardening_test.go) use [`internal/testutil`](../testutil/README.md) (`ManualClock`) to verify time/call limit breaches, edit baseline resets, cyclic failure halts, concurrent ticks, and 2-round-trip agent-delegated liveness classification without wall-clock sleeps or subprocesses.
