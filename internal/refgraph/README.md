# `internal/refgraph`

Scans repository skills (`skills/`, `.agent/skills/`), live MCP feature registrations (`feature.Feature`), `AGENTS.md` category tables, original reference files (`references/**/*.md`), and top-level repository docs to generate [`docs/reference-graph/`](../../docs/reference-graph/README.md) and synchronize generated Mermaid diagram blocks in `docs/`.

## Responsibilities

- Discover distributable (`skills/*`) and repo-local (`.agent/skills/*`) skills along with their local `references/**/*.md` files.
- Parse skill category groupings directly from `AGENTS.md` (`## Skill Interoperability & Architecture`) to avoid duplicating domain classifications in code.
- Represent graph edges with [`internal/set.Set`](../set/README.md) (`Adjacency`) and precompute scope sets, hub classification, and reverse edges once in `analysis`.
- Separate graph data construction from Mermaid/legend rendering via [`internal/diagram`](../diagram/README.md) (`mermaid.go`, `budget.go`) and Markdown (`markdown.go`) formatting.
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
- `type ScanOptions struct` — Configuration for `Scan` (`RepoRoot`, `Features`, `ExcludeDocsDir`).
- `func Scan(opts ScanOptions) (*Graph, error)` — Scans the repository and returns a populated `Graph`.
- `func RenderFiles(g *Graph, outDir string) map[string]string` — Renders the 5 focused pages (`README.md`, `user-graphs.md`, `user-usage.md`, `developer-graphs.md`, `developer-impact.md`) relative to `outDir`.
- `func RenderFeatureClassDiagram(features []FeatureSpec) string` — Renders the Mermaid `classDiagram` for `docs/architecture.md`.
- `func RenderCategoryOverview(categories []CategoryGroup) string` — Renders the High-Level Category Architecture Mermaid block for `docs/skill-interoperability.md`.
- `func ReplaceGeneratedBlock(content, markerName, replacement string) (string, error)` — Replaces a `BEGIN/END GENERATED` block in place.

## Invariants & Security Boundaries

- **Directory Containment (`os.OpenRoot`)**: `Scan` opens `RepoRoot` with `os.OpenRoot` (`*os.Root`) and confines all directory walks, link resolutions (`filepath.IsLocal` + `root.Stat`), and file reads inside the repository root, blocking symlink escapes and parent traversal.
- **Read-Only Scanning**: `Scan` only reads repository files and never mutates the filesystem or executes external commands (`os/exec` / network-free).
- **Deterministic Output**: All discovered skills, edges, tables, and Mermaid subgraphs are sorted deterministically so repeated runs produce byte-identical Markdown.
- **Fail-Fast Marker Sync**: `ReplaceGeneratedBlock` rejects missing, reversed, or malformed `BEGIN/END GENERATED` markers instead of silently overwriting surrounding prose.
- **Self-Exclusion**: `ScanOptions.ExcludeDocsDir` skips the generated output directory so generated reference-graph pages never feed back into reverse-reference scanning.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`discover.go`](discover.go) | Filesystem discovery (`skills/`, `.agent/skills/`, `docs/`) and `AGENTS.md` category table parsing. |
| [`scan.go`](scan.go) | `scanner` state, `Graph` initialization, and Markdown link/token extraction. |
| [`graph.go`](graph.go) | `Adjacency`, `analysis` precomputation, degree-based hub/feature classification, and category chunking. |
| [`budget.go`](budget.go) | Greedy node/edge budget partitioning (`<=15` nodes, `<=20` edges) and subgraph reassembly. |
| [`mermaid.go`](mermaid.go) | Declarative Mermaid `flowchart` model converting into `internal/diagram.Spec` for validated rendering with collapsible legends. |
| [`markdown.go`](markdown.go) | Semantic Markdown document (`mdDoc`) and table (`mdTable`) builders plus formatting helpers. |
| [`render.go`](render.go) | `RenderFiles` entrypoint, `docRenderer`, index page rendering, and shared MCP flowchart builder. |
| [`render_user.go`](render_user.go) | User View pages (`user-graphs.md` and `user-usage.md`). |
| [`render_dev.go`](render_dev.go) | Developer View pages (`developer-graphs.md` and `developer-impact.md`). |
| [`sync.go`](sync.go) | Existing-doc Mermaid generators (`RenderFeatureClassDiagram`, `RenderCategoryOverview`) and `ReplaceGeneratedBlock`. |
| [`refgraph_test.go`](refgraph_test.go) | Table-driven unit tests covering scanning, `Adjacency`, `flowchart`, category chunking, and deterministic rendering. |

## Testing

Unit tests use synthetic temporary repositories via `t.TempDir()` to verify extraction accuracy, self-link exclusion, hub-pass-through suppression, `Adjacency` operations, Mermaid rendering, category chunking, and byte-identical deterministic output.
