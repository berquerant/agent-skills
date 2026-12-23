package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/berquerant/agent-skills/internal/refgraph"
	"github.com/berquerant/agent-skills/internal/server"
)

const standaloneLintCLI = "agent-skills-lint"

func collectFeatures(repoRoot string) ([]refgraph.FeatureSpec, error) {
	reg, err := server.DefaultRegistry()
	if err != nil {
		return nil, fmt.Errorf("build default feature registry: %w", err)
	}
	feats := reg.Features()
	specs := make([]refgraph.FeatureSpec, 0, len(feats)+1)
	for _, f := range feats {
		specs = append(specs, refgraph.FeatureSpec{
			Name:  f.Name(),
			Tools: f.Tools(),
		})
	}
	if info, err := os.Stat(filepath.Join(repoRoot, "cmd", standaloneLintCLI)); err == nil && info.IsDir() {
		specs = append(specs, refgraph.FeatureSpec{
			Name:  standaloneLintCLI,
			Tools: []string{standaloneLintCLI},
		})
	}
	return specs, nil
}

func run(args []string) error {
	fs := flag.NewFlagSet("gen-refgraph", flag.ContinueOnError)
	repoRoot := fs.String("repo-root", ".", "Path to the repository root")
	output := fs.String("output", "", "Optional output file path (defaults to stdout)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	specs, err := collectFeatures(*repoRoot)
	if err != nil {
		return err
	}
	g, err := refgraph.Scan(*repoRoot, specs)
	if err != nil {
		return err
	}
	content := refgraph.RenderMarkdown(g)

	if *output == "" {
		_, err = os.Stdout.WriteString(content)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*output), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(*output, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", *output, err)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "gen-refgraph: %v\n", err)
		os.Exit(1)
	}
}
