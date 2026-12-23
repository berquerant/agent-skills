# `internal/refgraph`

Scans repository skills (`skills/`, `.agent/skills/`), live MCP feature registrations (`feature.Feature`), `AGENTS.md` category tables, original reference files (`references/**/*.md`), and top-level repository docs to generate `docs/reference-graph.md`.

## Responsibilities

- Discover distributable (`skills/*`) and repo-local (`.agent/skills/*`) skills along with their local `references/**/*.md` files.
- Parse skill category groupings directly from `AGENTS.md` (`## Skill Interoperability & Architecture`) to avoid duplicating domain classifications in code.
- Represent graph edges with [`internal/set.Set`](../set/README.md) (`Adjacency`) and precompute scope sets, hub classification, and reverse edges once in `analysis`.
- Separate graph data construction from Mermaid (`mermaid.go`) and Markdown (`markdown.go`) formatting.
- Render two separated views in Markdown:
  - **User View**: Distributable skills, MCP tools/CLI, and skill-local references with 1-hop indirect usage (excluding hub pass-through and repo-only assets).
  - **Developer View**: All skills (including `.agent/skills/`), MCP tools/CLI, original reference files, and top-level docs with reverse 2-hop impact indexes.

## Key Exported API

- `type Adjacency map[string]set.Set[string]` — Directed adjacency list with `Add`, `AddSet`, `Invert`, and `TwoHop`.
- `type TwoHopQuery struct` — Parameter struct for hub-excluding 2-hop neighbor queries.
- `type FeatureSpec struct` — Pairs a feature/CLI module name with its registered tool names.
- `type SkillInfo struct` — Metadata for a discovered skill (`Name`, `RelPath`, `Scope`, `References`).
- `type CategoryGroup struct` — Ordered category name and member skills parsed from `AGENTS.md`.
- `type Graph struct` — Complete scanned repository reference graph.
- `func Scan(repoRoot string, features []FeatureSpec) (*Graph, error)` — Scans the repository and returns a populated `Graph`.
- `func RenderMarkdown(g *Graph) string` — Renders `docs/reference-graph.md` deterministically.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`discover.go`](discover.go) | Filesystem discovery (`skills/`, `.agent/skills/`, `docs/`) and `AGENTS.md` category table parsing. |
| [`scan.go`](scan.go) | `scanner` state, `Graph` initialization, and Markdown link/token extraction. |
| [`graph.go`](graph.go) | `Adjacency`, `analysis` precomputation, degree-based hub/feature classification, and category chunking. |
| [`mermaid.go`](mermaid.go) | Declarative Mermaid `flowchart` model (`mermaidNode`, `mermaidSubgraph`, `mermaidEdge`) and renderer. |
| [`markdown.go`](markdown.go) | Semantic Markdown document (`mdDoc`) and table (`mdTable`) builders plus formatting helpers. |
| [`render.go`](render.go) | `RenderMarkdown` entrypoint, `docRenderer`, header/TOC rendering, and shared MCP flowchart builder. |
| [`render_user.go`](render_user.go) | User View section rendering (hub, category, and direct/indirect usage table). |
| [`render_dev.go`](render_dev.go) | Developer View section rendering (repo-local graph and MCP/skill/reference impact tables). |
| [`refgraph_test.go`](refgraph_test.go) | Table-driven unit tests covering scanning, `Adjacency`, `flowchart`, category chunking, and deterministic rendering. |

## Testing

Unit tests use synthetic temporary repositories via `t.TempDir()` to verify extraction accuracy, self-link exclusion, hub-pass-through suppression, `Adjacency` operations, Mermaid rendering, category chunking, and byte-identical deterministic output.
