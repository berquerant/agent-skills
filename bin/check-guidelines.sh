#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/.." && pwd)"
readonly script_dir repo_root

cd "${repo_root}"

failed=0

# 1. Token economy (Invariant I9): AGENTS.md loads at every session start (<= 120 lines AND <= 8192 bytes).
readonly max_agents_lines=120
readonly max_agents_bytes=8192
agents_lines="$(wc -l <AGENTS.md | tr -d ' ')"
agents_bytes="$(wc -c <AGENTS.md | tr -d ' ')"
if ((agents_lines > max_agents_lines)); then
  printf 'AGENTS.md line limit exceeded: %d lines (max %d)\n' "${agents_lines}" "${max_agents_lines}" >&2
  failed=1
fi
if ((agents_bytes > max_agents_bytes)); then
  printf 'AGENTS.md byte limit exceeded: %d bytes (max %d)\n' "${agents_bytes}" "${max_agents_bytes}" >&2
  failed=1
fi

# 2. Invariant I5: Go toolchain version must match across go.mod, .mise.toml, AGENTS.md, docs/mcp-guidelines.md, and Dockerfile.
go_mod_ver="$(awk '/^go[[:space:]]+/ { print $2; exit }' go.mod)"
mise_go_ver="$(awk -F'"' '/^go[[:space:]]*=/ { print $2; exit }' .mise.toml)"
if [[ -z "${go_mod_ver}" || "${go_mod_ver}" != "${mise_go_ver}" ]]; then
  printf 'Go version mismatch: go.mod=%q .mise.toml=%q\n' "${go_mod_ver}" "${mise_go_ver}" >&2
  failed=1
fi
for doc in AGENTS.md docs/mcp-guidelines.md Dockerfile; do
  if ! grep -Eq "(^|[^0-9.])${go_mod_ver//./\\.}([^0-9.]|$)" "${doc}"; then
    printf 'Go version %s missing from %s (Invariant I5)\n' "${go_mod_ver}" "${doc}" >&2
    failed=1
  fi
done

# 3. Invariants I4 & I11: Dynamically parse .mise.toml to verify gate parity and non-mutating check/diff tasks.
if ! python3 - <<'PY'
import re
import sys
import tomllib
from pathlib import Path

data = tomllib.loads(Path(".mise.toml").read_text())
tasks = data.get("tasks", {})
guidelines = Path("docs/mcp-guidelines.md").read_text()

def expand_deps(root: str, seen: set[str]) -> set[str]:
    if root in seen:
        return seen
    seen.add(root)
    for dep in tasks.get(root, {}).get("depends", []):
        expand_deps(dep, seen)
    return seen

check_tasks = expand_deps("check", set()) - {"check"}
check_tasks |= expand_deps("mcp:lint", set())
failed = False

for name in sorted(check_tasks):
    needle = f"mise run {name}"
    if not re.search(rf"{re.escape(needle)}(?![A-Za-z0-9_:-])", guidelines):
        print(f'Verification gate "{needle}" missing from docs/mcp-guidelines.md (Invariant I4)', file=sys.stderr)
        failed = True

# Non-mutating check/diff tasks must not depend on generator tasks that overwrite tracked files.
mutating_names = {"diagrams:gen", "docs:gen", "mcp:readme-gen", "mcp:notice", "fmt", "mcp:fmt"}
for name, cfg in sorted(tasks.items()):
    if "diff" in name or "check" in name:
        deps = expand_deps(name, set()) - {name}
        bad = sorted(deps & mutating_names)
        if bad:
            print(f'Check/diff task "{name}" depends on mutating task(s): {", ".join(bad)} (Invariant I11)', file=sys.stderr)
            failed = True

sys.exit(1 if failed else 0)
PY
then
  failed=1
fi

# 4. Supply-chain pinning: external reusable workflows at jobs.<id>.uses must be pinned to a full 40-hex commit SHA.
while IFS= read -r -d '' wf; do
  while IFS= read -r line; do
    ref="${line#*uses: }"
    ref="${ref%% #*}"
    ref="$(printf '%s' "${ref}" | tr -d '[:space:]"'"'")"
    if [[ "${ref}" == *".github/workflows/"* && "${ref}" != ./* ]]; then
      if [[ ! "${ref}" =~ @[0-9a-f]{40}$ ]]; then
        printf 'Reusable workflow in %s must be pinned to a 40-hex commit SHA: %s\n' "${wf}" "${ref}" >&2
        failed=1
      fi
    fi
  done < <(grep -E '^[[:space:]]+uses:[[:space:]]+' "${wf}" || true)
done < <(find .github/workflows -maxdepth 1 -type f \( -name '*.yml' -o -name '*.yaml' \) -print0 | sort -z)

if ((failed == 0)); then
  echo "Guideline checks passed (AGENTS.md=${agents_lines}/${max_agents_lines} lines/${agents_bytes}B, Go=${go_mod_ver}, I4/I5/I11 synced, reusable workflows SHA-pinned)."
fi
exit "${failed}"
