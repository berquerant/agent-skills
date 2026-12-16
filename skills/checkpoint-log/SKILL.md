---
name: checkpoint-log
description: >-
  Use this skill when recording step-by-step progress, decisions, and verification
  outcomes in the opaque MCP checkpoint ledger at task milestones, or when resuming
  interrupted work. Enforces UUIDv7-keyed append-only entries, full log reading, and
  rapid context recovery for both user and agent.
license: MIT
---

# Checkpoint Log

Use this skill to record progressive execution logs in the opaque MCP-managed checkpoint ledger at each task milestone or step, and to review or recover past context quickly.

It benefits both the user and the agent:
- **For the user**: Clear, persistent visibility into the agent's reasoning, executed actions, and ongoing progress via `checkpoint_read` or `checkpoint_resume` without losing track in long chat transcripts.
- **For the agent**: Reliable, low-cost grounding and context recovery across conversation turns or after token context compaction.

For logical scoping and UUIDv7 identifier conventions, refer to [path-conventions.md](references/path-conventions.md). For detailed entry templates and field conventions, refer to [log-format.md](references/log-format.md).

---

## Prerequisites

- **Required**: Access to the companion MCP server (`agent-skills-mcp`) providing the `checkpoint` toolset (`checkpoint_init`, `checkpoint_append`, `checkpoint_read`, `checkpoint_resume`, `checkpoint_set_status`, `checkpoint_list`). If `agent-skills-mcp` is unavailable, halt and prompt the user to install or connect it rather than managing checkpoint files manually.

---

## Step 1: Resolve Logical Scope or Existing Checkpoint ID

Determine the explicit scope identifiers before creating or resuming a log following [path-conventions.md](references/path-conventions.md):
1. **Determine Explicit Scope & Document Type**:
   - `project`: Explicit project/repository slug (never auto-derived from git).
   - `branch`: Explicit active branch name.
   - `context`: Brief kebab-case task topic (e.g. `doctor-quick`, `refactor-parser`).
   - `doc_type`: `checkpoint` (milestone log), `runbook` (procedure guide), or `report` (investigation/audit report).
2. **Check Existing Logs When Resuming**:
   - If resuming or continuing an ongoing run, call `checkpoint_list` (filtered by `project`, `branch`, `context`) to locate the target UUIDv7 `checkpoint_id` and proceed to Step 4.
   - If starting a new run, proceed directly to Step 2 (`checkpoint_init` issues a new UUIDv7 inside opaque server storage—no host file path is exposed or requires pre-confirmation unless the user explicitly asks to export a Markdown copy into the workspace).

Verify: Explicit `project`, `branch`, `context`, and `doc_type` (or an existing `checkpoint_id`) are resolved.

---

## Step 2: Initialize the Checkpoint Log

Initialize the log using the `checkpoint_init` MCP tool with explicit `project`, `branch`, `context`, `title`, `objective`, and optional `doc_type`. The server allocates an RFC 9562 UUIDv7 `checkpoint_id`, checks content for sensitive patterns, and atomically writes the header per [log-format.md](references/log-format.md).

Record the returned `checkpoint_id` for all subsequent operations in this run.

Verify: `checkpoint_init` returns `created: true` and a valid UUIDv7 `checkpoint_id`.

---

## Step 3: Record Milestone / Step Checkpoints

At each milestone (e.g. at the completion of each step in `explore-plan-execute`, `step-gate`, or other workflows):

1. **Append via MCP**: Call `checkpoint_append` with `checkpoint_id`, `title`, `status` (`COMPLETED`, `FAILED`, `BLOCKED`, or `ADJUSTED`), `actions`, `findings`, `decisions`, and `next_steps` (and optional `step`) following [log-format.md](references/log-format.md).
2. **Notify the user**: In the chat update, briefly note that the milestone has been recorded under `checkpoint_id`.

Verify: The new milestone entry is cleanly appended to the log and reflects verified outcomes and rationale.

---

## Step 4: Context Recovery & Full Reading

When recovering an interrupted task, reviewing full log contents, or recovering from context compaction:

1. **Structured Recovery**: Call `checkpoint_resume` with `checkpoint_id` (or explicit `project`, `branch`, and `context` to resolve the latest UUIDv7) to obtain header metadata, status, latest milestone, and next steps (`include_entries: true` for all steps, `include_body: true` for raw Markdown).
2. **Full Log Reading**: Call `checkpoint_read` with `checkpoint_id` whenever you or the user need the complete raw Markdown document (e.g., for review or exporting to a user-confirmed workspace file).
3. **Verify ground truth**: Check the local git status or environment to confirm the recorded state matches reality, then summarize where the task left off.

Verify: The agent accurately recovers the latest milestone via `checkpoint_resume` or `checkpoint_read` without accessing server storage directly.

---

## Step 5: Mark Task Completion

When the overall task is finished:

1. Call `checkpoint_set_status` with `checkpoint_id` and `status: "COMPLETED"` (or `"ABORTED"`).
2. Append a final milestone entry via `checkpoint_append` summarizing total achievements and final verification.

Verify: The log reflects overall task completion and final verification results.

---

## Guidelines

- **Pass explicit scope identifiers**: Always supply explicit `project`, `branch`, and `context` slugs to `checkpoint_init` and `checkpoint_resume` because the server never invokes `git`.
- **Treat `agent-skills-mcp` checkpoint storage as opaque**: Interact with checkpoints exclusively via `checkpoint_id` (UUIDv7) using `checkpoint_init`, `checkpoint_append`, `checkpoint_read`, `checkpoint_resume`, `checkpoint_set_status`, and `checkpoint_list`. Server paths are never returned; only confirm a file path with the user when exporting a copy to the workspace.
- **Maintain append-only history**: Append new milestone entries without overwriting or deleting prior entries so the audit trail remains intact across sessions.
- **Record both verified facts and rationale**: Document what was executed, what verification showed, and why decisions were made to enable rapid context recovery after compaction.
- **Keep logs sanitized and concise**: Omit API tokens, private keys, and raw log dumps to prevent secret exposure and log bloat.
- **Use portable GitHub-flavored Markdown**: Format logs in standard Markdown so exported copies render cleanly anywhere.
