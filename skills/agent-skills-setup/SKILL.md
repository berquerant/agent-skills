---
name: agent-skills-setup
description: >-
  Use this skill when initializing an AI agent session or starting a task to check
  workspace capabilities and adopt a minimal runtime trigger table for cross-cutting
  operational protocols. Replaces verbose rule pasting with on-demand skill loading.
license: MIT
---

# Agent Skills Setup

Bootstrap workspace awareness and enforce cross-cutting operational protocols on demand without bloating startup context.
Instead of pasting static rules into system prompts, use this lightweight router to load protocol skills only when their runtime triggers fire.

---

## Prerequisites

- Interactive AI agent session with access to workspace and repository tools.
- Core protocol skills installed in the same skill scope.
- **Required for core protocol skills**: `agent-skills-mcp` server for snippet, cache, checkpoint, task-DAG, and pacing management (`command-snippet`, `command-cache`, `cli-command-splitter`, `snippet-review`, `checkpoint-log`, `task-dependency-pipeline`, `edit-paced-execution`, and repo-local `repo-health-audit` and `skill-modernize`), plus standalone `agent-skills-lint` CLI for `skill-review`. If unavailable when a required skill triggers, halt and prompt the user to install or connect it.

---

## Step 1: Check Workspace & Capabilities

Inspect the minimal execution context before starting work:

1. **Workspace**: Note the repository root, current branch, and dirty files (`git status`).
2. **Tools & MCP**: Verify `agent-skills-mcp` and notification tools/MCPs are connected, inspect deferred schemas if needed, and note existing reusable or `project: "global"` snippets via `snippet_list` for efficient exploration and execution.
3. **Boundaries**: Note sandbox limits and never modify or expose protected configs (`.git/config`, hooks, shell rc) or secrets (`.env*`, `*.pem`, `*.key`).

Verify: Workspace state, available tools, and protected boundaries are identified.

---

## Step 2: Enforce Runtime Trigger Table

Adopt the following table as **mandatory runtime gates** for the entire session.
Whenever a condition applies, load and follow the target skill's `SKILL.md` before acting rather than relying on memory (keeping startup context minimal while enforcing the active protocol):

| Trigger (Before Acting) | Required Skill(s) |
|---|---|
| Running shell commands (check via `snippet_list` / `snippet_check_inline`; extract when `should_extract: true`, approval friction, or batching applies) | `command-snippet` → `snippet-review` |
| High-cost or remote read-only fetches (platform APIs, `gh`/`glab`, registry/remote queries, completed CI logs) | `command-cache` |
| Diagnosing issues, auditing behavior, or evaluating technical claims | `evidentiary-inquiry` |
| Mutating files, configs, or state on non-trivial tasks | `explore-plan-execute` (`scrutinize` mode if high-risk) |
| Drafting commits, PRs/MRs, or review replies | `change-message` / `review-discussion` |
| Elevated/approval action (preceding step), blocker, or task completion | `user-notification` |

Verify: All six runtime triggers are adopted as active pre-action gates.

---

## Step 3: Prevent Gate Drift During Execution

Maintain strict adherence across multi-turn sessions by checking these seven boundaries immediately before acting:

1. **Pre-Output Check**: Format navigable file paths, workspace targets, and web URLs as clickable, reliable Markdown links (`[label](target)` using `file://` URIs, workspace-root-resolved paths, or complete HTTPS URLs—avoiding cwd-dependent relative paths and redundant parenthetical raw strings). Keep trailing punctuation outside the link, preserve exact characters unescaped, and output unadorned paths/URLs in plain-text or shell contexts.
2. **Pre-Shell Check**: Call `snippet_list` to reuse existing helpers and `snippet_check_inline` on the intended command; when `should_extract: true` or approval friction applies, follow `command-snippet` (read-only local inspection may instead be split into short commands).
3. **Pre-Fetch Check**: Before high-cost or remote read-only fetches (platform APIs, `gh`/`glab`, registry/remote queries), follow `command-cache`: call `cache_get` first and store only idempotent, exit-`0` raw upstream fetch results (before local filters such as `grep`/`jq`) via `cache_set` with explicit TTLs.
4. **Pre-Investigation Check**: Use `evidentiary-inquiry` before diagnosing root causes or evaluating technical claims.
5. **Pre-Edit Check**: Confirm whether the task is non-trivial before mutating files; plan and obtain approval via `explore-plan-execute` (`standard` or `scrutinize` mode).
6. **Pre-Commit / Pre-PR Check**: Draft commit messages, PR descriptions, and review replies with `change-message` and `review-discussion`.
7. **Pre-Approval & Pre-Finish Check**: Dispatch `user-notification` in a standalone preceding step before approval prompts and before concluding (pairing any `command-snippet` Pre-Execution Notice with the notification tool call in Turn N, then executing in Turn N+1).

Do not rationalize skipping a gate because a task feels small or urgent—the trigger table overrides ad-hoc shortcuts.

Verify: Pre-action checks are bound to every output, shell call, remote fetch, investigation, edit, commit/PR, approval, and completion.

---

## Guidelines

- **Keep links clickable, viable, and uncluttered**: Present navigable paths and URLs as `[label](target)` with resolvable targets and clear labels (e.g., file basename or short title), falling back to plain paths in non-Markdown contexts.
- **Load on demand, not upfront**: Read a protocol skill's `SKILL.md` only when its trigger fires.
- **No silent improvisation**: If a required skill cannot be loaded, report the gap instead of guessing its rules.
- **Never skip gates for convenience**: Do not bypass thresholds or omit notifications under time pressure.
- **Keep startup prompts minimal**: Reference this skill and high-level action categories rather than duplicating thresholds.
- **Atomic execution**: Never yield a plain-text turn between a Pre-Execution Notice and its execution tool call (either pair Notice + `user-notification` in Turn N and execute in Turn N+1, or emit Notice + execute in the same turn when no notification tool is used).
- **Platform agnostic**: Apply these triggers consistently across any agent harness.
- **Opaque MCP storage**: Manage `agent-skills-mcp` state exclusively via its MCP tools—never read or modify `$XDG_STATE_HOME/agent-skills-mcp`, `$XDG_CACHE_HOME/agent-skills-mcp`, or the container `/data` volume directly.
