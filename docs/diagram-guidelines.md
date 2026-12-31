# Diagram Guidelines (`docs/diagram-guidelines.md`)

Conventions for creating, sizing, generating, and maintaining Mermaid diagrams and their companion legend tables across this repository.

---

## 1. Scope & Exclusions

- **In Scope**: All repository documentation Markdown files outside skill directories (`docs/`, `README.md`, `cmd/*/README.md`, `internal/*/README.md`, `e2e/README.md`, etc.).
- **Excluded**: All files under `skills/`, `.agent/skills/`, and `.agents/skills/` (both `SKILL.md` and `references/`). Skill files are loaded into agent context windows, so extra `<details>` tables and diagram generators are intentionally excluded there to protect token budgets.
- **Tables in Scope**: Only the **node legend table** and **edge legend table** attached to each diagram are generated from structured sources. General prose Markdown tables (such as category indexes, tool-skill matrices, and `File Layout` tables) remain normal Markdown.

---

## 2. Single Source of Truth (Hybrid Architecture)

Do **not** author raw ` ```mermaid ` blocks directly in in-scope Markdown files. Every diagram and its companion collapsible legend table must be generated through the shared Go engine (`internal/diagram`):

| Diagram Category | Source of Truth | Generator Command | Sync Marker Namespace |
|---|---|---|---|
| **Static diagrams** (architecture, workflows, package state machines) | `docs/diagrams/<id>.json` | `cmd/gen-diagrams` (`mise run diagrams:gen`) | `<!-- BEGIN GENERATED: diagram:<id> -->` ... `<!-- END GENERATED: diagram:<id> -->` |
| **Dynamic reference graphs** (`docs/reference-graph/*`, `docs/architecture.md` §4, `docs/skill-interoperability.md` §1) | Live repository scan (`skills/`, `AGENTS.md`, `feature.Feature` registry) via `internal/refgraph` | `cmd/gen-docs` (`mise run docs:gen`) | Full generated file under `docs/reference-graph/`, or `feature-class-diagram` / `category-overview` markers |

### Why Hybrid?
- Static diagrams live in declarative JSON files so Mermaid syntax and legend tables never drift apart.
- Dynamic diagrams derive from live code and skill metadata; duplicating them into manual JSON would create a second source of truth. Instead, `internal/refgraph` builds `diagram.Spec` values in memory and runs them through the same validator and renderer.
- Verification (`mise run diagrams:diff`) rejects any raw ` ```mermaid ` block found outside generated markers (and outside `docs/reference-graph/`).

---

## 3. Size & Edge-Label Budgets

Every diagram validated by `internal/diagram` must stay readable at a glance.

| Metric | Recommended | CI Hard Limit | Counting Rules |
|---|---|---|---|
| **Nodes** | ≤ 12 | **≤ 15** | `flowchart`: leaf nodes only (subgraphs are not counted as nodes). `stateDiagram-v2`: named states (`[*]` excluded). `sequenceDiagram`: participants/actors. `classDiagram`: classes/interfaces. |
| **Edges** | ≤ 15 | **≤ 20** | Each directed connection, transition, message, or class relation counts as 1. An edge targeting or originating from a subgraph ID counts as 1 edge. |
| **Edge labels (`flowchart` / `classDiagram`)** | ≤ 6 labeled edges, ≤ 20 chars each | **≤ 10 labeled edges, ≤ 24 chars each** | Labels are allowed for short cues, not full prose. Inline `<br/>` line breaks are forbidden inside edge labels; put full explanations in the legend `Description` column. |
| **Edge labels (`stateDiagram-v2`)** | ≤ 15 labeled edges, ≤ 30 chars each | **≤ 20 labeled edges, ≤ 48 chars each** | Transition triggers carry core state-machine semantics and may appear on every transition within the character limit. |
| **Edge labels (`sequenceDiagram`)** | ≤ 15 labeled edges, ≤ 48 chars each | **≤ 20 labeled edges, ≤ 64 chars each** | Messages carry core protocol semantics and may appear on every message within the character limit. |

---

## 4. Splitting & Readability Strategies

When a diagram exceeds the recommended or hard limit:

1. **Split by concern or phase**: Separate discovery/audit flows from remediation/handoff flows, or overview layer flows from per-layer detail diagrams.
2. **Split hubs one-by-one**: For high-fan-out reference graphs, dedicate one diagram per hub skill; if a single hub still exceeds the budget, partition its targets by category.
3. **Partition MCP tool graphs**: Slice tool usage and impact graphs by `(feature group × skill category)` rather than plotting all tools and skills together.
4. **Keep node labels terse**: Use short identifiers/titles on nodes and move verbose descriptions and edge rationales into the companion legend tables.
5. **Avoid excessive inline line breaks**: Do not cram multi-sentence explanations into node boxes with `<br/>`; reserve `<br/>` for short secondary labels when strictly needed, and never use `<br/>` in edge labels.

---

## 5. Collapsible Legend Format

Every rendered diagram is followed immediately by a collapsible HTML `<details>` block containing two Markdown tables. A **blank line after `</summary>` is mandatory** so GitHub-flavored Markdown renders the tables properly.

Every entity name and edge/message endpoint in the legend tables uses the **exact rendered display name** shown on screen in Mermaid (`Node.Label` falling back to `Node.ID`, `Subgroup.Title` falling back to `Subgroup.ID`, and `[*]` preserved for `stateDiagram-v2`), rather than hidden internal IDs. When an edge originates from or targets a subgroup, `Subgroup.Description` is required so the subgroup appears as `` `<Subgroup Title>` *(group)* `` in the entity table as well as in the edge table. `internal/diagram.Validate` enforces non-empty subgroup titles, descriptions on edge-referenced subgroups, and unique legend display names across visible entities (normalizing line breaks and `<br/>` tags).

```markdown
<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `Display Label` | Concise role or summary. |
| `Group Title` *(group)* | Summary of a subgroup referenced by an edge. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `Source Label` | `Destination Label` | Explanation of the relationship or hand-off. |

</details>
```

### Per-Diagram-Type Table Columns

| Diagram Type | Table 1 (Entities) | Table 2 (Connections) |
|---|---|---|
| `flowchart` | **Nodes**: `Node` \| `Description` | **Edges**: `Source` \| `Destination` \| `Description` |
| `stateDiagram-v2` | **States**: `State` \| `Description` | **Transitions**: `From` \| `To` \| `Trigger & Description` |
| `sequenceDiagram` | **Participants**: `Participant` \| `Description` | **Messages**: `#` \| `From` \| `To` \| `Description` *(numbered to match `autonumber`)* |
| `classDiagram` | **Classes**: `Class` \| `Description` | **Relations**: `Source` \| `Destination` \| `Relation & Description` |

---

## 6. Verification & Workflow

- **Regenerate static diagrams**: `mise run diagrams:gen` (runs `go run ./cmd/gen-diagrams`).
- **Verify static diagrams & no raw Mermaid**: `mise run diagrams:diff` (runs `go run ./cmd/gen-diagrams --check`; non-mutating).
- **Regenerate dynamic docs & graphs**: `mise run docs:gen` (runs `cmd/gen-docs`).
- **Verify dynamic docs & graphs**: `mise run docs:diff` (runs `cmd/gen-docs --check`; non-mutating).
- When editing both static diagram JSON specs and dynamic reference sources, run `mise run diagrams:gen` before `mise run docs:gen` so reverse-reference scanning observes the updated documentation.
- Both `diagrams:diff` and `docs:diff` run as part of `mise run check` and `mise run check:offline`.
