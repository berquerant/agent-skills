package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCollectFeatures(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "cmd", standaloneLintCLI), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	specs, err := collectFeatures(root)
	if err != nil {
		t.Fatalf("collectFeatures failed: %v", err)
	}
	foundLint := false
	for _, s := range specs {
		if s.Name == standaloneLintCLI {
			foundLint = true
		}
	}
	if !foundLint {
		t.Errorf("expected %s in collected features", standaloneLintCLI)
	}
	if len(specs) < 2 {
		t.Errorf("expected MCP features + standalone CLI, got %d specs", len(specs))
	}
}

func TestRunOutputFileAndInvalidFlag(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, "skills", "demo")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Demo\n\nUses `cache_get`.\n"), 0o600); err != nil {
		t.Fatalf("write SKILL.md: %v", err)
	}

	outFile := filepath.Join(root, "docs", "reference-graph.md")
	if err := run([]string{"--repo-root", root, "--output", outFile}); err != nil {
		t.Fatalf("run failed: %v", err)
	}
	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !strings.Contains(string(raw), "demo") || !strings.Contains(string(raw), "cache_get") {
		t.Errorf("unexpected generated output:\n%s", string(raw))
	}

	if err := run([]string{"--unknown-flag"}); err == nil {
		t.Errorf("expected error for unknown flag")
	}
}
