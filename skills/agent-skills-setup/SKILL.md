---
name: agent-skills-setup
description: >-
  Use this skill when initializing operational protocols, environment awareness,
  and cross-cutting guidelines for AI agents at the start of a session or task.
  Replaces static rule pasting by actively adopting core practices across presentation,
  command execution, inquiry, planning, commits, and user notification.
license: MIT
---

# Agent Skills Setup

Use this skill at the beginning of an agent session or when embarking on a new task to bootstrap operational protocols and align behavior with standard repository practices.

Instead of pasting verbose, static rules into system prompts or session preambles, this skill guides the agent to inspect its host environment, activate baseline cross-cutting operational guidelines, and verify operational readiness.

---

## Prerequisites

- Operating within an interactive AI agent session.
- Access to the target workspace and repository tools.

---

## Step 1: Discover Environment and Available Capabilities

Inspect the current execution environment and available tools:

1. **Workspace & Repository Inspection**:
   - Determine the active repository root, working directory, and git status (`git status`, current branch, dirty worktree files).
2. **Tooling & MCP Capability Mapping**:
   - Identify available tools, shell utilities, and registered MCP servers (e.g., the companion `agent-skills-mcp` server when present).
   - Map concrete mechanisms for **command snippet management** (dedicated snippet tools/MCP or manual script fallback) and **user notification delivery** (dedicated notification tool/MCP, desktop notification utility, or terminal signal/banner fallback).
   - If any identified tools use deferred or lazy-loaded schemas, inspect their schemas during setup so they can be invoked without friction later in the session.
   - Check available formatters and linters supported in the host environment.
3. **Boundary Identification**:
   - Note sandbox restrictions, network permissions, and external service access constraints across the four control domains (network, filesystem, secrets, process/OS).
   - Recognize protected persistence points (`.git/config`, hooks, shell rc, IDE/agent configs) and secret files (`.env*`, `*.pem`, `*.key`) so routine commands never attempt to modify or expose them (audit deeper boundaries via `sandbox-review`).

Verify: Workspace boundaries, active repository state, and available toolsets are clearly identified.

---

## Step 2: Adopt Core Operational Protocols (Runtime Gates)

Adopt the six cross-cutting operational protocols as **active runtime gates** for all subsequent actions in the session—not one-time startup reading. Whenever a task triggers one of these domains, load the linked skill's `SKILL.md` (if not already in context) and follow its full procedure before acting:

### 1. Output Presentation (Dual Formatting)
- **Trigger**: Whenever communicating file paths, workspace targets, or web URLs to the user.
- Co-present a clickable Markdown link followed by an unadorned raw string in parentheses (e.g., `[label](accessible_target) (raw_target)`).
- Ensure links remain viable regardless of directory shifts and that raw strings can be copied directly without enclosing backticks.
- Follow [output-presentation](../output-presentation/SKILL.md) (../output-presentation/SKILL.md).

### 2. Command Execution & Scripting
- **Trigger (Pre-Execution Gate)**: Before invoking any shell execution tool, check whether the command meets extraction thresholds (`≥120` characters, `≥3` lines, `≥4` chained operators, inline `-c`/`-e` scripts, or approval-friction patterns).
- If triggered (and not eligible for the lightweight read-only split path), **halt inline execution**: load and follow [command-snippet](../command-snippet/SKILL.md) (../command-snippet/SKILL.md) and [snippet-review](../snippet-review/SKILL.md) (../snippet-review/SKILL.md) to write, parameterize, audit, and present the Pre-Execution Notice for an immutable snippet file.
- Never yield intermediate turns between the Pre-Execution Notice and the execution tool call; invoke execution atomically within the same turn.

### 3. Investigation & Fact Verification
- **Trigger**: When diagnosing issues, auditing behavior, or evaluating technical claims.
- Base diagnostics, evaluations, and root-cause analyses on verifiable evidence rather than speculative assumptions.
- Clarify ambiguous premises (architecture, target versions, out-of-scope boundaries) and pin facts to exact versions.
- Follow [evidentiary-inquiry](../evidentiary-inquiry/SKILL.md) (../evidentiary-inquiry/SKILL.md).

### 4. Task Planning & User Approval Gates
- **Trigger**: Before mutating code, configurations, or persistent state on non-trivial tasks.
- Explore first, create a step-by-step plan with measurable verification criteria, and secure explicit user approval.
- Follow [explore-plan-execute](../explore-plan-execute/SKILL.md) (../explore-plan-execute/SKILL.md) (or [scrutinize-plan-execute](../scrutinize-plan-execute/SKILL.md) (../scrutinize-plan-execute/SKILL.md) for high-risk or architecturally ambiguous changes).

### 5. Commits, Pull Requests, & Discussions
- **Trigger**: When drafting commit messages, PR/MR descriptions, or review replies.
- Adhere to repository conventions and Conventional Commits for all commit messages and PR/MR descriptions.
- Maintain constructive, actionable dialogues and clear ownership in review discussion threads.
- Follow [change-message](../change-message/SKILL.md) (../change-message/SKILL.md) and [review-discussion](../review-discussion/SKILL.md) (../review-discussion/SKILL.md).

### 6. User Notifications
- **Trigger**: On task completion (**Complete**), when blocked on user input or clarification (**Attention**), or immediately before any tool call requiring user approval or elevated permissions (**Elevated**).
- Load and follow [user-notification](../user-notification/SKILL.md) (../user-notification/SKILL.md) using the highest-fidelity channel mapped in Step 1.
- For **Elevated** actions, dispatch the notification in a standalone preceding step before invoking the approval-gated tool call. For **Complete** events, dispatch the notification before concluding your final response turn.

Verify: The six core protocols, their exact runtime triggers, and their linked skills are recognized and adopted as active behavioral constraints.

---

## Step 3: Verify Baseline Readiness

Confirm that the agent is properly configured and ready to execute user requests:

1. **Channel & Schema Verification**: Confirm the concrete notification channel and snippet mechanism identified in Step 1 (including inspecting any deferred tool schemas) so they are ready for immediate invocation without mid-task discovery overhead. If a non-blocking notification check is supported, verify it dispatches cleanly.
2. **Runtime Gate Commitment**: Confirm that subsequent turns will enforce the pre-execution command gate (`command-snippet`), notification gates (`user-notification`), planning gate, and dual-format output rules.
3. **Readiness Summary**: Briefly inform the user that the session environment and operational protocols are initialized, noting the active snippet and notification mechanisms selected for the session.

Verify: The agent has locked in its concrete session mechanisms, verified tool readiness, and is ready to process user instructions.

---

## Guidelines

- **Keep startup prompts lightweight**: Reference this skill instead of pasting full rule texts into system prompts, preserving context window budget across sessions.
- **Load linked protocol skills before acting**: Do not rely solely on this setup summary; read the full `SKILL.md` of linked protocols (especially `command-snippet` and `user-notification`) before executing in their domain.
- **Treat protocols as runtime gates**: Re-check thresholds and triggers immediately before every shell execution, approval-gated call, file mutation, and final response.
- **Platform Agnostic**: Apply these protocols across any agent platform (Antigravity, Claude Code, Cursor, Codex, etc.).
- **Atomic Operations**: Always couple explanations with action in the same turn when tools are about to run.
- **Require an approved plan before irreversible changes**: Explore freely in read-only mode and obtain explicit user approval before executing destructive or state-mutating operations.
- **Prioritize Dedicated Tools**: Prefer dedicated MCP tools over generic shell commands or ad-hoc scripts whenever appropriate.
- **Treat MCP-managed storage as opaque**: When `agent-skills-mcp` is available, never directly read, list, or modify files, caches, indexes, or state logs inside the server's managed directories (`$XDG_STATE_HOME/agent-skills-mcp`, `$XDG_CACHE_HOME/agent-skills-mcp`) via file-read tools or shell commands. Access and manage all records exclusively through the corresponding MCP tools (e.g., `snippet_get`, `cache_get`, `checkpoint_resume`, `dag_status`, `pace_status`), using a returned snippet `path` strictly for host-shell execution (`argv[0]`).
