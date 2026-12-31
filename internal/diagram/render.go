package diagram

import (
	"fmt"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

// Render validates s and outputs the Mermaid code block followed immediately by
// a collapsible <details> legend containing both entity and connection tables.
func Render(s *Spec) (string, error) {
	if err := Validate(s); err != nil {
		return "", err
	}
	mermaid, err := renderMermaidBody(s)
	if err != nil {
		return "", err
	}
	legend := renderLegendBlock(s)
	return mermaid + "\n\n" + legend, nil
}

// RenderMermaid validates s and outputs only the fenced Mermaid block.
func RenderMermaid(s *Spec) (string, error) {
	if err := Validate(s); err != nil {
		return "", err
	}
	return renderMermaidBody(s)
}

func renderMermaidBody(s *Spec) (string, error) {
	switch s.Kind {
	case KindFlowchart:
		return renderFlowchart(s), nil
	case KindStateV2:
		return renderStateDiagram(s), nil
	case KindSequence:
		return renderSequenceDiagram(s), nil
	case KindClass:
		return renderClassDiagram(s), nil
	default:
		return "", fmt.Errorf("unsupported diagram kind %q", s.Kind)
	}
}

func renderFlowchart(s *Spec) string {
	dir := s.Direction
	if dir == "" {
		dir = DefaultFlowDirection
	}
	var b strings.Builder
	fmt.Fprintf(&b, "```mermaid\nflowchart %s\n", dir)

	grouped := set.New[string]()
	nodeByID := make(map[string]Node, len(s.Nodes))
	for _, n := range s.Nodes {
		nodeByID[n.ID] = n
	}
	for _, sg := range s.Subgroups {
		fmt.Fprintf(&b, "    subgraph %s [\"%s\"]\n", sg.ID, escapeMermaidLabel(subgroupDisplayName(sg)))
		if sg.Direction != "" {
			fmt.Fprintf(&b, "        direction %s\n", sg.Direction)
		}
		for _, id := range sg.Nodes {
			grouped.Add(id)
			fmt.Fprintf(&b, "        %s\n", formatFlowNode(nodeByID[id]))
		}
		b.WriteString("    end\n")
	}
	for _, n := range s.Nodes {
		if !grouped.Has(n.ID) {
			fmt.Fprintf(&b, "    %s\n", formatFlowNode(n))
		}
	}
	for _, e := range s.Edges {
		conn := flowConnector(e.Style)
		if e.Label != "" {
			fmt.Fprintf(&b, "    %s %s|\"%s\"| %s\n", e.From, conn, escapeMermaidLabel(e.Label), e.To)
		} else {
			fmt.Fprintf(&b, "    %s %s %s\n", e.From, conn, e.To)
		}
	}
	b.WriteString("```")
	return b.String()
}

func formatFlowNode(n Node) string {
	esc := escapeMermaidLabel(nodeDisplayName(n))
	switch n.Shape {
	case "round":
		return fmt.Sprintf("%s(\"%s\")", n.ID, esc)
	case "stadium":
		return fmt.Sprintf("%s([\"%s\"])", n.ID, esc)
	case "subroutine":
		return fmt.Sprintf("%s[[\"%s\"]]", n.ID, esc)
	case "cylinder":
		return fmt.Sprintf("%s[(\"%s\")]", n.ID, esc)
	case "circle":
		return fmt.Sprintf("%s((\"%s\"))", n.ID, esc)
	case "diamond":
		return fmt.Sprintf("%s{\"%s\"}", n.ID, esc)
	default:
		return fmt.Sprintf("%s[\"%s\"]", n.ID, esc)
	}
}

func flowConnector(style string) string {
	switch style {
	case "dotted":
		return "-.->"
	case "thick":
		return "==>"
	case "line":
		return "---"
	default:
		return "-->"
	}
}

func renderStateDiagram(s *Spec) string {
	var b strings.Builder
	b.WriteString("```mermaid\nstateDiagram-v2\n")
	for _, n := range s.Nodes {
		if label := nodeDisplayName(n); label != n.ID {
			fmt.Fprintf(&b, "    state \"%s\" as %s\n", escapeMermaidLabel(label), n.ID)
		}
	}
	for _, e := range s.Edges {
		if e.Label != "" {
			fmt.Fprintf(&b, "    %s --> %s : %s\n", e.From, e.To, e.Label)
		} else {
			fmt.Fprintf(&b, "    %s --> %s\n", e.From, e.To)
		}
	}
	b.WriteString("```")
	return b.String()
}

func renderSequenceDiagram(s *Spec) string {
	var b strings.Builder
	b.WriteString("```mermaid\nsequenceDiagram\n")
	if s.Autonumber {
		b.WriteString("    autonumber\n")
	}
	for _, n := range s.Nodes {
		kind := n.Kind
		if kind == "" {
			kind = "participant"
		}
		if label := nodeDisplayName(n); label != n.ID {
			fmt.Fprintf(&b, "    %s %s as %s\n", kind, n.ID, label)
		} else {
			fmt.Fprintf(&b, "    %s %s\n", kind, n.ID)
		}
	}
	renderSeqSteps(&b, s.Steps, "    ")
	b.WriteString("```")
	return b.String()
}

func renderSeqSteps(b *strings.Builder, steps []SeqStep, indent string) {
	for _, st := range steps {
		switch st.Type {
		case "message":
			arrow := st.Arrow
			if arrow == "" {
				arrow = "->>"
			}
			fmt.Fprintf(b, "%s%s%s%s: %s\n", indent, st.From, arrow, st.To, st.Label)
			if st.Activate {
				fmt.Fprintf(b, "%sactivate %s\n", indent, st.To)
			}
			if st.Deactivate {
				fmt.Fprintf(b, "%sdeactivate %s\n", indent, st.From)
			}
		case "opt":
			fmt.Fprintf(b, "%sopt %s\n", indent, st.Condition)
			renderSeqSteps(b, st.Steps, indent+"    ")
			fmt.Fprintf(b, "%send\n", indent)
		case "alt":
			for i, br := range st.Branches {
				kw := "alt"
				if i > 0 {
					kw = "else"
				}
				fmt.Fprintf(b, "%s%s %s\n", indent, kw, br.Label)
				renderSeqSteps(b, br.Steps, indent+"    ")
			}
			fmt.Fprintf(b, "%send\n", indent)
		}
	}
}

func renderClassDiagram(s *Spec) string {
	var b strings.Builder
	b.WriteString("```mermaid\nclassDiagram\n")
	for _, n := range s.Nodes {
		if label := nodeDisplayName(n); label != n.ID {
			fmt.Fprintf(&b, "    class %s[\"%s\"] {\n", n.ID, escapeMermaidLabel(label))
		} else {
			fmt.Fprintf(&b, "    class %s {\n", n.ID)
		}
		if n.Stereotype != "" {
			fmt.Fprintf(&b, "        <<%s>>\n", n.Stereotype)
		}
		for _, m := range n.Members {
			fmt.Fprintf(&b, "        %s\n", m)
		}
		b.WriteString("    }\n")
	}
	for _, e := range s.Edges {
		rel := classRelation(e.Style)
		if e.Label != "" {
			fmt.Fprintf(&b, "    %s %s %s : %s\n", e.From, rel, e.To, e.Label)
		} else {
			fmt.Fprintf(&b, "    %s %s %s\n", e.From, rel, e.To)
		}
	}
	b.WriteString("```")
	return b.String()
}

func classRelation(style string) string {
	switch style {
	case "inherit":
		return "<|--"
	case "compose":
		return "*--"
	case "aggregate":
		return "o--"
	case "associate":
		return "-->"
	case "dotted":
		return "..>"
	default:
		return "<|.."
	}
}

func renderLegendBlock(s *Spec) string {
	var b strings.Builder
	// Blank line after </summary> is required by GitHub-flavored Markdown to render tables.
	b.WriteString("<details>\n<summary>Diagram Legend (Nodes & Edges)</summary>\n\n")

	displayNames := buildDisplayNames(s)
	referencedSGs := referencedSubgroupSet(s)

	entityHeading, entityCol, edgeHeading, edgeCol := legendHeaders(s.Kind)
	fmt.Fprintf(&b, "#### %s\n\n", entityHeading)
	fmt.Fprintf(&b, "| %s | Description |\n| --- | --- |\n", entityCol)
	for _, n := range s.Nodes {
		fmt.Fprintf(&b, "| %s | %s |\n", formatCodeCell(displayNames[n.ID]), escapeCell(n.Description))
	}
	for _, sg := range s.Subgroups {
		if strings.TrimSpace(sg.Description) != "" || referencedSGs.Has(sg.ID) {
			fmt.Fprintf(&b, "| %s *(group)* | %s |\n", formatCodeCell(displayNames[sg.ID]), escapeCell(sg.Description))
		}
	}

	fmt.Fprintf(&b, "\n#### %s\n\n", edgeHeading)
	if s.Kind == KindSequence {
		b.WriteString("| # | From | To | Description |\n| --- | --- | --- | --- |\n")
		seq := 0
		walkSequenceSteps(s.Steps, func(st SeqStep, _ string) {
			if st.Type != "message" {
				return
			}
			seq++
			from := formatCodeCell(resolveDisplayName(displayNames, st.From))
			to := formatCodeCell(resolveDisplayName(displayNames, st.To))
			fmt.Fprintf(&b, "| %d | %s | %s | %s |\n", seq, from, to, escapeCell(st.Description))
		})
	} else {
		fromCol, toCol := "Source", "Destination"
		if s.Kind == KindStateV2 {
			fromCol, toCol = "From", "To"
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n| --- | --- | --- |\n", fromCol, toCol, edgeCol)
		for _, e := range s.Edges {
			from := formatCodeCell(resolveDisplayName(displayNames, e.From))
			to := formatCodeCell(resolveDisplayName(displayNames, e.To))
			fmt.Fprintf(&b, "| %s | %s | %s |\n", from, to, escapeCell(e.Description))
		}
	}
	b.WriteString("\n</details>")
	return b.String()
}

func legendHeaders(kind string) (entityHeading, entityCol, edgeHeading, edgeCol string) {
	switch kind {
	case KindStateV2:
		return "States", "State", "Transitions", "Trigger & Description"
	case KindSequence:
		return "Participants", "Participant", "Messages", "Description"
	case KindClass:
		return "Classes", "Class", "Relations", "Relation & Description"
	default:
		return "Nodes", "Node", "Edges", "Description"
	}
}

func escapeMermaidLabel(s string) string {
	return strings.ReplaceAll(s, `"`, `#quot;`)
}

func escapeCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.TrimSpace(s)
}
