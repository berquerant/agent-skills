# `internal/diagram`

Shared specification model, budget validator, Mermaid and collapsible legend renderer, generated-block marker updater, and raw-Mermaid scanner for repository documentation.

## Responsibilities

- Decode JSON diagram specifications strictly (`DisallowUnknownFields`, no trailing JSON tokens) within `os.OpenRoot`.
- Validate node counts, edge counts, edge-label counts/lengths, forbidden `<br/>` tags in edge labels, duplicate IDs, dangling endpoints, non-empty subgroup titles, descriptions on edge-referenced subgroups, and unique legend display names using a single set of budget constants.
- Render `flowchart`, `stateDiagram-v2`, `sequenceDiagram`, and `classDiagram` blocks paired with collapsible `<details>` legend tables (with a mandatory blank line after `</summary>`) whose entity and endpoint columns match the rendered Mermaid display names.
- Synchronize `<!-- BEGIN/END GENERATED: <marker> -->` blocks fail-fast and detect raw ` ```mermaid ` fences outside generated blocks.

## Key Exported API

- `type Spec struct`, `Node`, `Subgroup`, `Edge`, `SeqStep`, `SeqBranch` — Declarative diagram model shared by static JSON specs and `internal/refgraph`.
- `func DecodeSpec(data []byte) (*Spec, error)` / `func ReadSpecFile(root *os.Root, relPath string) (*Spec, error)` — Strict JSON spec parsing.
- `func Validate(s *Spec) error` — Budget and integrity validation across all four supported diagram kinds.
- `func Render(s *Spec) (string, error)` / `func RenderMermaid(s *Spec) (string, error)` — Deterministic Mermaid and collapsible legend rendering.
- `func ReplaceGeneratedBlock(content, markerName, replacement string) (string, error)` — Fail-fast marker replacement.
- `func FindRawMermaid(opts ScanOptions) ([]RawMermaidFinding, error)` — Contained repository scan for raw Mermaid blocks.

## Invariants & Security Boundaries

- **Directory containment**: `ReadSpecFile` and `FindRawMermaid` enforce `os.OpenRoot` containment and `filepath.IsLocal` checks, with `MaxSpecBytes` (1 MiB) capping spec file size.
- **Excluded skill directories**: `DefaultExcludedDirs` skips `skills/`, `.agent/skills/`, `.agents/skills/`, `.git/`, `.git-worktree/`, and `docs/reference-graph/` so skill prompts are never mutated or bloated.
- **Fail-fast validation**: Unknown JSON fields, unsupported diagram kinds, malformed markers, and budget violations return explicit errors.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`spec.go`](spec.go) | Diagram spec structs and strict JSON decoders. |
| [`validate.go`](validate.go) | Size/label budget constants and structural validators. |
| [`display.go`](display.go) | Shared display-name resolution, subgroup edge detection, and GFM code-span formatting helpers. |
| [`render.go`](render.go) | Mermaid and `<details>` legend table renderers. |
| [`sync.go`](sync.go) | Marker synchronization and raw-Mermaid scanner. |
| [`diagram_test.go`](diagram_test.go) | Table-driven unit tests for decode, validate, render, sync, and scan. |

## Testing

```sh
go test -race -cover ./internal/diagram/...
```
