# `internal/checkpoint`

Implements the `checkpoint` MCP feature for structured, append-only milestone logging, full log reading, status tracking, and interrupted-task recovery backing the [`checkpoint-log`](../../skills/checkpoint-log/SKILL.md) skill.

## Responsibilities

- Initialize opaque UUIDv7-keyed Markdown checkpoint logs (`<root>/<checkpoint_id>.md`) requiring explicit `project`, `branch`, and `context` identifiers.
- Append numbered milestone entries (`COMPLETED`, `FAILED`, `BLOCKED`, `ADJUSTED`) and update overall task status (`IN_PROGRESS`, `COMPLETED`, `ABORTED`).
- Provide full Markdown reading (`checkpoint_read`) and structured context recovery (`checkpoint_resume`) by UUIDv7 or latest matching `project`/`branch`/`context`.
- List checkpoint logs filtered by project, branch, context, or document type without exposing server storage paths.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `checkpoint_init` | Write (non-idempotent) | Create a new UUIDv7-keyed checkpoint log with header metadata. |
| `checkpoint_append` | Write (non-idempotent) | Append a numbered milestone entry (auto-incrementing step numbers) to a checkpoint log by UUIDv7. |
| `checkpoint_read` | Read-only | Return the full Markdown body and parsed header for a checkpoint log by UUIDv7. |
| `checkpoint_resume` | Read-only | Locate and parse a checkpoint log by UUIDv7 or latest for project/branch/context. |
| `checkpoint_set_status` | Write (idempotent) | Update the header `Status` field (`IN_PROGRESS`, `COMPLETED`, `ABORTED`). |
| `checkpoint_list` | Read-only | Enumerate UUIDv7 checkpoint logs under the configured root directory. |

## Architecture & Storage

```text
<checkpoint-root>/                # default: $XDG_CACHE_HOME/agent-skills-mcp/checkpoints
├── .locks/
└── <uuidv7>.md                   # opaque server-managed Markdown log (mode 0600)
```

## Invariants & Security Boundaries

- **Opaque storage & strict UUIDv7 keys**: `ValidateCheckpointID` rejects non-UUIDv7 inputs (preventing path traversal); server paths and `file://` links are never emitted.
- **Secret protection**: Header and milestone inputs are checked with [`internal/guard`](../guard/README.md) (`CheckNoSecrets`) before persistence.
- **Append-only integrity**: Milestones are appended chronologically under cross-process [`store.FileLock`](../store/README.md) synchronization within `os.OpenRoot`.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | `Feature` implementation (`NewFeature`, `NewFeatureWithDir`) and registration of the 6 `checkpoint_*` tools. |
| [`models.go`](models.go) | `DocType` (`checkpoint`, `runbook`, `report`), status enums, parsed log structs, and tool input/output payloads. |
| [`paths.go`](paths.go) | `NormalizeDocType`, `ValidateCheckpointID`, `List` (with pagination and `os.OpenRoot` `fs.ReadDir`), and internal relative filename resolution. |
| [`writer.go`](writer.go) | `Manager` orchestration for `Init`, atomic `Append`, and `SetStatus` using `store.LockPool` and `os.OpenRoot`. |
| [`parser.go`](parser.go) | `Read`, `Resume`, and Markdown header/milestone parser for deterministic context recovery. |
| [`checkpoint_test.go`](checkpoint_test.go), [`hardening_test.go`](hardening_test.go) | Unit, security, concurrency, and MCP integration tests for UUIDv7 validation, append-only numbering, pagination, bullet safety, and resume parsing. |

## Testing

[`checkpoint_test.go`](checkpoint_test.go) and [`hardening_test.go`](hardening_test.go) test UUIDv7 traversal rejection, multi-step append/read/resume round-trips, zero path leakage, status updates, concurrent appends, and latest-ID resolution with [`internal/testutil`](../testutil/README.md).
