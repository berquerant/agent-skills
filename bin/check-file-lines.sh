#!/usr/bin/env bash
set -euo pipefail

readonly max_lines="${1:-400}"
if [[ ! "${max_lines}" =~ ^[1-9][0-9]*$ ]]; then
  printf 'usage: %s [positive-int-max-lines] [dir...]\n' "$0" >&2
  exit 2
fi
if (($# > 0)); then
  shift
fi

target_dirs=("$@")
if ((${#target_dirs[@]} == 0)); then
  target_dirs=(cmd internal e2e)
fi

failed=0
while IFS= read -r -d '' file; do
  lines="$(wc -l <"${file}" | tr -d ' ')"
  if ((lines > max_lines)); then
    printf 'file line limit exceeded: %s has %d lines (max %d)\n' "${file}" "${lines}" "${max_lines}" >&2
    failed=1
  fi
done < <(find "${target_dirs[@]}" -type f -name '*.go' -print0 | sort -z)

exit "${failed}"
