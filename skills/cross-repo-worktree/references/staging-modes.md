# Staging Modes and Sandbox Behavior

Choose the staging mode in `cross-repo-worktree` based on whether the task requires editing/committing and how strictly the host sandbox restricts external `.git` directory access.

## Mode Comparison

| Mode | Command | Best For | Git Metadata Location | Cleanup |
|---|---|---|---|---|
| **Worktree (Read-only)** | `git -C <target> worktree add --detach <mount> <ref>` | Cross-repo code reading and search without creating branches | `<target>/.git/worktrees/` (outside `R`) | `git -C <target> worktree remove <mount>` |
| **Worktree (Modify)** | `git -C <target> worktree add <mount> -b <branch> <ref>` | Editing, local testing, and committing/pushing on a new branch | `<target>/.git/worktrees/` (outside `R`) | `git -C <target> worktree remove <mount>` |
| **Local Clone (Read-only)** | `git clone --local --depth 1 <target> <mount>` | Read-only investigation where `git log` / `git blame` must also stay inside `R` | `<mount>/.git/` (inside `R`) | `rm -rf <mount>` (after user confirmation) |

## `.git` Pointer Sandbox Nuance

A `git worktree` checkout creates a `.git` **file** (not a directory) inside `<mount>`:

```text
gitdir: /path/to/<target>/.git/worktrees/<worktree-name>
```

Because of this pointer:
1. **File-level tools** (reading files, searching text, editing source files, running language tests/linters inside `<mount>`) operate solely within `R`'s directory tree.
2. **Git commands** (`git status`, `git add`, `git commit`, `git worktree remove`) follow `gitdir:` and read or write `<target>/.git/` outside `R`. In strict sandboxes, these git commands may still trigger permission prompts even though file edits do not.
3. If the task is strictly read-only and requires running `git log` or `git diff` repeatedly without touching `<target>/.git/`, prefer `git clone --local --depth 1` (omitting `--shared` so objects are self-contained inside `R`).

## Anchor Repository Hygiene

- **Use `R/.git/info/exclude`**: Adding `/.git-worktree/` to `<R>/.git/info/exclude` hides staged worktrees from `R`'s `git status` without dirtying `R/.gitignore`.
- **Dot-prefixed directory**: Placing external worktrees under `.git-worktree/_external/` ensures tools that skip dot-directories (such as `go test ./...` and common search tools) do not accidentally traverse external repositories. If a project linter or bundler still scans dot-directories, add `.git-worktree/` to that tool's local ignore file only if needed.
