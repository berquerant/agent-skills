package main

import (
	"bytes"
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCLISubcommands(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		useTransport   bool
		wantErr        string
		wantOutContain []string
		wantOutEmpty   bool
		wantErrContain string
		wantErrEmpty   bool
	}{
		{
			name:           "version outputs server name and version",
			args:           []string{"version"},
			wantOutContain: []string{"agent-skills-mcp "},
			wantErrEmpty:   true,
		},
		{
			name: "help subcommand outputs usage and flags",
			args: []string{"help"},
			wantOutContain: []string{
				"## Usage",
				"## Configuration & Precedence",
				"## Flags",
				"--task-dag",
			},
			wantErrEmpty: true,
		},
		{
			name: "--help flag on default serve outputs usage and flags",
			args: []string{"--help"},
			wantOutContain: []string{
				"## Usage",
				"--cache-max-ttl",
			},
			wantErrEmpty: true,
		},
		{
			name:    "unknown subcommand fails",
			args:    []string{"nonexistent"},
			wantErr: "unknown subcommand",
		},
		{
			name:           "serve default subcommand runs over transport without polluting stdout",
			args:           []string{"--task-dag=false"},
			useTransport:   true,
			wantOutEmpty:   true,
			wantErrContain: "agent-skills-mcp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			var out, errOut bytes.Buffer
			home := t.TempDir()

			if tt.useTransport {
				runServeOverInMemoryTransport(t, inMemoryServeOptions{
					ctx: ctx, cancel: cancel, args: tt.args, home: home, out: &out, errOut: &errOut,
				})
			} else {
				err := run(ctx, runOptions{args: tt.args, homeDir: home, out: &out, errOut: &errOut})
				if tt.wantErr != "" {
					require.ErrorContains(t, err, tt.wantErr)
					return
				}
				require.NoError(t, err)
			}

			if tt.wantOutEmpty {
				assert.Empty(t, out.String(), "stdout must not contain non-MCP logs")
			}
			for _, sub := range tt.wantOutContain {
				assert.Contains(t, out.String(), sub)
			}
			if tt.wantErrEmpty {
				assert.Empty(t, errOut.String())
			}
			if tt.wantErrContain != "" {
				assert.Contains(t, errOut.String(), tt.wantErrContain)
			}
		})
	}
}

type inMemoryServeOptions struct {
	ctx    context.Context
	cancel context.CancelFunc
	args   []string
	home   string
	out    *bytes.Buffer
	errOut *bytes.Buffer
}

func runServeOverInMemoryTransport(t *testing.T, opts inMemoryServeOptions) {
	t.Helper()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	done := make(chan struct{})
	errCh := make(chan error, 1)
	go func() {
		defer close(done)
		errCh <- run(opts.ctx, runOptions{
			args:      opts.args,
			homeDir:   opts.home,
			out:       opts.out,
			errOut:    opts.errOut,
			transport: serverTransport,
		})
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "cli-test", Version: "1"}, nil)
	session, err := client.Connect(opts.ctx, clientTransport, nil)
	require.NoError(t, err)

	res, err := session.ListTools(opts.ctx, nil)
	require.NoError(t, err)
	assert.NotEmpty(t, res.Tools)

	_ = session.Close()
	opts.cancel()
	<-done
	if runErr := <-errCh; runErr != nil {
		assert.ErrorIs(t, runErr, context.Canceled)
	}
}
