package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/refgraph"
	"github.com/berquerant/agent-skills/internal/server"
)

const (
	// standaloneLintCLI names the CLI binary synthesized alongside MCP features in refgraph docs.
	standaloneLintCLI = "agent-skills-lint"
	// Output directory and file modes for committed documentation artifacts (world-readable).
	docDirPerm  = 0o755
	docFilePerm = 0o644
	// Default target values and repository documentation paths updated by gen-docs.
	defaultOutDir  = "docs/reference-graph"
	targetAll      = "all"
	targetRefGraph = "refgraph"
	targetSync     = "sync"
	archDocPath    = "docs/architecture.md"
	archMarker     = "feature-class-diagram"
	interopDocPath = "docs/skill-interoperability.md"
	interopMarker  = "category-overview"
)

type collectedFeatures struct {
	mcpOnly []refgraph.FeatureSpec // MCP server features only (used for architecture diagram).
	all     []refgraph.FeatureSpec // MCP features plus standalone CLIs when present (used for refgraph scan).
}

func collectFeatures(repoRoot string) (collectedFeatures, error) {
	reg, err := server.DefaultRegistry()
	if err != nil {
		return collectedFeatures{}, fmt.Errorf("build default feature registry: %w", err)
	}
	feats := reg.Features()
	mcpSpecs := make([]refgraph.FeatureSpec, 0, len(feats))
	for _, f := range feats {
		mcpSpecs = append(mcpSpecs, refgraph.FeatureSpec{
			Name:  f.Name(),
			Tools: f.Tools(),
		})
	}
	allSpecs := slices.Clone(mcpSpecs)
	// Include the standalone linter CLI only when its cmd/ directory exists in repoRoot.
	if info, err := os.Stat(filepath.Join(repoRoot, "cmd", standaloneLintCLI)); err == nil && info.IsDir() {
		allSpecs = append(allSpecs, refgraph.FeatureSpec{
			Name:  standaloneLintCLI,
			Tools: []string{standaloneLintCLI},
		})
	}
	return collectedFeatures{mcpOnly: mcpSpecs, all: allSpecs}, nil
}

func validateOutDir(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("invalid --out-dir %q: must be a non-empty path relative to repo-root", raw)
	}
	// Reject both POSIX and Windows-style absolute prefixes plus "." before filepath.IsLocal check.
	if filepath.IsAbs(trimmed) || strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, `\`) {
		return "", fmt.Errorf("invalid --out-dir %q: absolute paths are not allowed", raw)
	}
	clean := filepath.Clean(filepath.FromSlash(trimmed))
	if clean == "." || !filepath.IsLocal(clean) {
		return "", fmt.Errorf("invalid --out-dir %q: must stay within repo-root", raw)
	}
	return filepath.ToSlash(clean), nil
}

func writeRefGraphFiles(repoRoot, outDir string, g *refgraph.Graph) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("open repo-root %s: %w", repoRoot, err)
	}
	defer func() { _ = root.Close() }()

	outDirFS := filepath.FromSlash(outDir)
	if err := root.MkdirAll(outDirFS, docDirPerm); err != nil {
		return fmt.Errorf("create %s: %w", outDir, err)
	}
	files := refgraph.RenderFiles(g, outDir)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		dest := filepath.Join(outDirFS, name)
		if err := root.WriteFile(dest, []byte(files[name]), docFilePerm); err != nil {
			return fmt.Errorf("write %s: %w", dest, err)
		}
	}
	return nil
}

func syncGeneratedBlocks(repoRoot string, feats collectedFeatures, g *refgraph.Graph) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("open repo-root %s: %w", repoRoot, err)
	}
	defer func() { _ = root.Close() }()

	updates := []struct {
		relPath     string
		marker      string
		replacement string
	}{
		{
			relPath:     archDocPath,
			marker:      archMarker,
			replacement: refgraph.RenderFeatureClassDiagram(feats.mcpOnly),
		},
		{
			relPath:     interopDocPath,
			marker:      interopMarker,
			replacement: refgraph.RenderCategoryOverview(g.Categories),
		},
	}
	for _, u := range updates {
		relFS := filepath.FromSlash(u.relPath)
		raw, err := root.ReadFile(relFS)
		if err != nil {
			return fmt.Errorf("read %s: %w", u.relPath, err)
		}
		updated, err := refgraph.ReplaceGeneratedBlock(string(raw), u.marker, u.replacement)
		if err != nil {
			return fmt.Errorf("update %s: %w", u.relPath, err)
		}
		if err := root.WriteFile(relFS, []byte(updated), docFilePerm); err != nil {
			return fmt.Errorf("write %s: %w", u.relPath, err)
		}
	}
	return nil
}

func run(args []string) error {
	fs := flag.NewFlagSet("gen-docs", flag.ContinueOnError)
	repoRoot := fs.String("repo-root", ".", "Path to the repository root")
	outDir := fs.String("out-dir", defaultOutDir, "Output directory relative to repo-root")
	target := fs.String("target", targetAll, "Generation target: all, refgraph, or sync")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *target != targetAll && *target != targetRefGraph && *target != targetSync {
		return fmt.Errorf("invalid --target %q (expected all, refgraph, or sync)", *target)
	}
	cleanOutDir, err := validateOutDir(*outDir)
	if err != nil {
		return err
	}

	feats, err := collectFeatures(*repoRoot)
	if err != nil {
		return err
	}
	g, err := refgraph.Scan(refgraph.ScanOptions{
		RepoRoot:       *repoRoot,
		Features:       feats.all,
		ExcludeDocsDir: cleanOutDir,
	})
	if err != nil {
		return err
	}
	if *target == targetAll || *target == targetRefGraph {
		if err := writeRefGraphFiles(*repoRoot, cleanOutDir, g); err != nil {
			return err
		}
	}
	if *target == targetAll || *target == targetSync {
		if err := syncGeneratedBlocks(*repoRoot, feats, g); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "gen-docs: %v\n", err)
		os.Exit(1)
	}
}
