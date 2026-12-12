# `internal/snippetmgr`

Implements the `snippet-manager` MCP feature managing the end-to-end lifecycle of extracted shell and Python command snippets under `$XDG_STATE_HOME/agent-skills-mcp/snippets` backing the `command-snippet` and `cli-command-splitter` skills.

## Responsibilities

- Evaluate inline shell commands against `command-snippet` extraction thresholds (`snippet_check_inline`) using `internal/snippet` AST analysis.
- Validate self-descriptive naming, required header comments, and structured discovery metadata (`tools`, `access_mode`, `categories`, `args`, `output`, `tags`).
- Persist immutable versioned snippet scripts with `0500` permissions, SHA-256 digest and inode recording, automatic deprecation of prior versions, and a compact Pre-Execution Notice skeleton.
- Maintain a zstd-compressed listing index (`index.json.zst`) with `expr-lang` query filtering (`snippet_list`) across metadata fields and snippet bodies.
- Verify script integrity (`snippet_verify`), record host execution logs (`snippet_record_invocation`), deprecate versions (`0400`), and clean up deprecated or one-off script files while preserving metadata history.

## File Layout

| File | Role |
|---|---|
| `doc.go` | Package documentation comment. |
| `feature.go` | `Feature` implementation (`NewFeature`) and registration of the 8 `snippet_*` tools. |
| `models.go` | `Scope`, `VersionStatus`, `AccessMode`, `Category`, `VersionRecord`, `InvocationRecord`, and tool input/output types. |
| `inline_check.go` | `CheckInline` threshold evaluation (length, line count, chained operators, interpreter flags, AST audit). |
| `naming.go` | Snippet filename validation, versioned path resolution, and header verification. |
| `metadata_validate.go` | Validation of structured discovery metadata (`tools`, `access_mode`, `categories`, `args`, `output`, `tags`). |
| `storage.go` | `Manager` directory layout, `0500`/`0400` write-once file operations, SHA-256/inode checks, and atomic metadata persistence. |
| `index.go` | Zstd-compressed listing index (`index.json.zst`) maintenance and fast lookup. |
| `filter_expr.go` | Safe `expr-lang` expression compilation and evaluation for `snippet_list`. |
| `registry.go` | `Create`, `Get`, `List`, `Verify`, and `RecordInvocation` operations. |
| `lifecycle.go` | `Deprecate` (stripping execute bits to `0400`) and `Cleanup` operations. |
| `notice.go` | Compact Pre-Execution Notice and `next_action` directive formatting. |
| `*_test.go` | Unit and integration tests covering inline checks, lifecycle transitions, global/branch scoping, filtering, and notices. |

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

## Invariants & Security Boundaries

- **Write-once immutability**: Saved snippet files use mode `0500` (and `0400` once deprecated); modifying a snippet always produces a new incremented version.
- **Integrity verification**: `snippet_verify` checks status, permissions, SHA-256 digest, and inode before host execution.
- **Secret & path guarding**: Code and metadata are screened with `guard.CheckNoSecrets` and `guard.CheckPathAllowed`; disk mutations use `internal/store` atomic writes and locks.

## Testing

Table-driven tests cover inline extraction thresholds, `expr-lang` filters, global vs. branch-scoped resolution, SHA-256/permission tampering detection, deprecation/cleanup lifecycles, and notice generation.
