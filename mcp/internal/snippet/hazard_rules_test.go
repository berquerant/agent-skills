package snippet

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmbeddedHazardRulesLoaded(t *testing.T) {
	require.NoError(t, loadEmbeddedHazardRules())
	assert.True(t, hazardRules.shell.shellNames.Has("bash"))
	assert.True(t, hazardRules.shell.denseTextEngines.Has("awk"))
	assert.Contains(t, hazardRules.shell.inlineScriptComplexTokens, `\"`)
	assert.Contains(t, hazardRules.shell.inlineScriptComplexTokens, `\'`)
	assert.NotEmpty(t, hazardRules.goLang.unsafeImports["unsafe"])
	assert.True(t, hazardRules.goLang.lowLevelExecCalls.Has("syscall.Exec"))
	assert.True(t, hazardRules.python.evalBuiltins.Has("eval"))
	assert.True(t, hazardRules.python.subprocessExecFuncs.Has("Popen"))
	assert.True(t, hazardRules.python.asyncCalls["asyncio"].Has("create_task"))
}

func TestCompileHazardRulesValidation(t *testing.T) {
	valid := func() hazardRulesConfig {
		return hazardRulesConfig{
			Shell: shellHazardRulesConfig{
				ShellNames:                  []string{"sh"},
				DenseTextEngines:            []string{"awk"},
				InlineScriptComplexTokens:   []string{";"},
				InlineScriptControlKeywords: []string{" if "},
			},
			Go: goHazardRulesConfig{
				UnsafeImports:     map[string]string{"unsafe": "unsafe memory"},
				LowLevelExecCalls: []qualifiedCallConfig{{Qualifier: "syscall", Name: "Exec"}},
			},
			Python: pythonHazardRulesConfig{
				EvalBuiltins:        []string{"eval"},
				SubprocessExecFuncs: []string{"run"},
				OSExecExact:         []string{"system"},
				OSExecPrefixes:      []string{"exec"},
				AsyncCalls:          map[string][]string{"asyncio": {"run"}},
			},
		}
	}

	tests := []struct {
		name    string
		mutate  func(*hazardRulesConfig)
		wantErr string
	}{
		{
			name:    "empty shell_names",
			mutate:  func(c *hazardRulesConfig) { c.Shell.ShellNames = nil },
			wantErr: "shell.shell_names",
		},
		{
			name:    "empty dense_text_engines",
			mutate:  func(c *hazardRulesConfig) { c.Shell.DenseTextEngines = nil },
			wantErr: "shell.dense_text_engines",
		},
		{
			name:    "empty go unsafe_imports",
			mutate:  func(c *hazardRulesConfig) { c.Go.UnsafeImports = nil },
			wantErr: "go.unsafe_imports",
		},
		{
			name:    "invalid go low_level_exec_calls entry",
			mutate:  func(c *hazardRulesConfig) { c.Go.LowLevelExecCalls = []qualifiedCallConfig{{Qualifier: "os"}} },
			wantErr: "go.low_level_exec_calls",
		},
		{
			name:    "empty python eval_builtins",
			mutate:  func(c *hazardRulesConfig) { c.Python.EvalBuiltins = nil },
			wantErr: "python.eval_builtins",
		},
		{
			name:    "empty python async_calls module funcs",
			mutate:  func(c *hazardRulesConfig) { c.Python.AsyncCalls = map[string][]string{"asyncio": {}} },
			wantErr: "python.async_calls",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid()
			tt.mutate(&cfg)
			_, err := compileHazardRules(cfg)
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
