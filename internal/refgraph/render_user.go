package refgraph

import (
	"fmt"
	"path"
	"strings"

	"github.com/berquerant/agent-skills/internal/diagram"
	"github.com/berquerant/agent-skills/internal/set"
)

func (r *docRenderer) renderUserGraphs() string {
	var doc mdDoc
	doc.Comment(generatedNotice)
	doc.Heading(1, "User View: Reference Graphs")
	doc.Paragraph(
		"Shows direct references for distributable skills (`skills/*`). Repository-internal assets (`.agent/skills/*` and repo maintenance docs) are excluded.",
		fmt.Sprintf("Every diagram is automatically partitioned within the repository budget (≤ %d nodes, ≤ %d edges) and paired with a collapsible legend.", diagram.MaxNodesCount, diagram.MaxEdgesCount),
		"See [README.md](README.md) for overview and [user-usage.md](user-usage.md) for the full direct/indirect usage table.",
	)

	doc.Heading(2, "1. Hub / Entry Skills Reference Graphs")
	doc.Paragraph("High-fan-out entrypoint/router skills are split into per-hub diagrams within node/edge budgets.")
	for _, tf := range r.buildHubFlowcharts() {
		doc.Heading(3, tf.Title)
		doc.Flowchart(tf.Chart)
	}

	doc.Heading(2, "2. Distributable Skill → Skill Reference Graphs (by Category)")
	doc.Paragraph("Categories are parsed from `AGENTS.md` and automatically partitioned within node/edge budgets. Each diagram shows direct outgoing references.")
	for _, chunk := range r.analysis.domainChunks() {
		for _, tf := range r.buildCategoryFlowcharts(chunk) {
			doc.Heading(3, tf.Title)
			doc.Flowchart(tf.Chart)
		}
	}

	doc.Heading(2, "3. Skill → MCP Tool & CLI Usage Graphs")
	for _, grp := range r.analysis.featureGroups(r.analysis.distSkills) {
		for _, tf := range r.buildMCPFlowcharts(mcpGraphSpec{
			Title:    grp.Title,
			Skills:   r.analysis.distSkills,
			Features: grp.Features,
		}) {
			doc.Heading(3, tf.Title)
			doc.Flowchart(tf.Chart)
		}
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

func (r *docRenderer) buildHubFlowcharts() []titledFlowchart {
	g := r.analysis.graph
	var out []titledFlowchart
	for _, h := range set.Sorted(r.analysis.hubs) {
		nodeMeta := make(map[string]mermaidNode)
		groupOf := make(map[string]mermaidSubgraph)
		hn := skillNode(h)
		nodeMeta[hn.ID] = hn
		groupOf[hn.ID] = mermaidSubgraph{ID: "Hub", Title: "Hub Skill"}

		var edges []mermaidEdge
		targets := set.Sorted(g.SkillToSkills[h].Intersect(r.analysis.distSkills))
		for _, tgt := range targets {
			tn := skillNode(tgt)
			nodeMeta[tn.ID] = tn
			groupOf[tn.ID] = mermaidSubgraph{ID: "TargetSkills", Title: "Referenced Skills"}
			edges = append(edges, mermaidEdge{
				From:        hn.ID,
				To:          tn.ID,
				Description: fmt.Sprintf("Hub `%s` directly references `%s`", h, tgt),
			})
		}
		for _, tool := range set.Sorted(g.SkillToTools[h]) {
			tn := toolNode(tool)
			nodeMeta[tn.ID] = tn
			groupOf[tn.ID] = mermaidSubgraph{ID: "TargetTools", Title: "Referenced MCP Tools / CLI"}
			edges = append(edges, mermaidEdge{
				From:        hn.ID,
				To:          tn.ID,
				Dashed:      true,
				Description: fmt.Sprintf("Hub `%s` uses `%s`", h, tool),
			})
		}
		out = append(out, partitionEdgesByBudget(fmt.Sprintf("`%s`", h), edges, nodeMeta, groupOf)...)
	}
	return out
}

func (r *docRenderer) buildCategoryFlowcharts(chunk DomainChunk) []titledFlowchart {
	g := r.analysis.graph
	memberSet := set.New(chunk.Members...)
	nodeMeta := make(map[string]mermaidNode)
	groupOf := make(map[string]mermaidSubgraph)
	var edges []mermaidEdge

	domainSG := mermaidSubgraph{ID: "Domain", Title: chunk.Title}
	extSG := mermaidSubgraph{ID: "Referenced", Title: "Referenced Skills (Other Categories)"}
	for _, src := range chunk.Members {
		sn := skillNode(src)
		nodeMeta[sn.ID] = sn
		groupOf[sn.ID] = domainSG
		for _, dst := range set.Sorted(g.SkillToSkills[src].Intersect(r.analysis.distSkills)) {
			dn := skillNode(dst)
			nodeMeta[dn.ID] = dn
			if _, ok := groupOf[dn.ID]; !ok {
				if memberSet.Has(dst) {
					groupOf[dn.ID] = domainSG
				} else {
					groupOf[dn.ID] = extSG
				}
			}
			edges = append(edges, mermaidEdge{
				From:        sn.ID,
				To:          dn.ID,
				Description: fmt.Sprintf("`%s` directly references `%s`", src, dst),
			})
		}
	}
	return partitionEdgesByBudget(chunk.Title, edges, nodeMeta, groupOf)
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
