package refgraph

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/berquerant/agent-skills/internal/diagram"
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
	Desc  string
}

type mermaidSubgraph struct {
	ID    string
	Title string
	Nodes []mermaidNode
}

type mermaidEdge struct {
	From        string
	To          string
	Dashed      bool
	Description string
}

// flowchart is a declarative Mermaid flowchart LR model decoupled from Markdown formatting.
type flowchart struct {
	ID         string
	Subgraphs  []mermaidSubgraph
	Standalone []mermaidNode
	Edges      []mermaidEdge
}

func skillNode(name string) mermaidNode {
	return mermaidNode{ID: nodeID("S", name), Label: name, Shape: shapeRect, Desc: fmt.Sprintf("Skill `%s`", name)}
}

func toolNode(name string) mermaidNode {
	return mermaidNode{ID: nodeID("T", name), Label: name, Shape: shapeStadium, Desc: fmt.Sprintf("MCP tool / CLI `%s`", name)}
}

func nodeID(prefix, name string) string {
	return prefix + "_" + nonAlnumRE.ReplaceAllString(name, "_")
}

func (f flowchart) toDiagramSpec() *diagram.Spec {
	id := f.ID
	if id == "" {
		id = "refgraph"
	}
	spec := &diagram.Spec{
		ID:        id,
		Kind:      diagram.KindFlowchart,
		Direction: "LR",
	}
	nodeDesc := func(n mermaidNode) string {
		if n.Desc != "" {
			return n.Desc
		}
		return n.Label
	}
	nodeShapeName := func(sh nodeShape) string {
		if sh == shapeStadium {
			return "stadium"
		}
		return "rect"
	}
	for _, sg := range f.Subgraphs {
		members := make([]string, 0, len(sg.Nodes))
		for _, n := range sg.Nodes {
			members = append(members, n.ID)
			spec.Nodes = append(spec.Nodes, diagram.Node{
				ID:          n.ID,
				Label:       n.Label,
				Description: nodeDesc(n),
				Shape:       nodeShapeName(n.Shape),
			})
		}
		spec.Subgroups = append(spec.Subgroups, diagram.Subgroup{
			ID:    sg.ID,
			Title: sg.Title,
			Nodes: members,
		})
	}
	for _, n := range f.Standalone {
		spec.Nodes = append(spec.Nodes, diagram.Node{
			ID:          n.ID,
			Label:       n.Label,
			Description: nodeDesc(n),
			Shape:       nodeShapeName(n.Shape),
		})
	}
	for _, e := range f.Edges {
		style := "solid"
		desc := e.Description
		if e.Dashed {
			style = "dotted"
			if desc == "" {
				desc = "Uses MCP tool / CLI"
			}
		} else if desc == "" {
			desc = "Direct skill reference"
		}
		spec.Edges = append(spec.Edges, diagram.Edge{
			From:        e.From,
			To:          e.To,
			Style:       style,
			Description: desc,
		})
	}
	return spec
}

func (f flowchart) Render(b *strings.Builder) {
	out, err := diagram.Render(f.toDiagramSpec())
	if err != nil {
		// Panic on invariant violation in generated refgraph diagrams so CI/tests catch regressions immediately.
		panic(fmt.Sprintf("refgraph flowchart %q failed diagram validation: %v", f.ID, err))
	}
	b.WriteString(out)
	b.WriteByte('\n')
}
