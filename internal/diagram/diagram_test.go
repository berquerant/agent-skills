package diagram_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/internal/diagram"
)

func TestDecodeSpec(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:  "valid flowchart",
			input: `{"id":"ok","kind":"flowchart","nodes":[{"id":"A","description":"alpha"}],"edges":[]}`,
		},
		{
			name:    "unknown field rejected",
			input:   `{"id":"bad","kind":"flowchart","extra":true,"nodes":[]}`,
			wantErr: "unknown field",
		},
		{
			name:    "trailing json rejected",
			input:   `{"id":"bad","kind":"flowchart","nodes":[]}{}`,
			wantErr: "trailing JSON",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := diagram.DecodeSpec([]byte(tc.input))
			if tc.wantErr == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func makeNodes(n int) []diagram.Node {
	nodes := make([]diagram.Node, n)
	for i := range n {
		nodes[i] = diagram.Node{ID: fmt.Sprintf("N%d", i), Description: fmt.Sprintf("node %d", i)}
	}
	return nodes
}

func assertValidateCases(t *testing.T, tests []struct {
	name    string
	spec    *diagram.Spec
	wantErr string
}) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := diagram.Validate(tc.spec)
			if tc.wantErr == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestValidateBudgetsAndEndpoints(t *testing.T) {
	tooManyEdges := make([]diagram.Edge, diagram.MaxEdgesCount+1)
	for i := range tooManyEdges {
		tooManyEdges[i] = diagram.Edge{From: "N0", To: "N1", Description: "links"}
	}
	tooManyLabels := make([]diagram.Edge, diagram.MaxFlowLabeledEdgesCount+1)
	for i := range tooManyLabels {
		tooManyLabels[i] = diagram.Edge{From: "N0", To: "N1", Label: "go", Description: "links"}
	}
	assertValidateCases(t, []struct {
		name    string
		spec    *diagram.Spec
		wantErr string
	}{
		{
			name: "valid flowchart with subgroup edge",
			spec: &diagram.Spec{
				ID:        "sg-ok",
				Kind:      diagram.KindFlowchart,
				Nodes:     makeNodes(3),
				Subgroups: []diagram.Subgroup{{ID: "G1", Title: "Group 1", Description: "Target group", Nodes: []string{"N1", "N2"}}},
				Edges:     []diagram.Edge{{From: "N0", To: "G1", Label: "calls", Description: "Calls group"}},
			},
		},
		{
			name:    "too many nodes",
			spec:    &diagram.Spec{ID: "nodes", Kind: diagram.KindFlowchart, Nodes: makeNodes(diagram.MaxNodesCount + 1)},
			wantErr: "exceeds max",
		},
		{
			name:    "too many edges",
			spec:    &diagram.Spec{ID: "edges", Kind: diagram.KindFlowchart, Nodes: makeNodes(2), Edges: tooManyEdges},
			wantErr: "edge count",
		},
		{
			name:    "too many labeled flowchart edges",
			spec:    &diagram.Spec{ID: "labels", Kind: diagram.KindFlowchart, Nodes: makeNodes(2), Edges: tooManyLabels},
			wantErr: "labeled edge count",
		},
		{
			name: "flowchart edge label too long",
			spec: &diagram.Spec{
				ID:    "long-label",
				Kind:  diagram.KindFlowchart,
				Nodes: makeNodes(2),
				Edges: []diagram.Edge{{From: "N0", To: "N1", Label: strings.Repeat("a", diagram.MaxFlowEdgeLabelChars+1), Description: "r"}},
			},
			wantErr: "edge label length",
		},
		{
			name: "br tag forbidden in edge label",
			spec: &diagram.Spec{
				ID:    "br-label",
				Kind:  diagram.KindFlowchart,
				Nodes: makeNodes(2),
				Edges: []diagram.Edge{{From: "N0", To: "N1", Label: "a<br/>b", Description: "r"}},
			},
			wantErr: "<br/>",
		},
	})
}

func TestValidateDisplayNamesAndSubgroups(t *testing.T) {
	assertValidateCases(t, []struct {
		name    string
		spec    *diagram.Spec
		wantErr string
	}{
		{
			name:    "subgroup missing title rejected",
			spec:    &diagram.Spec{ID: "sg-no-title", Kind: diagram.KindFlowchart, Nodes: makeNodes(2), Subgroups: []diagram.Subgroup{{ID: "G1", Nodes: []string{"N1"}}}},
			wantErr: "title is required",
		},
		{
			name:    "edge-referenced subgroup missing description rejected",
			spec:    &diagram.Spec{ID: "sg-no-desc", Kind: diagram.KindFlowchart, Nodes: makeNodes(2), Subgroups: []diagram.Subgroup{{ID: "G1", Title: "Group 1", Nodes: []string{"N1"}}}, Edges: []diagram.Edge{{From: "N0", To: "G1", Description: "Calls group"}}},
			wantErr: "requires a description",
		},
		{
			name:    "duplicate legend display name rejected",
			spec:    &diagram.Spec{ID: "dup-display", Kind: diagram.KindFlowchart, Nodes: []diagram.Node{{ID: "A", Label: "Worker<br/>Node", Description: "first"}, {ID: "B", Label: "Worker Node", Description: "second"}}},
			wantErr: "duplicate legend display name",
		},
		{
			name:    "node and referenced subgroup display name collision rejected",
			spec:    &diagram.Spec{ID: "dup-sg-display", Kind: diagram.KindFlowchart, Nodes: []diagram.Node{{ID: "A", Label: "Shared", Description: "a"}, {ID: "B", Description: "b"}}, Subgroups: []diagram.Subgroup{{ID: "G1", Title: "Shared", Description: "g", Nodes: []string{"B"}}}, Edges: []diagram.Edge{{From: "A", To: "G1", Description: "links"}}},
			wantErr: "duplicate legend display name",
		},
		{
			name:    "state diagram display name matching terminal marker rejected",
			spec:    &diagram.Spec{ID: "state-terminal-collision", Kind: diagram.KindStateV2, Nodes: []diagram.Node{{ID: "START", Label: "[*]", Description: "bad"}}},
			wantErr: "conflicts with state terminal marker",
		},
	})
}

func TestValidateKindsAndDangling(t *testing.T) {
	assertValidateCases(t, []struct {
		name    string
		spec    *diagram.Spec
		wantErr string
	}{
		{
			name: "dangling edge rejected",
			spec: &diagram.Spec{
				ID:    "dangling",
				Kind:  diagram.KindFlowchart,
				Nodes: makeNodes(1),
				Edges: []diagram.Edge{{From: "N0", To: "MISSING", Description: "r"}},
			},
			wantErr: "unknown destination",
		},
		{
			name: "stateDiagram allows [*] endpoint",
			spec: &diagram.Spec{
				ID:    "st-ok",
				Kind:  diagram.KindStateV2,
				Nodes: []diagram.Node{{ID: "OK", Description: "healthy"}},
				Edges: []diagram.Edge{{From: "[*]", To: "OK", Label: "start", Description: "Initialize"}},
			},
		},
		{
			name: "sequenceDiagram validates nested alt steps",
			spec: &diagram.Spec{
				ID:    "seq-ok",
				Kind:  diagram.KindSequence,
				Nodes: []diagram.Node{{ID: "A", Description: "actor", Kind: "actor"}, {ID: "B", Description: "service"}},
				Steps: []diagram.SeqStep{{
					Type: "alt",
					Branches: []diagram.SeqBranch{
						{Label: "ok", Steps: []diagram.SeqStep{{Type: "message", From: "A", To: "B", Label: "call", Description: "Invoke"}}},
					},
				}},
			},
		},
		{
			name:    "unsupported kind rejected",
			spec:    &diagram.Spec{ID: "bad-kind", Kind: "pie"},
			wantErr: "unsupported diagram kind",
		},
	})
}

type renderLegendCase struct {
	name      string
	spec      *diagram.Spec
	want      []string
	notInBody []string
}

func renderLegendFlowAndStateCases() []renderLegendCase {
	return []renderLegendCase{
		{
			name: "flowchart uses display names for nodes and subgroups",
			spec: &diagram.Spec{
				ID:   "fc",
				Kind: diagram.KindFlowchart,
				Nodes: []diagram.Node{
					{ID: "A", Label: "Alpha Node", Description: "Alpha"},
					{ID: "B", Label: "Beta|Node", Description: "Beta|pipe"},
					{ID: "C", Label: "Gamma<br/>`Tick`", Description: "Gamma"},
				},
				Subgroups: []diagram.Subgroup{{ID: "G1", Title: "Target Group", Description: "Holds targets", Nodes: []string{"B", "C"}}},
				Edges: []diagram.Edge{
					{From: "A", To: "G1", Label: "calls", Description: "Invokes group"},
					{From: "B", To: "C", Description: "Links B to C"},
				},
			},
			want: []string{
				"```mermaid\nflowchart TD",
				"<summary>Diagram Legend (Nodes & Edges)</summary>\n\n#### Nodes",
				"| `Alpha Node` | Alpha |",
				"| `Beta\\|Node` | Beta\\|pipe |",
				"| `` Gamma `Tick` `` | Gamma |",
				"| `Target Group` *(group)* | Holds targets |",
				"| `Alpha Node` | `Target Group` | Invokes group |",
				"| `Beta\\|Node` | `` Gamma `Tick` `` | Links B to C |",
			},
			notInBody: []string{"| `A` |", "| `B` |", "| `C` |", "| `G1` |"},
		},
		{
			name: "state uses label alias and legend display name",
			spec: &diagram.Spec{
				ID:    "st",
				Kind:  diagram.KindStateV2,
				Nodes: []diagram.Node{{ID: "IDLE", Label: "Idle State", Description: "Waiting"}},
				Edges: []diagram.Edge{{From: "[*]", To: "IDLE", Label: "boot", Description: "Starts"}},
			},
			want:      []string{`state "Idle State" as IDLE`, "| `Idle State` | Waiting |", "| `[*]` | `Idle State` | Starts |"},
			notInBody: []string{"| `IDLE` |"},
		},
	}
}

func renderLegendSeqAndClassCases() []renderLegendCase {
	return []renderLegendCase{
		{
			name: "sequence uses participant labels in legend",
			spec: &diagram.Spec{
				ID:         "seq",
				Kind:       diagram.KindSequence,
				Autonumber: true,
				Nodes: []diagram.Node{
					{ID: "A", Label: "Host User", Description: "User", Kind: "actor"},
					{ID: "B", Label: "MCP Server", Description: "Server"},
				},
				Steps: []diagram.SeqStep{{Type: "message", From: "A", To: "B", Arrow: "->>", Label: "req", Description: "Send request"}},
			},
			want:      []string{"sequenceDiagram\n    autonumber", "actor A as Host User", "#### Participants", "| `Host User` | User |", "| # | From | To | Description |", "| 1 | `Host User` | `MCP Server` | Send request |"},
			notInBody: []string{"| `A` |", "| `B` |"},
		},
		{
			name: "class uses label alias and legend display name",
			spec: &diagram.Spec{
				ID:   "cls",
				Kind: diagram.KindClass,
				Nodes: []diagram.Node{
					{ID: "Feature", Stereotype: "interface", Description: "Base interface", Members: []string{"+Name() string"}},
					{ID: "Cache", Label: "Cache Module", Description: "Cache feature"},
				},
				Edges: []diagram.Edge{{From: "Feature", To: "Cache", Description: "Implements Feature"}},
			},
			want:      []string{"classDiagram", `class Cache["Cache Module"] {`, "Feature <|.. Cache", "#### Classes", "| `Cache Module` | Cache feature |", "#### Relations", "| `Feature` | `Cache Module` | Implements Feature |"},
			notInBody: []string{"| `Cache` |"},
		},
	}
}

func TestRenderFormatsLegendWithBlankLine(t *testing.T) {
	tests := append(renderLegendFlowAndStateCases(), renderLegendSeqAndClassCases()...)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := diagram.Render(tc.spec)
			if err != nil {
				t.Fatalf("Render error: %v", err)
			}
			for _, sub := range tc.want {
				if !strings.Contains(out, sub) {
					t.Errorf("missing %q in output:\n%s", sub, out)
				}
			}
			_, legend, _ := strings.Cut(out, "<details>")
			for _, bad := range tc.notInBody {
				if strings.Contains(legend, bad) {
					t.Errorf("unexpected raw ID %q in legend:\n%s", bad, legend)
				}
			}
		})
	}
}

func TestFindRawMermaidAndReplaceBlock(t *testing.T) {
	dir := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("docs/ok.md", "<!-- BEGIN GENERATED: diagram:a -->\n```mermaid\nflowchart TD\n```\n<!-- END GENERATED: diagram:a -->\n")
	mustWrite("docs/bad.md", "# Title\n```mermaid\nflowchart TD\n```\n")
	mustWrite("docs/reference-graph/gen.md", "<!-- Generated by cmd/gen-docs. -->\n```mermaid\nflowchart TD\n```\n")
	mustWrite("skills/s/SKILL.md", "```mermaid\nflowchart TD\n```\n")
	mustWrite(".agent/skills/s/SKILL.md", "```mermaid\nflowchart TD\n```\n")

	findings, err := diagram.FindRawMermaid(diagram.ScanOptions{RepoRoot: dir})
	if err != nil {
		t.Fatalf("FindRawMermaid error: %v", err)
	}
	if len(findings) != 1 || findings[0].RelPath != "docs/bad.md" || findings[0].Line != 2 {
		t.Fatalf("unexpected findings: %+v", findings)
	}

	replaced, err := diagram.ReplaceGeneratedBlock("a\n<!-- BEGIN GENERATED: x -->\nold\n<!-- END GENERATED: x -->\nb", "x", "new")
	if err != nil {
		t.Fatalf("ReplaceGeneratedBlock error: %v", err)
	}
	if !strings.Contains(replaced, "<!-- BEGIN GENERATED: x -->\nnew\n<!-- END GENERATED: x -->") {
		t.Fatalf("unexpected replacement:\n%s", replaced)
	}
}
