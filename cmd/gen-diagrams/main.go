package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/cliflag"
	"github.com/berquerant/agent-skills/internal/diagram"
	"github.com/spf13/cobra"
)

const (
	docFilePerm = 0o644
)

type diagramOptions struct {
	RepoRoot string `name:"repo-root" default:"." usage:"Path to the repository root"`
	SpecDir  string `name:"spec-dir" default:"docs/diagrams" usage:"Directory containing JSON diagram specs relative to repo-root"`
	Check    bool   `name:"check" default:"false" usage:"Verify generated diagrams match disk and no raw Mermaid blocks exist"`
}

type loadedSpec struct {
	relPath  string
	spec     *diagram.Spec
	rendered string
}

func validateRelDir(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("invalid --spec-dir %q: must be non-empty", raw)
	}
	if filepath.IsAbs(trimmed) || strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, `\`) {
		return "", fmt.Errorf("invalid --spec-dir %q: absolute paths are not allowed", raw)
	}
	clean := filepath.Clean(filepath.FromSlash(trimmed))
	if clean == "." || !filepath.IsLocal(clean) {
		return "", fmt.Errorf("invalid --spec-dir %q: must stay within repo-root", raw)
	}
	return filepath.ToSlash(clean), nil
}

func loadSpecs(root *os.Root, specDir string) ([]loadedSpec, error) {
	dirFS := filepath.FromSlash(specDir)
	if _, err := root.Stat(dirFS); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("stat %s: %w", specDir, err)
	}

	var specPaths []string
	err := fs.WalkDir(root.FS(), specDir, func(rel string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() && strings.HasSuffix(rel, ".json") {
			specPaths = append(specPaths, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", specDir, err)
	}
	slices.Sort(specPaths)

	seenTargets := make(map[string]string, len(specPaths))
	loaded := make([]loadedSpec, 0, len(specPaths))
	for _, p := range specPaths {
		spec, err := diagram.ReadSpecFile(root, p)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(spec.Target) == "" || strings.TrimSpace(spec.Marker) == "" {
			return nil, fmt.Errorf("%s: target and marker are required", p)
		}
		cleanTarget, err := validateRelTarget(spec.Target)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		spec.Target = cleanTarget
		key := spec.Target + "\x00" + spec.Marker
		if prev, dup := seenTargets[key]; dup {
			return nil, fmt.Errorf("duplicate (target, marker) (%q, %q) in %s and %s", spec.Target, spec.Marker, prev, p)
		}
		seenTargets[key] = p
		rendered, err := diagram.Render(spec)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		loaded = append(loaded, loadedSpec{relPath: p, spec: spec, rendered: rendered})
	}
	return loaded, nil
}

func validateRelTarget(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if filepath.IsAbs(trimmed) || strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, `\`) {
		return "", fmt.Errorf("invalid target %q: absolute paths are not allowed", raw)
	}
	clean := filepath.Clean(filepath.FromSlash(trimmed))
	if clean == "." || !filepath.IsLocal(clean) {
		return "", fmt.Errorf("invalid target %q: must stay within repo-root", raw)
	}
	return filepath.ToSlash(clean), nil
}

func buildExpectedFiles(root *os.Root, specs []loadedSpec) (map[string][]byte, error) {
	byTarget := make(map[string][]loadedSpec)
	for _, ls := range specs {
		byTarget[ls.spec.Target] = append(byTarget[ls.spec.Target], ls)
	}

	targets := make([]string, 0, len(byTarget))
	for t := range byTarget {
		targets = append(targets, t)
	}
	slices.Sort(targets)

	expected := make(map[string][]byte, len(targets))
	for _, target := range targets {
		raw, err := root.ReadFile(filepath.FromSlash(target))
		if err != nil {
			return nil, fmt.Errorf("read target %s: %w", target, err)
		}
		updated := string(raw)
		for _, ls := range byTarget[target] {
			updated, err = diagram.ReplaceGeneratedBlock(updated, ls.spec.Marker, ls.rendered)
			if err != nil {
				return nil, fmt.Errorf("update %s (%s): %w", target, ls.relPath, err)
			}
		}
		expected[target] = []byte(updated)
	}
	return expected, nil
}

func checkOutputsAndRawMermaid(repoRoot string, root *os.Root, expected map[string][]byte) error {
	targets := make([]string, 0, len(expected))
	for t := range expected {
		targets = append(targets, t)
	}
	slices.Sort(targets)

	var errs []error
	var drifted []string
	for _, target := range targets {
		actual, err := root.ReadFile(filepath.FromSlash(target))
		if err != nil || string(actual) != string(expected[target]) {
			drifted = append(drifted, target)
		}
	}
	if len(drifted) > 0 {
		errs = append(errs, fmt.Errorf("generated diagrams are out of date (run `mise run diagrams:gen`): %s", strings.Join(drifted, ", ")))
	}

	rawFindings, err := diagram.FindRawMermaid(diagram.ScanOptions{RepoRoot: repoRoot})
	if err != nil {
		errs = append(errs, err)
	} else if len(rawFindings) > 0 {
		var lines []string
		for _, f := range rawFindings {
			lines = append(lines, fmt.Sprintf("%s:%d", f.RelPath, f.Line))
		}
		errs = append(errs, fmt.Errorf("raw ```mermaid block(s) found outside GENERATED markers: %s", strings.Join(lines, ", ")))
	}
	return errors.Join(errs...)
}

func writeOutputs(root *os.Root, expected map[string][]byte) error {
	targets := make([]string, 0, len(expected))
	for t := range expected {
		targets = append(targets, t)
	}
	slices.Sort(targets)
	for _, target := range targets {
		if err := root.WriteFile(filepath.FromSlash(target), expected[target], docFilePerm); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
	}
	return nil
}

func newCommand() (*cobra.Command, error) {
	cmd := &cobra.Command{
		Use:   "gen-diagrams",
		Short: "Validate JSON diagram specs and synchronize generated Mermaid blocks",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts, err := cliflag.FromFlags[diagramOptions](cmd.Flags())
			if err != nil {
				return err
			}
			return execute(opts)
		},
	}
	if err := cliflag.RegisterFlags[diagramOptions](cmd.Flags()); err != nil {
		return nil, err
	}
	return cmd, nil
}

func execute(opts diagramOptions) error {
	cleanSpecDir, err := validateRelDir(opts.SpecDir)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(opts.RepoRoot)
	if err != nil {
		return fmt.Errorf("open repo-root %s: %w", opts.RepoRoot, err)
	}
	defer func() { _ = root.Close() }()

	specs, err := loadSpecs(root, cleanSpecDir)
	if err != nil {
		return err
	}
	expected, err := buildExpectedFiles(root, specs)
	if err != nil {
		return err
	}
	if opts.Check {
		return checkOutputsAndRawMermaid(opts.RepoRoot, root, expected)
	}
	return writeOutputs(root, expected)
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
		fmt.Fprintf(os.Stderr, "gen-diagrams: %v\n", err)
		os.Exit(1)
	}
}
