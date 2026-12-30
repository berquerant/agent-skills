package feature_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/testutil"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type safeToolIn struct {
	Mode   string `json:"mode"`
	APIKey string `json:"api_key,omitempty"`
}

type safeToolOut struct {
	Payload string `json:"payload"`
}

func TestAddSafeToolAndLogging(t *testing.T) {
	ctx := t.Context()
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	srv := mcp.NewServer(&mcp.Implementation{Name: "test-srv", Version: "0.0.1"}, nil)
	env := feature.Env{
		Logger:        logger,
		MaxOutputSize: 128,
	}

	feature.AddSafeTool(srv, env, &mcp.Tool{
		Name:        "demo_tool",
		Description: "test tool",
		Annotations: feature.ReadOnlyAnnotations(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in safeToolIn) (safeToolOut, error) {
		switch in.Mode {
		case "ok":
			return safeToolOut{Payload: "hello"}, nil
		case "err":
			return safeToolOut{}, errors.New("boom with ghp_1234567890abcdefghijklmnopqrstuvwxyz12")
		case "panic":
			panic("panic with ghp_1234567890abcdefghijklmnopqrstuvwxyz12")
		case "huge":
			return safeToolOut{Payload: strings.Repeat("X", 256)}, nil
		case "huge_in":
			return safeToolOut{Payload: "ok"}, nil
		default:
			return safeToolOut{Payload: "default"}, nil
		}
	})

	feature.AddSafeToolWithMax(srv, feature.SafeToolOptions{
		Env:      feature.Env{Logger: logger},
		MaxBytes: 0, // exercises fallback to DefaultMaxOutputBytes
		Tool: &mcp.Tool{
			Name:        "default_max_tool",
			Description: "default max tool",
			Annotations: feature.ReadOnlyAnnotations(),
		},
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (safeToolOut, error) {
		return safeToolOut{Payload: "ok"}, nil
	})

	session := testutil.ConnectInMemory(t, srv)

	tests := []struct {
		name        string
		tool        string
		args        map[string]any
		wantIsError bool
		wantContain string
	}{
		{name: "happy path", tool: "demo_tool", args: map[string]any{"mode": "ok", "api_key": "secret-val"}, wantIsError: false, wantContain: `"hello"`},
		{name: "handler error", tool: "demo_tool", args: map[string]any{"mode": "err"}, wantIsError: true, wantContain: "boom"},
		{name: "panic recovery redacts secret", tool: "demo_tool", args: map[string]any{"mode": "panic"}, wantIsError: true, wantContain: "***REDACTED***"},
		{name: "oversized output truncated", tool: "demo_tool", args: map[string]any{"mode": "huge"}, wantIsError: true, wantContain: "output_too_large"},
		{name: "oversized input redacts sensitive key", tool: "demo_tool", args: map[string]any{"mode": "huge_in", "api_key": "oversized-secret-" + strings.Repeat("Z", 5000)}, wantIsError: false, wantContain: `"ok"`},
		{name: "default max fallback succeeds", tool: "default_max_tool", args: map[string]any{}, wantIsError: false, wantContain: `"ok"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tt.tool, Arguments: tt.args})
			require.NoError(t, err)
			assert.Equal(t, tt.wantIsError, res.IsError)
			assert.Contains(t, testutil.FirstTextContent(t, res), tt.wantContain)
		})
	}

	logs := logBuf.String()
	assert.Contains(t, logs, "tool call payload")
	assert.Contains(t, logs, "***REDACTED***")
	assert.NotContains(t, logs, "ghp_1234567890abcdefghijklmnopqrstuvwxyz12")
	assert.NotContains(t, logs, "secret-val")
	assert.NotContains(t, logs, "oversized-secret-")
}

func TestEnvEffectiveClock(t *testing.T) {
	fixed := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	envNil := feature.Env{}
	assert.False(t, envNil.EffectiveClock().Now().IsZero())

	envCustom := feature.Env{Clock: testutil.NewManualClock(fixed)}
	assert.Equal(t, fixed, envCustom.EffectiveClock().Now())
}
