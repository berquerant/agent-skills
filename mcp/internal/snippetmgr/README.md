# `internal/snippetmgr`

Implements the `snippet-manager` MCP feature managing the end-to-end lifecycle of extracted shell and Python command snippets under `$XDG_STATE_HOME/agent-skills-mcp/snippets` backing the [`command-snippet`](../../../skills/command-snippet/SKILL.md) and [`cli-command-splitter`](../../../skills/cli-command-splitter/SKILL.md) skills.

## Responsibilities

- Evaluate inline shell commands against `command-snippet` extraction thresholds (`snippet_check_inline`) using [`internal/snippet`](../snippet/README.md) AST analysis.
- Validate self-descriptive naming, required header comments, and structured discovery metadata (`tools`, `access_mode`, `categories`, `args`, `output`, `tags`).
- Persist immutable versioned snippet scripts with `0500` permissions, SHA-256 digest and inode recording, automatic deprecation of prior versions, and a compact Pre-Execution Notice skeleton.
- Maintain a zstd-compressed listing index (`index.json.zst`) with `expr-lang` query filtering (`snippet_list`) across metadata fields and snippet bodies.
- Verify script integrity (`snippet_verify`), record host execution logs (`snippet_record_invocation`), deprecate versions (`0400`), and clean up deprecated or one-off script files while preserving metadata history.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `snippet_check_inline` | Read-only | Check whether an inline command exceeds extraction thresholds and return AST audit results. |
| `snippet_create` | Write (non-idempotent) | Audit, validate, and save an immutable `0500` versioned snippet, auto-deprecating prior versions. |
| `snippet_get` | Read-only | Retrieve snippet body, metadata, version history, audit report, and invocation records. |
| `snippet_list` | Read-only | Query managed snippets by project, branch, scope, status, or `expr-lang` filter expression. |
| `snippet_verify` | Read-only | Confirm a version is active, executable, write-protected, and matches its recorded SHA-256 digest and inode. |
| `snippet_record_invocation` | Write (non-idempotent) | Append a host execution record (args, exit code, duration, note) to the metadata ledger. |
| `snippet_deprecate` | Write (idempotent) | Mark active version(s) deprecated and strip execute permissions (`0400`). |
| `snippet_cleanup` | Destructive (idempotent) | Delete deprecated (and optionally active one-off) script files while retaining metadata history. |

## Architecture & Storage

```mermaid
stateDiagram-v2
    [*] --> active : snippet_create (mode 0500)
    active --> deprecated : snippet_deprecate or newer version (mode 0400)
    deprecated --> cleaned : snippet_cleanup (file removed, metadata kept)
    active --> cleaned : snippet_cleanup (one-off scope)
```

```text
<snippet-root>/                   # default: $XDG_STATE_HOME/agent-skills-mcp/snippets
├── index.json.zst                # zstd-compressed listing index for snippet_list
└── <project>/<branch>/           # or global/
    └── <name>/
        ├── meta.json             # version history, SHA-256/inode, invocation records
        └── <name>__v<N>.<ext>    # immutable script file (0500 active / 0400 deprecated)
```

## Invariants & Security Boundaries

- **Write-once immutability**: Saved snippet files use mode `0500` (and `0400` once deprecated); modifying a snippet always produces a new incremented version.
- **Integrity verification**: `snippet_verify` checks status, permissions, SHA-256 digest, and inode before host execution.
- **Secret & path guarding**: Code and metadata are screened with [`internal/guard`](../guard/README.md) (`CheckNoSecrets`, `CheckPathAllowed`); disk mutations use [`internal/store`](../store/README.md) atomic writes and locks.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | `Feature` implementation (`NewFeature`) and registration of the 8 `snippet_*` tools. |
| [`models.go`](models.go) | `Scope`, `VersionStatus`, `AccessMode`, `Category`, `VersionRecord`, `InvocationRecord`, and tool input/output types. |
| [`inline_check.go`](inline_check.go) | `CheckInline` threshold evaluation (length, line count, chained operators, interpreter flags, AST audit). |
| [`naming.go`](naming.go) | Snippet filename validation, versioned path resolution, and header verification. |
| [`metadata_validate.go`](metadata_validate.go) | Validation of structured discovery metadata (`tools`, `access_mode`, `categories`, `args`, `output`, `tags`). |
| [`storage.go`](storage.go) | `Manager` directory layout, `0500`/`0400` write-once file operations, SHA-256/inode checks, and atomic metadata persistence. |
| [`filter.go`](filter.go) | Structured snippet filter matching (`snippetFilter`) and compact summary projection (`buildSnippetSummary`). |
| [`index.go`](index.go) | Zstd-compressed listing index (`index.json.zst`) maintenance and fast lookup. |
| [`filter_expr.go`](filter_expr.go) | Safe `expr-lang` expression compilation and evaluation for `snippet_list`. |
| [`registry.go`](registry.go) | `Create`, `Get`, `List`, `Verify`, and `RecordInvocation` operations. |
| [`lifecycle.go`](lifecycle.go) | `Deprecate` (stripping execute bits to `0400`) and `Cleanup` operations. |
| [`notice.go`](notice.go) | Compact Pre-Execution Notice and `next_action` directive formatting. |
| [`snippetmgr_test.go`](snippetmgr_test.go), [`inline_check_test.go`](inline_check_test.go), [`filter_expr_test.go`](filter_expr_test.go), [`get_test.go`](get_test.go), [`global_branch_test.go`](global_branch_test.go), [`index_test.go`](index_test.go), [`notice_test.go`](notice_test.go) | Unit and integration tests covering inline checks, lifecycle transitions, global/branch scoping, filtering, indexing, and notices. |

## Testing

Table-driven tests cover inline extraction thresholds, `expr-lang` filters, global vs. branch-scoped resolution, SHA-256/permission tampering detection, deprecation/cleanup lifecycles, and notice generation.
