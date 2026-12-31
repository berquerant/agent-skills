// Package diagram provides a shared specification model, validator, Mermaid and
// collapsible legend renderer, generated-block marker updater, and raw-Mermaid
// scanner used by both cmd/gen-diagrams and internal/refgraph.
//
// It enforces node, edge, and edge-label budgets as well as rendered display-name
// correspondence between Mermaid blocks and legend tables uniformly across static
// JSON diagram specifications and dynamically generated reference graphs, and
// confines repository scans to the target root via os.OpenRoot.
package diagram
