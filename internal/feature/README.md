# `internal/feature`

Defines the pluggable feature contract, configuration resolution, safe tool dispatch wrapper, MCP tool annotations, and CLI help rendering for `agent-skills-mcp`.

## Responsibilities

- Define the `Feature` interface, `Clock` abstraction, runtime `Env`, and deterministic `Registry` with tool-name collision detection.
- Parse and merge runtime `Config` with precedence `default < AGENT_SKILLS_MCP_* env < CLI flag` via [`internal/cliflag`](../cliflag/README.md), `github.com/berquerant/structconfig`, and `github.com/spf13/pflag`.
- Resolve XDG base directories (`XDG_CACHE_HOME`, `XDG_STATE_HOME`), validate positive numeric limits, verify paths via [`internal/guard`](../guard/README.md) (`CheckPathAllowed`), and probe directory writability fail-fast.
- Wrap every MCP tool handler with `AddSafeTool` / `AddSafeToolWithMax` for panic recovery, structured invocation logging (with bounded secret redaction on debug payloads), serialized output size capping (`DefaultMaxOutputBytes = 32 KiB`), and compact wire payloads (omitting wire `outputSchema` and emitting JSON once via `TextContent` per Invariant I10).
- Infer and normalize tool JSON schemas via `NormalizeSchema`, rewriting multi-type arrays (e.g. `["null", "array"]`) into single-type `anyOf` branches while preserving nullability and metadata for strict MCP client portability.
- Provide standardized closed-world `ToolAnnotations` constructors and embedded Markdown help rendering ([`help.tmpl`](help.tmpl)) including `buildinfo.RepoURL`.

## Key Exported API

- **Feature Contract**: `Feature`, `Env` (with `EffectiveClock`), `Clock`, `SystemClock`, `Registry`, `NewRegistry`, `Active`.
- **Configuration**: `EnvPrefix` (`"AGENT_SKILLS_MCP_"`), `TransportStdio`, `TransportHTTP`, `DefaultHTTPAddr` (`"127.0.0.1:7999"`), `DefaultHTTPPath` (`"/mcp"`), `FeatureNames`, `Config`, `ResolveConfig`, `ParseConfig`, `SetFlags`, `FlagUsages`, `(*Config).ValidateDirs`, `(*Config).ToEnv`.
- **Safe Tool Registration & Schema Normalization**: `SafeToolOptions`, `AddSafeTool[In, Out any]`, `AddSafeToolWithMax[In, Out any]`, `NormalizeSchema`, `DefaultMaxOutputBytes`.
- **Tool Annotations**: `ReadOnlyAnnotations()`, `WriteAnnotations(idempotent bool)`, `DestructiveAnnotations(idempotent bool)`.
- **Help Output**: `HelpMarkdown()`, `Usage()`.

## Invariants & Security Boundaries

- **Deterministic registration**: `Registry` preserves registration order and rejects unknown feature names or duplicate tool names across enabled features.
- **XDG path strictness**: Relative `XDG_CACHE_HOME` or `XDG_STATE_HOME` values are rejected per the XDG Base Directory specification.
- **Path & secret hygiene**: Configured storage and log paths are checked with `guard.CheckPathAllowed`; debug-level tool payloads and errors are scrubbed with `guard.SanitizeForLog` and `guard.RedactSecretsInString`.
- **Bounded output**: Serialized tool outputs exceeding `maxBytes` are replaced with a structured `output_too_large` error payload rather than flooding the MCP client context.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | `Clock`, `SystemClock`, `Env`, `Feature`, `Registry`, `Active`, and `RegisterEnabled`. |
| [`config.go`](config.go) | `EnvPrefix`, `FeatureNames`, `Config`, `SetFlags`, `FlagUsages`, `ResolveConfig`, `ParseConfig`, `SyncEnabledMap`, `ValidateDirs`, and `ToEnv`. |
| [`safetool.go`](safetool.go) | `AddSafeTool`, `AddSafeToolWithMax`, panic recovery, debug payload redaction, and `output_too_large` truncation. |
| [`schema.go`](schema.go) | `NormalizeSchema` and schema inference rewriting multi-type arrays into single-type `anyOf` branches. |
| [`annotations.go`](annotations.go) | `ReadOnlyAnnotations`, `WriteAnnotations`, and `DestructiveAnnotations`. |
| [`help.go`](help.go) / [`help.tmpl`](help.tmpl) | Embedded Markdown help template and `HelpMarkdown` / `Usage` renderers. |
| [`feature_test.go`](feature_test.go) / [`safetool_test.go`](safetool_test.go) / [`schema_test.go`](schema_test.go) / [`annotations_test.go`](annotations_test.go) | Unit tests for config precedence, XDG validation, registry collision detection, safe tool wrapping, debug log redaction, schema normalization, and annotations. |

## Testing

Table-driven tests cover flag-over-env precedence (including explicit default-value CLI overrides), XDG resolution errors, directory write probes, panic recovery, truncation envelopes, and annotation flags.
