package refgraph

import (
	"fmt"
	"path"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

func (r *docRenderer) renderUserGraphs() string {
	var doc mdDoc
	doc.Comment(generatedNotice)
	doc.Heading(1, "User View: Reference Graphs")
	doc.Paragraph(
		"Shows direct references for distributable skills (`skills/*`). Repository-internal assets (`.agent/skills/*` and repo maintenance docs) are excluded.",
		"See [README.md](README.md) for overview and [user-usage.md](user-usage.md) for the full direct/indirect usage table.",
	)

	doc.Heading(2, "1. Hub / Entry Skills Reference Graph")
	doc.Paragraph("High-fan-out entrypoint/router skills are separated here to keep category graphs readable.")
	doc.Flowchart(r.buildHubFlowchart())

	doc.Heading(2, "2. Distributable Skill → Skill Reference Graphs (by Category)")
	doc.Paragraph(fmt.Sprintf("Categories are parsed from `AGENTS.md` and automatically split when a category exceeds %d skills. Each diagram shows direct outgoing references (`Source --> Referenced`).", maxSkillsPerGraph))
	for _, chunk := range r.analysis.domainChunks() {
		doc.Heading(3, chunk.Title)
		doc.Flowchart(r.buildCategoryFlowchart(chunk))
	}

	doc.Heading(2, "3. Skill → MCP Tool & CLI Usage Graphs")
	for _, grp := range r.analysis.featureGroups(r.analysis.distSkills) {
		doc.Heading(3, grp.Title)
		doc.Flowchart(r.buildMCPFlowchart(mcpGraphSpec{
			Skills:   r.analysis.distSkills,
			Features: grp.Features,
		}))
	}
	return doc.String()
}

func (r *docRenderer) renderUserUsage() string {
	var doc mdDoc
	doc.Comment(generatedNotice)
	doc.Heading(1, "User View: Direct & Indirect Usage Table")
	doc.Paragraph(
		"Shows what you end up using directly and indirectly when activating a distributable skill (`skills/*`).",
		"Indirect columns follow one hop through non-hub direct skill references so results stay actionable. See [user-graphs.md](user-graphs.md) for visual diagrams and [README.md](README.md) for overview.",
	)
	doc.Table(r.buildUserUsageTable())
	return doc.String()
}

func (r *docRenderer) buildHubFlowchart() flowchart {
	g := r.analysis.graph
	hubList := set.Sorted(r.analysis.hubs)
	fc := flowchart{
		Subgraphs: []mermaidSubgraph{{
			ID:    "Hubs",
			Title: "Hub / Entry Skills",
			Nodes: skillNodes(hubList),
		}},
	}

	seenSkills := set.New[string]()
	seenTools := set.New[string]()
	for _, h := range hubList {
		targets := set.Sorted(g.SkillToSkills[h].Intersect(r.analysis.distSkills))
		if len(targets) > hubAggregateThreshold {
			aggID := nodeID("AGG", h)
			fc.Standalone = append(fc.Standalone, mermaidNode{
				ID:    aggID,
				Label: fmt.Sprintf("All distributable skills (%d skills)", len(targets)),
				Shape: shapeRect,
			})
			fc.Edges = append(fc.Edges, mermaidEdge{From: nodeID("S", h), To: aggID})
		} else {
			for _, tgt := range targets {
				if !seenSkills.Has(tgt) {
					fc.Standalone = append(fc.Standalone, skillNode(tgt))
					seenSkills.Add(tgt)
				}
				fc.Edges = append(fc.Edges, mermaidEdge{From: nodeID("S", h), To: nodeID("S", tgt)})
			}
		}
		for _, tool := range set.Sorted(g.SkillToTools[h]) {
			if !seenTools.Has(tool) {
				fc.Standalone = append(fc.Standalone, toolNode(tool))
				seenTools.Add(tool)
			}
			fc.Edges = append(fc.Edges, mermaidEdge{From: nodeID("S", h), To: nodeID("T", tool), Dashed: true})
		}
	}
	return fc
}

func (r *docRenderer) buildCategoryFlowchart(chunk DomainChunk) flowchart {
	g := r.analysis.graph
	memberSet := set.New(chunk.Members...)
	external := set.New[string]()
	var edges []mermaidEdge

	for _, src := range chunk.Members {
		for _, dst := range set.Sorted(g.SkillToSkills[src].Intersect(r.analysis.distSkills)) {
			edges = append(edges, mermaidEdge{From: nodeID("S", src), To: nodeID("S", dst)})
			if !memberSet.Has(dst) {
				external.Add(dst)
			}
		}
	}

	subgraphs := []mermaidSubgraph{{
		ID:    "Domain",
		Title: chunk.Title,
		Nodes: skillNodes(chunk.Members),
	}}
	if external.Len() > 0 {
		subgraphs = append(subgraphs, mermaidSubgraph{
			ID:    "Referenced",
			Title: "Referenced Skills (Other Categories)",
			Nodes: skillNodes(set.Sorted(external)),
		})
	}
	return flowchart{Subgraphs: subgraphs, Edges: edges}
}

func (r *docRenderer) buildUserUsageTable() mdTable {
	g := r.analysis.graph
	table := mdTable{
		Headers: []string{
			"Skill",
			"Direct Skills",
			"Direct MCP Tools / CLI",
			"Skill References",
			"Indirect MCP Tools / CLI (via Direct Skills)",
			"Indirect Skills (2-hop, excl. hubs)",
		},
	}

	for _, skill := range set.Sorted(r.analysis.distSkills) {
		directSkills := g.SkillToSkills[skill].Intersect(r.analysis.distSkills)
		directTools := g.SkillToTools[skill]
		indirectTools := r.analysis.indirectTools(directSkills, directTools)
		indirectSkills := g.SkillToSkills.TwoHop(TwoHopQuery{
			Direct:      directSkills,
			Allowed:     r.analysis.distSkills,
			Hubs:        r.analysis.hubs,
			ExcludeSelf: skill,
		})
		refLinks := r.localRefLinks(skill)
		refCell := joinOrDash(refLinks)
		if len(refLinks) > 2 {
			refDir := "skills/" + skill + "/references"
			refCell = r.link(refDir, fmt.Sprintf("%d refs", len(refLinks)))
		}
		table.Rows = append(table.Rows, []string{
			r.link(g.Skills[skill].RelPath, skill),
			formatCompactCodeList(set.Sorted(directSkills)),
			formatCompactCodeList(set.Sorted(directTools)),
			refCell,
			formatCompactCodeList(indirectTools),
			formatCompactCodeList(indirectSkills),
		})
	}
	return table
}

func (r *docRenderer) localRefLinks(skill string) []string {
	prefix := "skills/" + skill + "/references/"
	var links []string
	for _, ref := range set.Sorted(r.analysis.graph.SkillToRefs[skill]) {
		if strings.HasPrefix(ref, prefix) {
			links = append(links, r.link(ref, path.Base(ref)))
		}
	}
	return links
}
