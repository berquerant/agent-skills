package refgraph

import (
	"fmt"
	"strings"

	"github.com/berquerant/agent-skills/internal/diagram"
)

// RenderFeatureClassDiagram renders the Mermaid classDiagram and collapsible legend
// for docs/architecture.md from the registered MCP features in canonical order.
func RenderFeatureClassDiagram(features []FeatureSpec) string {
	nodes := []diagram.Node{{
		ID:          "Feature",
		Stereotype:  "interface",
		Description: "Common interface implemented by all MCP feature modules.",
		Members: []string{
			"+Name() string",
			"+Tools() []string",
			"+Register(s *mcp.Server, env Env) error",
			"+Close() error",
		},
	}}
	edges := make([]diagram.Edge, 0, len(features))
	for _, feat := range features {
		cls := featureClassName(feat.Name)
		members := make([]string, 0, len(feat.Tools))
		for _, tool := range feat.Tools {
			members = append(members, "+"+tool)
		}
		nodes = append(nodes, diagram.Node{
			ID:          cls,
			Description: fmt.Sprintf("MCP feature module `%s` (%d tools).", feat.Name, len(feat.Tools)),
			Members:     members,
		})
		edges = append(edges, diagram.Edge{
			From:        "Feature",
			To:          cls,
			Style:       "realize",
			Description: fmt.Sprintf("Implemented by `%s`", feat.Name),
		})
	}
	spec := &diagram.Spec{
		ID:    "feature-class-diagram",
		Kind:  diagram.KindClass,
		Nodes: nodes,
		Edges: edges,
	}
	out, err := diagram.Render(spec)
	if err != nil {
		panic(fmt.Sprintf("RenderFeatureClassDiagram failed diagram validation: %v", err))
	}
	return out
}

func featureClassName(name string) string {
	var b strings.Builder
	for part := range strings.SplitSeq(name, "-") {
		if part == "" {
			continue
		}
		if strings.EqualFold(part, "dag") {
			b.WriteString("DAG")
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]))
		b.WriteString(part[1:])
	}
	b.WriteString("Feature")
	return b.String()
}

type categoryVisual struct {
	SubgraphID  string
	Title       string
	Description string
	NodeID      string
	NodeTitle   string
}

var categoryVisuals = map[string]categoryVisual{
	"Dispatch & Routing":          {SubgraphID: "Dispatch", Title: "1. Dispatch & Routing", Description: "Entry-point routing and skill pipeline proposal layer.", NodeID: "SR", NodeTitle: "skill-router"},
	"Planning & Isolation":        {SubgraphID: "Planning", Title: "2. Planning & Isolation", Description: "Task decomposition, worktree isolation, and scheduling layer.", NodeID: "PLAN", NodeTitle: "Planning & Scheduling"},
	"Execution & Pacing":          {SubgraphID: "Execution", Title: "3. Execution, Pacing & Presentation", Description: "Session setup, step gating, pacing, and command execution layer.", NodeID: "EXEC", NodeTitle: "Setup, Gating & Execution"},
	"Audit & Inquiry (Read-Only)": {SubgraphID: "Audit", Title: "4. Audit & Inquiry (Read-Only)", Description: "Read-only diagnostics, inquiries, and review layer.", NodeID: "AUD", NodeTitle: "Audit & Diagnostics"},
	"Remediation & PR Lifecycle":  {SubgraphID: "Remediation", Title: "5. Remediation & PR Lifecycle", Description: "Code/doc authoring, remediation, and PR lifecycle layer.", NodeID: "REM", NodeTitle: "Code & Doc Authoring"},
	"Meta & Lifecycle":            {SubgraphID: "Meta", Title: "6. Meta & Lifecycle", Description: "Skill authoring, auditing, modernization, and retrospective layer.", NodeID: "META", NodeTitle: "Skill Development"},
}

var categoryHandoffs = []struct {
	From        string
	Label       string
	Description string
	To          string
}{
	{"Dispatch", "Complex intent", "Routes multi-step or isolated workflows to planning skills.", "Planning"},
	{"Dispatch", "Audit/review intent", "Routes read-only diagnostics, inquiries, and reviews to audit skills.", "Audit"},
	{"Dispatch", "PR/dep triage", "Routes dependency updates and PR workflows to remediation skills.", "Remediation"},
	{"Audit", "Planned fix", "Diagnoses feed into approved step-by-step plans before mutations.", "Planning"},
	{"Audit", "Targeted cleanups", "Findings hand off to targeted refactoring or doc authoring skills.", "Remediation"},
	{"Planning", "Approved plan", "Approved step-by-step plan transfers to execution and pacing gates.", "Execution"},
	{"Execution", "Code mutations", "Executes code, documentation, or PR changes under pacing and snippet gates.", "Remediation"},
	{"Remediation", "Verifies changes", "Post-change verification loops back through read-only audit skills.", "Audit"},
	{"Meta", "Updates skills", "Evaluates, audits, and modernizes skills and execution protocols.", "Execution"},
}

// RenderCategoryOverview renders the High-Level Category Architecture Mermaid block
// and collapsible legend for docs/skill-interoperability.md using AGENTS.md categories.
func RenderCategoryOverview(categories []CategoryGroup) string {
	nodes := make([]diagram.Node, 0, len(categories))
	subgroups := make([]diagram.Subgroup, 0, len(categories))
	for i, cat := range categories {
		vis, ok := categoryVisuals[cat.Name]
		if !ok {
			vis = categoryVisual{
				SubgraphID:  nodeID("Cat", cat.Name),
				Title:       fmt.Sprintf("%d. %s", i+1, cat.Name),
				Description: fmt.Sprintf("Category container for %s.", cat.Name),
				NodeID:      nodeID("N", cat.Name),
				NodeTitle:   cat.Name,
			}
		}
		desc := fmt.Sprintf("Skills: %s", strings.Join(cat.Skills, ", "))
		if cat.Name == "Dispatch & Routing" {
			desc = fmt.Sprintf("Analyze intent & propose pipeline (%s)", strings.Join(cat.Skills, ", "))
		}
		nodes = append(nodes, diagram.Node{
			ID:          vis.NodeID,
			Label:       vis.NodeTitle,
			Description: desc,
		})
		subgroups = append(subgroups, diagram.Subgroup{
			ID:          vis.SubgraphID,
			Title:       vis.Title,
			Description: vis.Description,
			Nodes:       []string{vis.NodeID},
		})
	}
	present := make(map[string]struct{}, len(subgroups))
	for _, sg := range subgroups {
		present[sg.ID] = struct{}{}
	}
	edges := make([]diagram.Edge, 0, len(categoryHandoffs))
	for _, h := range categoryHandoffs {
		if _, okFrom := present[h.From]; !okFrom {
			continue
		}
		if _, okTo := present[h.To]; !okTo {
			continue
		}
		edges = append(edges, diagram.Edge{
			From:        h.From,
			To:          h.To,
			Label:       h.Label,
			Description: h.Description,
		})
	}
	spec := &diagram.Spec{
		ID:        "category-overview",
		Kind:      diagram.KindFlowchart,
		Direction: "TD",
		Nodes:     nodes,
		Subgroups: subgroups,
		Edges:     edges,
	}
	out, err := diagram.Render(spec)
	if err != nil {
		panic(fmt.Sprintf("RenderCategoryOverview failed diagram validation: %v", err))
	}
	return out
}

// ReplaceGeneratedBlock replaces the text between HTML marker comments
// <!-- BEGIN GENERATED: name --> and <!-- END GENERATED: name -->.
func ReplaceGeneratedBlock(content, markerName, replacement string) (string, error) {
	return diagram.ReplaceGeneratedBlock(content, markerName, replacement)
}
