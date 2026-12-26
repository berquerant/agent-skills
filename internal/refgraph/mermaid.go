package refgraph

import (
	"fmt"
	"regexp"
	"strings"
)

type nodeShape int

const (
	shapeRect    nodeShape = iota // id["label"]
	shapeStadium                  // id(["label"])
)

var nonAlnumRE = regexp.MustCompile(`[^a-zA-Z0-9]`)

type mermaidNode struct {
	ID    string
	Label string
	Shape nodeShape
}

type mermaidSubgraph struct {
	ID    string
	Title string
	Nodes []mermaidNode
}

type mermaidEdge struct {
	From   string
	To     string
	Dashed bool
}

// flowchart is a declarative Mermaid flowchart LR model decoupled from Markdown formatting.
type flowchart struct {
	Subgraphs  []mermaidSubgraph
	Standalone []mermaidNode
	Edges      []mermaidEdge
}

func skillNode(name string) mermaidNode {
	return mermaidNode{ID: nodeID("S", name), Label: name, Shape: shapeRect}
}

func toolNode(name string) mermaidNode {
	return mermaidNode{ID: nodeID("T", name), Label: name, Shape: shapeStadium}
}

func skillNodes(names []string) []mermaidNode {
	nodes := make([]mermaidNode, len(names))
	for i, name := range names {
		nodes[i] = skillNode(name)
	}
	return nodes
}

func toolNodes(names []string) []mermaidNode {
	nodes := make([]mermaidNode, len(names))
	for i, name := range names {
		nodes[i] = toolNode(name)
	}
	return nodes
}

func nodeID(prefix, name string) string {
	return prefix + "_" + nonAlnumRE.ReplaceAllString(name, "_")
}

func (f flowchart) Render(b *strings.Builder) {
	b.WriteString("```mermaid\nflowchart LR\n")
	for _, sg := range f.Subgraphs {
		renderSubgraph(b, sg)
	}
	for _, n := range f.Standalone {
		renderNode(b, "    ", n)
	}
	for _, e := range f.Edges {
		renderEdge(b, e)
	}
	b.WriteString("```\n")
}

func escapeMermaidLabel(s string) string {
	r := strings.NewReplacer(`"`, `&quot;`, "\r\n", "<br/>", "\n", "<br/>", "\r", "<br/>")
	return r.Replace(s)
}

func renderSubgraph(b *strings.Builder, sg mermaidSubgraph) {
	fmt.Fprintf(b, "    subgraph %s [\"%s\"]\n", sg.ID, escapeMermaidLabel(sg.Title))
	for _, n := range sg.Nodes {
		renderNode(b, "        ", n)
	}
	b.WriteString("    end\n")
}

func renderNode(b *strings.Builder, indent string, n mermaidNode) {
	switch n.Shape {
	case shapeStadium:
		fmt.Fprintf(b, "%s%s([\"%s\"])\n", indent, n.ID, escapeMermaidLabel(n.Label))
	default:
		fmt.Fprintf(b, "%s%s[\"%s\"]\n", indent, n.ID, escapeMermaidLabel(n.Label))
	}
}

func renderEdge(b *strings.Builder, e mermaidEdge) {
	arrow := "-->"
	if e.Dashed {
		arrow = "-.->"
	}
	fmt.Fprintf(b, "    %s %s %s\n", e.From, arrow, e.To)
}
