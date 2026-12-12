# Staging Modes and Sandbox Behavior

Choose the staging mode in `cross-repo-worktree` based on whether the task requires editing/committing and how strictly the host sandbox restricts external `.git` directory access.

## Mode Comparison

| Mode | Command | Best For | Git Metadata Location | Cleanup |
|---|---|---|---|---|
| **Worktree (Read-only)** | `git -C <target> worktree add --detach <mount> <ref>` | Cross-repo code reading and search without creating branches | `<target>/.git/worktrees/` (outside `R`) | `git -C <target> worktree remove <mount>` |
| **Worktree (Modify)** | `git -C <target> worktree add <mount> -b <branch> <ref>` | Editing, local testing, and committing/pushing on a new branch | `<target>/.git/worktrees/` (outside `R`) | `git -C <target> worktree remove <mount>` |
| **Local Clone (Read-only)** | `git init -q <mount>` → `git -C <mount> fetch -q [--depth <n>] file://<abs-target> <refspec>` → `git -C <mount> checkout -q --detach FETCH_HEAD` | Read-only investigation where `git log` / `git blame` must also stay inside `R` | `<mount>/.git/` (inside `R`) | `rm -rf <mount>` (after user confirmation) |

> [!NOTE]
> Fetch from the target over `file://`; plain local-path clones ignore `--depth` (warning: `--depth is ignored in local clones`) and copy full history. For a remote-tracking base ref, use the full refspec (`origin/main` → `refs/remotes/origin/main`) so the clone reflects the target's fetched remote state instead of a possibly stale or work-in-progress local `main`. `<abs-target>` must be an absolute path, and `<mount>` must not already exist (`git init` silently reinitializes).
>
> **History depth** (`clone_depth` in `worktree_plan_commands`): omit `--depth` (`0`, default) when `git log` / `git blame` are needed — at `--depth 1`, blame attributes every line to the single boundary commit. Use `--depth <n>` only to read the latest content of large repositories.

## `.git` Pointer Sandbox Nuance

A `git worktree` checkout creates a `.git` **file** (not a directory) inside `<mount>`:

```text
gitdir: /path/to/<target>/.git/worktrees/<worktree-name>
```

Because of this pointer:
1. **File-level tools** (reading files, searching text, editing source files, running language tests/linters inside `<mount>`) operate solely within `R`'s directory tree.
2. **Git commands** (`git status`, `git add`, `git commit`, `git worktree remove`) follow `gitdir:` and read or write `<target>/.git/` outside `R`. In strict sandboxes, these git commands may still trigger permission prompts even though file edits do not.
3. If the task is strictly read-only and requires running `git log` or `git diff` repeatedly without touching `<target>/.git/`, prefer the local clone above with full history (objects are copied into `<mount>/.git/`, so the clone is self-contained inside `R`).

## Anchor Repository Hygiene

- **Use `git -C <R> rev-parse --git-path info/exclude`**: Adding `/.git-worktree/` to the resolved git exclude file hides staged worktrees from `R`'s `git status` without dirtying `R/.gitignore`, and works both when `R` is a standard repository (`.git/info/exclude`) and when `R` is itself a linked `git worktree` (where `.git` is a file pointing to `<common-dir>`).
- **Dot-prefixed directory**: Placing external worktrees under `.git-worktree/_external/` ensures tools that skip dot-directories (such as `go test ./...` and common search tools) do not accidentally traverse external repositories. If a project linter or bundler still scans dot-directories, add `.git-worktree/` to that tool's local ignore file only if needed.
