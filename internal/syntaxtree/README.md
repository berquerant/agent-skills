# `internal/syntaxtree`

Defines the minimal, language-neutral parser and normalized syntax tree interfaces used by [`internal/snippet`](../snippet/README.md) so snippet auditing remains decoupled from concrete AST/CST libraries (`mvdan.cc/sh/v3`, `go/ast`, `gotreesitter`).

## Responsibilities

- Define the minimal `Parser`, `Tree`, and `Node` interfaces required to extract structural complexity metrics and security hazards.
- Provide immutable value-backed constructors (`BasicTree`, `BasicNode`) so concrete parser adapters can project library-specific trees and immediately release external resources.
- Normalize control-flow, function, pipeline, async/trap, positional-argument, call, and construct nodes across languages without exposing library-specific node types.

## Key Exported API

- **Interfaces**: `Parser`, `Tree`, `Node`.
- **Normalized Kinds**: `NodeKind` (`KindRoot`, `KindFunction`, `KindBranchBlock`, `KindBranchArm`, `KindBranchOp`, `KindSubshell`, `KindAsync`, `KindTrap`, `KindPipeline`, `KindCall`, `KindParamRef`, `KindConstruct`) and `ConstructKind` (`ConstructProcessSubst`, `ConstructParamExpansion`, `ConstructImport`).
- **Value Types**: `LineCounts`, `Span`, `ArgInfo`, `CallDetail`, `ConstructDetail`, `NodeDetail`, `BasicNode`, `BasicTree`, `NewNode`, `NewTree`.

## Invariants & Security Boundaries

- **Zero external parser imports**: This package depends solely on the Go standard library; concrete adapters live in isolated subpackages.
- **Read-only immutable trees**: `Tree` and `Node` expose no mutating operations and require no caller-managed resource disposal.
- **Strictly typed payloads**: All metadata structs use concrete Go types (no `any` fields).

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`types.go`](types.go) | `Parser`, `Tree`, `Node` interfaces, `NodeKind`/`ConstructKind` enums, and semantic detail structs. |
| [`tree.go`](tree.go) | Immutable `BasicNode` and `BasicTree` constructors. |

## Testing

`internal/syntaxtree` value types and contracts are exercised directly by [`internal/syntaxtree/shsyntax`](shsyntax/README.md) and [`internal/snippet`](../snippet/README.md) table-driven tests.
