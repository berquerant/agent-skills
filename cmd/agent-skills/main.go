package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	agentskills "github.com/berquerant/agent-skills"
	"github.com/berquerant/agent-skills/internal/buildinfo"
	"github.com/berquerant/agent-skills/internal/lintcli"
	"github.com/berquerant/agent-skills/internal/mcpcli"
	"github.com/berquerant/agent-skills/internal/skillinstall"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/pflag"
)

// cliName is the canonical binary name used in error prefixes and version output.
const cliName = "agent-skills"

func main() {
	os.Exit(mainExit())
}

func mainExit() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, runOptions{
		args:   os.Args[1:],
		out:    os.Stdout,
		errOut: os.Stderr,
	}); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%s: %v\n", cliName, err)
		return 1
	}
	return 0
}

type runOptions struct {
	args      []string
	homeDir   string        // Falls back to os.UserHomeDir() when empty.
	out       io.Writer     // Standard output (untouched during MCP serving).
	errOut    io.Writer     // Diagnostic output for MCP server logs.
	transport mcp.Transport // Optional MCP transport override for tests.
}

func run(ctx context.Context, opts runOptions) error {
	// Default to help when invoked without arguments so interactive users never hang on stdio.
	if len(opts.args) == 0 {
		return printHelp(opts.out)
	}
	sub := opts.args[0]
	rest := opts.args[1:]

	switch sub {
	case "help", "--help", "-h":
		return printHelp(opts.out)

	case "version":
		_, err := fmt.Fprintf(opts.out, "%s\n", buildinfo.Get().Format(cliName))
		return err

	case "prompt":
		_, err := fmt.Fprintf(opts.out, "%s\n", skillinstall.StartupPrompt())
		return err

	case "mcp":
		return mcpcli.Run(ctx, mcpcli.RunOptions{
			CLIName:   cliName + " mcp",
			Args:      rest,
			HomeDir:   opts.homeDir,
			Out:       opts.out,
			ErrOut:    opts.errOut,
			Transport: opts.transport,
		})

	case "lint":
		return lintcli.RunWithName(cliName+" lint", rest, opts.out)

	case "install":
		return runInstall(rest, opts.out)

	default:
		return fmt.Errorf("unknown subcommand %q (supported: mcp, lint, install, prompt, version, help)", sub)
	}
}

func runInstall(args []string, out io.Writer) error {
	var (
		dryRun bool
		list   bool
	)
	fs := pflag.NewFlagSet(cliName+" install", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	fs.BoolVar(&dryRun, "dry-run", false, "preview create/replace actions without modifying disk")
	fs.BoolVar(&list, "list", false, "list bundled distributable skill names")

	if len(args) == 1 && args[0] == "help" {
		return printInstallHelp(out, fs.FlagUsages())
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return printInstallHelp(out, fs.FlagUsages())
		}
		return err
	}

	skillsFS, err := agentskills.SkillsFS()
	if err != nil {
		return fmt.Errorf("load embedded skills: %w", err)
	}

	if list {
		if dryRun || fs.NArg() > 0 {
			return errors.New("--list cannot be combined with --dry-run or a target directory")
		}
		names, listErr := skillinstall.ListSkills(skillsFS)
		if listErr != nil {
			return listErr
		}
		for _, name := range names {
			if _, wErr := fmt.Fprintf(out, "%s\n", name); wErr != nil {
				return wErr
			}
		}
		return nil
	}

	if fs.NArg() != 1 {
		return fmt.Errorf("expected exactly one target directory argument (usage: %s install [--dry-run] <dir>)", cliName)
	}

	res, err := skillinstall.Install(skillinstall.Options{
		SkillsFS:  skillsFS,
		TargetDir: fs.Arg(0),
		DryRun:    dryRun,
	})
	if err != nil {
		return err
	}
	return printInstallResult(out, res)
}

func printInstallResult(out io.Writer, res skillinstall.Result) error {
	mode := "installed"
	if res.DryRun {
		mode = "dry-run"
	}
	var created, replaced int
	for _, s := range res.Skills {
		if s.Action == skillinstall.ActionReplace {
			replaced++
		} else {
			created++
		}
		if _, err := fmt.Fprintf(out, "%s\t%s\n", s.Action, s.Name); err != nil {
			return err
		}
	}
	for _, w := range res.Warnings {
		if _, err := fmt.Fprintf(out, "warning: %s\n", w); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(
		out,
		"%s: %s (created: %d, replaced: %d, preserved: %d)\n",
		mode,
		res.TargetDir,
		created,
		replaced,
		len(res.Preserved),
	)
	return err
}
