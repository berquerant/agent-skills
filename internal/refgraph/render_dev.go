package refgraph

import (
	"fmt"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

func (r *docRenderer) renderDeveloperView() {
	r.doc.Heading(2, "2. Developer View (Change Impact Analysis)")
	r.doc.Paragraph("Shows which skills, original reference files, and repository docs are affected when you modify an MCP tool, skill, or reference file.")

	r.doc.Heading(3, "2.1 Repo-Local Skills Reference Graph")
	r.doc.Flowchart(r.buildRepoLocalFlowchart())

	r.doc.Heading(3, "2.2 MCP Tool & CLI Impact Graphs (Reverse)")
	r.doc.Paragraph("Edges point from the modified tool to every skill (including `.agent/skills/*`) that directly references it.")
	for _, grp := range r.analysis.featureGroups(r.analysis.allSkills) {
		r.doc.Heading(4, grp.Title+" Impact")
		r.doc.Flowchart(r.buildMCPFlowchart(mcpGraphSpec{
			Skills:   r.analysis.allSkills,
			Features: grp.Features,
			Reverse:  true,
		}))
	}

	r.doc.Heading(3, "2.3 Impact Index: MCP Tool & CLI Changes")
	r.doc.Table(r.buildDevToolImpactTable())

	r.doc.Heading(3, "2.4 Impact Index: Skill Changes")
	r.doc.Table(r.buildDevSkillImpactTable())

	r.doc.Heading(3, "2.5 Impact Index: Original Reference File Changes")
	r.doc.Table(r.buildDevReferenceImpactTable())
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

func (r *docRenderer) buildDevToolImpactTable() mdTable {
	g := r.analysis.graph
	table := mdTable{
		Headers: []string{
			"Feature / CLI",
			"Tool",
			"Direct Referencing Skills",
			"2-Hop Impacted Skills (excl. hub pass-through)",
			"Referencing Repo Docs",
		},
	}

	for _, feat := range g.Features {
		for _, tool := range feat.Tools {
			direct := r.analysis.skillsUsingTool(tool)
			indirect := r.analysis.revAll.TwoHop(TwoHopQuery{
				Direct:  direct,
				Allowed: r.analysis.allSkills,
				Hubs:    r.analysis.hubs,
			})
			table.Rows = append(table.Rows, []string{
				"`" + feat.Name + "`",
				"`" + tool + "`",
				formatCodeList(set.Sorted(direct)),
				formatCodeList(indirect),
				joinOrDash(docsReferencing(g.DocToTools, tool)),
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
			relLinkFromDocs(info.RelPath, skill),
			"`" + info.Scope + "`",
			formatCodeList(set.Sorted(direct)),
			formatCodeList(indirect),
			joinOrDash(docsReferencing(g.DocToSkills, skill)),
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
			inbound = append(inbound, relLinkFromDocs(src, src))
		}
		inboundCell := "— (unlinked)"
		if len(inbound) > 0 {
			inboundCell = strings.Join(inbound, ", ")
		}
		table.Rows = append(table.Rows, []string{
			relLinkFromDocs(ref, ref),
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

func docsReferencing(docMap Adjacency, target string) []string {
	var docs []string
	for doc, items := range docMap {
		if items.Has(target) {
			docs = append(docs, relLinkFromDocs(doc, doc))
		}
	}
	slices.Sort(docs)
	return docs
}
