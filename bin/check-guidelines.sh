#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/.." && pwd)"
readonly script_dir repo_root

cd "${repo_root}"

failed=0

# 1. Token economy: AGENTS.md loads at every session start and must stay <= 120 lines.
readonly max_agents_lines=120
agents_lines="$(wc -l <AGENTS.md | tr -d ' ')"
if ((agents_lines > max_agents_lines)); then
  printf 'AGENTS.md line limit exceeded: %d lines (max %d)\n' "${agents_lines}" "${max_agents_lines}" >&2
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
  if ! grep -Fq "${go_mod_ver}" "${doc}"; then
    printf 'Go version %s missing from %s (Invariant I5)\n' "${go_mod_ver}" "${doc}" >&2
    failed=1
  fi
done

# 3. Invariant I4: Every verification subtask wired into [tasks.check] / [tasks."mcp:lint"] must be documented in docs/mcp-guidelines.md.
for task_name in lint check-skills check-skill-publish check-guidelines docs:diff mcp:check-licenses mcp:fmt-check mcp:fix mcp:vet mcp:golangci-lint mcp:readme-diff mcp:file-lines mcp:package-docs mcp:inspector-lint lizard mcp:test mcp:build; do
  if ! grep -Fq "mise run ${task_name}" docs/mcp-guidelines.md; then
    printf 'Verification gate "mise run %s" missing from docs/mcp-guidelines.md (Invariant I4)\n' "${task_name}" >&2
    failed=1
  fi
done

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
  echo "Guideline checks passed (AGENTS.md=${agents_lines}/${max_agents_lines} lines, Go=${go_mod_ver}, I4/I5 synced, reusable workflows SHA-pinned)."
fi
exit "${failed}"
