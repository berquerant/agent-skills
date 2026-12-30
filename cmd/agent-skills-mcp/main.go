package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/berquerant/agent-skills/internal/mcpcli"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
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

func run(ctx context.Context, opts runOptions) error {
	return mcpcli.Run(ctx, mcpcli.RunOptions{
		Args:      opts.args,
		HomeDir:   opts.homeDir,
		Out:       opts.out,
		ErrOut:    opts.errOut,
		Transport: opts.transport,
	})
}
