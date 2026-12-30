package mcpcli_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/berquerant/agent-skills/internal/mcpcli"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunSubcommands(t *testing.T) {
	tests := []struct {
		name           string
		cliName        string
		args           []string
		wantErr        string
		wantOutContain []string
		wantErrEmpty   bool
	}{
		{
			name: "version outputs server name and metadata",
			args: []string{"version"},
			wantOutContain: []string{
				"agent-skills-mcp ",
				"commit: ",
				"built: ",
				"go: ",
			},
			wantErrEmpty: true,
		},
		{
			name:    "custom cliName version outputs custom prefix",
			cliName: "agent-skills mcp",
			args:    []string{"version"},
			wantOutContain: []string{
				"agent-skills mcp ",
				"commit: ",
			},
			wantErrEmpty: true,
		},
		{
			name: "help outputs repository URL and usage",
			args: []string{"help"},
			wantOutContain: []string{
				"Repository: https://github.com/berquerant/agent-skills",
				"agent-skills-mcp [serve] [flags]",
				"## Usage",
				"--task-dag",
			},
			wantErrEmpty: true,
		},
		{
			name:    "custom cliName help renders custom invocation",
			cliName: "agent-skills mcp",
			args:    []string{"help"},
			wantOutContain: []string{
				"agent-skills mcp [serve] [flags]",
				"agent-skills mcp serve --transport=http",
			},
			wantErrEmpty: true,
		},
		{
			name: "--help flag outputs usage",
			args: []string{"--help"},
			wantOutContain: []string{
				"## Usage",
				"--cache-max-ttl",
			},
			wantErrEmpty: true,
		},
		{
			name:    "unknown subcommand returns error",
			args:    []string{"invalid"},
			wantErr: "unknown subcommand",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			err := mcpcli.Run(t.Context(), mcpcli.RunOptions{
				CLIName: tt.cliName,
				Args:    tt.args,
				HomeDir: t.TempDir(),
				Out:     &out,
				ErrOut:  &errOut,
			})
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			for _, sub := range tt.wantOutContain {
				assert.Contains(t, out.String(), sub)
			}
			if tt.wantErrEmpty {
				assert.Empty(t, errOut.String())
			}
		})
	}
}

func TestRunServeInMemory(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	var out, errOut bytes.Buffer
	errCh := make(chan error, 1)
	go func() {
		errCh <- mcpcli.Run(ctx, mcpcli.RunOptions{
			Args:      []string{"serve", "--pace-guard=false"},
			HomeDir:   t.TempDir(),
			Out:       &out,
			ErrOut:    &errOut,
			Transport: serverTransport,
		})
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "mcpcli-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)

	tools, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	assert.NotEmpty(t, tools.Tools)

	_ = session.Close()
	cancel()
	if err := <-errCh; err != nil {
		assert.ErrorIs(t, err, context.Canceled)
	}
	assert.Empty(t, out.String())
	assert.Contains(t, errOut.String(), "agent-skills-mcp")
}
