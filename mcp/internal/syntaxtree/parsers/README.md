# `internal/syntaxtree/parsers`

Registry package mapping canonical snippet language identifiers to concrete [`internal/syntaxtree`](../README.md) parser adapters so [`internal/snippet`](../../snippet/README.md) stays decoupled from individual parser packages.

## Responsibilities

- Resolve canonical language identifiers (`bash`, `sh`, `zsh`, `mksh`, `go`, `python`) to their `syntaxtree.Parser` implementations.
- Centralize parser wiring in one minimal factory package.

## Key Exported API

- `ForLanguage(lang string) (syntaxtree.Parser, error)` — returns the `syntaxtree.Parser` for a canonical language name.

## Invariants & Security Boundaries

- **Single wiring boundary**: Concrete adapter packages (`shsyntax`, `gosyntax`, `pysyntax`) are imported only here, keeping `internal/snippet` dependent strictly on `syntaxtree` interfaces.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`registry.go`](registry.go) | `ForLanguage` parser factory. |

## Testing

Verified via [`internal/snippet`](../../snippet/README.md) unit tests across all supported and unsupported language identifiers.
