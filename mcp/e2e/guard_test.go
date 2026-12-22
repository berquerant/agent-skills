//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/cache"
	"github.com/berquerant/agent-skills/mcp/internal/snippet"
	"github.com/berquerant/agent-skills/mcp/internal/snippetmgr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runGuardrailsE2E verifies that embedded security rules (internal/guard/rules.json)
// and snippet complexity gates actively reject unsafe inputs inside the container:
//   - cache_set rejects sensitive system paths and synthetic secret payloads.
//   - snippet_create refuses to save Level 4 opaque snippets unless allow_complex is set.
func runGuardrailsE2E(t *testing.T, h *mcpHarness) {
	t.Helper()

	// Step 1: Verify embedded guard rules block sensitive paths and synthetic secret tokens.
	cacheTests := []struct {
		name      string
		dir       string
		args      []string
		stdout    string
		wantInMsg string
	}{
		{
			name:      "reject sensitive system path",
			dir:       "/etc",
			args:      []string{"/etc/passwd"},
			stdout:    "ok",
			wantInMsg: "System auth file:",
		},
		{
			name:      "reject synthetic bearer token in stdout",
			dir:       "/workspace/sample",
			args:      []string{"status"},
			stdout:    "Authorization: Bearer synthetic_token_0123456789abcdef",
			wantInMsg: "HTTP Bearer Token:",
		},
	}

	for _, tt := range cacheTests {
		t.Run(tt.name, func(t *testing.T) {
			out := callToolJSON[cache.SetOutput](t, h, "cache_set", map[string]any{
				"type":    "command",
				"name":    "cat",
				"dir":     tt.dir,
				"args":    tt.args,
				"ttl":     60,
				"stdout":  tt.stdout,
				"stderr":  "",
				"success": true,
			})
			assert.False(t, out.Success)
			require.NotNil(t, out.Message)
			assert.Contains(t, *out.Message, tt.wantInMsg)
		})
	}

	// Step 2: Verify snippet_create blocks Level 4 opaque snippets when allow_complex is false.
	t.Run("reject opaque level-4 snippet without allow_complex", func(t *testing.T) {
		opaqueCode := "#!/usr/bin/env bash\n" +
			"# Purpose: Trigger Level 4 opaque audit rejection in E2E tests.\n" +
			"# Usage: e2e_blocked_eval.sh\n" +
			"set -euo pipefail\n" +
			"eval \"$UNSAFE_CMD\"\n"
		out := callToolJSON[snippetmgr.CreateOutput](t, h, "snippet_create", map[string]any{
			"name":     "e2e_blocked_eval",
			"code":     opaqueCode,
			"language": "bash",
			"scope":    "one-off",
			"project":  "e2e-proj",
			"branch":   "main",
		})
		assert.False(t, out.Saved)
		assert.NotEmpty(t, out.ActionRequired)
		assert.Equal(t, snippet.LevelOpaque, out.Audit.Level)
	})
}
