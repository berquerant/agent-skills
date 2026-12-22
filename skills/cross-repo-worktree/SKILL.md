---
name: cross-repo-worktree
description: >-
  Use this skill when investigating or modifying multiple related git repositories
  anchored from a primary workspace repository. Stages temporary worktrees under
  the anchor repository's git-excluded directory in one approved setup step for
  in-workspace access and clean teardown.
license: MIT
---

# Cross-Repo Worktree

Stage temporary worktrees (or local clones) of related git repositories inside an anchor workspace repository `R` so cross-repository file reads, searches, and edits stay within `R`'s workspace boundary after a single setup approval.

For staging mode trade-offs (`worktree --detach`, `worktree -b`, and local clone) and `.git` pointer sandbox behavior, see [staging-modes.md](references/staging-modes.md).

---

## Prerequisites

- `git` is installed and the anchor directory `R` is a git repository.
- Target external repositories are accessible locally (or via reachable remotes).
- Prefer `worktree_resolve_path`, `worktree_plan_commands`, and `worktree_parse_list` from `agent-skills-mcp` when available; fall back to the shell commands below when the MCP server is unavailable.

---

## Step 1: Scope & Target Discovery

Identify the anchor repository, target repositories, and staging mode before making any filesystem changes:

- **Shell gate**: Before running shell commands in this step (and subsequent staging/cleanup steps), call `snippet_list` (reusing shared `project: "global"`, `branch: "main"` helpers where available) and `snippet_check_inline` on the intended command; when it returns `should_extract: true` or approval friction applies, follow `command-snippet` (read-only local inspection may instead be split into short commands).

1. **Confirm Scope**:
   - **Anchor repository (`R`)**: The active primary workspace repository.
   - **Target repositories (`T_1, T_2, ...`)**: Local paths to related repositories (from user input or project discovery).
   - **Mode**:
     - **Read-only investigation**: `worktree --detach` (default, because it creates no branches in the target repository) or a local clone (full history by default; shallow only via `clone_depth`) if git history commands (`git log`, `git blame`) must also stay inside `R`.
     - **Modification**: `worktree -b <branch-name>` when edits and commits are planned.
2. **Inspect Target Repositories**:
   For each target repository `<target-path>`, fetch remote refs and resolve the default branch:
   ```sh
   git -C <target-path> fetch --prune origin
   git -C <target-path> symbolic-ref --short refs/remotes/origin/HEAD
   ```
   In modification mode, verify `<branch-name>` does not already exist locally or on `origin` (exit code 0 means it exists; run after the fetch above):
   ```sh
   git -C <target-path> show-ref --verify --quiet refs/heads/<branch-name>
   git -C <target-path> show-ref --verify --quiet refs/remotes/origin/<branch-name>
   ```
3. **Compute Mount Paths**:
   Use `worktree_resolve_path` (`mode: "external"`) or compose each path under `R`'s git-excluded external worktree namespace:
   ```text
   <R>/.git-worktree/_external/<repo-name>/<sanitized-branch-or-ref>
   ```
   When composing manually, replace `/` and other unsafe characters with `-` (e.g. `feat/x` → `feat-x`) to match `worktree_resolve_path`.
   Use `worktree_plan_commands` (`action: "setup"`) to synthesize shell-safe staging commands and the git exclude snippet (`git -C <R> rev-parse --git-path info/exclude`) for the approval gate.

Verify: Anchor `R`, target paths, staging mode, base refs, and collision-free mount paths are determined.

---

## Step 2: Approve & Stage Worktrees

Present the setup plan (target repositories, mode, base refs, mount paths under `R`, and the git exclude update) and obtain **one-time explicit user approval** before executing:

1. **Exclude from `R` Without Modifying `.gitignore`**:
   Add `/.git-worktree/` to `R`'s git exclude file (resolved via `git rev-parse --git-path info/exclude` so it works both in standard repositories and when `R` itself is a linked git worktree) idempotently so `R`'s tracked `.gitignore` and `git status` remain clean:
   ```sh
   exclude="$(git -C <R> rev-parse --git-path info/exclude)"
   mkdir -p "$(dirname "$exclude")"
   grep -qxF '/.git-worktree/' "$exclude" 2>/dev/null || printf '\n/.git-worktree/\n' >> "$exclude"
   ```
2. **Create Staged Worktrees (or Local Clones)**:
   Ensure parent directories exist, then stage each target according to the approved mode:
   ```sh
   mkdir -p <R>/.git-worktree/_external/<repo-name>
   # Read-only investigation:
   git -C <target-path> worktree add --detach <mount-path> <base-ref>
   # Modification mode:
   git -C <target-path> worktree add <mount-path> -b <branch-name> <base-ref>
   ```
   (For local-clone read-only isolation, see [staging-modes.md](references/staging-modes.md).)
3. **Verify Staging**:
   Run `git -C <target-path> worktree list --porcelain` (parsing with `worktree_parse_list` when available) and check `R` status:
   ```sh
   git -C <target-path> worktree list
   git -C <R> status --short
   ```

Verify: All staged worktrees appear in their target `git worktree list`, and `git -C <R> status --short` shows no untracked `.git-worktree` entries.

---

## Step 3: Operate Within Mounted Worktrees

Perform cross-repository investigation or edits directly under `<R>/.git-worktree/_external/<repo-name>/<sanitized-branch-or-ref>`:

- **In-workspace file access**: File reads, searches, and edits inside the mounted directory stay within `R`'s workspace boundary.
- **Git metadata boundary**: A `git worktree`'s `.git` file points to `<target-path>/.git/worktrees/...` outside `R`. Git write operations (`git commit`, `git push`) still touch `<target-path>/.git` and may require approval in strict sandboxes.
- **Hand-off**:
  - For structured investigation or planning, follow `explore-plan-execute` or `evidentiary-inquiry`.
  - For committing, pushing, or opening linked PRs/MRs across repositories, hand off to `change-message` or `multi-repo-change`.

Verify: Planned investigation or cross-repository edits and local checks are complete.

---

## Step 4: Teardown & Cleanup

Once the user confirms that cross-repository work is complete (or asks to clean up):

1. **Remove Staged Worktrees**:
   For each mounted worktree, remove it cleanly via its parent repository:
   ```sh
   git -C <target-path> worktree remove <mount-path>
   git -C <target-path> worktree prune
   ```
   If uncommitted changes exist, confirm with the user before passing `--force`. For local clones, confirm before removing `<mount-path>`.
2. **Clean Up Empty Directories**:
   Remove empty `<R>/.git-worktree/_external/` directories if no external worktrees remain (depth-limited so empty directories inside remaining worktrees are untouched):
   ```sh
   find <R>/.git-worktree/_external -mindepth 1 -maxdepth 2 -type d -empty -delete
   ```

Verify: Temporary worktrees no longer appear in `git -C <target-path> worktree list`, and `<R>/.git-worktree/_external/` is clean.

---

## Guidelines

- **Require one-time setup approval before staging**: Present the full target list, mode, and mount paths before running setup commands so workspace boundaries are expanded only with explicit user consent.
- **Exclude via git `info/exclude`, not `.gitignore`**: Register `/.git-worktree/` in `R`'s git exclude file (resolved via `git -C <R> rev-parse --git-path info/exclude`) so the anchor repository's tracked files and diffs stay clean—even when `R` itself is a linked git worktree.
- **Keep external checkouts isolated from primary working trees**: Stage from remote default branches or explicit refs via `worktree` or local clone so in-progress work in target repositories is never overwritten.
- **Respect the `.git` pointer boundary**: Treat file operations under `<R>/.git-worktree/_external/` as in-workspace, and handle `git commit`/`push`/`worktree remove` with appropriate approval when sandboxes restrict external `.git` writes.
- **Confirm before force-removing or discarding changes**: Never pass `--force` to `git worktree remove` or delete dirty clones without explicit user confirmation.
- **Reuse shared cross-repo snippets for common git/worktree steps**: Prefer `project: "global"` snippets (`readonly` / `ro_*` for inspection, explicitly reviewed `write`/`destructive` / `rw_*`/`rm_*` for mutations) over duplicating identical scripts per target repository.
