package snippet_test

import (
	"testing"

	"github.com/berquerant/agent-skills/internal/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type dynamicCommandCase struct {
	name string
	code string
	lang string
}

func assertDynamicCommandOpaque(t *testing.T, cases []dynamicCommandCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep := snippet.Analyze(tc.code, tc.lang)
			require.True(t, rep.OK)
			assert.Equal(t, snippet.LevelOpaque, rep.Level)
			assert.Equal(t, "Opaque", rep.Rating)
			assert.Equal(t, "halt_and_decompose", rep.Status)
			assertHasHazard(t, rep, snippet.HazardDynamicCommand)
		})
	}
}

func TestAnalyzeInlineInterpreterDynamicHazard(t *testing.T) {
	cases := []dynamicCommandCase{
		{
			name: "bash -e -c dynamic script",
			code: "set -euo pipefail\nbash -e -c \"$1\"\n",
		},
		{
			name: "bash -xcu dynamic script",
			code: "set -euo pipefail\nbash -xcu \"$1\"\n",
		},
		{
			name: "bash -c -- dynamic script",
			code: "set -euo pipefail\nbash -c -- \"$1\"\n",
		},
		{
			name: "sh -eu -c dynamic script",
			code: "set -euo pipefail\nsh -eu -c \"$1\"\n",
		},
		{
			name: "node --eval dynamic script",
			code: "set -euo pipefail\nnode --eval \"$1\"\n",
		},
		{
			name: "node --eval= dynamic script",
			code: "set -euo pipefail\nnode --eval=\"$1\"\n",
		},
		{
			name: "node --print dynamic script",
			code: "set -euo pipefail\nnode --print \"$1\"\n",
		},
		{
			name: "node -p dynamic script",
			code: "set -euo pipefail\nnode -p \"$1\"\n",
		},
		{
			name: "node -pe dynamic script",
			code: "set -euo pipefail\nnode -pe \"$1\"\n",
		},
		{
			name: "python3 attached -c dynamic script",
			code: "set -euo pipefail\npython3 -c\"$1\"\n",
		},
		{
			name: "ruby attached -e dynamic script",
			code: "set -euo pipefail\nruby -e\"$1\"\n",
		},
	}
	assertDynamicCommandOpaque(t, cases)
}
