# Approvable Example: Git Worktree Force-Push with Lease (`git-worktree-push`)

## 1. Overview & Use Cases

Pushes a rebased branch from an isolated git worktree back to the remote repository using `--force-with-lease`.

### Triggers & Avoidance Thresholds
- **Critical Safety Guard**: Blindly running `git push -f` or `git push --force` destroys upstream work if remote changes occurred. This snippet mandates `--force-with-lease`.
- **Refspec & Option Injection Guard**: Validates `branch_name` and pushes explicitly using `refs/heads/${branch_name}`, preventing accidental remote branch deletion via `:branch` refspecs or leading `-` option injection.
- **Approval Whitelist Stability**: Provides an invariant, auditable script name (`push_worktree.sh`) with trailing arguments for user approval review.

---

## 2. Approvable Script Implementation

Save this script as `push_worktree.sh`:

```bash
#!/usr/bin/env bash
#
# Description:
#   Pushes a rebased branch from an isolated git worktree to origin
#   using --force-with-lease to prevent accidental remote overwrite.
#
# Arguments:
#   $1 - worktree_dir (path to the target git worktree)
#   $2 - branch_name  (local branch name to push; no ':', '..', or leading '-')
#
# Usage:
#   ./push_worktree.sh /path/to/worktree feature/sample-update
#
# Prerequisites:
#   git, origin remote configured
#
set -euo pipefail

worktree_dir="${1:?Error: worktree directory path is required}"
branch_name="${2:?Error: branch name is required}"

if [[ ! -d "${worktree_dir}" ]]; then
  echo "Error: Directory not found: ${worktree_dir}" >&2
  exit 1
fi

if [[ ! "${branch_name}" =~ ^[A-Za-z0-9][A-Za-z0-9._/-]*$ ]] \
  || [[ "${branch_name}" == *".."* || "${branch_name}" == *"//"* ]] \
  || [[ "${branch_name}" == *"/" || "${branch_name}" == *"/."* ]] \
  || [[ "${branch_name}" == *.lock ]]; then
  echo "Error: Invalid branch name: ${branch_name}" >&2
  exit 1
fi

cd -- "${worktree_dir}"

echo "Pushing '${branch_name}' to origin with --force-with-lease..."
exec git push --force-with-lease origin "refs/heads/${branch_name}"
```

---

## 3. Parameters & Validation Specifications

| Parameter | Type | Required | Description & Validation |
|---|---|:---:|---|
| `$1` (`worktree_dir`) | Path | Yes | Local path to the git worktree. Verified with `[[ -d ... ]]`. |
| `$2` (`branch_name`) | String | Yes | Local branch name to push. Validated against `^[A-Za-z0-9][A-Za-z0-9._/-]*$` and rejected if containing `..`, blocking `:branch` deletion refspecs and leading `-` flags. |

- **Exit Codes**:
  - `0`: Success (branch pushed to `origin`).
  - `1`: Directory missing, invalid branch name, or push rejected (e.g., lease expired due to upstream commit).

---

## 4. Safety & Side-Effect Evaluation

- **Mutation Scope**: Updates the matching remote branch on `origin`.
- **Safety Safeguard**: `--force-with-lease` guarantees that the push fails if someone else updated the remote branch since the last fetch. Qualifying the ref as `refs/heads/${branch_name}` prevents refspec deletion syntax.
- **Execution Model**: Uses `exec` to hand off execution directly to `git push`.

---

## 5. Pre-Execution Notice Template

Present this notice to the user before running the snippet:

```markdown
### 📋 Snippet Pre-Execution Notice

- **Script**: [global/main/reusable/push_worktree v1](<file:///tmp/agent-skills-snippets/global--main--reusable--push_worktree-v1-<id8>.sh>) (Audit: Level 2 Moderate)
- **Invocation**: `/tmp/agent-skills-snippets/global--main--reusable--push_worktree-v1-<id8>.sh "/path/to/worktree" "feature/sample-update"`
- **Purpose**: Push rebased branch `feature/sample-update` to `origin` with `--force-with-lease`.
- **Arguments**: `$1` (`worktree_dir`): [worktree](<file:///path/to/worktree>); `$2` (`branch_name`): `feature/sample-update`
- **Side-Effects & Safety**: Write (updates remote branch on `origin`; protected by `--force-with-lease` against overwriting unobserved upstream commits).
```

---

## 6. Variations & Adaptations

### Tracking Verification Prior to Push
When verifying that local `HEAD` matches the expected branch before pushing:

```bash
cd -- "${worktree_dir}"
current_branch="$(git rev-parse --abbrev-ref HEAD)"
if [[ "${current_branch}" != "${branch_name}" ]]; then
  echo "Error: Expected branch '${branch_name}', but worktree is on '${current_branch}'" >&2
  exit 1
fi
exec git push --force-with-lease origin "refs/heads/${branch_name}"
```
