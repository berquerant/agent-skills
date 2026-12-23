package refgraph

import (
	"fmt"
	"path"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

func (r *docRenderer) renderUserView() {
	r.doc.Heading(2, "1. User View (Usage & Indirect Discovery)")
	r.doc.Paragraph(
		"Shows what you end up using directly and indirectly when activating a distributable skill (`skills/*`).",
		"Repository-internal assets (`.agent/skills/*` and top-level repo maintenance docs) are excluded from this view.",
	)

	r.doc.Heading(3, "1.1 Hub / Entry Skills Reference Graph")
	r.doc.Paragraph("High-fan-out entrypoint/router skills are separated here to keep category graphs readable.")
	r.doc.Flowchart(r.buildHubFlowchart())

	r.doc.Heading(3, "1.2 Distributable Skill → Skill Reference Graphs (by Category)")
	r.doc.Paragraph("Categories are parsed from `AGENTS.md` and automatically split when a category exceeds 5 skills. Each diagram shows direct outgoing references (`Source --> Referenced`).")
	for _, chunk := range r.analysis.domainChunks() {
		r.doc.Heading(4, chunk.Title)
		r.doc.Flowchart(r.buildCategoryFlowchart(chunk))
	}

	r.doc.Heading(3, "1.3 Skill → MCP Tool & CLI Usage Graphs")
	for _, grp := range r.analysis.featureGroups(r.analysis.distSkills) {
		r.doc.Heading(4, grp.Title)
		r.doc.Flowchart(r.buildMCPFlowchart(mcpGraphSpec{
			Skills:   r.analysis.distSkills,
			Features: grp.Features,
		}))
	}

	r.doc.Heading(3, "1.4 Direct & Indirect Usage Table")
	r.doc.Paragraph("Indirect columns follow one hop through non-hub direct skill references so results stay actionable.")
	r.doc.Table(r.buildUserUsageTable())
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
		table.Rows = append(table.Rows, []string{
			relLinkFromDocs(g.Skills[skill].RelPath, skill),
			formatCodeList(set.Sorted(directSkills)),
			formatCodeList(set.Sorted(directTools)),
			joinOrDash(r.localRefLinks(skill)),
			formatCodeList(indirectTools),
			formatCodeList(indirectSkills),
		})
	}
	return table
}

func (r *docRenderer) localRefLinks(skill string) []string {
	prefix := "skills/" + skill + "/references/"
	var links []string
	for _, ref := range set.Sorted(r.analysis.graph.SkillToRefs[skill]) {
		if strings.HasPrefix(ref, prefix) {
			links = append(links, relLinkFromDocs(ref, path.Base(ref)))
		}
	}
	return links
}
