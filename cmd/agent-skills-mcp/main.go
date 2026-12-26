package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/berquerant/agent-skills/internal/buildinfo"
	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/pflag"
)

func main() {
	os.Exit(mainExit())
}

// mainExit sets up signal handling for graceful shutdown on SIGINT and SIGTERM,
// executes run with stdio streams, and maps errors to standard process exit codes.
func mainExit() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, runOptions{
		args:   os.Args[1:],
		out:    os.Stdout,
		errOut: os.Stderr,
	}); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%s: %v\n", server.ServerName, err)
		return 1
	}
	return 0
}

type runOptions struct {
	args      []string
	homeDir   string // Falls back to os.UserHomeDir() when empty.
	out       io.Writer
	errOut    io.Writer
	transport mcp.Transport // Defaults to mcp.StdioTransport when nil.
}

// run parses CLI subcommands ("serve", "version", "help"), initializes the MCP server
// instance with parsed configurations, and connects it to the specified transport.
// If opts.transport is nil, it defaults to mcp.StdioTransport.
func run(ctx context.Context, opts runOptions) error {
	sub := "serve"
	rest := opts.args
	// Treat leading '-' flags as implicit "serve" flags so `agent-skills-mcp --flag` works.
	if len(opts.args) > 0 && !strings.HasPrefix(opts.args[0], "-") {
		sub = opts.args[0]
		rest = opts.args[1:]
	}

	switch sub {
	case "version":
		_, err := fmt.Fprintf(opts.out, "%s %s\n", server.ServerName, buildinfo.Version())
		return err

	case "help":
		_, err := fmt.Fprintf(opts.out, "%s\n", feature.Usage())
		return err

	case "serve":
		cfg, err := feature.ParseConfig(rest, opts.homeDir)
		if errors.Is(err, pflag.ErrHelp) {
			_, wErr := fmt.Fprintf(opts.out, "%s\n", feature.Usage())
			return wErr
		}
		if err != nil {
			return err
		}
		inst, err := server.New(cfg, server.Options{ErrOut: opts.errOut})
		if err != nil {
			return err
		}
		defer func() {
			_ = inst.Close()
		}()
		t := opts.transport
		if t != nil {
			return inst.MCPServer.Run(ctx, t)
		}
		if cfg.Transport == feature.TransportHTTP {
			return inst.ServeHTTP(ctx, cfg.HTTPAddr)
		}
		return inst.MCPServer.Run(ctx, &mcp.StdioTransport{})

	default:
		return fmt.Errorf("unknown subcommand %q (supported: serve, version, help)", sub)
	}
}
