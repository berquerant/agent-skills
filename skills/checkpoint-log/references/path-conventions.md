# Checkpoint & Artifact Path Conventions

This document specifies the path resolution and generation-managed file naming conventions for checkpoint logs, procedure guides (runbooks), and reports managed by `checkpoint-log` and related workflows.

---

## 1. Directory Structure Overview

All artifact files (checkpoint logs, runbooks, reports) are stored in a hierarchical, context-scoped directory structure under the designated storage root:

```text
<root>/<project>/<branch>/<context>/<doc_type>-<timestamp>.md
```

### Path Components

| Component | Description | Resolution Method & Examples |
|---|---|---|
| `<root>` | Base storage directory | Base directory configured in the environment or explicitly confirmed by the user. |
| `<project>` | Project / repository identifier | Top-level repository directory name (e.g. `basename $(git rev-parse --show-toplevel)`). Example: `agent-skills`. |
| `<branch>` | Active git branch or worktree | Current branch name sanitized for filesystem safety (`/` replaced with `-`). Example: `main`, `feat-checkpoint-log`. If detached HEAD, use the short commit hash. |
| `<context>` | Specific task or topic slug | Short, kebab-case identifier describing the concrete objective or issue. Example: `doctor-quick`, `auth-token-leak`, `refactor-parser`. |
| `<doc_type>` | Document type classification | Standard document category: `checkpoint` (milestone log), `runbook` (procedure guide), `report` (investigation/audit report). |
| `<timestamp>` | Generation timestamp | ISO-compact local timestamp: `YYYYMMDD-HHMMSS` (e.g. `20261019-130500`). Ensures immutable generation tracking across multiple runs. |

---

## 2. Supported Document Types

| Document Type | Filename Pattern | Typical Use Cases |
|---|---|---|
| **Checkpoint Log** | `checkpoint-<YYYYMMDD-HHMMSS>.md` | Step-by-step milestone execution records, decision tracking, and context recovery anchors. |
| **Runbook / Procedure** | `runbook-<YYYYMMDD-HHMMSS>.md` | Step-by-step operational runbooks, migration steps, reproduction procedures, or deployment guides. |
| **Report** | `report-<YYYYMMDD-HHMMSS>.md` | Investigation findings, code/project audit summaries, doctor diagnostic outputs, or security assessments. |

---

## 3. MCP Path Resolution & Generation Discovery

`agent-skills-mcp` (`checkpoint` toolset) handles directory creation, timestamping, locking, and path confinement automatically under `--checkpoint-root`:

- **Opaque UUIDv7 Ledger**: `checkpoint_init` requires explicit `project`, `branch`, and `context` identifiers and allocates an RFC 9562 UUIDv7 `checkpoint_id` inside opaque server storage (never exposing server file paths). Use `checkpoint_read` / `checkpoint_resume` / `checkpoint_list` to inspect logs; confirm a file path with the user only when exporting a copy into the workspace.
- **Discovery & Resumption**: Call `checkpoint_list` (filtered by `project`, `branch`, `context`, or `doc_type`) to discover existing generations sorted chronologically by their `YYYYMMDD-HHMMSS` timestamps, and `checkpoint_resume` to read header metadata, status, and entries without accessing the checkpoint storage directory directly.

---

## 4. Sanitization & Safety Rules

- **Filesystem Safety**: Characters outside `[a-zA-Z0-9_-]` in `<project>`, `<branch>`, and `<context>` are normalized to `-` or `_` by the server.
- **No Path Collisions**: Never overwrite past generation files. Starting a new run for the same context creates a fresh file with a new timestamp.
- **Resuming Within a Generation**: When continuing an in-progress task session, append to the active generation via `checkpoint_append` rather than creating a new timestamped file, unless the user explicitly requests starting a new generation.
