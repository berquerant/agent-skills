# `internal/pace`

Implements the `pace-guard` MCP feature for edit-paced execution tracking, non-edit tool call budgets, cyclic failure detection, and background process liveness monitoring backing the [`edit-paced-execution`](../../../skills/edit-paced-execution/SKILL.md) skill.

## Responsibilities

- Persist per-session pacing state (`Session`) under `<state-dir>/pace-guard` using atomic JSON storage and file locking via [`internal/store`](../store/README.md).
- Enforce complexity presets (`quick`, `standard`, `deep`) and execution modes (`standard`, `heavy`, `critical`, `unmonitored`) with configurable time and non-edit call limits.
- Track `edit`, `non_edit`, and `parallel_batch` ticks, resetting pacing baselines on edits and flagging `EXCEEDED` when wall-clock time, non-edit call counts, or consecutive cyclic failures (limit: 3) breach thresholds.
- Generate formatted user proposal statements and structured checkpoint reports when thresholds are exceeded.
- Register and inspect background process liveness (`ACTIVE`, `STALLED`, `ZOMBIE`, `EXITED`) via `pace_watch` and `pace_liveness`.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `pace_start` | Write (non-idempotent) | Initialize a pacing session with profile/mode thresholds and return a user proposal template. |
| `pace_tick` | Write (non-idempotent) | Record an `edit`, `non_edit`, or `parallel_batch` step and evaluate threshold compliance. |
| `pace_status` | Read-only | Inspect elapsed time and remaining budget without mutating counters. |
| `pace_reset` | Write (idempotent) | Reset timers and counters after user direction, optionally updating thresholds or mode. |
| `pace_watch` | Write (non-idempotent) | Register or update a watched background process/command for liveness tracking. |
| `pace_liveness` | Read-only | Evaluate a watched process's liveness state (`ACTIVE`, `STALLED`, `ZOMBIE`, `EXITED`). |

## Architecture & Storage

```mermaid
stateDiagram-v2
    [*] --> OK : pace_start
    OK --> OK : pace_tick (edit resets baseline)
    OK --> EXCEEDED : time / call limit or 3 cyclic failures
    EXCEEDED --> OK : pace_reset (after user direction)
```

## Invariants & Security Boundaries

- **Session isolation**: Sessions are keyed by sanitized `pace_id` (default `"default"`) and stored atomically under `<state-dir>/pace-guard` via [`internal/store`](../store/README.md) (`WriteJSONAtomicRoot`).
- **Path & process boundaries**: Both `pace_watch` and every `pace_liveness` sample re-validate `log_path` and `artifact_path` via `guard.CheckPathAllowed` (preventing post-registration symlink TOCTOU metadata leaks), and PID monitoring rejects processes owned by a different OS UID.
- **Cyclic failure guard**: Three consecutive cyclic failures trigger an immediate `EXCEEDED` halt regardless of remaining call/time budgets.
- **Deterministic time**: All elapsed-time calculations use [`feature.Clock`](../feature/README.md) for reproducible testing.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | `Feature` implementation (`NewFeature`, `NewFeatureWithDir`) and registration of the 6 `pace_*` tools. |
| [`models.go`](models.go) | Enums (`Profile`, `ExecMode`, `TickKind`, `PaceStatus`, `LivenessState`), `Session`, and tool input/output types. |
| [`tracker.go`](tracker.go) | `Tracker` session persistence, threshold evaluation, cyclic failure tracking, and reset logic. |
| [`report.go`](report.go) | Proposal template and threshold-exceeded checkpoint report formatting. |
| [`watcher.go`](watcher.go) | Background PID registration, heartbeat inspection, and process liveness classification. |
| [`pace_test.go`](pace_test.go) | Unit and integration tests covering profiles, ticks, cyclic failures, resets, and process watching. |

## Testing

[`pace_test.go`](pace_test.go) uses [`internal/testutil`](../testutil/README.md) (`ManualClock`) to verify time/call limit breaches, edit baseline resets, cyclic failure halts, and liveness classification without wall-clock sleeps.
