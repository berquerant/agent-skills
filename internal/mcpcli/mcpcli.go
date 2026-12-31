package mcpcli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/berquerant/agent-skills/internal/cliflag"
	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

// RunOptions configures execution of the MCP server CLI runner.
type RunOptions struct {
	CLIName   string        // Display name for help/version output (defaults to server.ServerName).
	Args      []string      // Raw CLI arguments after the binary or parent subcommand.
	HomeDir   string        // Falls back to os.UserHomeDir() when empty.
	Out       io.Writer     // Standard output for help/version text (untouched during MCP serving).
	ErrOut    io.Writer     // Diagnostic output for startup summaries and server logs.
	Transport mcp.Transport // Defaults to mcp.StdioTransport when nil.
}

// CommandOptions configures construction of a reusable Cobra command tree for the MCP server.
type CommandOptions struct {
	Use         string        // Single-token Cobra Use name (defaults to server.ServerName).
	DisplayName string        // Optional multi-word display name override for standalone Run callers.
	HomeDir     string        // Falls back to os.UserHomeDir() when empty.
	ErrOut      io.Writer     // Diagnostic output override (defaults to cmd.ErrOrStderr()).
	Transport   mcp.Transport // Defaults to mcp.StdioTransport when nil.
}

// NewCommand builds the Cobra command tree for the MCP server ("serve" default, "version", "help").
// Server flags are registered locally on both the root/mcp command and "serve" so they do not
// leak onto "version" while keeping `<bin> --flag` working without an explicit "serve".
func NewCommand(opts CommandOptions) (*cobra.Command, error) {
	use := strings.TrimSpace(opts.Use)
	if use == "" {
		use = server.ServerName
	}
	displayOverride := strings.TrimSpace(opts.DisplayName)

	runServeFn := func(cmd *cobra.Command, _ []string) error {
		return runServe(cmd, opts)
	}
	helpFn := func(cmd *cobra.Command, _ []string) {
		target := displayOverride
		if target == "" {
			target = cmd.CommandPath()
			if cmd.Name() == "serve" && cmd.Parent() != nil {
				target = cmd.Parent().CommandPath()
			}
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s\n", feature.UsageFor(target))
	}

	mcpCmd := &cobra.Command{
		Use:   use,
		Short: "Run the agent-skills-mcp server (stdio default, or --transport=http)",
		Args:  cliflag.RejectUnknownSubcommand("serve", "version", "help"),
		RunE:  runServeFn,
	}
	if err := feature.SetFlags(mcpCmd.Flags()); err != nil {
		return nil, err
	}
	mcpCmd.SetHelpFunc(helpFn)

	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the agent-skills-mcp server over stdio or Streamable HTTP",
		Args:  cobra.NoArgs,
		RunE:  runServeFn,
	}
	if err := feature.SetFlags(serveCmd.Flags()); err != nil {
		return nil, err
	}
	serveCmd.SetHelpFunc(helpFn)

	mcpCmd.AddCommand(serveCmd, cliflag.NewVersionCommandWithName(displayOverride), cliflag.NewHelpCommand())
	return mcpCmd, nil
}

// Run parses CLI subcommands ("serve", "version", "help"), initializes the MCP server
// instance with parsed configuration, and connects it to the configured transport.
// Leading '-' flags are treated as implicit "serve" flags so `<bin> --flag` works.
func Run(ctx context.Context, opts RunOptions) error {
	use := server.ServerName
	displayOverride := ""
	if name := strings.TrimSpace(opts.CLIName); name != "" {
		if strings.Contains(name, " ") {
			displayOverride = name
		} else {
			use = name
		}
	}
	cmd, err := NewCommand(CommandOptions{
		Use:         use,
		DisplayName: displayOverride,
		HomeDir:     opts.HomeDir,
		ErrOut:      opts.ErrOut,
		Transport:   opts.Transport,
	})
	if err != nil {
		return err
	}
	cliflag.ConfigureRoot(cmd, opts.Out, opts.ErrOut)
	// Cobra treats nil args as os.Args[1:]; pass an empty non-nil slice to honor empty opts.Args.
	args := opts.Args
	if args == nil {
		args = []string{}
	}
	cmd.SetArgs(args)
	return cmd.ExecuteContext(ctx)
}

func runServe(cmd *cobra.Command, opts CommandOptions) error {
	cfg, err := feature.ResolveConfig(cmd.Flags(), opts.HomeDir)
	if err != nil {
		return err
	}
	errOut := opts.ErrOut
	if errOut == nil {
		errOut = cmd.ErrOrStderr()
	}
	inst, err := server.New(cfg, server.Options{ErrOut: errOut})
	if err != nil {
		return err
	}
	defer func() {
		_ = inst.Close()
	}()
	if opts.Transport != nil {
		return inst.MCPServer.Run(cmd.Context(), opts.Transport)
	}
	if cfg.Transport == feature.TransportHTTP {
		return inst.ServeHTTP(cmd.Context(), cfg.HTTPAddr)
	}
	return inst.MCPServer.Run(cmd.Context(), &mcp.StdioTransport{})
}
