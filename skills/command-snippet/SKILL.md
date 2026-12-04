---
name: command-snippet
description: >-
  Use this skill when executing complex, chained, or multi-line shell commands, normalizing CLI arguments, or constraining operational scope. Converts inline commands into documented, parameterized snippet files and audits them via snippet-review before execution.
license: MIT
---

# Command Snippet

Use this skill to convert long, chained, or complex shell commands—or commands requiring approval-friendly argument normalization—into dedicated, documented, and parameterized snippet files before execution. Directly running long inline commands reduces readability and makes inspecting, debugging, and verifying execution difficult for users.

This workflow coordinates `snippet-review` to audit the cognitive intelligibility of every generated snippet and mandate explaining its intent and side-effects to the user before execution, formatting all script, argument, and affected file paths per `output-presentation`.

---

## Prerequisites

- An intended shell or interpreter command ready for evaluation and execution.
- Optional: Access to the companion MCP server (`agent-skills-mcp`) providing the `snippet-manager` tools (`snippet_check_inline`, `snippet_create`, `snippet_get`, `snippet_list`, `snippet_verify`, `snippet_record_invocation`, `snippet_deprecate`, `snippet_cleanup`). When available, prefer these MCP tools for structural naming validation, write-once immutable `0500` storage, automatic versioning, SHA-256 and `inode` verification, and invocation tracking; otherwise follow [manual-fallback.md](references/manual-fallback.md) (references/manual-fallback.md).

---

## Step 1: Detect Long, Complex, or Inline Interpreter Commands

When `agent-skills-mcp` is available, invoke `snippet_check_inline` with the intended `command` (and optional `language`) to evaluate structural thresholds and AST complexity deterministically, and also check for approval-friction patterns (infix variable arguments, trailing target files, broad CLI scope). If `should_extract` is `true` or an approval-friction pattern applies, halt inline execution and proceed to Step 2.

If `agent-skills-mcp` is unavailable, check the command against the core thresholds (≥4 chained commands, ≥120 chars, ≥3 lines, inline `-c`/`-e` scripts, or infix/broad-scope friction) per [manual-fallback.md](references/manual-fallback.md) (references/manual-fallback.md).

If the command meets any of these criteria, **do not execute it inline**. Halt inline execution and proceed to create a snippet file with the appropriate extension (e.g., `.sh`, `.py`, `.js`).

- **Risk-Proportional Lightweight Path for Read-Only Local Inspection**: When a command is strictly **read-only, local, and side-effect-free** (e.g., local `find`/`grep`/`awk` pipelines without file mutations, network access, or elevated permissions), prefer splitting it into simple $<120$-character commands first; escalate to full snippet creation and `snippet-review` when logic must be reused, exceeds simple splitting, or needs persistent read approval on a specific file.

Verify: You have checked the command against all avoidance thresholds and confirmed that it requires snippet creation.

---

## Step 2: Determine Scope and Reusability

Evaluate how the snippet will be used:

1. **Check Existing Snippets First**: Before writing a new snippet, search existing active snippets—both for the current project and shared cross-repository snippets (`project: "global"`)—via `snippet_list` with an `expr-lang` `filter` over `tools`, `categories`, `tags`, or `body` (or by inspecting the script directory as fallback). To inspect the source code, header, or version history of an existing MCP-managed snippet, always call `snippet_get` (which returns `body` by default)—never read the underlying snippet or metadata files directly via file-read tools or shell commands. If an existing snippet already satisfies the task, reuse it (verifying integrity via `snippet_verify` when using `agent-skills-mcp`) instead of creating a duplicate.
2. **Reusability & Cross-Repository Layering Assessment**: Determine whether the snippet is strictly one-time (`one-off`) or reusable (`reusable`). When working across multiple repositories, separate snippets into three layers per [approvable-patterns.md](references/approvable-patterns.md) (references/approvable-patterns.md):
   - **Shared cross-repository (`project: "global"`)**: Homogeneous, toolchain-independent operations (e.g., `git`, `gh`, `glab`, worktree inspection/management) parameterized by trailing target directory (`$1`). When `project: "global"` is passed to `agent-skills-mcp`, `branch` is automatically normalized to `"main"` so all repositories resolve the same canonical path.
   - **Per-repository (default `project` auto-derived from git)**: Toolchain-specific or repo-specific workflows (tests, linters, builds, codegen, curried log/file inspection).
   - **Task-scoped batch (current anchor project, Level 3, zero-argument)**: Fixed-target monitoring or multi-repo mutations pinned to an explicit array of active target repositories/PRs for the current task.
3. **Target File Location**:
   - **With `agent-skills-mcp` (Preferred)**: Let `snippet_create` manage storage automatically inside its opaque server-managed store (pass `scope: "one-off"` or `scope: "reusable"`, and `project: "global"` for cross-repository shared snippets). Do not inspect, list, or read/write files under the MCP server's internal storage directory directly; interact with managed snippets exclusively through `snippet_*` MCP tools (except when executing the returned script path via the host shell).
   - **Manual fallback**: Place one-off snippets in an appropriate scratch or temporary directory, and reusable snippets in a designated project or shared utility script path.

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
   - Apply approvable snippet patterns per [approvable-patterns.md](references/approvable-patterns.md) (references/approvable-patterns.md) and reference standalone catalog implementations in [examples/README.md](references/examples/README.md) (references/examples/README.md):
     - PR operations: [gh-pr-list.md](references/examples/gh-pr-list.md) (references/examples/gh-pr-list.md), [gh-pr-merge.md](references/examples/gh-pr-merge.md) (references/examples/gh-pr-merge.md), [gh-pr-checks.md](references/examples/gh-pr-checks.md) (references/examples/gh-pr-checks.md), [gh-main-ci.md](references/examples/gh-main-ci.md) (references/examples/gh-main-ci.md).
     - Worktree operations: [git-worktree-setup.md](references/examples/git-worktree-setup.md) (references/examples/git-worktree-setup.md), [git-worktree-rebase.md](references/examples/git-worktree-rebase.md) (references/examples/git-worktree-rebase.md), [git-worktree-push.md](references/examples/git-worktree-push.md) (references/examples/git-worktree-push.md), [git-worktree-cleanup.md](references/examples/git-worktree-cleanup.md) (references/examples/git-worktree-cleanup.md).
     - **Right-align dynamic variables**: Curry fixed commands and operations inside the snippet so that context-dependent variables (such as directory paths or hostnames) are exposed exclusively as trailing CLI arguments (`$1`, `$2`).
     - **Curry target files for persistent read approval**: When repeatedly searching or inspecting a specific target file (e.g., `grep` over a log file or codebase target), curry the target file path inside the snippet as a constant and expose search patterns and optional flags as arguments. This allows prefix-based approval systems to grant persistent read approval for that file without granting blanket read access to the rest of the filesystem.
     - **Logical atomic task scope over command wrapping**: A snippet should represent a single logical task stage or atomic transaction rather than wrapping a single isolated command. Deterministic sequences that do not require interactive user decisions between steps (e.g. resolve dependencies -> commit -> verify test/lint) should be encapsulated in one atomic snippet, avoiding excessive script proliferation and approval fatigue. However, never pass arbitrary action verbs or subcommands dynamically into a generalized wrapper (e.g. avoid `git -C "$1" "$2"`).
     - **Self-descriptive snippet naming**: Name snippet files so that reviewers can immediately deduce the exact action, target, and scope from the filename alone (e.g. `rebase_and_test_worktree.sh` or `update_deps_and_verify.sh`). Never use generic, ambiguous, or misleading names (e.g. `resolve_and_verify.sh`, `run.sh`, `helper.sh`) that fail to convey concrete functionality or might be mistaken for existing local project utilities.
     - **Zero-argument batch monitor pattern**: When repeatedly inspecting or polling status across multiple specific targets during an investigation or parallel workflow (e.g. checking CI status for active PRs #42, #45, #48), curry the entire target list inside the snippet as a constant array rather than taking arguments. Zero-argument snippets produce exact, invariant command lines (e.g. `./check_active_prs_status.sh`), allowing permanent, friction-free re-execution under approval whitelists while eliminating argument mistyping risks.
     - **Universal directory context encapsulation**: Avoid relying on tool-specific directory flags (such as `git -C` vs tools like `gh` that lack `-C`). Standardize on validating and changing into the target directory inside the script (`cd "${target_dir:?}"`) before executing commands.
     - **Constrain operational scope granularity**: Apply the 4-tier scope granularity model. Select parameter-constrained snippets (Level 2) for recurring read-only queries across dynamic items, and fully fixed resource snippets (Level 3) for state-mutating operations, workflows strictly focused on single/batch fixed targets, or persistent read access to a specific file, minimizing human review friction without introducing approval fatigue.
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

## Step 5: Audit Intelligibility & Explain Intent to User

Before executing any snippet, evaluate its cognitive intelligibility and ensure the user understands its operation (when `agent-skills-mcp` is available, `snippet_create` in Step 6 performs `snippet_audit` and generates the Pre-Execution Notice skeleton atomically, so skip calling `snippet_audit` separately unless auditing an existing file):

1. **Intelligibility Audit & Immutability**:
   - Audit the snippet using `snippet-review` against its four-tier rubric (Transparent, Moderate, Complex, Opaque).
   - If the snippet is rated **Level 3 (Complex)** or **Level 4 (Opaque)**:
     - Attempt to simplify the logic (inline single-use functions, remove dense regex, linearize control flow, add Why comments).
     - **Snippet Immutability Rule**: When simplifying or modifying a snippet, **never edit an existing snippet file in place**. Modifying an existing snippet risks Time-of-Check to Time-of-Use (TOCTOU) discrepancies where code is executed that the user never saw or approved. Always write the simplified code to a **new versioned file** (e.g. `script_v2.sh`).
     - If simplification is not feasible, open the **User Consultation Gate** per `snippet-review` and present the three options:
       1. Split into smaller, sequential steps
       2. Proceed as-is under explicit user acknowledgment
       3. Abandon the snippet and switch to an alternative method
2. **Mandatory Pre-Execution Notice**:
   - Once the snippet is verified as intelligible (Level 1/2 or user-approved Level 3/4), do NOT casually run the command. Output an explicit, prominent notice block in the conversation immediately before invoking the execution tool:

   ```markdown
   ### 📋 Snippet Pre-Execution Notice

   - **Script Path**: [<script-name>](<accessible-target>) (<raw-target>)
   - **Invocation**: `<script-path> [arguments...]`
   - **Purpose**: <Clear, concrete explanation of what the script does and why a snippet was necessary>
   - **Parameters & Arguments**:
     - `$1` (or `<flag>`): `<value>` (if a file/directory path, co-present per `output-presentation`) — <what this parameter represents>
   - **Expected Side-Effects & Safety**:
     - **Filesystem**: <files created, edited, or deleted, co-presented per `output-presentation`, or "Read-only (no filesystem changes)">
     - **Environment / Network**: <network calls, environment changes, or "None">
     - **Reversibility**: <Reversible / Non-destructive / Irreversible>
   ```

   - **Output Presentation Compliance**: Format all file and directory paths (including the script path itself, argument target files, and affected filesystem paths) by co-presenting an accessible Markdown link and an unadorned raw string in parentheses per `output-presentation` (e.g., `[script.sh](<file:///path/to/script.sh>) (path/to/script.sh)`).
   - **Atomic Notice-and-Execute (Strict Prohibition of Yielding Turns)**:
     You **MUST** invoke the execution tool in the exact same response turn where you output the notice. Never end your turn with plain text or ask the user to chat "ok" or "proceed" before running the tool. The host environment provides native execution approval dialogs at the tool-call boundary; yielding the chat turn beforehand forces the user into redundant chat replies and wastes interaction cycles.
   - Informal, single-sentence mentions (e.g., "Running script now to check files.") are strictly prohibited. The structured notice must be presented clearly.
   - **Approval Invalidation**: If any change or correction is made to the snippet after this notice is presented, the previous approval is automatically void. A new versioned file must be created and a new notice presented.

Verify: The snippet's intelligibility is audited, any high complexity is simplified into a new versioned file or consulted on, and the mandatory Pre-Execution Notice is output in the exact same turn that invokes the execution tool with all paths formatted per `output-presentation`.

---

## Step 6: Save, Execute, and Verify

1. **Save Snippet File as Immutable**:
   - **With `agent-skills-mcp` (Preferred)**: Invoke `snippet_create` with a self-descriptive `name` (chosen per Step 3), `code`, `language`, `scope`, and `purpose` (plus `project: "global"` for shared cross-repository snippets). Optionally attach structured discovery metadata (`tools`, `access_mode`, `categories`, `args`, `output`, and `tags` per the tool schema). It validates structural naming (`^[a-z][a-z0-9_-]*$`, no manual `_vN` suffix), shebang/header/hardening, secret hygiene, payload size limits, and `snippet_audit` atomically, writes the file as write-protected executable (`0500`) with automatic `_vN` versioning, deprecates prior active versions (`0400`), and returns the formatted `pre_execution_notice` skeleton and `direct_invocation_hint`.
     - If `saved: false` (`action_required: "simplify_or_consult"`), simplify the code and retry `snippet_create`, or open the User Consultation Gate from Step 5 before passing `allow_complex: true`.
     - Before re-executing an existing snippet, optionally run `snippet_verify` (passing `project: "global"` and matching `scope` for shared snippets) to confirm active status, `0500` permissions, and SHA-256 / `inode` integrity.
   - **Manual fallback**: Save with `+x` permissions and treat as strictly immutable (write fixes to `_v2`) per [manual-fallback.md](references/manual-fallback.md) (references/manual-fallback.md).
2. **Execute via Direct Script Binary (No Interpreter Prefix or Chmod Compound)**:
   - **Direct Script-Binary Invocation**:
     Execute the snippet directly through the host shell using its script path (e.g., `<script-path> [args...]` or `./<script-name> [args...]`). Even when managed by `agent-skills-mcp`, execution always happens via the host shell so approval engines bind permissions to the immutable script path (`argv[0]`). Use the returned `path` strictly for host-shell execution (and Pre-Execution Notice presentation)—never pass it to file-read tools or `cat`/`head`/`tail` to inspect its contents (use `snippet_get` instead).
   - **Prohibit Generic Interpreter Prefixes**:
     Do **not** prepend generic runtime interpreters (`bash` or `python3`) to the command line. Doing so places the interpreter as `argv[0]`, prompting users to grant execution permissions to `bash` or `python3` itself (a dangerous blanket permission hazard) rather than authorizing the specific immutable script file.
   - **Prohibit Compound Chmod Lines**:
     Do **not** use compound commands such as `chmod +x ... && exec ...`. Ensure execute permissions are set upon saving the file so the execution turn remains a single, unchained command line that whitelists the script path directly without repetitive approval friction.
3. **Verify Outcome & Record Invocation**:
   - Check the command exit code and output against expectations.
   - When `agent-skills-mcp` is available, call `snippet_record_invocation` with `name`, `version`, `args`, `exit_code`, and optional `duration_ms`/`note` (plus `project: "global"` and matching `scope` for shared snippets) to persist an audit trail in the snippet ledger.
   - Stop and inspect if the script fails. If failure remediation requires code changes, create a new versioned snippet (`snippet_create` auto-increments to `_v2`, or manually save `_v2`) and restart Step 5.

Verify: The snippet executed cleanly and satisfied the intended operation without `chmod` compound commands or in-place file modifications.

---

## Step 7: Post-Execution Lifecycle Management

Based on the reusability decision from Step 2:

- **With `agent-skills-mcp` (Preferred)**:
  - Use `snippet_list` (with optional `filter` expr-lang expressions and `limit`) / `snippet_get` (returns `body` by default; pass `exclude_body: true` for metadata only, and `project: "global"` with matching `scope` for shared snippets) to inspect active or superseded versions without reading managed files directly.
  - Use `snippet_deprecate` (passing `project: "global"` and matching `scope` for shared snippets) to strip execute permissions (`0400`) from versions no longer needed, and `snippet_cleanup` (previewing with `dry_run: true` when appropriate) to remove deprecated files and completed `one-off` snippets (`include_active_one_off: true`) while preserving metadata and invocation history.
- **Manual fallback**: Clean up completed `one-off` or superseded `_v1` files and retain documented `reusable` scripts per [manual-fallback.md](references/manual-fallback.md) (references/manual-fallback.md).

Verify: Unneeded temporary files and superseded snippet versions are disposed of, and reusable scripts are preserved in their designated locations.

---

## Guidelines

- **Extract complex commands into documented snippet files**: Convert commands meeting the avoidance thresholds (≥4 chained commands, ≥120 characters, ≥3 lines, or non-trivial `-c`/`-e` payloads) into snippet files so users can inspect and approve them cleanly.
- **Execute snippets directly as standalone binaries**: Execute snippets directly via `<path> [args...]` or `./<name> [args...]`; strictly prohibit generic interpreter prefixes (`bash`, `python3`) and `chmod +x ... && exec ...` compound patterns to keep the script path as `argv[0]` for pinpointed authorization without repetitive approval friction.
- **Rely on script path for approval whitelisting**: Keep the command line clean and unchained so approval engines bind permissions specifically to the immutable script binary rather than broad interpreters.
- **Require self-descriptive snippet names**: Give snippets explicit, self-evident names reflecting exact scope and action (e.g. `rebase_and_test_worktree.sh`), avoiding ambiguous or generic names that fail to convey functionality or could be mistaken for pre-existing local repository tools.
- **Pass inputs via explicit CLI arguments**: Expose inputs as positional arguments or flags rather than ambient environment variables so every invocation is self-contained in terminal history.
- **Use option-array parameterization with fixed commands**: Build dynamic flag lists with arrays (`opts=(...); fixed_cmd "${opts[@]}"`) rather than `eval` or variable command/subcommand dispatch (`"$1"`, `git -C "$1" "$2"`) to prevent injection hazards and privilege escalation.
- **Layer shared vs. per-repository snippets in multi-repo workflows**: Store homogeneous, toolchain-independent operations under `project: "global"` (canonical `branch: "main"`) and keep repo-specific builds/tests/curried files per-repository. Reserve persistent prefix approval of `global` snippets for `readonly` (`ro_*`) operations; require per-invocation review or task-pinned Level 3 batch snippets for `write` and `destructive` (`rw_*`/`rm_*`) operations.
- **Include a complete documentation header**: Document purpose, arguments, usage, and prerequisites at the top of every snippet file.
- **Treat saved snippets as write-once (immutable)**: Write any revision, bug fix, or simplification to a new versioned file (e.g., `_v2`) rather than editing in place to prevent TOCTOU approval discrepancies.
- **Audit intelligibility before execution**: Evaluate every snippet with `snippet-review` prior to execution.
- **Output Pre-Execution Notice atomically with tool invocation**: Present the `### 📋 Snippet Pre-Execution Notice` block and invoke the execution tool within the exact same response turn; strictly prohibit yielding the chat turn to the user between notice output and tool execution.
- **Encapsulate atomic task stages rather than single command wrapping**: Group deterministic sequences of commands forming a single logical milestone (e.g., resolve -> commit -> verify) into an atomic snippet per [approvable-patterns.md](references/approvable-patterns.md) (references/approvable-patterns.md) to prevent script proliferation and approval fatigue, while keeping dynamic subcommands strictly forbidden.
- **Curry multi-target batches into zero-argument monitor snippets**: For repetitive polling across a fixed batch of items (e.g. active PR CI checks), curry the target list into a zero-argument snippet (e.g. `./check_active_prs_status.sh`) to enable invariant, friction-free re-execution under approval rules without argument drift.
- **Universal directory context encapsulation**: Validate target paths and enter the target directory via `cd "${target_dir:?}"` inside the script per [approvable-patterns.md](references/approvable-patterns.md) (references/approvable-patterns.md) instead of relying on tool-specific options (`git -C` vs `gh`).
- **Curry target files for persistent read approval**: When repeatedly searching or inspecting a specific target file (e.g., `grep [options] <pattern> <file>`), curry the target file path inside a dedicated snippet per [approvable-patterns.md](references/approvable-patterns.md) (references/approvable-patterns.md) so users can grant persistent read approval for that file via prefix matching without granting blanket read access to the rest of the filesystem.
- **Constrain operational scope**: Restrict broad CLI tools (`gh`, `aws`, `kubectl`) to specific subcommands or exact targets per [approvable-patterns.md](references/approvable-patterns.md) (references/approvable-patterns.md) to reduce review friction.
- **Treat `agent-skills-mcp` snippet storage as opaque**: When `agent-skills-mcp` is available, always use `snippet_get` (which returns `body` by default) and `snippet_list` to inspect snippet contents and metadata. Never directly read, list, or modify files inside the MCP server's managed storage directory using file-read tools or shell commands; use the returned `path` only for host-shell execution (`argv[0]`).
