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
				Subgroups: []diagram.Subgroup{{ID: "G1", Title: "Group 1", Nodes: []string{"N1", "N2"}}},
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

func TestRenderFormatsLegendWithBlankLine(t *testing.T) {
	tests := []struct {
		name string
		spec *diagram.Spec
		want []string
	}{
		{
			name: "flowchart",
			spec: &diagram.Spec{
				ID:    "fc",
				Kind:  diagram.KindFlowchart,
				Nodes: []diagram.Node{{ID: "A", Description: "Alpha"}, {ID: "B", Description: "Beta|pipe"}},
				Edges: []diagram.Edge{{From: "A", To: "B", Label: "calls", Description: "Invokes B"}},
			},
			want: []string{"```mermaid\nflowchart TD", "<summary>Diagram Legend (Nodes & Edges)</summary>\n\n#### Nodes", `Beta\|pipe`, "#### Edges"},
		},
		{
			name: "sequence",
			spec: &diagram.Spec{
				ID:         "seq",
				Kind:       diagram.KindSequence,
				Autonumber: true,
				Nodes:      []diagram.Node{{ID: "A", Description: "User", Kind: "actor"}, {ID: "B", Description: "Server"}},
				Steps:      []diagram.SeqStep{{Type: "message", From: "A", To: "B", Arrow: "->>", Label: "req", Description: "Send request"}},
			},
			want: []string{"sequenceDiagram\n    autonumber", "#### Participants", "| # | From | To | Description |", "| 1 | `A` | `B` | Send request |"},
		},
		{
			name: "class",
			spec: &diagram.Spec{
				ID:    "cls",
				Kind:  diagram.KindClass,
				Nodes: []diagram.Node{{ID: "Feature", Stereotype: "interface", Description: "Base interface", Members: []string{"+Name() string"}}, {ID: "Cache", Description: "Cache feature"}},
				Edges: []diagram.Edge{{From: "Feature", To: "Cache", Description: "Implements Feature"}},
			},
			want: []string{"classDiagram", "Feature <|.. Cache", "#### Classes", "#### Relations"},
		},
	}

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
