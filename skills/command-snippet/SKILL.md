---
name: command-snippet
description: >-
  Use this skill when executing complex, chained, or multi-line shell commands, normalizing CLI arguments, or constraining operational scope. Converts inline commands into documented, parameterized snippet files and audits them via snippet-review before execution.
license: MIT
---

# Command Snippet

Use this skill to convert long, chained, or complex shell commands—or commands requiring approval-friendly argument normalization—into dedicated, documented, and parameterized snippet files before execution. Directly running long inline commands reduces readability and makes inspecting, debugging, and verifying execution difficult for users.

This workflow coordinates `snippet-review` to audit the cognitive intelligibility of every generated snippet and mandate explaining its intent and side-effects to the user before execution, formatting all script, argument, and affected file paths as clickable Markdown links.

---

## Prerequisites

- An intended shell command ready for evaluation and execution.
- **Required**: Access to the companion MCP server (`agent-skills-mcp`) providing the `snippet-manager` tools (`snippet_check_inline`, `snippet_create`, `snippet_get`, `snippet_list`, `snippet_record_invocation`, `snippet_deprecate`, `snippet_cleanup`) for structural naming validation, opaque write-once `0400` storage, automatic versioning, SHA-256 verification on `snippet_get`, and invocation tracking. If `agent-skills-mcp` is unavailable, halt and prompt the user to install or connect it rather than managing snippet files manually.

---

## Step 1: Detect Long, Complex, or Inline Interpreter Commands

Invoke `snippet_check_inline` with the intended `command` (and optional `language`) to evaluate structural thresholds (≥4 chained commands, ≥120 chars, ≥3 lines, inline `-c`/`-e` scripts) and AST complexity deterministically, and also check for approval-friction patterns (infix variable arguments, trailing target files, broad CLI scope). If `should_extract` is `true` or an approval-friction pattern applies, halt inline execution and proceed to Step 2. When `cache_hint` is returned (e.g. a remote fetch CLI piped into a local filter such as `curl ... | grep ...`), separate the raw upstream fetch for `command-cache` before filtering locally.

If the command meets any of these criteria, **do not execute it inline**. Halt inline execution and proceed to create a snippet file (`.sh`, `.py`, or `.go`).

- **Risk-Proportional Lightweight Path for Read-Only Local Inspection**: When a command is strictly **read-only, local, and side-effect-free** (e.g., local `find`/`grep`/`awk` pipelines without file mutations, network access, or elevated permissions), prefer splitting it into simple $<120$-character commands first; escalate to full snippet creation and `snippet-review` when logic must be reused, exceeds simple splitting, or needs persistent read approval on a specific file.

Verify: You have checked the command against all avoidance thresholds and confirmed that it requires snippet creation.

---

## Step 2: Determine Scope and Reusability

Evaluate how the snippet will be used:

1. **Check Existing Snippets First**: Before writing a new snippet, search existing active snippets—both for the current project and shared cross-repository snippets (`project: "global"`)—via `snippet_list` with an `expr-lang` `filter` over `tools`, `categories`, `tags`, or `body`. To inspect and verify an existing MCP-managed snippet, always call `snippet_get` (which verifies active status, read-only immutability, and SHA-256 digest and returns `body`, `temp_script_path`, `pre_execution_notice`, and `next_action`)—never access server storage directly.
2. **Reusability & Cross-Repository Layering Assessment**: Determine whether the snippet is strictly one-time (`one-off`) or reusable (`reusable`). Always pass explicit `project` and `branch` identifiers (never rely on git auto-derivation). When working across multiple repositories, separate snippets into three layers per [approvable-patterns.md](references/approvable-patterns.md):
   - **Shared cross-repository (`project: "global"`, `branch: "main"`)**: Homogeneous, toolchain-independent operations (e.g., `git`, `gh`, `glab`, worktree inspection/management) parameterized by trailing target directory (`$1`).
   - **Per-repository (explicit `project` and `branch`)**: Toolchain-specific or repo-specific workflows (tests, linters, builds, codegen, curried log/file inspection).
   - **Task-scoped batch (current anchor project, Level 3, zero-argument)**: Fixed-target monitoring or multi-repo mutations pinned to an explicit array of active target repositories/PRs for the current task.
3. **Opaque Storage & Fixed-Prefix Host Staging**:
   - Let `snippet_create` store snippets inside its opaque server-managed store (`0400`, never returning server absolute paths). Prior to host execution, stage the verified `body` atomically into an owner-only (`0700`) `/tmp/agent-skills-snippets/` directory at the returned `temp_script_path` (`/tmp/agent-skills-snippets/<project>--<branch>--<scope>--<name>-v<version>-<id8>.<ext>`): mode `0500` for interpreted `.sh`/`.py` snippets, or for `.go` snippets mode `0400` + reproducible `build_command` (`go build -trimpath -buildvcs=false -ldflags="-buildid=<sha256>" -o <temp_binary_path> <temp_script_path>`, `chmod 0500 <temp_binary_path>`) verifiable at any time via `verify_command` (`go tool buildid <temp_binary_path>` == source `sha256`, or bit-for-bit reproducible rebuild).

Verify: The reusability status is determined and an appropriate file path is selected.

---

## Step 3: Parameterize via CLI Arguments

Design the snippet's interface:

1. **Accept CLI Arguments**: If the snippet is marked for reuse, structure it to accept command-line arguments (e.g., `$1`, `$2`, or flags) rather than hardcoding context-specific values.
2. **Avoid Environment Variables for Input**: Do **not** use environment variables to pass arguments or configuration to the snippet; always prefer explicit CLI arguments so invocations remain self-contained in terminal history.
3. **Safe Command Execution over `eval` & Dynamic Wrappers**:
   - Do **not** use `eval`, raw string concatenation, or dynamic command/subcommand dispatch (e.g., `"$1" ...`, `exec "${cmd[@]}"`, `git -C "$1" "$2"`, or any CLI taking an action verb as an argument) inside snippets; `snippet_audit` flags `eval` and known `dynamic_command` patterns as high-severity hazards (Level 4), and unfamiliar CLIs or nested subcommands must still be rejected by policy during `snippet-review`.
   - Use safe option-array parameterization with fixed commands and subcommands:
     - Option array parameterization: `opts=("-v" "--filter" "$1"); grep "${opts[@]}" -- "$2"`
     - Clean subshell invocation with a fixed literal command: `bash -c 'fixed_cmd "$1"' _ "$1"`
4. **Trailing Variable Arguments & Logical Atomic Responsibility**:
   - Apply approvable snippet patterns per [approvable-patterns.md](references/approvable-patterns.md) and reference standalone catalog implementations in [examples/README.md](references/examples/README.md):
     - PR operations: [gh-pr-list.md](references/examples/gh-pr-list.md), [gh-pr-merge.md](references/examples/gh-pr-merge.md), [gh-pr-checks.md](references/examples/gh-pr-checks.md), [gh-main-ci.md](references/examples/gh-main-ci.md).
     - Worktree operations: [git-worktree-setup.md](references/examples/git-worktree-setup.md), [git-worktree-rebase.md](references/examples/git-worktree-rebase.md), [git-worktree-push.md](references/examples/git-worktree-push.md), [git-worktree-cleanup.md](references/examples/git-worktree-cleanup.md).
     - Runner constraints (beyond subcommand): [uv-run-pytest.md](references/examples/uv-run-pytest.md), [mise-run-task.md](references/examples/mise-run-task.md).
     - **Right-align dynamic variables**: Curry fixed commands and operations inside the snippet so that context-dependent variables (such as directory paths or hostnames) are exposed exclusively as trailing CLI arguments (`$1`, `$2`).
     - **Curry target files for persistent read approval**: When repeatedly searching or inspecting a specific target file (e.g., `grep` over a log file or codebase target), curry the target file path inside the snippet as a constant and expose search patterns and optional flags as arguments. This allows prefix-based approval systems to grant persistent read approval for that file without granting blanket read access to the rest of the filesystem.
     - **Logical atomic task scope over command wrapping**: A snippet should represent a single logical task stage or atomic transaction rather than wrapping a single isolated command. Deterministic sequences that do not require interactive user decisions between steps (e.g. resolve dependencies -> commit -> verify test/lint) should be encapsulated in one atomic snippet, avoiding excessive script proliferation and approval fatigue. However, never pass arbitrary action verbs or subcommands dynamically into a generalized wrapper (e.g. avoid `git -C "$1" "$2"`).
     - **Self-descriptive snippet naming**: Name snippet files so that reviewers can immediately deduce the exact action, target, and scope from the filename alone (e.g. `rebase_and_test_worktree.sh` or `update_deps_and_verify.sh`). Never use generic, ambiguous, or misleading names (e.g. `resolve_and_verify.sh`, `run.sh`, `helper.sh`) that fail to convey concrete functionality or might be mistaken for existing local project utilities.
     - **Zero-argument batch monitor pattern**: When repeatedly inspecting or polling status across multiple specific targets during an investigation or parallel workflow (e.g. checking CI status for active PRs #42, #45, #48), curry the entire target list inside the snippet as a constant array rather than taking arguments. Zero-argument snippets produce exact, invariant command lines (e.g. `./check_active_prs_status.sh`), allowing permanent, friction-free re-execution under approval whitelists while eliminating argument mistyping risks.
     - **Universal directory context encapsulation**: Avoid relying on tool-specific directory flags (such as `git -C` vs tools like `gh` that lack `-C`). Standardize on validating and changing into the target directory inside the script (`cd -- "${target_dir:?}"`) before executing commands.
     - **Constrain operational scope granularity**: Apply the 4-tier scope granularity model. Select parameter-constrained snippets (Level 2) for recurring read-only queries across dynamic items, and fully fixed resource snippets (Level 3) for state-mutating operations, workflows strictly focused on single/batch fixed targets, or persistent read access to a specific file, minimizing human review friction without introducing approval fatigue. For arbitrary-execution runners (`uv run`, `mise run`, `npm run`, `docker run`), never stop at subcommand pinning—hardcode the exact inner executable or task name.
     - **Shell hardening**: Include `set -euo pipefail`, explicit argument checks (`"${1:?error message}"`), input existence validation, and clean execution.

Verify: All variable inputs are mapped to explicit positional arguments or
command-line flags, dynamic arguments are right-aligned to trailing positions without generalized multi-action wrappers, no inputs rely on ambient environment variables, and commands bind fixed commands/subcommands without `eval` or dynamic command/subcommand dispatch.

---

## Step 4: Add Documentation Header

Place a structured documentation comment header at the very beginning of the
snippet file. The header must detail:

- **Purpose**: What the script does and why it was created.
- **Arguments**: Each positional or optional argument and its expected format.
- **Usage Examples**: Concrete command lines showing how to run the script.
- **Prerequisites**: Any required dependencies, tools, or permissions.

Example header format:

```bash
#!/usr/bin/env bash
#
# Description:
#   Brief description of the script's purpose.
#
# Arguments:
#   $1 - target_directory (path to the target directory)
#   $2 - filter_pattern   (regex pattern to match)
#
# Usage:
#   ./script.sh path/to/dir "pattern"
#
# Prerequisites:
#   ripgrep (rg), jq
```

Verify: The snippet file begins with a complete documentation header explaining
purpose, arguments, usage, and prerequisites.

---

## Step 5: Save, Audit & Consultation Gate

Persist the snippet as an immutable read-only (`0400`) file in opaque storage and verify its cognitive intelligibility before proceeding to execution:

1. **Save or Retrieve & Verify Snippet**:
   - **New or revised snippet**: Invoke `snippet_create` with explicit `project`, `branch`, self-descriptive `name`, `code`, `language` (`bash`, `sh`, `zsh`, `mksh`, `go`, or `python`), `scope`, and `purpose` (plus optional discovery metadata). It validates naming, language-specific entrypoint/header/hardening (shebang + `set -euo pipefail`/`set -eu` for shell, Python shebang for Python, `package main` without shebang for Go), secret hygiene, cross-version language-family immutability, and fail-closed `snippet_audit` atomically, saves the immutable `0400` version with auto-deprecation of prior versions, and returns `temp_script_path`, `pre_execution_notice`, and `next_action`.
   - **Reused existing snippet**: Invoke `snippet_get` (passing explicit `project`, `branch`, and `scope`) to verify active status, read-only immutability, and SHA-256 integrity; when `valid: true`, it returns `body`, `temp_script_path`, `pre_execution_notice`, and `next_action`.
   - If `snippet_create` returns `saved: false` (`action_required: "simplify_or_consult"`), simplify the code and retry `snippet_create`, or open the User Consultation Gate below before passing `allow_complex: true`.
2. **Immutability & Complexity Gate (Level 3/4 Only)**:
   - **Snippet Immutability Rule**: Never edit an existing snippet file in place. Modifying an existing snippet risks Time-of-Check to Time-of-Use (TOCTOU) discrepancies where code is executed that the user never saw or approved. Always submit revisions or simplifications to `snippet_create` using the **same base `name`** (never manually appending `_vN`), which auto-increments to a new immutable version (`v2`, `v3`, ...) and deprecates prior versions. Any change voids prior notices.
   - **Level 1 (Transparent) / Level 2 (Moderate) — Auto-Cleared**: No chat confirmation is needed. Proceed immediately to Step 6 without yielding the turn.
   - **Level 3 (Complex) / Level 4 (Opaque) — Consultation Gate**: Attempt to simplify first (inline single-use functions, remove dense regex, linearize control flow, add Why comments). Only if simplification is not feasible, open the **User Consultation Gate** per `snippet-review` and pause for user direction among the three choices:
     1. Split into smaller, sequential steps
     2. Proceed as-is under explicit user acknowledgment
     3. Abandon the snippet and switch to an alternative method

Verify: The snippet is saved or verified (`valid: true`, `0400` opaque storage), audited (Level 1/2 auto-cleared or Level 3/4 user-acknowledged), and ready for Step 6.

---

## Step 6: Emit Pre-Execution Notice, Execute, and Verify

Output the mandatory notice and invoke the snippet atomically—never run silently and never yield a plain-text turn between notice and execution:

1. **Stage & Emit Compact Pre-Execution Notice (Mandatory)**:
   First stage the verified snippet body atomically into `/tmp/agent-skills-snippets/` (verifying the directory is owner-only `0700` and not a symlink, writing via a temp file + atomic `mv` to `temp_script_path` with mode `0500` for `.sh`/`.py`; for `.go`, staging the source at mode `0400`, checking any existing `temp_binary_path` via `verify_command` (`go tool buildid <temp_binary_path>` must equal source `sha256`) or compiling reproducibly via `build_command` (`go build -trimpath -buildvcs=false -ldflags="-buildid=<sha256>" -o <temp_binary_path> <temp_script_path>`) with mode `0500`) so the staged script link is immediately navigable and the binary provenance is verifiable. Then, immediately before invoking execution (or notification + execution), output the compact 5-line notice block in the conversation (using `pre_execution_notice` from `snippet_create` / `snippet_get`, keeping the `- **Script**` link to `temp_script_path` and expected `buildid/SHA-256` for Go snippets, and filling any remaining placeholders):

   ```markdown
   ### 📋 Snippet Pre-Execution Notice

   - **Script**: [<project>/<branch>/<scope>/<name> v<version>](<file:///tmp/agent-skills-snippets/<project>--<branch>--<scope>--<name>-v<version>-<id8>.sh>) (Audit: Level <N> <Rating>)
   - **Invocation**: `/tmp/agent-skills-snippets/<project>--<branch>--<scope>--<name>-v<version>-<id8>.sh [arguments...]`
   - **Purpose**: <Clear, concrete explanation of what the script does and why a snippet was necessary>
   - **Arguments**: <`$1` (`name`): [basename](<file:///path/to/target>) — meaning; or "None">
   - **Side-Effects & Safety**: <Read-only / Write / Destructive; affected targets as clickable links ([file](<file:///path/to/file>)) and reversibility>
   ```

   - **Link the staged script and all invocation files**: Keep `- **Script**` linked to the host-staged `temp_script_path` (`file://` URI, never server storage paths), and format every navigable file or directory path used in the invocation (positional/flag arguments, curried input/config files, or created/modified/deleted targets in `- **Arguments**` and `- **Side-Effects & Safety**`) as a clickable Markdown `file://` link (`[label](target)`). Keep `- **Invocation**` as the verbatim command line in backticks so it matches the approval prompt.
   - Informal, single-sentence mentions (e.g., "Running script now to check files.") are strictly prohibited.
2. **Execute Without Yielding the Turn**:
   Choose the topology matching your environment's notification setup:
   - **With notification tool (`user-notification`)**: In Turn N, output the Pre-Execution Notice text **and** invoke the notification tool in the same turn; in Turn N+1 (after the notification tool returns), immediately invoke the snippet via the host shell.
   - **Without notification tool**: In the exact same turn where you output the Pre-Execution Notice text, invoke the snippet via the host shell.
   - **Execution sequence patterns**:
     - **Good**: `[Notice text] + [shell tool call]` (or `[Notice text] + [notification tool call]` → next turn `[shell tool call]`).
     - **Bad A (Silent execution)**: `[shell tool call]` with no Pre-Execution Notice.
     - **Bad B (Premature turn yield)**: `[Notice text]` followed by ending the turn with no tool call.
   - **Direct Invocation**: Execute `temp_script_path [args...]` directly for `.sh`/`.py`, or `<binary_path> [args...]` (compiled from `temp_script_path` without `.go`) for `.go`, so approval engines bind permissions to the fixed `/tmp/agent-skills-snippets/` prefix (`argv[0]`).
   - **Prohibit Generic Interpreter Prefixes & Compound Chmod Lines**: Do **not** prepend `bash`, `sh`, `python3`, or `go run` (which requests blanket interpreter/runner permission), and do **not** chain `chmod +x ... && exec ...` in the invocation line.
3. **Verify Outcome & Record Invocation**:
   - Check the command exit code and output against expectations.
   - Call `snippet_record_invocation` with explicit `project`, `branch`, `name`, `version`, `args`, `exit_code`, and optional `duration_ms`/`note` to persist an audit trail in the snippet ledger.
   - Stop and inspect if the script fails. If failure remediation requires code changes, create a new versioned snippet via `snippet_create` (which auto-increments to `_v2`) and restart Step 5.

Verify: The compact Pre-Execution Notice was emitted, the snippet executed directly without yielding a plain-text turn or using interpreter/chmod prefixes, and the invocation outcome was verified and recorded.

---

## Step 7: Post-Execution Lifecycle Management

Based on the reusability decision from Step 2:

- Use `snippet_list` (with optional `filter` expr-lang expressions and `limit`) and `snippet_get` (returns `body` by default; pass `exclude_body: true` for metadata only, and `project: "global"` with matching `scope` for shared snippets) to inspect active or superseded versions without reading managed files directly.
- Use `snippet_deprecate` (passing explicit `project`, `branch`, and `scope`) to mark versions deprecated, and `snippet_cleanup` (previewing with `dry_run: true` when appropriate) to remove deprecated files and completed `one-off` snippets (`include_active_one_off: true`) while preserving metadata and invocation history.

Verify: Unneeded temporary files and superseded snippet versions are disposed of, and reusable scripts are preserved in their designated locations.

---

## Guidelines

- **Extract complex commands into documented snippet files**: Convert commands meeting the avoidance thresholds (≥4 chained commands, ≥120 characters, ≥3 lines, or non-trivial `-c`/`-e` payloads) into snippet files so users can inspect and approve them cleanly.
- **Execute staged snippets directly as standalone binaries**: Stage verified bodies atomically under `/tmp/agent-skills-snippets/` (`0700` dir; `0500` file for `.sh`/`.py`, or `0400` source + reproducible `build_command` embedding source `sha256` into Go `buildid` with mode `0500` for `.go`, verifiable via `go tool buildid <temp_binary_path>`) and execute the staged script or compiled binary directly; prohibit generic interpreter/runner prefixes (`bash`, `sh`, `python3`, `go run`) and `chmod +x ... && exec ...` compound invocation lines.
- **Rely on script path for approval whitelisting**: Keep the command line clean and unchained so approval engines bind permissions specifically to the immutable script binary rather than broad interpreters.
- **Require self-descriptive snippet names**: Give snippets explicit, self-evident names reflecting exact scope and action (e.g. `rebase_and_test_worktree.sh`), avoiding ambiguous or generic names that fail to convey functionality or could be mistaken for pre-existing local repository tools.
- **Pass inputs via explicit CLI arguments**: Expose inputs as positional arguments or flags rather than ambient environment variables so every invocation is self-contained in terminal history.
- **Use option-array parameterization with fixed commands**: Build dynamic flag lists with arrays (`opts=(...); fixed_cmd "${opts[@]}"`) rather than `eval` or variable command/subcommand dispatch (`"$1"`, `git -C "$1" "$2"`) to prevent injection hazards and privilege escalation.
- **Layer shared vs. per-repository snippets in multi-repo workflows**: Store homogeneous, toolchain-independent operations under `project: "global"` (canonical `branch: "main"`) and keep repo-specific builds/tests/curried files per-repository. Reserve persistent prefix approval of `global` snippets for `readonly` (`ro_*`) operations; require per-invocation review or task-pinned Level 3 batch snippets for `write` and `destructive` (`rw_*`/`rm_*`) operations.
- **Include a complete documentation header**: Document purpose, arguments, usage, and prerequisites at the top of every snippet file.
- **Treat saved snippets as write-once (immutable)**: Submit any revision, bug fix, or simplification via `snippet_create` with the same base `name` (auto-versioned to `v2`, never appending `_vN`) rather than editing in place to prevent TOCTOU approval discrepancies.
- **Audit intelligibility before execution**: Evaluate every snippet with `snippet-review` prior to execution.
- **Output Pre-Execution Notice with clickable links and without yielding the turn**: Stage the script at `temp_script_path` first, present the compact 5-line `### 📋 Snippet Pre-Execution Notice` block linking the staged script (`- **Script**`) and all file/directory paths used or affected by the invocation (`- **Arguments**` and `- **Side-Effects & Safety**`), and either invoke the execution tool in the same turn, or pair Notice + `user-notification` in Turn N and invoke the execution tool in Turn N+1; strictly prohibit ending a plain-text turn between notice output and tool execution.
- **Encapsulate atomic task stages rather than single command wrapping**: Group deterministic sequences of commands forming a single logical milestone (e.g., resolve -> commit -> verify) into an atomic snippet per [approvable-patterns.md](references/approvable-patterns.md) to prevent script proliferation and approval fatigue, while keeping dynamic subcommands strictly forbidden.
- **Curry multi-target batches into zero-argument monitor snippets**: For repetitive polling across a fixed batch of items (e.g. active PR CI checks), curry the target list into a zero-argument snippet (e.g. `./check_active_prs_status.sh`) to enable invariant, friction-free re-execution under approval rules without argument drift.
- **Universal directory context encapsulation**: Validate target paths and enter the target directory via `cd -- "${target_dir:?}"` inside the script per [approvable-patterns.md](references/approvable-patterns.md) instead of relying on tool-specific options (`git -C` vs `gh`).
- **Curry target files for persistent read approval**: When repeatedly searching or inspecting a specific target file (e.g., `grep [options] <pattern> <file>`), curry the target file path inside a dedicated snippet per [approvable-patterns.md](references/approvable-patterns.md) so users can grant persistent read approval for that file via prefix matching without granting blanket read access to the rest of the filesystem.
- **Constrain operational scope**: Restrict broad CLI tools (`gh`, `aws`, `kubectl`) to specific subcommands or exact targets per [approvable-patterns.md](references/approvable-patterns.md) to reduce review friction.
- **Treat `agent-skills-mcp` snippet storage as opaque**: Always use `snippet_get` and `snippet_list` to retrieve and verify snippet contents and metadata; server storage paths are never exposed, and execution always runs from the staged fixed-prefix path `/tmp/agent-skills-snippets/<project>--<branch>--<scope>--<name>-v<version>-<id8>.<ext>` (or its compiled binary without `.go` for Go snippets).
