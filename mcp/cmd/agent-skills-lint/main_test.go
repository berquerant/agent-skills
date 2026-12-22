package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCLIUtilitySubcommands(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		wantOutContain []string
	}{
		{
			name:           "version outputs cli name and version",
			args:           []string{"version"},
			wantOutContain: []string{"agent-skills-lint "},
		},
		{
			name:           "help subcommand outputs usage and flags",
			args:           []string{"help"},
			wantOutContain: []string{"Usage of agent-skills-lint:", "--strict", "--format", "--protocol-rules"},
		},
		{
			name:           "--help flag outputs usage and flags",
			args:           []string{"--help"},
			wantOutContain: []string{"Usage of agent-skills-lint:", "--strict", "--format", "--protocol-rules"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, run(tt.args, &out))
			for _, sub := range tt.wantOutContain {
				assert.Contains(t, out.String(), sub)
			}
		})
	}
}

func TestLintExecution(t *testing.T) {
	t.Run("markdown output for repository skill with protocol rules", func(t *testing.T) {
		var out bytes.Buffer
		err := run([]string{"--strict", "--protocol-rules=../../../.agent/protocol-rules.json", "../../../skills/skill-review"}, &out)
		require.NoError(t, err)
		assert.Contains(t, out.String(), "# Skill Lint Report")
		assert.Contains(t, out.String(), "skill-review")
		assert.Contains(t, out.String(), "PASS")
	})

	t.Run("json output format", func(t *testing.T) {
		var out bytes.Buffer
		err := run([]string{"--format=json", "../../../skills/skill-review"}, &out)
		require.NoError(t, err)
		assert.Contains(t, out.String(), `"ok": true`)
		assert.Contains(t, out.String(), `"passed": true`)
		assert.Contains(t, out.String(), `"skill_name": "skill-review"`)
	})

	t.Run("invalid format option returns error", func(t *testing.T) {
		var out bytes.Buffer
		err := run([]string{"--format=yaml"}, &out)
		require.ErrorContains(t, err, "invalid format")
	})

	t.Run("nonexistent target returns error", func(t *testing.T) {
		var out bytes.Buffer
		err := run([]string{"/nonexistent/target/dir"}, &out)
		require.Error(t, err)
	})

	t.Run("invalid skill fails and reports findings", func(t *testing.T) {
		tempDir := t.TempDir()
		invalidSkillDir := filepath.Join(tempDir, "bad-skill")
		require.NoError(t, os.MkdirAll(invalidSkillDir, 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(invalidSkillDir, "SKILL.md"), []byte("invalid content\n"), 0o600))

		var out bytes.Buffer
		err := run([]string{"--strict", invalidSkillDir}, &out)
		require.Error(t, err)
		assert.Contains(t, out.String(), "FAIL")
		assert.Contains(t, out.String(), "## Findings")
	})
}
