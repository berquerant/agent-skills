package snippet

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmbeddedHazardRulesLoaded(t *testing.T) {
	rules, err := parseEmbeddedHazardRules()
	require.NoError(t, err)
	assert.True(t, rules.shell.shellNames.Has("bash"))
	assert.True(t, rules.shell.remoteFetchCommands.Has("curl"))
	assert.True(t, rules.shell.localFilterCommands.Has("grep"))
	assert.True(t, rules.shell.denseTextEngines.Has("awk"))
	assert.NotEmpty(t, rules.shell.denseTextEnginesReason)
	assert.Contains(t, rules.shell.inlineScriptComplexTokens, `\"`)
	assert.Contains(t, rules.shell.inlineScriptComplexTokens, `\'`)
	assert.NotEmpty(t, rules.goLang.unsafeImports["unsafe"].detail)
	assert.NotEmpty(t, rules.goLang.unsafeImports["unsafe"].reason)
	assert.NotEmpty(t, rules.goLang.lowLevelExecCalls["syscall.Exec"])
	assert.True(t, rules.python.evalBuiltins.Has("eval"))
	assert.NotEmpty(t, rules.python.evalBuiltinsReason)
	assert.True(t, rules.python.subprocessExecFuncs.Has("Popen"))
	assert.NotEmpty(t, rules.python.osExecExactReason)
	assert.NotEmpty(t, rules.python.osExecPrefixesReason)
	assert.True(t, rules.python.asyncCalls["asyncio"].Has("create_task"))
}

func validHazardRulesConfig() hazardRulesConfig {
	return hazardRulesConfig{
		Shell: shellHazardRulesConfig{
			ShellNames:          []string{"sh"},
			RemoteFetchCommands: []string{"curl"},
			LocalFilterCommands: []string{"grep"},
			DenseTextEngines: reasonedListConfig{
				Reason: "hard to audit",
				Items:  []string{"awk"},
			},
			InlineScriptComplexTokens:   []string{";"},
			InlineScriptControlKeywords: []string{" if "},
		},
		Go: goHazardRulesConfig{
			UnsafeImports: map[string]unsafeImportRuleConfig{
				"unsafe": {Detail: "unsafe memory", Reason: "bypasses type safety"},
			},
			LowLevelExecCalls: []qualifiedCallConfig{
				{Qualifier: "syscall", Name: "Exec", Reason: "bypasses os/exec"},
			},
		},
		Python: pythonHazardRulesConfig{
			EvalBuiltins: reasonedListConfig{
				Reason: "dynamic code execution",
				Items:  []string{"eval"},
			},
			SubprocessExecFuncs: []string{"run"},
			OSExecExact: reasonedListConfig{
				Reason: "invokes system shell",
				Items:  []string{"system"},
			},
			OSExecPrefixes: reasonedListConfig{
				Reason: "spawns raw OS processes",
				Items:  []string{"exec"},
			},
			AsyncCalls: map[string][]string{"asyncio": {"run"}},
		},
	}
}

type hazardRulesValidationCase struct {
	name    string
	mutate  func(*hazardRulesConfig)
	wantErr string
}

func hazardRulesValidationCases() []hazardRulesValidationCase {
	return []hazardRulesValidationCase{
		{
			name:    "empty shell_names",
			mutate:  func(c *hazardRulesConfig) { c.Shell.ShellNames = nil },
			wantErr: "shell.shell_names",
		},
		{
			name:    "empty remote_fetch_commands",
			mutate:  func(c *hazardRulesConfig) { c.Shell.RemoteFetchCommands = nil },
			wantErr: "shell.remote_fetch_commands",
		},
		{
			name:    "empty local_filter_commands",
			mutate:  func(c *hazardRulesConfig) { c.Shell.LocalFilterCommands = nil },
			wantErr: "shell.local_filter_commands",
		},
		{
			name:    "empty dense_text_engines items",
			mutate:  func(c *hazardRulesConfig) { c.Shell.DenseTextEngines.Items = nil },
			wantErr: "shell.dense_text_engines: items",
		},
		{
			name:    "empty dense_text_engines reason",
			mutate:  func(c *hazardRulesConfig) { c.Shell.DenseTextEngines.Reason = "" },
			wantErr: "shell.dense_text_engines: reason",
		},
		{
			name:    "empty entry in inline_script_complex_tokens",
			mutate:  func(c *hazardRulesConfig) { c.Shell.InlineScriptComplexTokens = []string{";", ""} },
			wantErr: "shell.inline_script_complex_tokens[1]",
		},
		{
			name:    "empty entry in inline_script_control_keywords",
			mutate:  func(c *hazardRulesConfig) { c.Shell.InlineScriptControlKeywords = []string{""} },
			wantErr: "shell.inline_script_control_keywords[0]",
		},
		{
			name:    "empty go unsafe_imports",
			mutate:  func(c *hazardRulesConfig) { c.Go.UnsafeImports = nil },
			wantErr: "go.unsafe_imports",
		},
		{
			name: "empty go unsafe_imports reason",
			mutate: func(c *hazardRulesConfig) {
				c.Go.UnsafeImports["unsafe"] = unsafeImportRuleConfig{Detail: "unsafe memory", Reason: ""}
			},
			wantErr: "go.unsafe_imports",
		},
		{
			name:    "invalid go low_level_exec_calls entry",
			mutate:  func(c *hazardRulesConfig) { c.Go.LowLevelExecCalls = []qualifiedCallConfig{{Qualifier: "os"}} },
			wantErr: "go.low_level_exec_calls",
		},
		{
			name: "empty go low_level_exec_calls reason",
			mutate: func(c *hazardRulesConfig) {
				c.Go.LowLevelExecCalls = []qualifiedCallConfig{{Qualifier: "syscall", Name: "Exec", Reason: ""}}
			},
			wantErr: "go.low_level_exec_calls[0]",
		},
		{
			name:    "empty python eval_builtins items",
			mutate:  func(c *hazardRulesConfig) { c.Python.EvalBuiltins.Items = nil },
			wantErr: "python.eval_builtins: items",
		},
		{
			name:    "empty python eval_builtins reason",
			mutate:  func(c *hazardRulesConfig) { c.Python.EvalBuiltins.Reason = "" },
			wantErr: "python.eval_builtins: reason",
		},
		{
			name:    "empty python os_exec_exact reason",
			mutate:  func(c *hazardRulesConfig) { c.Python.OSExecExact.Reason = "" },
			wantErr: "python.os_exec_exact: reason",
		},
		{
			name:    "empty python os_exec_prefixes reason",
			mutate:  func(c *hazardRulesConfig) { c.Python.OSExecPrefixes.Reason = "" },
			wantErr: "python.os_exec_prefixes: reason",
		},
		{
			name:    "empty python async_calls module funcs",
			mutate:  func(c *hazardRulesConfig) { c.Python.AsyncCalls = map[string][]string{"asyncio": {}} },
			wantErr: "python.async_calls",
		},
	}
}

func TestCompileHazardRulesValidation(t *testing.T) {
	for _, tt := range hazardRulesValidationCases() {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validHazardRulesConfig()
			tt.mutate(&cfg)
			_, err := compileHazardRules(cfg)
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestHazardReasonsPopulatedFromJSONRules(t *testing.T) {
	tests := []struct {
		name          string
		lang          string
		code          string
		wantKind      HazardKind
		wantReasonSub string
	}{
		{
			name:          "shell dense text engine",
			lang:          "bash",
			code:          "#!/usr/bin/env bash\nawk 'BEGIN { total = 0 } { for (i = 1; i <= NF; i++) total += length($i) } END { print total }' file.txt\n",
			wantKind:      HazardDenseTextEngine,
			wantReasonSub: "audit",
		},
		{
			name:          "go unsafe import",
			lang:          "go",
			code:          "package main\nimport \"unsafe\"\nfunc main() { _ = unsafe.Sizeof(0) }\n",
			wantKind:      HazardUnsafeConstruct,
			wantReasonSub: "memory safety",
		},
		{
			name:          "go syscall.Exec",
			lang:          "go",
			code:          "package main\nimport \"syscall\"\nfunc main() { _ = syscall.Exec(\"/bin/ls\", nil, nil) }\n",
			wantKind:      HazardDynamicCommand,
			wantReasonSub: "os/exec",
		},
		{
			name:          "python eval builtin",
			lang:          "python",
			code:          "def run(expr):\n    return eval(expr)\n",
			wantKind:      HazardEval,
			wantReasonSub: "statically audited",
		},
		{
			name:          "python os.system",
			lang:          "python",
			code:          "import os\nos.system('echo hi')\n",
			wantKind:      HazardDynamicCommand,
			wantReasonSub: "shell injection",
		},
		{
			name:          "python os.execv",
			lang:          "python",
			code:          "import os\nos.execv('/bin/ls', ['ls'])\n",
			wantKind:      HazardDynamicCommand,
			wantReasonSub: "subprocess",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := Analyze(tt.code, tt.lang)
			require.True(t, report.OK)
			var matched *Hazard
			for i := range report.Hazards {
				if report.Hazards[i].Kind == tt.wantKind {
					matched = &report.Hazards[i]
					break
				}
			}
			require.NotNil(t, matched, "expected hazard %s in %+v", tt.wantKind, report.Hazards)
			assert.Contains(t, matched.Reason, tt.wantReasonSub)
		})
	}
}
