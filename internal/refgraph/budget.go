package refgraph

import (
	"fmt"

	"github.com/berquerant/agent-skills/internal/diagram"
	"github.com/berquerant/agent-skills/internal/set"
)

// titledFlowchart pairs a Markdown subsection suffix with a budget-bounded flowchart.
type titledFlowchart struct {
	Title string
	Chart flowchart
}

// partitionEdgesByBudget greedily splits a deterministic slice of (from, to, edge)
// items so every resulting partition satisfies diagram.MaxNodesCount and diagram.MaxEdgesCount.
func partitionEdgesByBudget(
	baseTitle string,
	edges []mermaidEdge,
	nodeMeta map[string]mermaidNode,
	groupOf map[string]mermaidSubgraph,
) []titledFlowchart {
	if len(edges) == 0 {
		return nil
	}

	var raw [][]mermaidEdge
	var cur []mermaidEdge
	curNodes := set.New[string]()

	for _, e := range edges {
		nextNodes := set.WithCap[string](curNodes.Len() + 2)
		for id := range curNodes {
			nextNodes.Add(id)
		}
		nextNodes.Add(e.From)
		nextNodes.Add(e.To)
		if len(cur) > 0 && (nextNodes.Len() > diagram.MaxNodesCount || len(cur)+1 > diagram.MaxEdgesCount) {
			raw = append(raw, cur)
			cur = nil
			curNodes = set.New[string]()
			curNodes.Add(e.From)
			curNodes.Add(e.To)
		} else {
			curNodes = nextNodes
		}
		cur = append(cur, e)
	}
	if len(cur) > 0 {
		raw = append(raw, cur)
	}

	out := make([]titledFlowchart, len(raw))
	for i, part := range raw {
		title := baseTitle
		if len(raw) > 1 {
			title = fmt.Sprintf("%s (%d/%d)", baseTitle, i+1, len(raw))
		}
		out[i] = titledFlowchart{
			Title: title,
			Chart: assembleFlowchart(part, nodeMeta, groupOf),
		}
	}
	return out
}

func assembleFlowchart(
	edges []mermaidEdge,
	nodeMeta map[string]mermaidNode,
	groupOf map[string]mermaidSubgraph,
) flowchart {
	used := set.New[string]()
	for _, e := range edges {
		used.Add(e.From)
		used.Add(e.To)
	}

	var sgOrder []string
	sgNodes := make(map[string][]mermaidNode)
	sgTitles := make(map[string]string)
	var standalone []mermaidNode

	for _, id := range set.Sorted(used) {
		n := nodeMeta[id]
		if sg, ok := groupOf[id]; ok {
			if _, exists := sgNodes[sg.ID]; !exists {
				sgOrder = append(sgOrder, sg.ID)
				sgTitles[sg.ID] = sg.Title
			}
			sgNodes[sg.ID] = append(sgNodes[sg.ID], n)
		} else {
			standalone = append(standalone, n)
		}
	}

	subgraphs := make([]mermaidSubgraph, 0, len(sgOrder))
	for _, sgID := range sgOrder {
		subgraphs = append(subgraphs, mermaidSubgraph{
			ID:    sgID,
			Title: sgTitles[sgID],
			Nodes: sgNodes[sgID],
		})
	}
	return flowchart{Subgraphs: subgraphs, Standalone: standalone, Edges: edges}
}
