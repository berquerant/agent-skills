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
			name: "version outputs cli name and build metadata",
			args: []string{"version"},
			wantOutContain: []string{
				"agent-skills-lint ",
				"commit: ",
				"built: ",
				"go: ",
			},
		},
		{
			name: "help subcommand outputs usage and flags",
			args: []string{"help"},
			wantOutContain: []string{
				"Usage of agent-skills-lint:",
				"Repository: https://github.com/berquerant/agent-skills",
				"--strict",
				"--format",
				"--protocol-rules",
			},
		},
		{
			name: "--help flag outputs usage and flags",
			args: []string{"--help"},
			wantOutContain: []string{
				"Usage of agent-skills-lint:",
				"Repository: https://github.com/berquerant/agent-skills",
				"--strict",
				"--format",
				"--protocol-rules",
			},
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
	tempDir := t.TempDir()
	invalidSkillDir := filepath.Join(tempDir, "bad-skill")
	require.NoError(t, os.MkdirAll(invalidSkillDir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(invalidSkillDir, "SKILL.md"), []byte("invalid content\n"), 0o600))

	// Relative paths resolve against cmd/agent-skills-lint (go test sets cwd to the package directory).
	tests := []struct {
		name     string
		args     []string
		wantErr  string
		wantSubs []string
	}{
		{
			name:     "markdown output for repository skill with protocol rules",
			args:     []string{"--strict", "--protocol-rules=../../.agent/protocol-rules.json", "../../skills/skill-review"},
			wantSubs: []string{"# Skill Lint Report", "skill-review", "PASS"},
		},
		{
			name:     "json output format",
			args:     []string{"--format=json", "../../skills/skill-review"},
			wantSubs: []string{`"ok": true`, `"passed": true`, `"skill_name": "skill-review"`},
		},
		{
			name:    "invalid format option returns error",
			args:    []string{"--format=yaml"},
			wantErr: "invalid format",
		},
		{
			name:    "nonexistent target returns error",
			args:    []string{"/nonexistent/target/dir"},
			wantErr: "no such file",
		},
		{
			name:     "invalid skill fails and reports findings",
			args:     []string{"--strict", invalidSkillDir},
			wantErr:  "failed",
			wantSubs: []string{"FAIL", "## Findings"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := run(tt.args, &out)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			for _, sub := range tt.wantSubs {
				assert.Contains(t, out.String(), sub)
			}
		})
	}
}
