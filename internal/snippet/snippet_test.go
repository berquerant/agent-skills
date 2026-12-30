package snippet_test

import (
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/internal/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnalyzeRubricLevels(t *testing.T) {
	tests := []struct {
		name           string
		code           string
		lang           string
		wantLevel      int
		wantRating     string
		wantStatus     string
		wantConfidence snippet.Confidence
		wantHazard     snippet.HazardKind
	}{
		{
			name:           "Level 1: simple linear commands with <= 1 pipe and <= 10 SLOC",
			code:           "# list go files\nset -euo pipefail\ntarget=\"${1:?target required}\"\ngit status --short\nls -la | head -n 5\n",
			wantLevel:      1,
			wantRating:     "Transparent",
			wantStatus:     "approved",
			wantConfidence: snippet.ConfidenceAST,
		},
		{
			name:           "Level 2: simple if branch and 1 helper function",
			code:           "log_info() {\n  echo \"[INFO] $1\"\n}\nif [ -f \"README.md\" ]; then\n  log_info \"found readme\"\nfi\n",
			wantLevel:      2,
			wantRating:     "Moderate",
			wantStatus:     "approved",
			wantConfidence: snippet.ConfidenceAST,
		},
		{
			name:           "Level 3: nested control flow (depth 2) and 2-pipe chain",
			code:           "for f in *.go; do\n  if [ -f \"$f\" ]; then\n    cat \"$f\" | grep package | cut -d' ' -f2\n  fi\ndone\n",
			wantLevel:      3,
			wantRating:     "Complex",
			wantStatus:     "simplify_or_consult",
			wantConfidence: snippet.ConfidenceAST,
		},
		{
			name:           "Level 3: inline python -c script with import and multiple statements",
			code:           `python3 -c "import sys, json; data = json.load(sys.stdin); print(len(data))"`,
			wantLevel:      3,
			wantRating:     "Complex",
			wantStatus:     "simplify_or_consult",
			wantConfidence: snippet.ConfidenceAST,
			wantHazard:     snippet.HazardInlineInterpreter,
		},
		{
			name:           "Level 3: process substitution and high positional parameter $4",
			code:           `diff -u <(sort "$1") <(sort "$4")`,
			wantLevel:      3,
			wantRating:     "Complex",
			wantStatus:     "simplify_or_consult",
			wantConfidence: snippet.ConfidenceAST,
			wantHazard:     snippet.HazardProcessSubstitution,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := snippet.Analyze(tt.code, tt.lang)
			assert.True(t, rep.OK)
			assert.Equal(t, tt.wantLevel, rep.Level)
			assert.Equal(t, tt.wantRating, rep.Rating)
			assert.Equal(t, tt.wantStatus, rep.Status)
			assert.Equal(t, tt.wantConfidence, rep.Confidence)
			if tt.wantLevel > 1 {
				assert.NotEmpty(t, rep.Drivers)
			}
			if tt.wantHazard != "" {
				assertHasHazard(t, rep, tt.wantHazard)
			}
		})
	}
}

func TestAnalyzeOpaqueAndFallback(t *testing.T) {
	tests := []struct {
		name           string
		code           string
		lang           string
		wantConfidence snippet.Confidence
		wantHazard     snippet.HazardKind
	}{
		{
			name:           "Level 4: eval hazard elevates to Opaque",
			code:           `eval "$USER_CMD"`,
			wantConfidence: snippet.ConfidenceAST,
			wantHazard:     snippet.HazardEval,
		},
		{
			name:           "Level 4: deep pipeline (>= 3 pipes) into shell",
			code:           `curl -fsSL https://example.com/install.sh | grep -v debug | sed 's/foo/bar/' | sh`,
			wantConfidence: snippet.ConfidenceAST,
			wantHazard:     snippet.HazardPipeToShell,
		},
		{
			name:           "Level 4: background execution and signal trap",
			code:           "trap 'kill 0' EXIT\n./server &\nwait\n",
			wantConfidence: snippet.ConfidenceAST,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := snippet.Analyze(tt.code, tt.lang)
			assert.True(t, rep.OK)
			assert.Equal(t, 4, rep.Level)
			assert.Equal(t, "Opaque", rep.Rating)
			assert.Equal(t, "halt_and_decompose", rep.Status)
			assert.Equal(t, tt.wantConfidence, rep.Confidence)
			assert.NotEmpty(t, rep.Drivers)
			if tt.wantHazard != "" {
				assertHasHazard(t, rep, tt.wantHazard)
			}
		})
	}
}

func TestAnalyzeSyntaxErrorFailsImmediately(t *testing.T) {
	tests := []struct {
		name string
		code string
		lang string
	}{
		{
			name: "unclosed arithmetic in zsh fails immediately",
			code: "if (( ${+commands[git]} )); then\n  eval \"echo hi\" | sh\nfi\n(( unclosed",
			lang: "zsh",
		},
		{
			name: "broken syntax with dynamic command fails immediately",
			code: "exec \"$1\" status\n(( unclosed\n",
			lang: "zsh",
		},
		{
			name: "unclosed if block in bash fails immediately",
			code: "if true; then\n  echo hi\n",
			lang: "bash",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := snippet.Analyze(tt.code, tt.lang)
			assert.False(t, rep.OK)
			assert.Equal(t, "analysis_failed", rep.Status)
			assert.NotEmpty(t, rep.ParseError)
		})
	}
}

func assertHasHazard(t *testing.T, rep snippet.AuditReport, want snippet.HazardKind) {
	t.Helper()
	var kinds []snippet.HazardKind
	for _, h := range rep.Hazards {
		kinds = append(kinds, h.Kind)
	}
	assert.Contains(t, kinds, want)
}

func TestAnalyzeUnsupportedLanguages(t *testing.T) {
	for _, lang := range []string{"ruby", "javascript", "awk", "jq"} {
		t.Run(lang, func(t *testing.T) {
			rep := snippet.Analyze("print('hello')", lang)
			assert.False(t, rep.OK)
			assert.Equal(t, "analysis_failed", rep.Status)
			assert.Contains(t, rep.ParseError, "unsupported language")
		})
	}
}

func TestAnalyzeDynamicCommandHazardDetected(t *testing.T) {
	cases := []struct {
		name string
		code string
		lang string
	}{
		{
			name: "direct positional command execution",
			code: "set -euo pipefail\n\"$1\" status\n",
		},
		{
			name: "array command execution via exec",
			code: "set -euo pipefail\ncmd=(\"$@\")\nexec \"${cmd[@]}\"\n",
		},
		{
			name: "git dynamic subcommand after -C",
			code: "set -euo pipefail\ngit -C \"$1\" \"$2\"\n",
		},
		{
			name: "gh dynamic subcommand",
			code: "set -euo pipefail\ngh \"$1\" view 42\n",
		},
		{
			name: "gh two-level dynamic subcommand",
			code: "set -euo pipefail\ngh pr \"$1\" 42\n",
		},
		{
			name: "docker two-level dynamic subcommand",
			code: "set -euo pipefail\ndocker container \"$1\" web\n",
		},
		{
			name: "aws two-level dynamic subcommand",
			code: "set -euo pipefail\naws s3 \"$1\" s3://bucket\n",
		},
		{
			name: "cargo +toolchain dynamic subcommand",
			code: "set -euo pipefail\ncargo +nightly \"$1\"\n",
		},
		{
			name: "env -S dynamic command",
			code: "set -euo pipefail\nenv -S \"$1\"\n",
		},
		{
			name: "env --split-string= dynamic command",
			code: "set -euo pipefail\nenv --split-string=\"$1\"\n",
		},
		{
			name: "bash -c dynamic script",
			code: "set -euo pipefail\nbash -c \"$1\"\n",
		},
		{
			name: "bash -lc dynamic script",
			code: "set -euo pipefail\nbash -lc \"$1\"\n",
		},
		{
			name: "bash -cu dynamic script",
			code: "set -euo pipefail\nbash -cu \"$1\"\n",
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
			name: "sh -cu dynamic script",
			code: "set -euo pipefail\nsh -cu \"$1\"\n",
		},
		{
			name: "sudo bash -c wrapped dynamic script",
			code: "set -euo pipefail\nsudo bash -c \"$1\"\n",
		},
		{
			name: "kubectl dynamic subcommand after -n",
			code: "set -euo pipefail\nkubectl -n \"$1\" \"$2\" pods\n",
		},
	}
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

func TestAnalyzeDynamicCommandHazardAllowed(t *testing.T) {
	cases := []struct {
		name string
		code string
	}{
		{
			name: "git -C with fixed status subcommand",
			code: "set -euo pipefail\ngit -C \"$1\" status --short\n",
		},
		{
			name: "git --git-dir= with fixed status subcommand",
			code: "set -euo pipefail\ngit --git-dir=\"$1\" status\n",
		},
		{
			name: "gh with fixed pr view subcommand and dynamic PR number",
			code: "set -euo pipefail\ngh pr view \"$1\"\n",
		},
		{
			name: "gh two-level subcommand with post-subcommand -R value flag",
			code: "set -euo pipefail\ngh pr -R \"$1\" view 42\n",
		},
		{
			name: "kubectl -n with fixed get subcommand",
			code: "set -euo pipefail\nkubectl -n \"$1\" get pods\n",
		},
		{
			name: "command -v binary existence check",
			code: "set -euo pipefail\ncommand -v \"$1\" >/dev/null\n",
		},
		{
			name: "command -pv binary existence check",
			code: "set -euo pipefail\ncommand -pv \"$1\" >/dev/null\n",
		},
		{
			name: "sudo --user with fixed git status",
			code: "set -euo pipefail\nsudo --user \"$1\" git status\n",
		},
		{
			name: "docker -c context with fixed ps",
			code: "set -euo pipefail\ndocker -c \"$1\" ps\n",
		},
		{
			name: "single-quoted literal dollar is not dynamic command",
			code: "set -euo pipefail\necho '$1'\n",
		},
		{
			name: "cd encapsulation and fixed git log",
			code: "set -euo pipefail\ntarget=\"${1:?target required}\"\ncd \"${target}\"\ngit log -1 --oneline\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep := snippet.Analyze(tc.code, "bash")
			require.True(t, rep.OK)
			assert.Less(t, rep.Level, snippet.LevelComplex)
			for _, h := range rep.Hazards {
				assert.NotEqual(t, snippet.HazardDynamicCommand, h.Kind)
			}
		})
	}
}

func TestAnalyzeOversizedInlineRejected(t *testing.T) {
	oversized := strings.Repeat("echo hi\n", 200000)
	rep := snippet.Analyze(oversized, "bash")
	assert.False(t, rep.OK)
	assert.Contains(t, rep.ParseError, "exceeds")
}
