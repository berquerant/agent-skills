# Staging, Multi-Repo Layering & Direct Execution

On-demand reference for `command-snippet` Steps 2 and 6.

---

## 1. Three-Layer Multi-Repository Snippet Scope

Always pass explicit `project` and `branch` slugs (never rely on git auto-derivation):

| Layer | `project` / `branch` | Use Case | Approval Policy |
|---|---|---|---|
| **Shared cross-repo** | `project: "global"`, `branch: "main"` | Toolchain-independent operations (`git`, `gh`, `glab`, worktrees) parameterized by trailing target directory (`$1`) | Persistent prefix approval only for `readonly` (`ro_*`) snippets |
| **Per-repository** | Explicit `project` and `branch` | Toolchain-specific workflows (tests, linters, builds, codegen, curried file inspection) | Per-repo review or `ro_*` prefix approval |
| **Task-scoped batch** | Current anchor `project` (Level 3, zero-arg) | Fixed-target monitoring or multi-repo mutations pinned to an explicit constant array | Per-invocation review or task-pinned whitelist |

---

## 2. Opaque Storage & Fixed-Prefix Host Staging

`snippet_create` stores scripts in opaque server-managed storage (`0400`, never returning server absolute paths). Before execution on the host:

1. Verify `/tmp/agent-skills-snippets` is a non-symlink directory owned by the current user (mode `0700`).
2. Stage the verified `body` atomically (temp file + `mv`) at the returned `temp_script_path`:
   `/tmp/agent-skills-snippets/<project>--<branch>--<scope>--<name>-v<version>-<id8>.<ext>`
3. **Interpreted snippets (`.sh`, `.py`)**: Set mode `0500` and execute `temp_script_path [args...]` directly (no `bash`/`sh`/`python3` prefix and no chained `chmod +x && exec`).
4. **Go snippets (`.go`)**:
   - Stage `.go` source at mode `0400`.
   - If `temp_binary_path` already exists, verify provenance with `verify_command` (`go tool buildid <temp_binary_path>` must equal source `sha256`).
   - Otherwise compile reproducibly via `build_command`:
     `go build -trimpath -buildvcs=false -ldflags="-buildid=<sha256>" -o <temp_binary_path> <temp_script_path>`
   - Set mode `0500` on `<temp_binary_path>` and execute it directly (never via `go run`).

---

## 3. Atomic Notice + Execution Topologies

Never run a snippet silently, and never yield a plain-text turn between emitting the Pre-Execution Notice and invoking execution:

- **With notification tool (`user-notification`)**:
  - Turn N: Output the 5-line Pre-Execution Notice text **and** call the notification tool in the same turn.
  - Turn N+1: Immediately invoke the staged snippet via the host shell once the notification tool returns.
- **Without notification tool**:
  - Same turn: Output the 5-line Pre-Execution Notice text **and** invoke the staged snippet in the same turn.
- **Prohibited**: Silent execution without a notice, or emitting a notice followed by ending the turn with no tool call.
