package server_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingRegisterFeature struct{}

func (failingRegisterFeature) Name() string    { return "fail-reg" }
func (failingRegisterFeature) Tools() []string { return []string{"fail_tool"} }
func (failingRegisterFeature) Register(*mcp.Server, feature.Env) error {
	return errors.New("register failed")
}
func (failingRegisterFeature) Close() error { return nil }

func TestServerLogLevelsAndLogFile(t *testing.T) {
	tests := []struct {
		name      string
		logLevel  string
		wantError bool
	}{
		{name: "debug level", logLevel: "debug"},
		{name: "info level", logLevel: "info"},
		{name: "warn level", logLevel: "warn"},
		{name: "warning alias", logLevel: "warning"},
		{name: "empty defaults to warn", logLevel: ""},
		{name: "error level", logLevel: "error"},
		{name: "invalid level rejected", logLevel: "trace", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmp := t.TempDir()
			logPath := filepath.Join(tmp, "server.log")
			cfg := &feature.Config{
				StateDir:       filepath.Join(tmp, "state"),
				CacheDir:       filepath.Join(tmp, "cache"),
				CheckpointRoot: filepath.Join(tmp, "checkpoints"),
				SnippetRoot:    filepath.Join(tmp, "snippets"),
				MaxOutputSize:  feature.DefaultMaxOutputBytes,
				LogLevel:       tt.logLevel,
				LogFile:        logPath,
				Enabled:        map[string]bool{"worktree": true},
			}
			var stderrBuf bytes.Buffer
			inst, err := server.New(cfg, server.Options{ErrOut: &stderrBuf})
			if tt.wantError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "invalid --log-level")
				return
			}
			require.NoError(t, err)
			require.NoError(t, inst.Close())

			content, readErr := os.ReadFile(logPath)
			require.NoError(t, readErr)
			assert.Contains(t, string(content), server.ServerName)
			assert.Empty(t, stderrBuf.String())
		})
	}
}

func TestServerNewErrorPaths(t *testing.T) {
	tmp := t.TempDir()
	blockingFile := filepath.Join(tmp, "not-a-dir")
	require.NoError(t, os.WriteFile(blockingFile, []byte("x"), 0o600))

	reg := feature.NewRegistry()
	require.NoError(t, reg.Add(failingRegisterFeature{}))

	tests := []struct {
		name    string
		cfg     *feature.Config
		opts    server.Options
		wantErr string
	}{
		{
			name: "sensitive log file path denied",
			cfg: &feature.Config{
				LogFile: filepath.Join(t.TempDir(), ".ssh", "server.log"),
				Enabled: map[string]bool{"worktree": true},
			},
			opts:    server.Options{ErrOut: &bytes.Buffer{}},
			wantErr: "log file path denied",
		},
		{
			name: "unwritable log file fails",
			cfg: &feature.Config{
				LogFile: filepath.Join(tmp, "no-such-dir", "server.log"),
				Enabled: map[string]bool{"worktree": true},
			},
			opts:    server.Options{ErrOut: &bytes.Buffer{}},
			wantErr: "open log file",
		},
		{
			name: "register failure closes opened log file",
			cfg: &feature.Config{
				LogFile:  filepath.Join(tmp, "fail.log"),
				LogLevel: "warn",
				Enabled:  map[string]bool{"fail-reg": true},
			},
			opts:    server.Options{Registry: reg, ErrOut: &bytes.Buffer{}},
			wantErr: "register failed",
		},
		{
			name: "validate dirs failure returns error",
			cfg: &feature.Config{
				Cache:    true,
				CacheDir: blockingFile,
			},
			opts:    server.Options{ErrOut: &bytes.Buffer{}},
			wantErr: "validate directories",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := server.New(tt.cfg, tt.opts)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}
