---
name: command-snippet
description: >-
  Use this skill when executing complex, chained, or multi-line shell commands, normalizing CLI arguments, or constraining operational scope. Converts inline commands into documented, parameterized snippet files and audits them via snippet-review before execution.
license: MIT
---

# Command Snippet

Convert long, chained, or approval-friction shell commands into immutable, documented, parameterized snippets audited by `snippet-review` before execution.

Load references on demand:
- [approvable-patterns.md](references/approvable-patterns.md): design patterns for Step 3 parameterization and scope constraints.
- [staging-and-execution.md](references/staging-and-execution.md): 3-layer multi-repo scoping, Go `buildid` staging, and notice/execution topologies for Steps 2 and 6.
- [examples/README.md](references/examples/README.md): standalone catalog templates (load only the matching file):
  - PR/CI: [gh-pr-list.md](references/examples/gh-pr-list.md), [gh-pr-merge.md](references/examples/gh-pr-merge.md), [gh-pr-checks.md](references/examples/gh-pr-checks.md), [gh-main-ci.md](references/examples/gh-main-ci.md).
  - Worktrees: [git-worktree-setup.md](references/examples/git-worktree-setup.md), [git-worktree-rebase.md](references/examples/git-worktree-rebase.md), [git-worktree-push.md](references/examples/git-worktree-push.md), [git-worktree-cleanup.md](references/examples/git-worktree-cleanup.md).
  - Runners: [uv-run-pytest.md](references/examples/uv-run-pytest.md), [mise-run-task.md](references/examples/mise-run-task.md).

---

## Prerequisites

- An intended shell command to evaluate and execute.
- **Required**: `agent-skills-mcp` (`snippet-manager`: `snippet_check_inline`, `snippet_create`, `snippet_get`, `snippet_list`, `snippet_record_invocation`, `snippet_deprecate`, `snippet_cleanup`). If unavailable, halt and ask the user to install or connect it rather than managing snippet files manually.

---

## Step 1: Evaluate Inline Command

Call `snippet_check_inline` with `command` (and optional `language`). It checks structural thresholds (≥4 chained commands, ≥120 chars, ≥3 lines, inline `-c`/`-e` scripts) and AST complexity.

- If `should_extract` is `true` or approval-friction patterns apply (infix variables, trailing target files, broad CLI scope), halt inline execution and proceed to Step 2.
- If `cache_hint` is returned (e.g., remote fetch piped to local filter), split the raw upstream fetch for `command-cache` before filtering locally.
- **Lightweight read-only path**: For strictly local, read-only, side-effect-free inspection, split into simple `<120`-character commands first; escalate to snippets when reuse or persistent read approval is valuable.

Verify: The command is evaluated against avoidance thresholds and extraction is confirmed (or cleanly split).

---

## Step 2: Check Existing Snippets & Scope

1. Search active project and `project: "global"` snippets via `snippet_list` (defaults to `detail: "compact"`; pass `detail: "full"` or an `expr-lang` `filter` when needed).
2. Inspect/verify any existing snippet exclusively via `snippet_get` (pass explicit `project`, `branch`, `scope`; returns compact selected-version metadata, `body`, `temp_script_path`, and `pre_execution_notice`, with opt-in `include_history` / `include_invocations`).
3. Choose `one-off` or `reusable` with explicit `project` and `branch` slugs (for multi-repo layering and fixed-prefix staging paths, see [staging-and-execution.md](references/staging-and-execution.md)).

Verify: Existing helpers are checked, scope (`one-off`/`reusable`), `project`, and `branch` are chosen.

---

## Step 3: Design Parameterized, Hardened Interface

Follow [approvable-patterns.md](references/approvable-patterns.md) (and [examples/README.md](references/examples/README.md) when matching a catalog pattern):

1. **CLI args over env vars**: Expose variable inputs as `$1`, `$2`, or flags—never ambient environment variables.
2. **No `eval` or dynamic dispatch**: Bind fixed commands/subcommands with option arrays (`opts=("-v" "$1"); grep "${opts[@]}" -- "$2"`). Never dispatch `"$1"` or `git -C "$1" "$2"`.
3. **Right-align variables & encapsulate directory**: Validate and `cd -- "${target_dir:?}"` inside the script rather than relying on tool-specific flags; keep dynamic variables trailing.
4. **Atomic task scope & self-descriptive naming**: Encapsulate one logical milestone (never wrap isolated single commands) with clear names (e.g., `rebase_and_test_worktree`, not `run`/`helper`).
5. **Curry fixed targets**: Curry single target files for persistent read approval and fixed multi-target lists into zero-arg batch monitor snippets. For arbitrary runners (`uv run`, `mise run`, `npm run`, `docker run`), hardcode the inner executable or task name.
6. **Hardening**: Include `set -euo pipefail`, `${1:?message}` guards, and target-existence checks.

Verify: All inputs use explicit trailing CLI args, commands/subcommands are fixed, directory checks are encapsulated, and hardening guards are present.

---

## Step 4: Add Documentation Header

Begin every snippet with a header documenting **Description**, **Arguments**, **Usage**, and **Prerequisites**:

```bash
#!/usr/bin/env bash
# Description: Brief purpose of the snippet.
# Arguments:   $1 - target_dir (path to target directory)
# Usage:       /tmp/agent-skills-snippets/<staged-path>.sh /path/to/dir
# Prerequisites: git
```

Verify: Header covers Description, Arguments, Usage, and Prerequisites.

---

## Step 5: Save, Audit & Consultation Gate

1. **New or revised snippet**: Call `snippet_create` with explicit `project`, `branch`, base `name` (never append `_vN`), `code`, `language` (`bash`/`sh`/`zsh`/`mksh`/`go`/`python`), `scope`, and `purpose`. `snippet_create` validates naming, headers/hardening, secrets, language immutability, and runs `snippet_audit` atomically (also invoked directly via `snippet-review`). It stores an immutable `0400` version and auto-deprecates prior versions.
2. **Reused snippet**: Confirm `snippet_get` returned `valid: true`.
3. **Complexity gate**:
   - **Level 1 / 2**: Auto-cleared; proceed directly to Step 6.
   - **Level 3 / 4** (`action_required: "simplify_or_consult"`): Simplify first and retry `snippet_create`. Only if irreducible, pause via `snippet-review` consultation gate (1: split, 2: proceed with `allow_complex: true`, 3: abandon).

Verify: Snippet is saved or verified (`valid: true`, `0400`) and cleared for execution.

---

## Step 6: Stage, Emit Pre-Execution Notice & Execute

Follow [staging-and-execution.md](references/staging-and-execution.md) for owner-only (`0700`) staging and Go `buildid` verification:

1. Stage verified `body` atomically at `temp_script_path` (`0500` for `.sh`/`.py`; `0400` source + reproducible `build_command` -> `0500` binary for `.go`).
2. Emit the 5-line notice from `pre_execution_notice` (linking staged script and all affected/argument paths as clickable `file://` links; keep backticked verbatim invocation path matching approval prompt):

   ```markdown
   ### 📋 Snippet Pre-Execution Notice

   - **Script**: [<project>/<branch>/<scope>/<name> v<version>](<file:///tmp/agent-skills-snippets/<staged>>) (Audit: Level <N> <Rating>)
   - **Invocation**: `/tmp/agent-skills-snippets/<staged-exec> [args...]`
   - **Purpose**: <Concrete purpose>
   - **Arguments**: <`$1` (`name`): [basename](<file:///path>) — meaning; or "None">
   - **Side-Effects & Safety**: <Read-only / Write / Destructive; targets & reversibility>
   ```

3. **Execute without yielding the turn**: Pair Notice + shell call in one turn (or Notice + `user-notification` in Turn N, then shell call in Turn N+1). Invoke the staged executable directly—no `bash`/`sh`/`python3`/`go run` prefixes and no chained `chmod`.
4. Check exit code and output, then call `snippet_record_invocation` with `project`, `branch`, `name`, `version`, `args`, `exit_code`, and optional `duration_ms`/`note`.

Verify: Notice emitted, staged executable ran directly without turn yield or interpreter prefix, and invocation outcome was recorded.

---

## Step 7: Lifecycle Cleanup

Inspect via `snippet_list` / `snippet_get` (`exclude_body: true` for metadata only). Mark superseded versions via `snippet_deprecate`, and remove deprecated or finished `one-off` files via `snippet_cleanup` (`dry_run: true` to preview; `include_active_one_off: true` for active one-offs).

Verify: Obsolete files are cleaned up and reusable snippets remain active.

---

## Guidelines

- **Extract complex commands to immutable snippets**: Thresholds (≥4 chains, ≥120 chars, ≥3 lines, inline `-c`/`-e`) live here and in `snippet_check_inline` so sibling skills stay DRY.
- **Prevent TOCTOU via write-once versioning**: Never edit saved snippets in place; submit revisions under the same base `name` via `snippet_create`.
- **Bind approvals to staged executables**: Stage under `/tmp/agent-skills-snippets/` (`0700`) and run the script/compiled binary directly without generic interpreter prefixes or `chmod && exec` chains.
- **Keep CLI interfaces reviewable**: Prefer self-descriptive names, trailing CLI args (never env vars), fixed commands with option arrays (no `eval`), encapsulated `cd --`, and inner-task pinning on runners.
- **Emit notice atomically**: Always show the clickable 5-line notice and execute in the same turn (or immediately after the preceding `user-notification` turn).
- **Treat MCP storage as opaque**: Access snippets strictly via `snippet_*` tools rather than inspecting server paths.
