package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/buildinfo"
	"github.com/berquerant/agent-skills/mcp/internal/skilllint"
	"github.com/spf13/pflag"
)

const cliName = "agent-skills-lint"

type lintOptions struct {
	strict           bool
	format           string
	registrationDocs []string
	protocolRules    string
}

func main() {
	os.Exit(mainExit())
}

func mainExit() int {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%s: %v\n", cliName, err)
		return 1
	}
	return 0
}

func run(args []string, out io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "version":
			_, err := fmt.Fprintf(out, "%s %s\n", cliName, buildinfo.Version())
			return err
		case "help":
			return printUsage(out)
		}
	}

	var opts lintOptions
	fs := newFlagSet(&opts)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return printUsage(out)
		}
		return err
	}

	opts.format = strings.ToLower(strings.TrimSpace(opts.format))
	if opts.format != "markdown" && opts.format != "json" {
		return fmt.Errorf("invalid format %q: must be 'markdown' or 'json'", opts.format)
	}

	batch, err := skilllint.LintTargetsWithOptions(fs.Args(), skilllint.Options{
		Strict:            opts.strict,
		RegistrationDocs:  opts.registrationDocs,
		ProtocolRulesFile: opts.protocolRules,
	})
	if err != nil {
		return err
	}

	cwd, _ := os.Getwd()
	if err := skilllint.RenderOutput(out, batch, opts.format, cwd); err != nil {
		return err
	}

	if !batch.Passed {
		return errors.New("agent-skills-lint failed")
	}
	return nil
}

func newFlagSet(opts *lintOptions) *pflag.FlagSet {
	fs := pflag.NewFlagSet(cliName, pflag.ContinueOnError)
	fs.BoolVar(&opts.strict, "strict", false, "treat warnings as failures")
	fs.StringVar(&opts.format, "format", "markdown", "output format: markdown or json")
	fs.StringArrayVar(&opts.registrationDocs, "registration-doc", nil, "additional repo-relative doc that must list each skill (repeatable)")
	fs.StringVar(&opts.protocolRules, "protocol-rules", "", "optional path to JSON rules file for Check L protocol gates")
	return fs
}

func printUsage(out io.Writer) error {
	var opts lintOptions
	fs := newFlagSet(&opts)
	fs.SetOutput(out)
	_, _ = fmt.Fprintf(out, "Usage of %s:\n", cliName)
	_, _ = fmt.Fprintf(out, "  %s [--strict] [--format=markdown|json] [--registration-doc=<path>...] [--protocol-rules=<path>] [path...]\n", cliName)
	_, _ = fmt.Fprintf(out, "  %s version\n", cliName)
	_, _ = fmt.Fprintf(out, "  %s help\n\nFlags:\n", cliName)
	fs.PrintDefaults()
	return nil
}
