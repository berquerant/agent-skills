#!/usr/bin/env bash
set -euo pipefail

target_dirs=("$@")
if ((${#target_dirs[@]} == 0)); then
  target_dirs=(cmd internal e2e)
fi

status=0
diff_output="$(gofmt -d -- "${target_dirs[@]}")" || status=$?

if [ -n "${diff_output}" ]; then
  printf '%s\n' "${diff_output}" >&2
  echo "Go files are not formatted. Run 'mise run mcp:fmt'." >&2
  exit 1
fi

exit "${status}"
