// Package main provides the gen-diagrams CLI, which validates declarative JSON
// diagram specifications under docs/diagrams/, renders Mermaid diagrams paired
// with collapsible legend tables via internal/diagram, synchronizes BEGIN/END
// GENERATED marker blocks in target Markdown files, and in --check mode
// verifies zero drift and zero raw Mermaid blocks outside generated markers.
package main
