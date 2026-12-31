package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/cliflag"
	"github.com/berquerant/agent-skills/internal/refgraph"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/spf13/cobra"
)

const (
	// standaloneLintCLI names the CLI binary synthesized alongside MCP features in refgraph docs.
	standaloneLintCLI = "agent-skills-lint"
	// Output directory and file modes for committed documentation artifacts (world-readable).
	docDirPerm  = 0o755
	docFilePerm = 0o644
	// Default target values and repository documentation paths updated by gen-docs.
	targetAll      = "all"
	targetRefGraph = "refgraph"
	targetSync     = "sync"
	archDocPath    = "docs/architecture.md"
	archMarker     = "feature-class-diagram"
	interopDocPath = "docs/skill-interoperability.md"
	interopMarker  = "category-overview"
)

type docOptions struct {
	RepoRoot string `name:"repo-root" default:"." usage:"Path to the repository root"`
	OutDir   string `name:"out-dir" default:"docs/reference-graph" usage:"Output directory relative to repo-root"`
	Target   string `name:"target" default:"all" usage:"Generation target: all, refgraph, or sync"`
	Check    bool   `name:"check" default:"false" usage:"Verify generated outputs match disk without modifying any files"`
}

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
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return collectedFeatures{}, fmt.Errorf("open repo-root %s: %w", repoRoot, err)
	}
	defer func() { _ = root.Close() }()
	// Include the standalone linter CLI only when its cmd/ directory exists in repoRoot.
	if info, err := root.Stat(filepath.Join("cmd", standaloneLintCLI)); err == nil && info.IsDir() {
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

func collectRefGraphFiles(outDir string, g *refgraph.Graph) map[string][]byte {
	rendered := refgraph.RenderFiles(g, outDir)
	out := make(map[string][]byte, len(rendered))
	for name, content := range rendered {
		out[filepath.ToSlash(filepath.Join(outDir, name))] = []byte(content)
	}
	return out
}

func collectSyncedBlocks(repoRoot string, feats collectedFeatures, g *refgraph.Graph) (map[string][]byte, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil, fmt.Errorf("open repo-root %s: %w", repoRoot, err)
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
	out := make(map[string][]byte, len(updates))
	for _, u := range updates {
		relFS := filepath.FromSlash(u.relPath)
		raw, err := root.ReadFile(relFS)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", u.relPath, err)
		}
		updated, err := refgraph.ReplaceGeneratedBlock(string(raw), u.marker, u.replacement)
		if err != nil {
			return nil, fmt.Errorf("update %s: %w", u.relPath, err)
		}
		out[u.relPath] = []byte(updated)
	}
	return out, nil
}

func checkGeneratedOutputs(repoRoot string, expected map[string][]byte) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("open repo-root %s: %w", repoRoot, err)
	}
	defer func() { _ = root.Close() }()

	paths := make([]string, 0, len(expected))
	for p := range expected {
		paths = append(paths, p)
	}
	slices.Sort(paths)

	var drifted []string
	for _, relPath := range paths {
		actual, readErr := root.ReadFile(filepath.FromSlash(relPath))
		if readErr != nil || string(actual) != string(expected[relPath]) {
			drifted = append(drifted, relPath)
		}
	}
	if len(drifted) > 0 {
		return fmt.Errorf("generated documentation is out of date (run `mise run docs:gen`): %s", strings.Join(drifted, ", "))
	}
	return nil
}

func writeRefGraphFiles(repoRoot, outDir string, expected map[string][]byte) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("open repo-root %s: %w", repoRoot, err)
	}
	defer func() { _ = root.Close() }()

	if err := root.MkdirAll(filepath.FromSlash(outDir), docDirPerm); err != nil {
		return fmt.Errorf("create %s: %w", outDir, err)
	}
	return writeExpectedFiles(root, expected)
}

func writeExpectedFiles(root *os.Root, expected map[string][]byte) error {
	paths := make([]string, 0, len(expected))
	for p := range expected {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	for _, relPath := range paths {
		dest := filepath.FromSlash(relPath)
		if err := root.WriteFile(dest, expected[relPath], docFilePerm); err != nil {
			return fmt.Errorf("write %s: %w", relPath, err)
		}
	}
	return nil
}

func syncGeneratedBlocks(repoRoot string, expected map[string][]byte) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("open repo-root %s: %w", repoRoot, err)
	}
	defer func() { _ = root.Close() }()
	return writeExpectedFiles(root, expected)
}

func mergeMaps(parts ...map[string][]byte) map[string][]byte {
	out := make(map[string][]byte)
	for _, m := range parts {
		maps.Copy(out, m)
	}
	return out
}

func executeTargets(repoRoot, cleanOutDir string, feats collectedFeatures, wantRef, wantSync bool) error {
	g, err := refgraph.Scan(refgraph.ScanOptions{
		RepoRoot:       repoRoot,
		Features:       feats.all,
		ExcludeDocsDir: cleanOutDir,
	})
	if err != nil {
		return err
	}
	if wantSync {
		syncFiles, err := collectSyncedBlocks(repoRoot, feats, g)
		if err != nil {
			return err
		}
		if err := syncGeneratedBlocks(repoRoot, syncFiles); err != nil {
			return err
		}
		// When running both targets, rescan after syncing docs/ so reference-graph pages
		// immediately reflect updated generated blocks in a single invocation.
		if wantRef {
			g, err = refgraph.Scan(refgraph.ScanOptions{
				RepoRoot:       repoRoot,
				Features:       feats.all,
				ExcludeDocsDir: cleanOutDir,
			})
			if err != nil {
				return err
			}
		}
	}
	if wantRef {
		return writeRefGraphFiles(repoRoot, cleanOutDir, collectRefGraphFiles(cleanOutDir, g))
	}
	return nil
}

func checkTargets(repoRoot, cleanOutDir string, feats collectedFeatures, wantRef, wantSync bool) error {
	g, err := refgraph.Scan(refgraph.ScanOptions{
		RepoRoot:       repoRoot,
		Features:       feats.all,
		ExcludeDocsDir: cleanOutDir,
	})
	if err != nil {
		return err
	}
	var refFiles, syncFiles map[string][]byte
	if wantRef {
		refFiles = collectRefGraphFiles(cleanOutDir, g)
	}
	if wantSync {
		syncFiles, err = collectSyncedBlocks(repoRoot, feats, g)
		if err != nil {
			return err
		}
	}
	return checkGeneratedOutputs(repoRoot, mergeMaps(refFiles, syncFiles))
}

func newCommand() (*cobra.Command, error) {
	cmd := &cobra.Command{
		Use:   "gen-docs",
		Short: "Generate reference-graph pages and sync generated Mermaid blocks in docs/",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts, err := cliflag.FromFlags[docOptions](cmd.Flags())
			if err != nil {
				return err
			}
			return execute(opts)
		},
	}
	if err := cliflag.RegisterFlags[docOptions](cmd.Flags()); err != nil {
		return nil, err
	}
	return cmd, nil
}

func execute(opts docOptions) error {
	if opts.Target != targetAll && opts.Target != targetRefGraph && opts.Target != targetSync {
		return fmt.Errorf("invalid --target %q (expected all, refgraph, or sync)", opts.Target)
	}
	cleanOutDir, err := validateOutDir(opts.OutDir)
	if err != nil {
		return err
	}
	feats, err := collectFeatures(opts.RepoRoot)
	if err != nil {
		return err
	}
	wantRef := opts.Target == targetAll || opts.Target == targetRefGraph
	wantSync := opts.Target == targetAll || opts.Target == targetSync
	if opts.Check {
		return checkTargets(opts.RepoRoot, cleanOutDir, feats, wantRef, wantSync)
	}
	return executeTargets(opts.RepoRoot, cleanOutDir, feats, wantRef, wantSync)
}

func run(args []string) error {
	cmd, err := newCommand()
	if err != nil {
		return err
	}
	cliflag.ConfigureRoot(cmd, os.Stdout, os.Stderr)
	// Cobra treats nil args as os.Args[1:]; pass an empty non-nil slice to honor empty args.
	if args == nil {
		args = []string{}
	}
	cmd.SetArgs(args)
	return cmd.Execute()
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "gen-docs: %v\n", err)
		os.Exit(1)
	}
}
