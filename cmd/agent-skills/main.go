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
	"github.com/berquerant/agent-skills/internal/cliflag"
	"github.com/berquerant/agent-skills/internal/lintcli"
	"github.com/berquerant/agent-skills/internal/mcpcli"
	"github.com/berquerant/agent-skills/internal/skillinstall"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// cliName is the canonical binary name used in error prefixes and version output.
const cliName = "agent-skills"

type installOptions struct {
	DryRun bool `name:"dry-run" default:"false" usage:"preview create/replace actions without modifying disk"`
	List   bool `name:"list" default:"false" usage:"list bundled distributable skill names"`
}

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

func newRootCommand(opts runOptions) (*cobra.Command, error) {
	rootCmd := &cobra.Command{
		Use:   cliName,
		Short: "Unified standalone CLI for agent-skills",
		Args:  cliflag.RejectUnknownSubcommand("mcp", "lint", "install", "prompt", "version", "help"),
		// Default to help when invoked without arguments so interactive users never hang on stdio.
		RunE: func(cmd *cobra.Command, _ []string) error {
			return printHelp(cmd.OutOrStdout())
		},
	}
	rootCmd.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		_ = printHelp(cmd.OutOrStdout())
	})

	mcpCmd, err := mcpcli.NewCommand(mcpcli.CommandOptions{
		Use:       "mcp",
		HomeDir:   opts.homeDir,
		ErrOut:    opts.errOut,
		Transport: opts.transport,
	})
	if err != nil {
		return nil, err
	}
	lintCmd, err := lintcli.NewCommand(lintcli.CommandOptions{
		Use: "lint",
	})
	if err != nil {
		return nil, err
	}
	installCmd, err := newInstallCommand()
	if err != nil {
		return nil, err
	}
	promptCmd := &cobra.Command{
		Use:   "prompt",
		Short: "Print only the canonical 2-line agent startup prompt",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, wErr := fmt.Fprintf(cmd.OutOrStdout(), "%s\n", skillinstall.StartupPrompt())
			return wErr
		},
	}

	rootCmd.AddCommand(mcpCmd, lintCmd, installCmd, promptCmd, cliflag.NewVersionCommand())
	cliflag.ConfigureRoot(rootCmd, opts.out, opts.errOut)
	return rootCmd, nil
}

func run(ctx context.Context, opts runOptions) error {
	rootCmd, err := newRootCommand(opts)
	if err != nil {
		return err
	}
	// Cobra treats nil args as os.Args[1:]; pass an empty non-nil slice to honor empty opts.args.
	args := opts.args
	if args == nil {
		args = []string{}
	}
	rootCmd.SetArgs(args)
	return rootCmd.ExecuteContext(ctx)
}

func newInstallCommand() (*cobra.Command, error) {
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Extract embedded distributable skills into a target directory",
		Args:  cobra.ArbitraryArgs,
		RunE:  runInstall,
	}
	if err := cliflag.RegisterFlags[installOptions](installCmd.Flags()); err != nil {
		return nil, err
	}
	installCmd.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		_ = printInstallHelp(cmd.OutOrStdout(), installFlagUsages())
	})
	return installCmd, nil
}

func installFlagUsages() string {
	fs := pflag.NewFlagSet(cliName+" install", pflag.ContinueOnError)
	_ = cliflag.RegisterFlags[installOptions](fs)
	return fs.FlagUsages()
}

func runInstall(cmd *cobra.Command, args []string) error {
	opts, err := cliflag.FromFlags[installOptions](cmd.Flags())
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()

	// Preserve `agent-skills install help` compatibility without creating a "help" directory.
	if len(args) == 1 && args[0] == "help" && !opts.DryRun && !opts.List {
		return printInstallHelp(out, installFlagUsages())
	}

	skillsFS, err := agentskills.SkillsFS()
	if err != nil {
		return fmt.Errorf("load embedded skills: %w", err)
	}

	if opts.List {
		if opts.DryRun || len(args) > 0 {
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

	if len(args) != 1 {
		return fmt.Errorf("expected exactly one target directory argument (usage: %s install [--dry-run] <dir>)", cliName)
	}

	res, err := skillinstall.Install(skillinstall.Options{
		SkillsFS:  skillsFS,
		TargetDir: args[0],
		DryRun:    opts.DryRun,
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
