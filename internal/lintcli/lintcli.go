package lintcli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/berquerant/agent-skills/internal/buildinfo"
	"github.com/berquerant/agent-skills/internal/cliflag"
	"github.com/berquerant/agent-skills/internal/skilllint"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	// DefaultCLIName is the canonical standalone linter binary name used when callers omit a custom name.
	DefaultCLIName = "agent-skills-lint"
	// Output format names accepted by --format; kept as constants to share validation and defaults.
	formatMarkdown = "markdown"
	formatJSON     = "json"
)

type lintOptions struct {
	Strict           bool     `name:"strict" default:"false" usage:"treat warnings as failures"`
	Format           string   `name:"format" default:"markdown" usage:"output format: markdown or json"`
	RegistrationDocs []string `name:"registration-doc" usage:"additional repo-relative doc that must list each skill (repeatable)"`
	ProtocolRules    string   `name:"protocol-rules" usage:"optional path to JSON rules file for Check L protocol gates"`
}

// CommandOptions configures construction of a reusable Cobra command tree for skill linting.
type CommandOptions struct {
	Use         string // Single-token Cobra Use name (defaults to DefaultCLIName).
	DisplayName string // Optional multi-word display name override for standalone RunWithName callers.
}

// NewCommand builds the Cobra command tree for static skill linting (including "version" and "help").
func NewCommand(opts CommandOptions) (*cobra.Command, error) {
	use := strings.TrimSpace(opts.Use)
	if use == "" {
		use = DefaultCLIName
	}
	displayOverride := strings.TrimSpace(opts.DisplayName)
	resolveName := func(cmd *cobra.Command) string {
		if displayOverride != "" {
			return displayOverride
		}
		return cmd.CommandPath()
	}

	lintCmd := &cobra.Command{
		Use:   use,
		Short: "Run Agent Skills Specification static checks (A-K, opt-in Check L)",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLint(resolveName(cmd), cmd, args)
		},
	}
	if err := cliflag.RegisterFlags[lintOptions](lintCmd.Flags()); err != nil {
		return nil, err
	}
	lintCmd.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		printUsage(resolveName(cmd), cmd.OutOrStdout())
	})
	lintCmd.AddCommand(cliflag.NewVersionCommandWithName(displayOverride), cliflag.NewHelpCommand())
	return lintCmd, nil
}

// Run parses CLI arguments and executes static skill linting using DefaultCLIName.
func Run(args []string, out io.Writer) error {
	return RunWithName(DefaultCLIName, args, out)
}

// RunWithName parses CLI arguments and executes static skill linting using cliName
// in usage output, version banners, and failure messages.
func RunWithName(cliName string, args []string, out io.Writer) error {
	use := DefaultCLIName
	displayOverride := ""
	if name := strings.TrimSpace(cliName); name != "" {
		if strings.Contains(name, " ") {
			displayOverride = name
		} else {
			use = name
		}
	}
	cmd, err := NewCommand(CommandOptions{
		Use:         use,
		DisplayName: displayOverride,
	})
	if err != nil {
		return err
	}
	cliflag.ConfigureRoot(cmd, out, io.Discard)
	// Cobra treats nil args as os.Args[1:]; pass an empty non-nil slice to honor empty args.
	if args == nil {
		args = []string{}
	}
	cmd.SetArgs(args)
	return cmd.Execute()
}

func runLint(cliName string, cmd *cobra.Command, args []string) error {
	opts, err := cliflag.FromFlags[lintOptions](cmd.Flags())
	if err != nil {
		return err
	}
	opts.Format = strings.ToLower(strings.TrimSpace(opts.Format))
	if opts.Format != formatMarkdown && opts.Format != formatJSON {
		return fmt.Errorf("invalid format %q: must be '%s' or '%s'", opts.Format, formatMarkdown, formatJSON)
	}

	batch, err := skilllint.LintTargetsWithOptions(args, skilllint.Options{
		Strict:            opts.Strict,
		RegistrationDocs:  opts.RegistrationDocs,
		ProtocolRulesFile: opts.ProtocolRules,
	})
	if err != nil {
		return err
	}

	// RenderOutput handles an empty cwd by displaying absolute paths safely.
	cwd, _ := os.Getwd()
	if err := skilllint.RenderOutput(cmd.OutOrStdout(), batch, opts.Format, cwd); err != nil {
		return err
	}

	if !batch.Passed {
		return fmt.Errorf("%s failed", cliName)
	}
	return nil
}

func printUsage(cliName string, out io.Writer) {
	// Use a dedicated FlagSet so Cobra's auto-added -h/--help does not clutter flag defaults.
	fs := pflag.NewFlagSet(cliName, pflag.ContinueOnError)
	_ = cliflag.RegisterFlags[lintOptions](fs)
	fs.SetOutput(out)
	_, _ = fmt.Fprintf(out, "Usage of %s:\n", cliName)
	_, _ = fmt.Fprintf(out, "  %s [--strict] [--format=markdown|json] [--registration-doc=<path>...] [--protocol-rules=<path>] [path...]\n", cliName)
	_, _ = fmt.Fprintf(out, "  %s version\n", cliName)
	_, _ = fmt.Fprintf(out, "  %s help\n\nRepository: %s\n\nFlags:\n", cliName, buildinfo.RepoURL)
	fs.PrintDefaults()
}
