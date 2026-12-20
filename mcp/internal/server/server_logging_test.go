package server_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/feature"
	"github.com/berquerant/agent-skills/mcp/internal/server"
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
	t.Run("sensitive log file path denied", func(t *testing.T) {
		cfg := &feature.Config{
			LogFile: filepath.Join(t.TempDir(), ".ssh", "server.log"),
			Enabled: map[string]bool{"worktree": true},
		}
		_, err := server.New(cfg, server.Options{ErrOut: &bytes.Buffer{}})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "log file path denied")
	})

	t.Run("unwritable log file fails", func(t *testing.T) {
		tmp := t.TempDir()
		cfg := &feature.Config{
			LogFile: filepath.Join(tmp, "no-such-dir", "server.log"),
			Enabled: map[string]bool{"worktree": true},
		}
		_, err := server.New(cfg, server.Options{ErrOut: &bytes.Buffer{}})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "open log file")
	})

	t.Run("register failure closes opened log file", func(t *testing.T) {
		tmp := t.TempDir()
		logPath := filepath.Join(tmp, "fail.log")
		reg := feature.NewRegistry()
		require.NoError(t, reg.Add(failingRegisterFeature{}))
		cfg := &feature.Config{
			LogFile:  logPath,
			LogLevel: "warn",
			Enabled:  map[string]bool{"fail-reg": true},
		}
		_, err := server.New(cfg, server.Options{Registry: reg, ErrOut: &bytes.Buffer{}})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "register failed")
	})

	t.Run("validate dirs failure returns error", func(t *testing.T) {
		tmp := t.TempDir()
		blockingFile := filepath.Join(tmp, "not-a-dir")
		require.NoError(t, os.WriteFile(blockingFile, []byte("x"), 0o600))
		cfg := &feature.Config{
			Cache:    true,
			CacheDir: blockingFile,
		}
		_, err := server.New(cfg, server.Options{ErrOut: &bytes.Buffer{}})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "validate directories")
	})
}
