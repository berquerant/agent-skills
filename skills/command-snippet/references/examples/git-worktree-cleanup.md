# Approvable Example: Git Worktree Cleanup (`git-worktree-cleanup`)

## 1. Overview & Use Cases

Safely removes a completed git worktree under `.git-worktree/<branch-name>` and deletes its corresponding local tracking branch.

### Triggers & Avoidance Thresholds
- **Multi-Command Chaining**: Combines `git worktree remove` and `git branch -d` into a single atomic teardown stage (`-D` / `--force` require a separate explicitly confirmed invocation).
- **Directory Scope Confinement**: Pins removal strictly under `.git-worktree/<branch-name>` and rejects `..` or leading `-` in `branch_name`, preventing accidental deletion of arbitrary repository directories.
- **Resource Leak Prevention**: Removes both the worktree registration and its local branch in one step so stale refs do not accumulate.

---

## 2. Approvable Script Implementation

Save this script as `cleanup_pr_worktree.sh`:

```bash
#!/usr/bin/env bash
#
# Description:
#   Removes an isolated git worktree under .git-worktree/<branch-name>
#   and deletes its corresponding local branch.
#
# Arguments:
#   $1 - branch_name (branch name to remove; no '..' or leading '-')
#   $2 - repo_dir    (optional, path to main repository root; defaults to '.')
#
# Usage:
#   ./cleanup_pr_worktree.sh feature/sample-update
#   ./cleanup_pr_worktree.sh feature/sample-update /path/to/repo
#
# Prerequisites:
#   git
#
set -euo pipefail

branch_name="${1:?Error: branch name is required}"
repo_dir="${2:-.}"

if [[ ! "${branch_name}" =~ ^[A-Za-z0-9][A-Za-z0-9._/-]*$ ]] \
  || [[ "${branch_name}" == *".."* || "${branch_name}" == *"//"* ]] \
  || [[ "${branch_name}" == *"/" || "${branch_name}" == *"/."* ]] \
  || [[ "${branch_name}" == *.lock ]]; then
  echo "Error: Invalid branch name: ${branch_name}" >&2
  exit 1
fi

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Main repository directory not found: ${repo_dir}" >&2
  exit 1
fi

cd -- "${repo_dir}"
worktree_path=".git-worktree/${branch_name}"

# Remove safely (fails if dirty or unmerged; pass --force / -D only after explicit user confirmation)
git worktree remove -- "${worktree_path}"
git branch -d -- "${branch_name}"
echo "Worktree cleanup completed for ${branch_name}."
```

---

## 3. Parameters & Validation Specifications

| Parameter | Type | Required | Description & Validation |
|---|---|:---:|---|
| `$1` (`branch_name`) | String | Yes | Target branch name. Validated against `^[A-Za-z0-9][A-Za-z0-9._/-]*$` and rejected if containing `..`, confining removal strictly inside `.git-worktree/`. |
| `$2` (`repo_dir`) | Path | No | Optional main repository root. Defaults to `.`. Verified with `[[ -d ... ]]`. |

- **Exit Codes**:
  - `0`: Success (worktree removed and local branch deleted).
  - `1` (or git non-zero): Invalid branch name, missing repository directory, or missing worktree/branch.

---

## 4. Safety & Side-Effect Evaluation

- **Mutation Scope**: Destructively removes `.git-worktree/<branch-name>` on the local filesystem and deletes the local branch ref.
- **Isolation Guarantee**: Cannot traverse outside `.git-worktree/`, does not delete remote branches, and does not affect the main checkout.
- **Fail-Fast**: `set -euo pipefail` aborts before branch deletion if worktree removal fails.

---

## 5. Pre-Execution Notice Template

Present this notice to the user before running the snippet:

```markdown
### 📋 Snippet Pre-Execution Notice

- **Script**: [global/main/reusable/cleanup_pr_worktree v1](<file:///tmp/agent-skills-snippets/global--main--reusable--cleanup_pr_worktree-v1-<id8>.sh>) (Audit: Level 2 Moderate)
- **Invocation**: `/tmp/agent-skills-snippets/global--main--reusable--cleanup_pr_worktree-v1-<id8>.sh "feature/sample-update" "/path/to/repo"`
- **Purpose**: Remove isolated worktree `.git-worktree/feature/sample-update` and delete local branch `feature/sample-update`.
- **Arguments**: `$1` (`branch_name`): `feature/sample-update`; `$2` (`repo_dir`): [repo](<file:///path/to/repo>)
- **Side-Effects & Safety**: Destructive (removes [feature/sample-update](<file:///path/to/repo/.git-worktree/feature/sample-update>) from local filesystem and deletes local branch `feature/sample-update`; remote branches are untouched).
```

---

## 6. Variations & Adaptations

### Worktree Prune Only
When cleaning up stale worktree metadata after a directory was already deleted manually:

```bash
#!/usr/bin/env bash
#
# Description:
#   Prunes stale git worktree administrative metadata in a target repository.
#
# Arguments:
#   $1 - repo_dir (optional, path to main repository root; defaults to '.')
#
# Usage:
#   ./prune_worktrees.sh /path/to/repo
#
# Prerequisites:
#   git
#
set -euo pipefail

repo_dir="${1:-.}"

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Main repository directory not found: ${repo_dir}" >&2
  exit 1
fi

cd -- "${repo_dir}"
exec git worktree prune
```
