package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/agent-skills/internal/skillinstall"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnifiedCLISubcommands(t *testing.T) {
	tests := []cliTestCase{
		{
			name: "no args prints help with startup prompt and mcp config",
			args: nil,
			wantOutContain: []string{
				"Repository: https://github.com/berquerant/agent-skills",
				"agent-skills install [--dry-run] <dir>",
				"agent-skills install --list",
				`"args": ["mcp"]`,
				skillinstall.StartupPrompt(),
			},
		},
		{
			name: "help subcommand prints help",
			args: []string{"help"},
			wantOutContain: []string{
				"## Subcommands",
				skillinstall.StartupPrompt(),
			},
		},
		{
			name: "version outputs unified binary metadata",
			args: []string{"version"},
			wantOutContain: []string{
				"agent-skills ",
				"commit: ",
				"built: ",
				"go: ",
			},
		},
		{
			name: "prompt outputs canonical directive",
			args: []string{"prompt"},
			wantOutContain: []string{
				skillinstall.StartupPrompt(),
			},
		},
		{
			name: "install --list prints bundled skills without repo-local ones",
			args: []string{"install", "--list"},
			wantOutContain: []string{
				"agent-skills-setup",
				"skill-review",
			},
		},
		{
			name: "install --help prints install usage",
			args: []string{"install", "--help"},
			wantOutContain: []string{
				"Usage of agent-skills install:",
				"--dry-run",
				"--list",
			},
		},
		{
			name:    "install missing dir fails",
			args:    []string{"install"},
			wantErr: "expected exactly one target directory",
		},
		{
			name:    "unknown subcommand fails",
			args:    []string{"bogus"},
			wantErr: "unknown subcommand",
		},
	}

	runCLICases(t, tests)
}

func TestInstallAndMCPSubcommandFlags(t *testing.T) {
	tests := []cliTestCase{
		{
			name: "install help subcommand prints install usage without creating dir",
			args: []string{"install", "help"},
			wantOutContain: []string{
				"Usage of agent-skills install:",
				"--dry-run",
				"--list",
			},
		},
		{
			name:    "install --list rejects --dry-run",
			args:    []string{"install", "--list", "--dry-run"},
			wantErr: "--list cannot be combined",
		},
		{
			name:    "install --list rejects target dir",
			args:    []string{"install", "--list", "/tmp/example-dir"},
			wantErr: "--list cannot be combined",
		},
		{
			name: "mcp help uses unified cli display name",
			args: []string{"mcp", "help"},
			wantOutContain: []string{
				"agent-skills mcp [serve] [flags]",
			},
		},
		{
			name: "mcp serve --help uses unified cli display name",
			args: []string{"mcp", "serve", "--help"},
			wantOutContain: []string{
				"agent-skills mcp [serve] [flags]",
			},
		},
		{
			name: "lint help uses unified cli display name",
			args: []string{"lint", "help"},
			wantOutContain: []string{
				"Usage of agent-skills lint:",
			},
		},
		{
			name: "mcp version uses unified cli display name",
			args: []string{"mcp", "version"},
			wantOutContain: []string{
				"agent-skills mcp ",
			},
		},
	}

	runCLICases(t, tests)
}

type cliTestCase struct {
	name           string
	args           []string
	wantErr        string
	wantOutContain []string
}

func runCLICases(t *testing.T, tests []cliTestCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			err := run(t.Context(), runOptions{
				args:    tt.args,
				homeDir: t.TempDir(),
				out:     &out,
				errOut:  &errOut,
			})
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			for _, sub := range tt.wantOutContain {
				assert.Contains(t, out.String(), sub)
			}
			if len(tt.args) >= 2 && tt.args[0] == "install" && tt.args[1] == "--list" {
				assert.NotContains(t, out.String(), "repo-health-audit")
				assert.NotContains(t, out.String(), "skill-modernize")
			}
		})
	}
}

func TestInstallAndLintSubcommands(t *testing.T) {
	target := filepath.Join(t.TempDir(), "skills")

	var dryOut bytes.Buffer
	require.NoError(t, run(t.Context(), runOptions{
		args:   []string{"install", "--dry-run", target},
		out:    &dryOut,
		errOut: &bytes.Buffer{},
	}))
	assert.Contains(t, dryOut.String(), "dry-run:")
	assert.Contains(t, dryOut.String(), "create\tskill-review")
	_, statErr := os.Stat(target)
	assert.True(t, os.IsNotExist(statErr))

	require.NoError(t, os.MkdirAll(filepath.Join(target, ".tmp-agent-skills-leftover"), 0o750))
	var installOut bytes.Buffer
	require.NoError(t, run(t.Context(), runOptions{
		args:   []string{"install", target},
		out:    &installOut,
		errOut: &bytes.Buffer{},
	}))
	assert.Contains(t, installOut.String(), "warning: leftover temporary or backup entry \".tmp-agent-skills-leftover\"")
	assert.Contains(t, installOut.String(), "installed:")

	var lintOut bytes.Buffer
	require.NoError(t, run(t.Context(), runOptions{
		args:   []string{"lint", "--strict", "--protocol-rules=../../.agent/protocol-rules.json", target},
		out:    &lintOut,
		errOut: &bytes.Buffer{},
	}))
	assert.Contains(t, lintOut.String(), "PASS")
}

func TestMCPSubcommandInMemory(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	var out, errOut bytes.Buffer
	errCh := make(chan error, 1)
	go func() {
		errCh <- run(ctx, runOptions{
			args:      []string{"mcp", "--pace-guard=false"},
			homeDir:   t.TempDir(),
			out:       &out,
			errOut:    &errOut,
			transport: serverTransport,
		})
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "unified-cli-test", Version: "1"}, nil)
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
	assert.Empty(t, out.String(), "stdout must stay reserved for MCP JSON-RPC frames")
	assert.Contains(t, errOut.String(), "agent-skills-mcp")
}
