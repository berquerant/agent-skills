package lintcli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/berquerant/agent-skills/internal/buildinfo"
	"github.com/berquerant/agent-skills/internal/skilllint"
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
	strict           bool
	format           string
	registrationDocs []string
	protocolRules    string
}

// Run parses CLI arguments and executes static skill linting using DefaultCLIName.
func Run(args []string, out io.Writer) error {
	return RunWithName(DefaultCLIName, args, out)
}

// RunWithName parses CLI arguments and executes static skill linting using cliName
// in usage output, version banners, and failure messages.
func RunWithName(cliName string, args []string, out io.Writer) error {
	if strings.TrimSpace(cliName) == "" {
		cliName = DefaultCLIName
	}
	if len(args) > 0 {
		switch args[0] {
		case "version":
			_, err := fmt.Fprintf(out, "%s\n", buildinfo.Get().Format(cliName))
			return err
		case "help":
			return printUsage(cliName, out)
		}
	}

	var opts lintOptions
	fs := newFlagSet(cliName, &opts)
	// Suppress pflag's default stderr printing so callers own all usage and error routing.
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return printUsage(cliName, out)
		}
		return err
	}

	opts.format = strings.ToLower(strings.TrimSpace(opts.format))
	if opts.format != formatMarkdown && opts.format != formatJSON {
		return fmt.Errorf("invalid format %q: must be '%s' or '%s'", opts.format, formatMarkdown, formatJSON)
	}

	batch, err := skilllint.LintTargetsWithOptions(fs.Args(), skilllint.Options{
		Strict:            opts.strict,
		RegistrationDocs:  opts.registrationDocs,
		ProtocolRulesFile: opts.protocolRules,
	})
	if err != nil {
		return err
	}

	// RenderOutput handles an empty cwd by displaying absolute paths safely.
	cwd, _ := os.Getwd()
	if err := skilllint.RenderOutput(out, batch, opts.format, cwd); err != nil {
		return err
	}

	if !batch.Passed {
		return fmt.Errorf("%s failed", cliName)
	}
	return nil
}

func newFlagSet(cliName string, opts *lintOptions) *pflag.FlagSet {
	fs := pflag.NewFlagSet(cliName, pflag.ContinueOnError)
	fs.BoolVar(&opts.strict, "strict", false, "treat warnings as failures")
	fs.StringVar(&opts.format, "format", formatMarkdown, "output format: markdown or json")
	fs.StringArrayVar(&opts.registrationDocs, "registration-doc", nil, "additional repo-relative doc that must list each skill (repeatable)")
	fs.StringVar(&opts.protocolRules, "protocol-rules", "", "optional path to JSON rules file for Check L protocol gates")
	return fs
}

func printUsage(cliName string, out io.Writer) error {
	var opts lintOptions
	fs := newFlagSet(cliName, &opts)
	fs.SetOutput(out)
	_, _ = fmt.Fprintf(out, "Usage of %s:\n", cliName)
	_, _ = fmt.Fprintf(out, "  %s [--strict] [--format=markdown|json] [--registration-doc=<path>...] [--protocol-rules=<path>] [path...]\n", cliName)
	_, _ = fmt.Fprintf(out, "  %s version\n", cliName)
	_, _ = fmt.Fprintf(out, "  %s help\n\nRepository: %s\n\nFlags:\n", cliName, buildinfo.RepoURL)
	fs.PrintDefaults()
	return nil
}
