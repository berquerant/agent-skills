package mcpcli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/berquerant/agent-skills/internal/buildinfo"
	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/pflag"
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

// Run parses CLI subcommands ("serve", "version", "help"), initializes the MCP server
// instance with parsed configuration, and connects it to the configured transport.
// Leading '-' flags are treated as implicit "serve" flags so `<bin> --flag` works.
func Run(ctx context.Context, opts RunOptions) error {
	sub := "serve"
	rest := opts.Args
	if len(opts.Args) > 0 && !strings.HasPrefix(opts.Args[0], "-") {
		sub = opts.Args[0]
		rest = opts.argsOrEmpty()
	}

	switch sub {
	case "version":
		_, err := fmt.Fprintf(opts.Out, "%s\n", buildinfo.Get().Format(opts.cliName()))
		return err

	case "help":
		_, err := fmt.Fprintf(opts.Out, "%s\n", feature.UsageFor(opts.cliName()))
		return err

	case "serve":
		return runServe(ctx, rest, opts)

	default:
		return fmt.Errorf("unknown subcommand %q (supported: serve, version, help)", sub)
	}
}

func (o RunOptions) cliName() string {
	if name := strings.TrimSpace(o.CLIName); name != "" {
		return name
	}
	return server.ServerName
}

func (o RunOptions) argsOrEmpty() []string {
	if len(o.Args) <= 1 {
		return nil
	}
	return o.Args[1:]
}

func runServe(ctx context.Context, args []string, opts RunOptions) error {
	cfg, err := feature.ParseConfig(args, opts.HomeDir)
	if errors.Is(err, pflag.ErrHelp) {
		_, wErr := fmt.Fprintf(opts.Out, "%s\n", feature.UsageFor(opts.cliName()))
		return wErr
	}
	if err != nil {
		return err
	}
	inst, err := server.New(cfg, server.Options{ErrOut: opts.ErrOut})
	if err != nil {
		return err
	}
	defer func() {
		_ = inst.Close()
	}()
	if opts.Transport != nil {
		return inst.MCPServer.Run(ctx, opts.Transport)
	}
	if cfg.Transport == feature.TransportHTTP {
		return inst.ServeHTTP(ctx, cfg.HTTPAddr)
	}
	return inst.MCPServer.Run(ctx, &mcp.StdioTransport{})
}
