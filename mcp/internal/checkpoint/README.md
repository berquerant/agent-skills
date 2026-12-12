# `internal/checkpoint`

Implements the `checkpoint` MCP feature for structured, append-only milestone logging, status tracking, and interrupted-task recovery backing the [`checkpoint-log`](../../../skills/checkpoint-log/SKILL.md) skill.

## Responsibilities

- Resolve context-scoped log paths following `<root>/<project>/<branch>/<context>/<doc_type>-<timestamp>.md` (auto-deriving `project` and `branch` via [`internal/pathutil`](../pathutil/README.md) when omitted).
- Support `propose_only` path previewing before writing to disk so agents can obtain explicit user path confirmation.
- Initialize Markdown header blocks, append numbered milestone entries (`COMPLETED`, `FAILED`, `BLOCKED`, `ADJUSTED`), and update overall task status (`IN_PROGRESS`, `COMPLETED`, `ABORTED`).
- Parse existing logs to recover completed milestones, unresolved steps, and next actions (with optional full history or raw Markdown body).
- List checkpoint logs filtered by project, branch, context, or status.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `checkpoint_init` | Write (non-idempotent) | Preview (`propose_only=true`) or create a context-scoped checkpoint Markdown file with header metadata. |
| `checkpoint_append` | Write (non-idempotent) | Append a numbered milestone entry (auto-incrementing step numbers) to an existing log file. |
| `checkpoint_resume` | Read-only | Locate and parse a checkpoint log by path or latest generation for context recovery. |
| `checkpoint_set_status` | Write (idempotent) | Update the header `Status` field (`IN_PROGRESS`, `COMPLETED`, `ABORTED`). |
| `checkpoint_list` | Read-only | Enumerate checkpoint logs under the configured root directory. |

## Architecture & Storage

```text
<checkpoint-root>/                # default: $XDG_CACHE_HOME/agent-skills-mcp/checkpoints
└── <project>/
    └── <branch>/
        └── <context>/
            └── <doc_type>-<YYYYMMDD-HHMMSS>.md   # checkpoint | runbook | report
```

## Invariants & Security Boundaries

- **Root containment**: `ResolveRelativeWithinRoot` rejects paths outside the configured checkpoint root, non-`.md` targets, and sensitive paths via [`internal/guard`](../guard/README.md) (`CheckPathAllowed`).
- **Secret protection**: Header and milestone inputs are checked with `guard.CheckNoSecrets` before persistence.
- **Append-only integrity**: Milestones are appended chronologically under cross-process [`store.FileLock`](../store/README.md) synchronization; Markdown link references are formatted via `pathutil.FormatMarkdownLink`.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | `Feature` implementation (`NewFeature`, `NewFeatureWithDir`) and MCP tool registration (with 256 KiB output cap for `checkpoint_resume`). |
| [`models.go`](models.go) | `DocType` (`checkpoint`, `runbook`, `report`), status enums, parsed log structs, and tool input/output payloads. |
| [`paths.go`](paths.go) | `NormalizeDocType`, `ResolveRelativeWithinRoot`, and `FindLatestGeneration`. |
| [`writer.go`](writer.go) | `Manager` orchestration for `Init`, `Append`, `SetStatus`, `Resume`, and `List` using `store.LockPool` and `os.OpenRoot`. |
| [`parser.go`](parser.go) | Markdown header and milestone entry parser for deterministic context recovery. |
| [`checkpoint_test.go`](checkpoint_test.go) | Unit and integration tests for path containment, append-only numbering, status transitions, and resume parsing. |

## Testing

[`checkpoint_test.go`](checkpoint_test.go) tests path traversal rejection, `propose_only` previews, multi-step append/resume round-trips, status updates, and generation discovery with [`internal/testutil`](../testutil/README.md) (`ManualClock`).
