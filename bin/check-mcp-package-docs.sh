#!/usr/bin/env bash
set -euo pipefail

target_dirs=("$@")
if ((${#target_dirs[@]} == 0)); then
  target_dirs=(cmd internal e2e)
fi

failed=0

check_doc_go() {
  local doc_file="$1"
  local pkg_name=""
  local pkg_count=0
  local has_pkg_comment=0
  local prev_is_comment=0
  local line

  while IFS= read -r line || [ -n "${line}" ]; do
    if [[ "${line}" =~ ^[[:space:]]*$ ]]; then
      prev_is_comment=0
      has_pkg_comment=0
      continue
    fi
    if [[ "${line}" =~ ^// ]]; then
      if ((pkg_count > 0)); then
        printf 'doc.go must not have comments after package declaration: %s\n' "${doc_file}" >&2
        return 1
      fi
      if [[ "${line}" =~ ^//[[:space:]]Package[[:space:]]+([A-Za-z0-9_]+) ]]; then
        has_pkg_comment=1
      fi
      prev_is_comment=1
      continue
    fi
    if [[ "${line}" =~ ^package[[:space:]]+([A-Za-z0-9_]+)[[:space:]]*$ ]]; then
      if ((prev_is_comment == 0)); then
        printf 'doc.go package comment must immediately precede package declaration without blank lines: %s\n' "${doc_file}" >&2
        return 1
      fi
      pkg_name="${BASH_REMATCH[1]}"
      pkg_count=$((pkg_count + 1))
      prev_is_comment=0
      continue
    fi
    printf 'doc.go must contain only package comment and package declaration: %s (unexpected line: %s)\n' "${doc_file}" "${line}" >&2
    return 1
  done <"${doc_file}"

  if ((pkg_count != 1)); then
    printf 'doc.go must declare exactly one package statement: %s (found %d)\n' "${doc_file}" "${pkg_count}" >&2
    return 1
  fi
  if ((has_pkg_comment == 0)); then
    printf 'doc.go is missing a "// Package %s ..." doc comment: %s\n' "${pkg_name}" "${doc_file}" >&2
    return 1
  fi
  if ! grep -Eq "^// Package ${pkg_name}([[:space:]]|$)" "${doc_file}"; then
    printf 'doc.go package comment must start with "// Package %s": %s\n' "${pkg_name}" "${doc_file}" >&2
    return 1
  fi

  printf '%s' "${pkg_name}"
  return 0
}

check_duplicate_pkg_comments() {
  local pkg_dir="$1"
  local pkg_name="$2"
  local go_file
  local file_pkg

  while IFS= read -r -d '' go_file; do
    if [ "$(basename "${go_file}")" = "doc.go" ]; then
      continue
    fi
    file_pkg="$(awk '/^package[[:space:]]+/ { print $2; exit }' "${go_file}")"
    if [ "${file_pkg}" != "${pkg_name}" ]; then
      continue
    fi
    if grep -Eq "^// Package ${pkg_name}([[:space:]]|$)" "${go_file}"; then
      printf 'duplicate package doc comment outside doc.go: %s\n' "${go_file}" >&2
      failed=1
    fi
  done < <(find "${pkg_dir}" -maxdepth 1 -type f -name '*.go' -print0 | sort -z)
}

while IFS= read -r pkg_dir; do
  [ -n "${pkg_dir}" ] || continue

  doc_file="${pkg_dir}/doc.go"
  readme_file="${pkg_dir}/README.md"

  if [ ! -s "${doc_file}" ]; then
    printf 'missing or empty doc.go: %s\n' "${doc_file}" >&2
    failed=1
  else
    if pkg_name="$(check_doc_go "${doc_file}")"; then
      check_duplicate_pkg_comments "${pkg_dir}" "${pkg_name}"
    else
      failed=1
    fi
  fi

  if [ ! -s "${readme_file}" ]; then
    printf 'missing or empty README.md: %s\n' "${readme_file}" >&2
    failed=1
  fi

  # Invariant I7: every Go package README must be linked from docs/architecture.md when present.
  if [ -f "docs/architecture.md" ] && ! grep -Fq "${pkg_dir}/README.md" "docs/architecture.md"; then
    printf 'missing package README link in docs/architecture.md: %s/README.md (Invariant I7)\n' "${pkg_dir}" >&2
    failed=1
  fi
done < <(find "${target_dirs[@]}" -type f -name '*.go' -exec dirname {} + | LC_ALL=C sort -u)

exit "${failed}"
