package refgraph

import (
	"fmt"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

func (r *docRenderer) renderDeveloperGraphs() string {
	var doc mdDoc
	doc.Comment(generatedNotice)
	doc.Heading(1, "Developer View: Change Impact Graphs")
	doc.Paragraph(
		"Visualizes repo-local skill references and reverse MCP tool impact across all skills (including `.agent/skills/*`).",
		"See [developer-impact.md](developer-impact.md) for complete reverse impact tables and [README.md](README.md) for overview.",
	)

	doc.Heading(2, "1. Repo-Local Skills Reference Graph")
	doc.Flowchart(r.buildRepoLocalFlowchart())

	doc.Heading(2, "2. MCP Tool & CLI Impact Graphs (Reverse)")
	doc.Paragraph("Edges point from the modified tool to every skill (including `.agent/skills/*`) that directly references it.")
	for _, grp := range r.analysis.featureGroups(r.analysis.allSkills) {
		doc.Heading(3, grp.Title+" Impact")
		doc.Flowchart(r.buildMCPFlowchart(mcpGraphSpec{
			Skills:   r.analysis.allSkills,
			Features: grp.Features,
			Reverse:  true,
		}))
	}
	return doc.String()
}

func (r *docRenderer) renderDeveloperImpact() string {
	var doc mdDoc
	doc.Comment(generatedNotice)
	doc.Heading(1, "Developer View: Change Impact Indexes")
	doc.Paragraph(
		"Reverse lookup tables showing which skills, original reference files, and repository docs are affected when you modify an MCP tool, skill, or reference file.",
		"See [developer-graphs.md](developer-graphs.md) for visual diagrams and [README.md](README.md) for overview.",
	)

	doc.Heading(2, "1. Impact Index: MCP Tool & CLI Changes")
	doc.Table(r.buildDevToolImpactTable())

	doc.Heading(2, "2. Impact Index: Skill Changes")
	doc.Table(r.buildDevSkillImpactTable())

	doc.Heading(2, "3. Impact Index: Original Reference File Changes")
	doc.Table(r.buildDevReferenceImpactTable())
	return doc.String()
}

func (r *docRenderer) buildRepoLocalFlowchart() flowchart {
	g := r.analysis.graph
	repoList := set.Sorted(r.analysis.repoSkills)
	targetSkills := set.New[string]()
	targetTools := set.New[string]()
	var edges []mermaidEdge

	for _, s := range repoList {
		for _, tgt := range set.Sorted(g.SkillToSkills[s]) {
			if !r.analysis.repoSkills.Has(tgt) {
				targetSkills.Add(tgt)
			}
			edges = append(edges, mermaidEdge{From: nodeID("S", s), To: nodeID("S", tgt)})
		}
		for _, tool := range set.Sorted(g.SkillToTools[s]) {
			targetTools.Add(tool)
			edges = append(edges, mermaidEdge{From: nodeID("S", s), To: nodeID("T", tool), Dashed: true})
		}
	}

	subgraphs := []mermaidSubgraph{{
		ID:    "RepoSkills",
		Title: ".agent/skills/ (Repo-Local)",
		Nodes: skillNodes(repoList),
	}}
	if targetSkills.Len() > 0 {
		subgraphs = append(subgraphs, mermaidSubgraph{
			ID:    "RefSkills",
			Title: "Referenced Skills",
			Nodes: skillNodes(set.Sorted(targetSkills)),
		})
	}
	if targetTools.Len() > 0 {
		subgraphs = append(subgraphs, mermaidSubgraph{
			ID:    "RefTools",
			Title: "Referenced MCP Tools / CLI",
			Nodes: toolNodes(set.Sorted(targetTools)),
		})
	}
	return flowchart{Subgraphs: subgraphs, Edges: edges}
}

func formatCompactCodeList(items []string) string {
	if len(items) == 0 {
		return "—"
	}
	if len(items) <= maxCompactListLen {
		return formatCodeList(items)
	}
	return formatCodeList(items[:maxCompactListLen]) + fmt.Sprintf(" (+%d)", len(items)-maxCompactListLen)
}

func (r *docRenderer) buildDevToolImpactTable() mdTable {
	g := r.analysis.graph
	table := mdTable{
		Headers: []string{
			"Feature / CLI",
			"Tool(s)",
			"Direct Skills",
			"2-Hop Impact (excl. hubs)",
			"Docs",
		},
	}

	type toolImpactGroup struct {
		tools    []string
		direct   []string
		indirect []string
		docs     string
	}

	for _, feat := range g.Features {
		var groups []toolImpactGroup
		indexBySig := make(map[string]int)
		for _, tool := range feat.Tools {
			direct := set.Sorted(r.analysis.skillsUsingTool(tool))
			indirect := r.analysis.revAll.TwoHop(TwoHopQuery{
				Direct:  r.analysis.skillsUsingTool(tool),
				Allowed: r.analysis.allSkills,
				Hubs:    r.analysis.hubs,
			})
			docs := joinOrDash(r.docsReferencing(g.DocToTools, tool))
			sig := strings.Join(direct, ",") + "\x00" + strings.Join(indirect, ",") + "\x00" + docs
			if idx, ok := indexBySig[sig]; ok {
				groups[idx].tools = append(groups[idx].tools, tool)
				continue
			}
			indexBySig[sig] = len(groups)
			groups = append(groups, toolImpactGroup{
				tools:    []string{tool},
				direct:   direct,
				indirect: indirect,
				docs:     docs,
			})
		}
		for _, grp := range groups {
			table.Rows = append(table.Rows, []string{
				"`" + feat.Name + "`",
				formatCodeList(grp.tools),
				formatCompactCodeList(grp.direct),
				formatCompactCodeList(grp.indirect),
				grp.docs,
			})
		}
	}
	return table
}

func (r *docRenderer) buildDevSkillImpactTable() mdTable {
	g := r.analysis.graph
	table := mdTable{
		Headers: []string{
			"Skill",
			"Scope",
			"Direct Referencing Skills",
			"2-Hop Impacted Skills (excl. hub pass-through)",
			"Referencing Repo Docs",
		},
	}

	for _, skill := range set.Sorted(r.analysis.allSkills) {
		info := g.Skills[skill]
		direct := r.analysis.revAll[skill]
		indirect := r.analysis.revAll.TwoHop(TwoHopQuery{
			Direct:      direct,
			Allowed:     r.analysis.allSkills,
			Hubs:        r.analysis.hubs,
			ExcludeSelf: skill,
		})
		table.Rows = append(table.Rows, []string{
			r.link(info.RelPath, skill),
			"`" + info.Scope + "`",
			formatCompactCodeList(set.Sorted(direct)),
			formatCompactCodeList(indirect),
			joinOrDash(r.docsReferencing(g.DocToSkills, skill)),
		})
	}
	return table
}

func (r *docRenderer) buildDevReferenceImpactTable() mdTable {
	g := r.analysis.graph
	table := mdTable{
		Headers: []string{"Original Reference File", "Owner", "Referenced By"},
	}

	for _, ref := range g.AllReferences {
		var inbound []string
		for _, src := range set.Sorted(g.RefInbound[ref]) {
			label := src
			if parts := strings.Split(src, "/"); len(parts) > 0 {
				label = parts[len(parts)-1]
			}
			inbound = append(inbound, r.link(src, label))
		}
		inboundCell := "— (unlinked)"
		if len(inbound) > 0 {
			inboundCell = strings.Join(inbound, ", ")
		}
		refLabel := ref
		if _, after, ok := strings.Cut(ref, "/references/"); ok {
			refLabel = after
		}
		table.Rows = append(table.Rows, []string{
			r.link(ref, refLabel),
			referenceOwner(ref),
			inboundCell,
		})
	}
	return table
}

func referenceOwner(ref string) string {
	parts := strings.Split(ref, "/")
	if len(parts) >= 2 && parts[0] == "skills" {
		return fmt.Sprintf("`%s` (%s)", parts[1], ScopeDistributable)
	}
	if len(parts) >= 3 && parts[0] == ".agent" {
		return fmt.Sprintf("`%s` (%s)", parts[2], ScopeRepoLocal)
	}
	return "`repo`"
}

func (r *docRenderer) docsReferencing(docMap Adjacency, target string) []string {
	var docs []string
	for doc, items := range docMap {
		if items.Has(target) {
			docs = append(docs, r.link(doc, doc))
		}
	}
	slices.Sort(docs)
	return docs
}
