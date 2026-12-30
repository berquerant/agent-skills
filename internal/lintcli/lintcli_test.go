package lintcli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/agent-skills/internal/lintcli"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunWithNameUtility(t *testing.T) {
	tests := []struct {
		name           string
		cliName        string
		args           []string
		wantOutContain []string
	}{
		{
			name:    "default name version",
			cliName: "",
			args:    []string{"version"},
			wantOutContain: []string{
				"agent-skills-lint ",
				"commit: ",
				"built: ",
				"go: ",
			},
		},
		{
			name:    "custom name help",
			cliName: "agent-skills lint",
			args:    []string{"help"},
			wantOutContain: []string{
				"Usage of agent-skills lint:",
				"Repository: https://github.com/berquerant/agent-skills",
				"--strict",
				"--format",
			},
		},
		{
			name:    "custom name --help flag",
			cliName: "agent-skills lint",
			args:    []string{"--help"},
			wantOutContain: []string{
				"Usage of agent-skills lint:",
				"--protocol-rules",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, lintcli.RunWithName(tt.cliName, tt.args, &out))
			for _, sub := range tt.wantOutContain {
				assert.Contains(t, out.String(), sub)
			}
		})
	}
}

func TestRunValidationAndLinting(t *testing.T) {
	badDir := filepath.Join(t.TempDir(), "bad-skill")
	require.NoError(t, os.MkdirAll(badDir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(badDir, "SKILL.md"), []byte("invalid\n"), 0o600))

	tests := []struct {
		name     string
		cliName  string
		args     []string
		wantErr  string
		wantSubs []string
	}{
		{
			name:     "valid skill markdown",
			cliName:  lintcli.DefaultCLIName,
			args:     []string{"--strict", "--protocol-rules=../../.agent/protocol-rules.json", "../../skills/skill-review"},
			wantSubs: []string{"# Skill Lint Report", "PASS"},
		},
		{
			name:     "valid skill json",
			cliName:  lintcli.DefaultCLIName,
			args:     []string{"--format=json", "../../skills/skill-review"},
			wantSubs: []string{`"passed": true`, `"skill_name": "skill-review"`},
		},
		{
			name:    "invalid format rejected",
			cliName: lintcli.DefaultCLIName,
			args:    []string{"--format=yaml"},
			wantErr: "invalid format",
		},
		{
			name:     "failing skill uses custom cli name",
			cliName:  "agent-skills lint",
			args:     []string{"--strict", badDir},
			wantErr:  "agent-skills lint failed",
			wantSubs: []string{"FAIL"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := lintcli.RunWithName(tt.cliName, tt.args, &out)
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
