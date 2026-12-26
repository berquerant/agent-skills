package refgraph

import (
	"fmt"
	"strings"
)

// RenderFeatureClassDiagram renders the Mermaid classDiagram for docs/architecture.md
// from the registered MCP features in canonical order.
func RenderFeatureClassDiagram(features []FeatureSpec) string {
	var b strings.Builder
	b.WriteString("```mermaid\nclassDiagram\n")
	b.WriteString("    class Feature {\n")
	b.WriteString("        <<interface>>\n")
	b.WriteString("        +Name() string\n")
	b.WriteString("        +Tools() []string\n")
	b.WriteString("        +Register(s *mcp.Server, env Env) error\n")
	b.WriteString("        +Close() error\n")
	b.WriteString("    }\n")

	classNames := make([]string, 0, len(features))
	for _, feat := range features {
		cls := featureClassName(feat.Name)
		classNames = append(classNames, cls)
		fmt.Fprintf(&b, "\n    class %s {\n", cls)
		for _, tool := range feat.Tools {
			fmt.Fprintf(&b, "        +%s\n", tool)
		}
		b.WriteString("    }\n")
	}
	b.WriteByte('\n')
	for _, cls := range classNames {
		fmt.Fprintf(&b, "    Feature <|.. %s\n", cls)
	}
	b.WriteString("```")
	return b.String()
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
	SubgraphID string
	Title      string
	NodeID     string
	NodeTitle  string
}

var categoryVisuals = map[string]categoryVisual{
	"Dispatch & Routing":          {SubgraphID: "Dispatch", Title: "1. Dispatch & Routing", NodeID: "SR", NodeTitle: "skill-router"},
	"Planning & Isolation":        {SubgraphID: "Planning", Title: "2. Planning & Isolation", NodeID: "PLAN", NodeTitle: "Planning & Scheduling"},
	"Execution & Pacing":          {SubgraphID: "Execution", Title: "3. Execution, Pacing & Presentation", NodeID: "EXEC", NodeTitle: "Setup, Gating & Execution"},
	"Audit & Inquiry (Read-Only)": {SubgraphID: "Audit", Title: "4. Audit & Inquiry (Read-Only)", NodeID: "AUD", NodeTitle: "Audit & Diagnostics"},
	"Remediation & PR Lifecycle":  {SubgraphID: "Remediation", Title: "5. Remediation & PR Lifecycle", NodeID: "REM", NodeTitle: "Code & Doc Authoring"},
	"Meta & Lifecycle":            {SubgraphID: "Meta", Title: "6. Meta & Lifecycle", NodeID: "META", NodeTitle: "Skill Development"},
}

var categoryHandoffs = []struct {
	From  string
	Label string
	To    string
}{
	{"Dispatch", "Routes complex intent", "Planning"},
	{"Dispatch", "Routes audit/review intent", "Audit"},
	{"Dispatch", "Routes PR/dep triage", "Remediation"},
	{"Audit", "Diagnoses suggest planned fix", "Planning"},
	{"Audit", "Targeted cleanups", "Remediation"},
	{"Planning", "Approved step-by-step plan", "Execution"},
	{"Execution", "Executes code mutations", "Remediation"},
	{"Remediation", "Verifies post-change state", "Audit"},
	{"Meta", "Evaluates and updates skills", "Execution"},
}

// RenderCategoryOverview renders the High-Level Category Architecture Mermaid block
// for docs/skill-interoperability.md using the live category skill lists from AGENTS.md.
func RenderCategoryOverview(categories []CategoryGroup) string {
	var b strings.Builder
	b.WriteString("```mermaid\nflowchart TD\n")
	for i, cat := range categories {
		vis, ok := categoryVisuals[cat.Name]
		if !ok {
			vis = categoryVisual{
				SubgraphID: nodeID("Cat", cat.Name),
				Title:      fmt.Sprintf("%d. %s", i+1, cat.Name),
				NodeID:     nodeID("N", cat.Name),
				NodeTitle:  cat.Name,
			}
		}
		fmt.Fprintf(&b, "    subgraph %s [\"%s\"]\n", vis.SubgraphID, vis.Title)
		if cat.Name == "Dispatch & Routing" {
			fmt.Fprintf(&b, "        %s[\"%s<br/>(Analyze intent & propose pipeline)\"]\n", vis.NodeID, strings.Join(cat.Skills, ", "))
		} else {
			fmt.Fprintf(&b, "        %s[\"%s<br/>(%s)\"]\n", vis.NodeID, vis.NodeTitle, strings.Join(cat.Skills, ", "))
		}
		b.WriteString("    end\n\n")
	}
	b.WriteString("    %% High-level hand-offs\n")
	for _, h := range categoryHandoffs {
		fmt.Fprintf(&b, "    %s -->|\"%s\"| %s\n", h.From, h.Label, h.To)
	}
	b.WriteString("```")
	return b.String()
}

// ReplaceGeneratedBlock replaces the text between HTML marker comments
// <!-- BEGIN GENERATED: name --> and <!-- END GENERATED: name -->.
func ReplaceGeneratedBlock(content, markerName, replacement string) (string, error) {
	begin := fmt.Sprintf("<!-- BEGIN GENERATED: %s -->", markerName)
	end := fmt.Sprintf("<!-- END GENERATED: %s -->", markerName)

	startIdx := strings.Index(content, begin)
	if startIdx < 0 {
		return "", fmt.Errorf("missing marker %q", begin)
	}
	afterBegin := startIdx + len(begin)
	if strings.Contains(content[afterBegin:], begin) {
		return "", fmt.Errorf("duplicate marker %q", begin)
	}
	endRel := strings.Index(content[afterBegin:], end)
	if endRel < 0 {
		return "", fmt.Errorf("missing marker %q", end)
	}
	endIdx := afterBegin + endRel
	if strings.Contains(content[endIdx+len(end):], end) {
		return "", fmt.Errorf("duplicate marker %q", end)
	}

	var b strings.Builder
	b.WriteString(content[:afterBegin])
	b.WriteByte('\n')
	b.WriteString(strings.TrimRight(replacement, "\n"))
	b.WriteByte('\n')
	b.WriteString(content[endIdx:])
	return b.String(), nil
}
