# `internal/guard`

Centralized security guardrail package enforcing sensitive path blocking, secret detection, log scrubbing, and declarative rule loading across all `agent-skills-mcp` features.

## Responsibilities

- Block filesystem access to sensitive filenames (e.g. `.env*`, credential files), private key/certificate extensions, and sensitive directory/system patterns, including best-effort symlink target resolution.
- Scan text payloads for secret patterns (API tokens, private keys, credential headers) before caching, logging, or persisting state.
- Redact sensitive keys and secret values from structured objects and error strings prior to emitting debug logs.
- Load and compile declarative security and dynamic-command rule catalogs from embedded [`rules.json`](rules.json) at package initialization.

## Key Exported API

- **Path Guarding**: `IsSensitivePath(filePath string) (bool, string)`, `CheckPathAllowed(filePath string) error`.
- **Secret Scanning & Redaction**: `ScanTextForSecrets(text string) []string`, `CheckNoSecrets(texts ...string) error`, `RedactSecretsInString(text string) string`.
- **Log Scrubbing**: `RedactedMask` (`"***REDACTED***"`), `IsSensitiveKey(key string) bool`, `SanitizeForLog(v any) any`.
- **Declarative Rules**: `SensitiveFilenames`, `SensitiveExtensions`, `SensitiveKeySubstrings`, `DynamicCommandRules`, `DynamicCommandRuleSet`, `MultiSubcommandCLISpec`, `InlineInterpreterSpec`.

## Invariants & Security Boundaries

- **Declarative catalog separation**: Security rules live in [`rules.json`](rules.json) rather than ad-hoc inline regexes. Violation-defining sections (`sensitive_filenames`, `sensitive_extensions`, `sensitive_path_patterns`, `secret_value_patterns`) require a non-empty `reason` surfaced in `CheckPathAllowed` / `CheckNoSecrets` errors; invalid or empty rule catalogs fail fast in `init()`.
- **Symlink-aware path checking**: `CheckPathAllowed` evaluates both the input path and its best-effort resolved symlink target (walking up to the nearest existing ancestor for non-existent target files).
- **Flag-value normalization**: Leading `-flag=path` tokens are unpacked before path classification so sensitive path arguments cannot hide behind flag prefixes.
- **Rule maintenance**: See [`security-rules.md`](../../docs/security-rules.md) for rule inclusion criteria and update procedures.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`rules.json`](rules.json) | Embedded declarative catalog of sensitive filenames, extensions, path patterns, key substrings, secret value patterns, and dynamic command rules. |
| [`rules.go`](rules.go) | `//go:embed rules.json` loader, regex compilation, and exported rule sets (`SensitiveFilenames`, `SensitiveExtensions`, `SensitiveKeySubstrings`, `DynamicCommandRules`). |
| [`paths.go`](paths.go) | `IsSensitivePath`, `CheckPathAllowed`, and ancestor-walking symlink resolution. |
| [`secrets.go`](secrets.go) | `ScanTextForSecrets`, `CheckNoSecrets`, and `RedactSecretsInString`. |
| [`keys.go`](keys.go) | `RedactedMask`, `IsSensitiveKey`, and recursive JSON-based `SanitizeForLog`. |
| [`guard_test.go`](guard_test.go), [`rules_test.go`](rules_test.go) | Table-driven tests covering path rules, symlink traversal, secret detection, log sanitization, and embedded/schema rule validation. |

## Testing

[`guard_test.go`](guard_test.go) uses synthetic test tokens and temporary symlinks (never real credentials or host paths) to verify every rule category and edge case.
