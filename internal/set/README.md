# `internal/set`

Generic, zero-overhead set utility backed by `map[T]struct{}` for internal packages of `agent-skills-mcp`.

## Responsibilities

- Provide a type-safe `Set[T comparable]` abstraction replacing ad-hoc `map[T]bool` and `map[T]struct{}` boilerplate across internal packages.
- Offer deterministic sorted extraction (`Sorted[T cmp.Ordered]`) alongside standard membership and mutation helpers (`New`, `WithCap`, `Add`, `Delete`, `Has`, `Len`, `Slice`).
- Preserve standard Go map nil-safety for read operations (`Has`, `Len`, `Slice`, `Sorted`) and `Delete`, while requiring initialization via `New` or `WithCap` before calling `Add`.

## Key Exported API

- `type Set[T comparable] map[T]struct{}`
- `New[T comparable](elems ...T) Set[T]`
- `WithCap[T comparable](n int) Set[T]`
- `(s Set[T]) Add(elems ...T)`
- `(s Set[T]) Delete(elems ...T)`
- `(s Set[T]) Has(elem T) bool`
- `(s Set[T]) Len() int`
- `(s Set[T]) Slice() []T`
- `(s Set[T]) Intersect(other Set[T]) Set[T]`
- `Sorted[T cmp.Ordered](s Set[T]) []T`

## Invariants & Security Boundaries

- **Deterministic ordering**: `Sorted` returns a deterministically sorted slice so callers never expose Go map iteration nondeterminism in tool outputs.
- **Zero external dependencies**: Uses only the Go standard library (`cmp`, `slices`).

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`set.go`](set.go) | `Set[T]` type definition and operations. |
| [`set_test.go`](set_test.go) | Unit tests covering creation, mutation, sorted output, and nil-set reads. |

## Testing

[`set_test.go`](set_test.go) verifies creation, insertion, deletion, sorted extraction, and nil-set read safety.
