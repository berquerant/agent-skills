//go:build e2e

package e2e_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCLIContainers verifies non-MCP container CLI entrypoints under the exact
// hardened docker run flags documented in the repository README:
//  1. agent-skills-mcp version reports the expected build version and metadata.
//  2. agent-skills-lint version reports the expected build version and metadata.
//  3. agent-skills-lint --strict passes against a read-only mounted repository.
func TestCLIContainers(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	require.NoError(t, err)
	repoRoot, err = filepath.EvalSymlinks(repoRoot)
	require.NoError(t, err)

	wantVer := expectedVersion()

	tests := []struct {
		name           string
		extraDockerArg []string
		image          string
		cmdArgs        []string
		wantPrefix     string
		wantContain    []string
	}{
		{
			name:        "agent-skills-mcp version",
			image:       mcpImage(),
			cmdArgs:     []string{"version"},
			wantPrefix:  "agent-skills-mcp " + wantVer + " (",
			wantContain: []string{"commit: ", "built: ", "go: go"},
		},
		{
			name:        "agent-skills-lint version",
			image:       lintImage(),
			cmdArgs:     []string{"version"},
			wantPrefix:  "agent-skills-lint " + wantVer + " (",
			wantContain: []string{"commit: ", "built: ", "go: go"},
		},
		{
			name:           "agent-skills-lint strict check on skill-review",
			extraDockerArg: []string{"-v", repoRoot + ":/workspace:ro"},
			image:          lintImage(),
			cmdArgs:        []string{"--strict", "skills/skill-review"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), connectTimeout)
			defer cancel()

			args := []string{"run"}
			args = append(args, dockerHardeningFlags()...)
			args = append(args, tt.extraDockerArg...)
			args = append(args, tt.image)
			args = append(args, tt.cmdArgs...)

			// #nosec G204 -- E2E test runs local distroless CLI containers with hardened README flags.
			cmd := exec.CommandContext(ctx, "docker", args...)
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "docker %v failed; output:\n%s", args, string(out))

			if tt.wantPrefix != "" {
				got := strings.TrimSpace(string(out))
				assert.NotContains(t, got, "\n")
				assert.True(t, strings.HasPrefix(got, tt.wantPrefix), "expected prefix %q in %q", tt.wantPrefix, got)
				assert.True(t, strings.HasSuffix(got, ")"), "expected closing paren in %q", got)
				for _, sub := range tt.wantContain {
					assert.Contains(t, got, sub)
				}
			}
		})
	}
}
