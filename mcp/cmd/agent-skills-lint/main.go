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
	strict bool
	format string
}

func main() {
	os.Exit(mainExit())
}

func mainExit() int {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%s: %v\n", cliName, err)
		return 1
	}
	return 0
}

func run(args []string, out, _ io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "version":
			_, err := fmt.Fprintf(out, "%s %s\n", cliName, buildinfo.Version())
			return err
		case "help":
			return printUsage(out)
		}
	}

	fs := newFlagSet(io.Discard)
	fs.Usage = func() {}
	var opts lintOptions
	bindFlags(fs, &opts)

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

	batch, err := skilllint.LintTargets(fs.Args(), opts.strict)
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

func newFlagSet(out io.Writer) *pflag.FlagSet {
	fs := pflag.NewFlagSet(cliName, pflag.ContinueOnError)
	fs.SetOutput(out)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(out, "Usage of %s:\n", cliName)
		_, _ = fmt.Fprintf(out, "  %s [--strict] [--format=markdown|json] [path...]\n", cliName)
		_, _ = fmt.Fprintf(out, "  %s version\n", cliName)
		_, _ = fmt.Fprintf(out, "  %s help\n\nFlags:\n", cliName)
		fs.PrintDefaults()
	}
	return fs
}

func bindFlags(fs *pflag.FlagSet, opts *lintOptions) {
	fs.BoolVar(&opts.strict, "strict", false, "treat warnings as failures")
	fs.StringVar(&opts.format, "format", "markdown", "output format: markdown or json")
}

func printUsage(out io.Writer) error {
	fs := newFlagSet(out)
	var opts lintOptions
	bindFlags(fs, &opts)
	fs.Usage()
	return nil
}
