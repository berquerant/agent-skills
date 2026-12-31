# `internal/snippetmgr`

Implements the `snippet-manager` MCP feature managing the end-to-end lifecycle of extracted execution snippets (`.sh`, `.py`, `.go`) under an opaque server-managed root directory (default `$XDG_STATE_HOME/agent-skills-mcp/snippets`) backing the [`command-snippet`](../../skills/command-snippet/SKILL.md) and [`cli-command-splitter`](../../skills/cli-command-splitter/SKILL.md) skills.

## Responsibilities

- Evaluate inline commands against `command-snippet` extraction thresholds (`snippet_check_inline`) using [`internal/snippet`](../snippet/README.md) syntax-tree analysis.
- Validate self-descriptive naming, required header comments, language-specific entrypoint/hardening rules (shebang + `set -euo pipefail` for shell, Python shebang for Python, `package main` without shebang for Go), and structured discovery metadata (`tools`, `access_mode`, `categories`, `args`, `output`, `tags`).
- Persist immutable versioned snippet scripts (`.sh`, `.py`, `.go`) with read-only `0400` permissions and SHA-256 digests, auto-deprecating prior versions while forbidding cross-version language-family switches.
- Retrieve and verify snippet bodies (`snippet_get`: active status, read-only immutability, SHA-256 digest) along with a compact Pre-Execution Notice and fixed-prefix host staging path (`/tmp/agent-skills-snippets/<project>--<branch>--<scope>--<name>-v<version>-<id8>.<ext>`, plus `temp_binary_path`, reproducible `build_command` embedding the source SHA-256 in Go `buildid`, and `verify_command` (`go tool buildid`) for `.go`).
- Maintain a zstd-compressed listing index (`index.json.zst`) with `expr-lang` query filtering (`snippet_list`) across metadata fields and snippet bodies.
- Record host execution logs (`snippet_record_invocation`), deprecate versions (`snippet_deprecate`), and clean up deprecated or one-off script files (`snippet_cleanup`) while preserving metadata history.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `snippet_check_inline` | Read-only | Check whether an inline command or snippet exceeds extraction thresholds and return syntax-tree audit results. |
| `snippet_create` | Write (non-idempotent) | Audit, validate, and save an immutable `0400` versioned snippet (`.sh`, `.py`, `.go`), auto-deprecating prior versions. |
| `snippet_get` | Read-only | Verify status, immutability, and SHA-256 digest and return compact selected-version metadata, snippet body, Pre-Execution Notice, and fixed-prefix `temp_script_path` (with opt-in `include_history` / `include_invocations`). |
| `snippet_list` | Read-only | Query managed snippets by project, branch, scope, status, or `expr-lang` filter expression (`detail`: `"compact"` default or `"full"`). |
| `snippet_record_invocation` | Write (non-idempotent) | Append a host execution record (args, exit code, duration, note) to the metadata ledger. |
| `snippet_deprecate` | Write (idempotent) | Mark active version(s) deprecated. |
| `snippet_cleanup` | Destructive (idempotent) | Delete deprecated (and optionally active one-off) script files while retaining metadata history. |

## Architecture & Storage

<!-- BEGIN GENERATED: diagram:snippetmgr-state -->
```mermaid
stateDiagram-v2
    [*] --> active : snippet_create (mode 0400)
    active --> deprecated : snippet_deprecate or newer version
    deprecated --> cleaned : snippet_cleanup (file removed, metadata kept)
    active --> cleaned : snippet_cleanup (one-off scope)
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### States

| State | Description |
| --- | --- |
| `active` | Immutable read-only snippet script (mode 0400) eligible for verified retrieval. |
| `deprecated` | Superseded or explicitly deprecated snippet retained in metadata history. |
| `cleaned` | Script file removed from disk while preserving the metadata ledger. |

#### Transitions

| From | To | Trigger & Description |
| --- | --- | --- |
| `[*]` | `active` | Writes a new immutable snippet version with mode 0400. |
| `active` | `deprecated` | Marks the active version deprecated when superseded or retired. |
| `deprecated` | `cleaned` | Deletes the script file while retaining historical metadata. |
| `active` | `cleaned` | Optionally removes active one-off scripts during cleanup. |

</details>
<!-- END GENERATED: diagram:snippetmgr-state -->

## Invariants & Security Boundaries

- **Opaque server storage**: Server storage absolute paths (and `file://` links to server storage) are never returned to callers; agents retrieve verified snippet bodies via `snippet_get` and stage them atomically into `/tmp/agent-skills-snippets/`, and `pre_execution_notice` links only to that host-staged fixed-prefix `temp_script_path`.
- **Write-once read-only storage**: Saved snippet files use mode `0400`; modifying a snippet always produces a new incremented version.
- **Integrated SHA-256 verification**: `snippet_get` verifies active status, read-only permissions, and SHA-256 digest before returning `valid: true` and `pre_execution_notice`.
- **Secret & path guarding**: Code and metadata are screened with [`internal/guard`](../guard/README.md) (`CheckNoSecrets`, `CheckPathAllowed`); disk mutations use [`internal/store`](../store/README.md) atomic writes and locks.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | `Feature` implementation (`NewFeature`) and registration of the 7 `snippet_*` tools. |
| [`models.go`](models.go) | `Scope`, `VersionStatus`, `AccessMode`, `Category`, `VersionRecord`, `InvocationRecord`, and tool input/output types. |
| [`inline_check.go`](inline_check.go) | `CheckInline` threshold evaluation (length, line count, chained commands), AST audit delegation, and non-blocking `cache_hint` detection for fetch-filter pipelines. |
| [`naming.go`](naming.go) | Snippet filename validation, language normalization (Shell/Go/Python), and header/hardening verification. |
| [`metadata_validate.go`](metadata_validate.go) | Validation of structured discovery metadata (`tools`, `access_mode`, `categories`, `args`, `output`, `tags`). |
| [`storage.go`](storage.go) | `Manager` directory layout, `0400` write-once file operations, SHA-256 helper, and atomic metadata persistence. |
| [`filter.go`](filter.go) | Structured snippet filter matching (`snippetFilter`) and compact summary projection (`buildSnippetSummary`). |
| [`index.go`](index.go) | Zstd-compressed listing index (`index.json.zst`) maintenance and fast lookup. |
| [`filter_expr.go`](filter_expr.go) | Safe `expr-lang` expression compilation and evaluation for `snippet_list`. |
| [`registry.go`](registry.go) | `Create` and `List` operations. |
| [`get.go`](get.go) | `Get` operation with integrated status, `0400` immutability, and SHA-256 verification. |
| [`lifecycle.go`](lifecycle.go) | `RecordInvocation`, `Deprecate`, and `Cleanup` operations. |
| [`notice.go`](notice.go) | Fixed-prefix `TempScriptPrefix`, `FormatTempScriptPath`, `FormatGoBuildCommand`, `FormatGoVerifyCommand`, and Pre-Execution Notice formatting. |
| [`snippetmgr_test.go`](snippetmgr_test.go), [`multilang_test.go`](multilang_test.go), [`inline_check_test.go`](inline_check_test.go), [`filter_expr_test.go`](filter_expr_test.go), [`filter_expr_bypass_test.go`](filter_expr_bypass_test.go), [`filter_hardening_test.go`](filter_hardening_test.go), [`get_test.go`](get_test.go), [`global_branch_test.go`](global_branch_test.go), [`index_test.go`](index_test.go), [`list_detail_test.go`](list_detail_test.go), [`lifecycle_bounds_test.go`](lifecycle_bounds_test.go), [`notice_test.go`](notice_test.go) | Unit and integration tests covering inline checks, multi-language lifecycle (Shell/Go/Python), global/branch scoping, filtering, AST nesting & range-op hardening, compact/full list modes, invocation bounds, indexing, and notices. |

## Testing

Table-driven tests cover inline extraction thresholds, `expr-lang` filters, global vs. branch-scoped resolution, SHA-256/permission tampering detection, legacy metadata tolerance, deprecation/cleanup lifecycles, and notice generation without exposing server paths.
