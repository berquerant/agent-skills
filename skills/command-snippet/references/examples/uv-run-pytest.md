# Approvable Example: Purpose-Pinned `uv run` Test Execution (`uv-run-pytest`)

## 1. Overview & Use Cases

Runs `pytest` inside a project's locked `uv` environment for a validated relative test path without allowing arbitrary command execution or lockfile mutation.

### Why Subcommand Pinning Alone Is Insufficient
For runner and launcher subcommands such as `uv run`, `npx`, `cargo run`, or `docker run`, pinning only the subcommand does **not** reduce risk:

```bash
# ANTI-PATTERN: Fixing only 'uv run' still allows arbitrary command execution
uv run "$@"                    # Can run: uv run bash -c "rm -rf ..."
uv run python "$@"             # Can run: uv run python -c "import os; ..."
```

To make a runner snippet genuinely approvable, you must constrain **beyond the subcommand**:
1. **Pin the exact inner tool and mode**: Hardcode `pytest` (never accept a command or interpreter argument).
2. **Prevent implicit environment mutation**: Pass `--frozen` so `uv run` does not resolve network dependencies or rewrite `uv.lock`.
3. **Restrict trailing arguments to validated paths**: Accept only a relative test path (rejecting `..` and leading `-`) and terminate flags with `--`.

---

## 2. Approvable Script Implementation

Save this script as `run_uv_pytest.sh`:

```bash
#!/usr/bin/env bash
#
# Description:
#   Runs pytest via 'uv run --frozen' for a validated relative test path.
#   Constrains 'uv run' strictly to pytest so arbitrary commands cannot execute
#   and uv.lock is never mutated implicitly.
#
# Arguments:
#   $1 - repo_dir  (path to local repository root)
#   $2 - test_path (optional, relative test file or directory; defaults to 'tests')
#
# Usage:
#   ./run_uv_pytest.sh /path/to/repo
#   ./run_uv_pytest.sh /path/to/repo tests/unit/test_parser.py
#
# Prerequisites:
#   uv, pre-synced project environment with pytest and uv.lock
#
set -euo pipefail

repo_dir="${1:?Error: repository directory is required}"
test_path="${2:-tests}"

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Repository directory not found: ${repo_dir}" >&2
  exit 1
fi

if [[ ! "${test_path}" =~ ^[A-Za-z0-9][A-Za-z0-9._/-]*$ ]] \
  || [[ "${test_path}" == *".."* || "${test_path}" == *"//"* ]] \
  || [[ "${test_path}" == *"/" || "${test_path}" == *"/."* ]]; then
  echo "Error: Invalid relative test path: ${test_path}" >&2
  exit 1
fi

cd -- "${repo_dir}"
exec uv run --frozen -- pytest -- "${test_path}"
```

---

## 3. Parameters & Validation Specifications

| Parameter | Type | Required | Description & Validation |
|---|---|:---:|---|
| `$1` (`repo_dir`) | Path | Yes | Local repository root containing `pyproject.toml` and `uv.lock`. Verified with `[[ -d "${repo_dir}" ]]`. |
| `$2` (`test_path`) | Relative Path | No | Target test file or directory. Defaults to `tests`. Validated against `^[A-Za-z0-9][A-Za-z0-9._/-]*$` and rejected if containing `..`, blocking path traversal and option injection (e.g., `-o`, `--import-mode`). |

- **Exit Codes**:
  - `0`: All selected tests passed.
  - `1` (or `pytest` non-zero): Invalid arguments, missing directory, test failures, or missing locked environment.

---

## 4. Safety & Side-Effect Evaluation

- **Arbitrary Execution Blocked**: The inner binary is hardcoded to `pytest` with no `"$@"` passthrough, eliminating the `uv run bash -c` / `uv run python -c` escape hatch.
- **Lockfile & Network Guard**: `--frozen` forbids `uv` from modifying `uv.lock` or silently re-resolving packages.
- **Mutation Scope**: Read-only with respect to source and lockfiles (subject to project test behavior such as local `.pytest_cache` creation).
- **Execution Model**: Uses `exec` to replace the shell process directly with `uv`.

---

## 5. Pre-Execution Notice Template

Present this notice to the user before running the snippet:

```markdown
### 📋 Snippet Pre-Execution Notice

- **Script**: [<project>/<branch>/reusable/run_uv_pytest v1](<file:///tmp/agent-skills-snippets/<project>--<branch>--reusable--run_uv_pytest-v1-<id8>.sh>) (Audit: Level 2 Moderate)
- **Invocation**: `/tmp/agent-skills-snippets/<project>--<branch>--reusable--run_uv_pytest-v1-<id8>.sh "/path/to/repo" "tests/unit/test_parser.py"`
- **Purpose**: Run `pytest` on [test_parser.py](<file:///path/to/repo/tests/unit/test_parser.py>) via `uv run --frozen` without mutating [uv.lock](<file:///path/to/repo/uv.lock>) or allowing arbitrary commands.
- **Arguments**: `$1` (`repo_dir`): [repo](<file:///path/to/repo>); `$2` (`test_path`): [test_parser.py](<file:///path/to/repo/tests/unit/test_parser.py>)
- **Side-Effects & Safety**: Read-only test execution (locked via `--frozen`; may update local `.pytest_cache`).
```

---

## 6. Variations & Adaptations

### Read-Only Linter Variant (`uv run --frozen -- ruff check`)
When constraining `uv run` strictly to static linting without auto-fix (`--fix` is omitted):

```bash
#!/usr/bin/env bash
#
# Description:
#   Runs read-only ruff lint checks via 'uv run --frozen' on a target path.
#
# Arguments:
#   $1 - repo_dir    (path to local repository root)
#   $2 - target_path (optional, relative path to lint; defaults to 'src')
#
# Usage:
#   ./run_uv_ruff_check.sh /path/to/repo
#   ./run_uv_ruff_check.sh /path/to/repo src/app
#
# Prerequisites:
#   uv, pre-synced project environment with ruff and uv.lock
#
set -euo pipefail

repo_dir="${1:?Error: repository directory is required}"
target_path="${2:-src}"

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Repository directory not found: ${repo_dir}" >&2
  exit 1
fi

if [[ ! "${target_path}" =~ ^[A-Za-z0-9][A-Za-z0-9._/-]*$ ]] \
  || [[ "${target_path}" == *".."* || "${target_path}" == *"//"* ]] \
  || [[ "${target_path}" == *"/" || "${target_path}" == *"/."* ]]; then
  echo "Error: Invalid relative target path: ${target_path}" >&2
  exit 1
fi

cd -- "${repo_dir}"
exec uv run --frozen -- ruff check -- "${target_path}"
```

### Zero-Argument Full Test Suite Variant (Level 3 Curry)
When running the full test suite repeatedly inside a single fixed repository with zero dynamic arguments:

```bash
#!/usr/bin/env bash
#
# Description:
#   Runs the full pytest suite in the current repository via 'uv run --frozen'.
#
# Arguments:
#   None
#
# Usage:
#   ./run_uv_pytest_all.sh
#
# Prerequisites:
#   uv, pre-synced project environment with pytest and uv.lock
#
set -euo pipefail

exec uv run --frozen -- pytest
```
