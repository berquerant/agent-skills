package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunGenerateAndCheck(t *testing.T) {
	dir := t.TempDir()
	specJSON := `{
		"id": "demo",
		"kind": "flowchart",
		"target": "docs/sample.md",
		"marker": "diagram:demo",
		"nodes": [
			{"id": "A", "description": "Source node"},
			{"id": "B", "description": "Target node"}
		],
		"edges": [
			{"from": "A", "to": "B", "label": "next", "description": "Advances workflow"}
		]
	}`
	writeFixture(t, dir, "docs/diagrams/demo.json", specJSON)
	writeFixture(t, dir, "docs/sample.md", "# Sample\n\n<!-- BEGIN GENERATED: diagram:demo -->\nold\n<!-- END GENERATED: diagram:demo -->\n")

	if err := run([]string{"--repo-root", dir, "--check"}); err == nil {
		t.Fatal("expected --check to fail before generation")
	}
	if err := run([]string{"--repo-root", dir}); err != nil {
		t.Fatalf("generate failed: %v", err)
	}
	if err := run([]string{"--repo-root", dir, "--check"}); err != nil {
		t.Fatalf("expected --check to pass after generation, got: %v", err)
	}

	writeFixture(t, dir, "docs/raw.md", "# Raw\n```mermaid\nflowchart TD\n```\n")
	err := run([]string{"--repo-root", dir, "--check"})
	if err == nil || !strings.Contains(err.Error(), "docs/raw.md:2") {
		t.Fatalf("expected raw mermaid error pointing to docs/raw.md:2, got: %v", err)
	}
}

func TestRunRejectsDuplicateTargetMarker(t *testing.T) {
	dir := t.TempDir()
	spec := `{"id":"d","kind":"flowchart","target":"docs/a.md","marker":"diagram:x","nodes":[{"id":"A","description":"a"}]}`
	writeFixture(t, dir, "docs/diagrams/one.json", spec)
	writeFixture(t, dir, "docs/diagrams/two.json", spec)
	writeFixture(t, dir, "docs/a.md", "<!-- BEGIN GENERATED: diagram:x -->\n<!-- END GENERATED: diagram:x -->\n")

	err := run([]string{"--repo-root", dir, "--check"})
	if err == nil || !strings.Contains(err.Error(), "duplicate (target, marker)") {
		t.Fatalf("expected duplicate target/marker error, got: %v", err)
	}
}

func TestValidateRelDir(t *testing.T) {
	tests := []struct {
		raw     string
		wantErr bool
	}{
		{"docs/diagrams", false},
		{"", true},
		{".", true},
		{"/abs/path", true},
		{"../escape", true},
	}
	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			_, err := validateRelDir(tc.raw)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateRelDir(%q) err=%v, wantErr=%v", tc.raw, err, tc.wantErr)
			}
		})
	}
}
