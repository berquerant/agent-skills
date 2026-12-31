package refgraph

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/internal/set"
)

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func assertScannedGraph(t *testing.T, g *Graph) {
	t.Helper()
	if !g.SkillToSkills["alpha"].Has("beta") {
		t.Errorf("expected alpha -> beta edge")
	}
	if g.SkillToSkills["alpha"].Has("repo-audit") {
		t.Errorf("code-fenced repo-audit should not be extracted as skill edge")
	}
	if g.SkillToSkills["alpha"].Has("alpha") {
		t.Errorf("self-reference alpha -> alpha should be excluded")
	}
	if !g.SkillToTools["alpha"].Has("tool_one") {
		t.Errorf("expected alpha -> tool_one edge")
	}
	if !g.RefInbound["skills/alpha/references/guide.md"].Has("skills/alpha/SKILL.md") {
		t.Errorf("expected inbound reference from alpha SKILL.md to guide.md")
	}
}

func assertRenderedFiles(t *testing.T, first, second map[string]string) {
	t.Helper()
	if len(first) != 5 {
		t.Fatalf("expected 5 rendered files, got %d", len(first))
	}
	for name, content := range first {
		if content != second[name] {
			t.Fatalf("RenderFiles[%q] is not deterministic", name)
		}
	}
	userGraphs, userUsage := first["user-graphs.md"], first["user-usage.md"]
	if strings.Contains(userGraphs, "repo-audit") || strings.Contains(userUsage, "repo-audit") {
		t.Errorf("User View must exclude repo-local skill repo-audit")
	}
	if !strings.Contains(userUsage, "`tool_two`") {
		t.Errorf("User View should surface indirect tool_two via beta")
	}
	if !strings.Contains(userUsage, "../../skills/alpha/SKILL.md") {
		t.Errorf("expected relative link ../../skills/alpha/SKILL.md from docs/reference-graph")
	}
	devGraphs, devImpact := first["developer-graphs.md"], first["developer-impact.md"]
	if !strings.Contains(devGraphs, "repo-audit") || !strings.Contains(devImpact, "repo-audit") {
		t.Errorf("Developer View must include repo-local skill repo-audit")
	}
	if !strings.Contains(devImpact, "skills/alpha/references/guide.md") {
		t.Errorf("Developer View must include original reference file")
	}
}

func TestScanAndRenderFiles(t *testing.T) {
	root := t.TempDir()

	writeTestFile(t, root, "AGENTS.md", `
## Skill Interoperability & Architecture

| Category | Skills | Workflow Details & Diagrams |
|---|---|---|
| **Core** | `+"`alpha`"+`, `+"`beta`"+` | [link](docs/skill-interoperability.md) |
| **Meta** | `+"`repo-audit`"+` | [link](docs/skill-interoperability.md) |
`)
	writeTestFile(t, root, "README.md", "Mentions `alpha` and `tool_one`.\n")
	writeTestFile(t, root, "skills/alpha/SKILL.md", `---
name: alpha
description: Alpha skill
---
# Alpha

Calls `+"`beta`"+` and `+"`tool_one`"+`. See [guide.md](references/guide.md).
`+"```sh\n# ignore `repo-audit` inside code fence\n```\n")
	writeTestFile(t, root, "skills/alpha/references/guide.md", "Local guide for `alpha`.\n")
	writeTestFile(t, root, "skills/beta/SKILL.md", `---
name: beta
description: Beta skill
---
# Beta

Uses `+"`tool_two`"+`.
`)
	writeTestFile(t, root, ".agent/skills/repo-audit/SKILL.md", `---
name: repo-audit
description: Repo audit
---
# Repo Audit

Checks `+"`alpha`"+` and `+"`lint-cli`"+`. See [rules.md](references/rules.md).
`)
	writeTestFile(t, root, ".agent/skills/repo-audit/references/rules.md", "Repo rules.\n")

	features := []FeatureSpec{
		{Name: "feat-a", Tools: []string{"tool_one", "tool_two"}},
		{Name: "lint-cli", Tools: []string{"lint-cli"}},
	}

	g, err := Scan(ScanOptions{RepoRoot: root, Features: features})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	assertScannedGraph(t, g)
	assertRenderedFiles(t, RenderFiles(g, "docs/reference-graph"), RenderFiles(g, "docs/reference-graph"))
}

func TestSyncGeneratorsAndMarkerReplace(t *testing.T) {
	cls := RenderFeatureClassDiagram([]FeatureSpec{
		{Name: "cache", Tools: []string{"cache_get"}},
		{Name: "task-dag", Tools: []string{"dag_create"}},
	})
	for _, want := range []string{"class CacheFeature", "+cache_get", "class TaskDAGFeature", "+dag_create", "Feature <|.. TaskDAGFeature"} {
		if !strings.Contains(cls, want) {
			t.Errorf("class diagram missing %q:\n%s", want, cls)
		}
	}

	overview := RenderCategoryOverview([]CategoryGroup{
		{Name: "Dispatch & Routing", Skills: []string{"skill-router"}},
		{Name: "Planning & Isolation", Skills: []string{"explore-plan-execute"}},
	})
	for _, want := range []string{
		"flowchart TD",
		"| `skill-router` |",
		"| `Planning & Scheduling` |",
		"| `1. Dispatch & Routing` *(group)* |",
		"| `2. Planning & Isolation` *(group)* |",
		"| `1. Dispatch & Routing` | `2. Planning & Isolation` |",
	} {
		if !strings.Contains(overview, want) {
			t.Errorf("category overview missing %q:\n%s", want, overview)
		}
	}
	_, overviewLegend, _ := strings.Cut(overview, "<details>")
	for _, bad := range []string{"| `SR` |", "| `PLAN` |", "| `Dispatch` |", "| `Planning` |"} {
		if strings.Contains(overviewLegend, bad) {
			t.Errorf("category overview legend leaked raw ID %q:\n%s", bad, overviewLegend)
		}
	}

	src := "top\n<!-- BEGIN GENERATED: block -->\nold\n<!-- END GENERATED: block -->\nbottom\n"
	got, err := ReplaceGeneratedBlock(src, "block", "new-line")
	if err != nil {
		t.Fatalf("ReplaceGeneratedBlock failed: %v", err)
	}
	want := "top\n<!-- BEGIN GENERATED: block -->\nnew-line\n<!-- END GENERATED: block -->\nbottom\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if _, err := ReplaceGeneratedBlock(src, "missing", "x"); err == nil {
		t.Errorf("expected error for missing marker")
	}
}

func TestAdjacencyInvertAndTwoHop(t *testing.T) {
	adj := make(Adjacency)
	adj.Add("a", "b")
	adj.Add("b", "c")
	adj.Add("a", "hub")
	adj.Add("hub", "d")

	allowed := set.New("a", "b", "c", "d", "hub")
	rev := adj.Invert(allowed)
	if !rev["c"].Has("b") || !rev["b"].Has("a") {
		t.Fatalf("unexpected inverted adjacency: %v", rev)
	}

	got := adj.TwoHop(TwoHopQuery{
		Direct:      set.New("b", "hub"),
		Allowed:     allowed,
		Hubs:        set.New("hub"),
		ExcludeSelf: "a",
	})
	if len(got) != 1 || got[0] != "c" {
		t.Fatalf("TwoHop = %v, want [c]", got)
	}
}

func TestFlowchartRender(t *testing.T) {
	fc := flowchart{
		Subgraphs: []mermaidSubgraph{{
			ID:    "G1",
			Title: "Group One",
			Nodes: []mermaidNode{skillNode("alpha")},
		}},
		Standalone: []mermaidNode{toolNode("tool_one")},
		Edges: []mermaidEdge{
			{From: nodeID("S", "alpha"), To: nodeID("T", "tool_one"), Dashed: true},
		},
	}
	var b strings.Builder
	fc.Render(&b)
	out := b.String()
	for _, want := range []string{
		"```mermaid\nflowchart LR\n",
		`subgraph G1 ["Group One"]`,
		`S_alpha["alpha"]`,
		`T_tool_one(["tool_one"])`,
		"S_alpha -.-> T_tool_one",
		"| `alpha` | Skill `alpha` |",
		"| `tool_one` | MCP tool / CLI `tool_one` |",
		"| `alpha` | `tool_one` | Uses MCP tool / CLI |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("flowchart output missing %q:\n%s", want, out)
		}
	}
	_, legend, _ := strings.Cut(out, "<details>")
	for _, bad := range []string{"| `S_alpha` |", "| `T_tool_one` |"} {
		if strings.Contains(legend, bad) {
			t.Errorf("flowchart legend leaked raw ID %q:\n%s", bad, legend)
		}
	}
}

func TestSplitCategory(t *testing.T) {
	tests := []struct {
		name       string
		members    []string
		wantChunks int
	}{
		{name: "empty", members: nil, wantChunks: 0},
		{name: "small", members: []string{"a", "b", "c"}, wantChunks: 1},
		{name: "exact", members: []string{"a", "b", "c", "d", "e"}, wantChunks: 1},
		{name: "split-two", members: []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}, wantChunks: 2},
		{name: "split-two-even", members: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}, wantChunks: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := splitCategory("Cat", tc.members)
			if len(got) != tc.wantChunks {
				t.Fatalf("got %d chunks, want %d", len(got), tc.wantChunks)
			}
			total := 0
			for _, c := range got {
				if len(c.Members) > maxSkillsPerGraph {
					t.Errorf("chunk %q has %d members (max %d)", c.Title, len(c.Members), maxSkillsPerGraph)
				}
				total += len(c.Members)
			}
			if total != len(tc.members) {
				t.Errorf("total members = %d, want %d", total, len(tc.members))
			}
		})
	}
}

func TestScanContainmentRejectsEscapingSymlinks(t *testing.T) {
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "secret.md")
	if err := os.WriteFile(outsideFile, []byte("Mentions `beta`.\n"), 0o600); err != nil {
		t.Fatalf("write outside file: %v", err)
	}

	t.Run("ignores escaping symlink references and parent traversal links", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, "skills/alpha/SKILL.md", "---\nname: alpha\ndescription: Alpha\n---\n# Alpha\nSee [escape](references/escape.md) and [outside](../../../secret.md).\n")
		writeTestFile(t, root, "skills/beta/SKILL.md", "---\nname: beta\ndescription: Beta\n---\n# Beta\n")
		refsDir := filepath.Join(root, "skills", "alpha", "references")
		if err := os.MkdirAll(refsDir, 0o755); err != nil {
			t.Fatalf("mkdir refs: %v", err)
		}
		if err := os.Symlink(outsideFile, filepath.Join(refsDir, "escape.md")); err != nil {
			t.Fatalf("symlink escape.md: %v", err)
		}

		g, err := Scan(ScanOptions{RepoRoot: root})
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}
		if len(g.AllReferences) != 0 {
			t.Errorf("escaping symlink reference should be excluded, got %v", g.AllReferences)
		}
		if g.SkillToSkills["alpha"].Has("beta") {
			t.Errorf("escaping symlink content must not be read into SkillToSkills")
		}
	})

	t.Run("rejects escaping symlink for AGENTS.md", func(t *testing.T) {
		root := t.TempDir()
		if err := os.Symlink(outsideFile, filepath.Join(root, "AGENTS.md")); err != nil {
			t.Fatalf("symlink AGENTS.md: %v", err)
		}
		if _, err := Scan(ScanOptions{RepoRoot: root}); err == nil {
			t.Fatalf("expected Scan to fail on escaping AGENTS.md symlink")
		}
	})
}
