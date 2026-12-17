# Checkpoint Log Format Specification

This document defines the structure, rendered Markdown format, and field guidelines for checkpoint logs managed by `agent-skills-mcp` (`checkpoint_init`, `checkpoint_append`, `checkpoint_read`, `checkpoint_resume`, `checkpoint_set_status`, `checkpoint_list`). The server generates and appends these Markdown blocks atomically inside opaque UUIDv7 storage; use Section 4 and Section 5 to author clean, sanitized tool inputs. For logical scoping and UUIDv7 ledger conventions, refer to [path-conventions.md](path-conventions.md).
Record file paths, locations, and targets as accessible Markdown links (or unadorned raw strings where plain-text logs are required).

---

## 1. File Structure Overview

A checkpoint log file consists of two parts:
1. **Header Block**: Task metadata, UUIDv7 identifier, objective, and UTC creation timestamp.
2. **Sequential Entries**: Chronological log entries appended at the end of each milestone or step.

---

## 2. Header Block Template

`checkpoint_init` writes the following header block at the top of the log file:

```markdown
# Task Checkpoint Log: <Short Task Title>

- **Checkpoint ID**: `<uuidv7>`
- **Doc Type**: `<checkpoint | runbook | report>`
- **Created**: <YYYY-MM-DD HH:MM:SS>
- **Project**: `<project_name>`
- **Branch**: `<branch_name>`
- **Context**: `<task_context_slug>`
- **Objective**: <One-sentence summary of the task objective>
- **Status**: IN_PROGRESS

---
```

---

## 3. Step Checkpoint Entry Template

`checkpoint_append` appends an entry in the following format whenever a step or milestone is completed:

```markdown
## [<YYYY-MM-DD HH:MM:SS>] Step <N>: <Step Title>

- **Status**: COMPLETED | FAILED | BLOCKED | ADJUSTED
- **Executed Actions**:
  - <Concrete actions taken, files edited, or commands run>
- **Verification & Findings**:
  - <Exact command used, exit code, test results, or observed facts>
- **Decisions & Rationale**:
  - <Why a specific choice was made, trade-offs considered, or obstacles encountered>
- **Next Step**:
  - <Next planned step or awaiting user approval>

---
```

---

## 4. Entry Field Guidelines

| Field | Purpose | Guidelines |
|---|---|---|
| **Timestamp** | Chronological ordering | Rendered in UTC timestamp format (`YYYY-MM-DD HH:MM:SS`, e.g. `2026-10-13 15:30:00`). |
| **Status** | State of the step | Use standard keywords: `COMPLETED` (success), `FAILED` (verification failed), `BLOCKED` (waiting for user input/external dependency), `ADJUSTED` (plan modified). |
| **Executed Actions** | Action log | List modified files and key commands concisely. |
| **Verification & Findings** | Verifiable evidence | Record actual test/linter outcomes, exit codes, and key findings. Separate raw facts from interpretation. |
| **Decisions & Rationale** | Cognitive context | Explain *why* a particular direction was chosen or how an unexpected problem was handled. This is critical for future context re-anchoring. |
| **Next Step** | Forward momentum | State what should happen next so resumption is instantaneous. |

---

## 5. Information Safety Rules

- **No Secrets**: Never write API keys, tokens, passwords, or personal credentials into the log.
- **No Massive Dumps**: Avoid dumping entire file contents, huge stack traces, or compiler logs. Summarize error messages or link to local log files instead.
- **Preserve Append-Only Integrity**: Always append to the end of the file. Do not rewrite, reorder, or delete prior milestone entries unless explicitly correcting historical inaccuracies upon user request.
