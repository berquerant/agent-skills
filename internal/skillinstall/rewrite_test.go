package skillinstall_test

import (
	"testing"

	"github.com/berquerant/agent-skills/internal/skillinstall"
	"github.com/stretchr/testify/assert"
)

func TestRewriteLintCommand(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "command invocation",
			in:   "agent-skills-lint --strict skills/<target-skill>",
			want: "agent-skills lint --strict skills/<target-skill>",
		},
		{
			name: "backticked reference",
			in:   "Executed via the standalone `agent-skills-lint` CLI.",
			want: "Executed via the standalone `agent-skills lint` CLI.",
		},
		{
			name: "unrelated text untouched",
			in:   "Use agent-skills-mcp for cache_get and checkpoint_init.",
			want: "Use agent-skills-mcp for cache_get and checkpoint_init.",
		},
		{
			name: "multiple occurrences in one line",
			in:   "Run `agent-skills-lint` if `agent-skills-lint` is installed.",
			want: "Run `agent-skills lint` if `agent-skills lint` is installed.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, skillinstall.RewriteLintCommand(tt.in))
		})
	}
}
