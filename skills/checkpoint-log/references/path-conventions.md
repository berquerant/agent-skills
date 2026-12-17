# Checkpoint & Artifact Scoping Conventions

This document specifies the logical scoping identifiers, opaque UUIDv7 ledger keys, and optional workspace export naming conventions for checkpoint logs, procedure guides (runbooks), and reports managed by `checkpoint-log` and related workflows.

---

## 1. Logical Scoping & Opaque UUIDv7 Ledger

`agent-skills-mcp` (`checkpoint` toolset) stores all checkpoint logs, runbooks, and reports inside an **opaque flat UUIDv7 ledger** under `--checkpoint-root` (never exposing server file paths or `file://` links to callers):

```text
<checkpoint-root>/<checkpoint_id>.md   # opaque server-managed storage (mode 0600)
```

### Required Logical Identifiers

Every `checkpoint_init` call requires explicit logical scoping fields (git-based auto-derivation is not supported):

| Field | Description | Examples & Conventions |
|---|---|---|
| `project` | Explicit project / repository slug | Short repository identifier (e.g. `agent-skills`). |
| `branch` | Explicit active branch or worktree slug | Branch name sanitized for safety (`/` replaced with `-`, e.g. `main`, `feat-checkpoint-log`). For detached HEAD, pass the short commit hash. |
| `context` | Specific task or topic slug | Short kebab-case identifier describing the concrete objective or issue (e.g. `doctor-quick`, `auth-token-leak`, `refactor-parser`). |
| `doc_type` | Document type classification | `checkpoint` (default milestone log), `runbook` (procedure guide), or `report` (investigation/audit report). |
| `checkpoint_id` | Server-allocated RFC 9562 UUIDv7 key | Returned by `checkpoint_init` and `checkpoint_list` (e.g. `0196a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b`). |

---

## 2. Supported Document Types

| Document Type (`doc_type`) | Typical Use Cases | Optional Workspace Export Name |
|---|---|---|
| **`checkpoint`** | Step-by-step milestone execution records, decision tracking, and context recovery anchors. | `checkpoint-<context>.md` |
| **`runbook`** | Step-by-step operational runbooks, migration steps, reproduction procedures, or deployment guides. | `runbook-<context>.md` |
| **`report`** | Investigation findings, code/project audit summaries, doctor diagnostic outputs, or security assessments. | `report-<context>.md` |

---

## 3. MCP Ledger Operations & Discovery

`agent-skills-mcp` handles UUIDv7 allocation, locking, atomic persistence, and path confinement automatically under `--checkpoint-root`:

- **Initialization (`checkpoint_init`)**: Requires explicit `project`, `branch`, `context`, `title`, and `objective`, and allocates a fresh RFC 9562 UUIDv7 `checkpoint_id` (plus `previous_checkpoint_id` when an earlier generation exists for the same scope). No upfront file path confirmation is needed; confirm a target path with the user **only** when exporting a copy into the workspace.
- **Discovery (`checkpoint_list`)**: Filter by optional `project`, `branch`, `context`, `doc_type`, and `limit` (default 20, max 100). Results are sorted by `UpdatedAt` (RFC 3339 UTC) descending, then `CheckpointID` descending.
- **Inspection & Resumption (`checkpoint_read` / `checkpoint_resume`)**: Call `checkpoint_read` with a `checkpoint_id` to fetch the full Markdown body and parsed header, or `checkpoint_resume` (by `checkpoint_id` or latest matching explicit `project`/`branch`/`context`) to recover completed steps, unresolved entries, and next actions without accessing server storage directly.

---

## 4. Sanitization & Generation Rules

- **Slug Normalization (`SanitizeSlug`)**: Characters outside `[a-zA-Z0-9_-]` in `project`, `branch`, and `context` are replaced with `-`, leading/trailing `-` and `_` are trimmed, empty results are rejected, and slugs are capped at 128 bytes.
- **No Generation Collisions**: Starting a new run for the same scope allocates a fresh UUIDv7 `checkpoint_id` rather than overwriting past generations.
- **Resuming Within a Generation**: When continuing an in-progress task session, append to the active `checkpoint_id` via `checkpoint_append` rather than creating a new UUIDv7 generation, unless the user explicitly requests starting a new run.
