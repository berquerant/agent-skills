package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func TestCollectFeatures(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "cmd", standaloneLintCLI), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	feats, err := collectFeatures(root)
	if err != nil {
		t.Fatalf("collectFeatures failed: %v", err)
	}
	if len(feats.all) != len(feats.mcpOnly)+1 {
		t.Errorf("expected all (%d) = mcpOnly (%d) + 1", len(feats.all), len(feats.mcpOnly))
	}
}

func TestRunAllAndTargets(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "AGENTS.md", "## Skill Interoperability & Architecture\n\n| Category | Skills | Workflow |\n|---|---|---|\n| **Dispatch & Routing** | `demo` | link |\n")
	writeFile(t, root, "skills/demo/SKILL.md", "# Demo\n\nUses `cache_get`.\n")
	writeFile(t, root, "docs/architecture.md", "before\n<!-- BEGIN GENERATED: feature-class-diagram -->\nold\n<!-- END GENERATED: feature-class-diagram -->\nafter\n")
	writeFile(t, root, "docs/skill-interoperability.md", "before\n<!-- BEGIN GENERATED: category-overview -->\nold\n<!-- END GENERATED: category-overview -->\nafter\n")

	if err := run([]string{"--repo-root", root, "--target", "all"}); err != nil {
		t.Fatalf("run all failed: %v", err)
	}

	for _, name := range []string{"README.md", "user-graphs.md", "user-usage.md", "developer-graphs.md", "developer-impact.md"} {
		path := filepath.Join(root, "docs", "reference-graph", name)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("missing generated file %s: %v", name, err)
		}
	}

	archRaw, err := os.ReadFile(filepath.Join(root, "docs", "architecture.md"))
	if err != nil {
		t.Fatalf("read architecture.md: %v", err)
	}
	if !strings.Contains(string(archRaw), "class CacheFeature") {
		t.Errorf("architecture.md missing synced CacheFeature:\n%s", string(archRaw))
	}

	interopRaw, err := os.ReadFile(filepath.Join(root, "docs", "skill-interoperability.md"))
	if err != nil {
		t.Fatalf("read skill-interoperability.md: %v", err)
	}
	if !strings.Contains(string(interopRaw), "demo") {
		t.Errorf("skill-interoperability.md missing synced demo skill:\n%s", string(interopRaw))
	}
}

func TestRunCheckMode(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "AGENTS.md", "## Skill Interoperability & Architecture\n\n| Category | Skills | Workflow |\n|---|---|---|\n| **Dispatch & Routing** | `demo` | link |\n")
	writeFile(t, root, "skills/demo/SKILL.md", "# Demo\n\nUses `cache_get`.\n")
	writeFile(t, root, "docs/architecture.md", "before\n<!-- BEGIN GENERATED: feature-class-diagram -->\nold\n<!-- END GENERATED: feature-class-diagram -->\nafter\n")
	writeFile(t, root, "docs/skill-interoperability.md", "before\n<!-- BEGIN GENERATED: category-overview -->\nold\n<!-- END GENERATED: category-overview -->\nafter\n")

	if err := run([]string{"--repo-root", root, "--check"}); err == nil {
		t.Fatal("expected --check to fail before generation")
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "reference-graph")); err == nil {
		t.Fatal("--check must not create docs/reference-graph directory")
	}
	if err := run([]string{"--repo-root", root, "--target", "all"}); err != nil {
		t.Fatalf("run all failed: %v", err)
	}
	if err := run([]string{"--repo-root", root, "--check"}); err != nil {
		t.Fatalf("expected --check to pass after generation: %v", err)
	}
}

func TestRunInvalidArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "invalid target", args: []string{"--target", "bogus"}},
		{name: "unknown flag", args: []string{"--unknown-flag"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := run(tt.args); err == nil {
				t.Errorf("expected error for args %v", tt.args)
			}
		})
	}
}

func TestValidateOutDir(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "default relative dir", raw: "docs/reference-graph", want: "docs/reference-graph"},
		{name: "normalized relative dir", raw: "./docs/nested/../out", want: "docs/out"},
		{name: "empty", raw: "", wantErr: true},
		{name: "whitespace only", raw: "   ", wantErr: true},
		{name: "dot root", raw: ".", wantErr: true},
		{name: "dot slash root", raw: "./", wantErr: true},
		{name: "absolute unix path", raw: "/tmp/out", wantErr: true},
		{name: "backslash rooted path", raw: `\tmp\out`, wantErr: true},
		{name: "parent traversal", raw: "../escape", wantErr: true},
		{name: "nested parent traversal", raw: "docs/../../escape", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := validateOutDir(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("validateOutDir(%q) = %q, want error", tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateOutDir(%q) unexpected error: %v", tc.raw, err)
			}
			if got != tc.want {
				t.Errorf("validateOutDir(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestRunRejectsInvalidAndSymlinkOutDir(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeFile(t, root, "AGENTS.md", "## Skill Interoperability & Architecture\n\n| Category | Skills | Workflow |\n|---|---|---|\n| **Dispatch & Routing** | `demo` | link |\n")
	writeFile(t, root, "skills/demo/SKILL.md", "# Demo\n")

	if err := os.Symlink(outside, filepath.Join(root, "escape-link")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	tests := []struct {
		name   string
		outDir string
	}{
		{name: "absolute path", outDir: outside},
		{name: "parent traversal", outDir: "../escape"},
		{name: "symlink escaping repo-root", outDir: "escape-link/out"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := run([]string{"--repo-root", root, "--target", "refgraph", "--out-dir", tc.outDir}); err == nil {
				t.Errorf("run(--out-dir=%q) succeeded, want error", tc.outDir)
			}
		})
	}
}
