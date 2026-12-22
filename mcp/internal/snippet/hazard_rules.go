package snippet

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/set"
)

//go:embed hazard_rules.json
var embeddedHazardRulesJSON []byte

type hazardRulesConfig struct {
	Shell  shellHazardRulesConfig  `json:"shell"`
	Go     goHazardRulesConfig     `json:"go"`
	Python pythonHazardRulesConfig `json:"python"`
}

type shellHazardRulesConfig struct {
	ShellNames                  []string `json:"shell_names"`
	DenseTextEngines            []string `json:"dense_text_engines"`
	InlineScriptComplexTokens   []string `json:"inline_script_complex_tokens"`
	InlineScriptControlKeywords []string `json:"inline_script_control_keywords"`
}

type qualifiedCallConfig struct {
	Qualifier string `json:"qualifier"`
	Name      string `json:"name"`
}

type goHazardRulesConfig struct {
	UnsafeImports     map[string]string     `json:"unsafe_imports"`
	LowLevelExecCalls []qualifiedCallConfig `json:"low_level_exec_calls"`
}

type pythonHazardRulesConfig struct {
	EvalBuiltins        []string            `json:"eval_builtins"`
	SubprocessExecFuncs []string            `json:"subprocess_exec_funcs"`
	OSExecExact         []string            `json:"os_exec_exact"`
	OSExecPrefixes      []string            `json:"os_exec_prefixes"`
	AsyncCalls          map[string][]string `json:"async_calls"`
}

type compiledHazardRules struct {
	shell  compiledShellHazardRules
	goLang compiledGoHazardRules
	python compiledPythonHazardRules
}

type compiledShellHazardRules struct {
	shellNames                  set.Set[string]
	denseTextEngines            set.Set[string]
	inlineScriptComplexTokens   []string
	inlineScriptControlKeywords []string
}

type compiledGoHazardRules struct {
	unsafeImports     map[string]string
	lowLevelExecCalls set.Set[string]
}

type compiledPythonHazardRules struct {
	evalBuiltins        set.Set[string]
	subprocessExecFuncs set.Set[string]
	osExecExact         set.Set[string]
	osExecPrefixes      []string
	asyncCalls          map[string]set.Set[string]
}

var hazardRules compiledHazardRules

func init() {
	compiled, err := parseEmbeddedHazardRules()
	if err != nil {
		panic(fmt.Sprintf("snippet: failed to load embedded hazard_rules.json: %v", err))
	}
	hazardRules = compiled
}

func parseEmbeddedHazardRules() (compiledHazardRules, error) {
	var cfg hazardRulesConfig
	if err := json.Unmarshal(embeddedHazardRulesJSON, &cfg); err != nil {
		return compiledHazardRules{}, fmt.Errorf("decode hazard_rules.json: %w", err)
	}
	return compileHazardRules(cfg)
}

func compileHazardRules(cfg hazardRulesConfig) (compiledHazardRules, error) {
	shellRules, err := compileShellHazardRules(cfg.Shell)
	if err != nil {
		return compiledHazardRules{}, err
	}
	goRules, err := compileGoHazardRules(cfg.Go)
	if err != nil {
		return compiledHazardRules{}, err
	}
	pyRules, err := compilePythonHazardRules(cfg.Python)
	if err != nil {
		return compiledHazardRules{}, err
	}
	return compiledHazardRules{
		shell:  shellRules,
		goLang: goRules,
		python: pyRules,
	}, nil
}

func compileShellHazardRules(cfg shellHazardRulesConfig) (compiledShellHazardRules, error) {
	shellNames := toTrimmedSet(cfg.ShellNames)
	if shellNames.Len() == 0 {
		return compiledShellHazardRules{}, fmt.Errorf("shell.shell_names must not be empty")
	}
	engines := toTrimmedSet(cfg.DenseTextEngines)
	if engines.Len() == 0 {
		return compiledShellHazardRules{}, fmt.Errorf("shell.dense_text_engines must not be empty")
	}
	if len(cfg.InlineScriptComplexTokens) == 0 {
		return compiledShellHazardRules{}, fmt.Errorf("shell.inline_script_complex_tokens must not be empty")
	}
	for i, tok := range cfg.InlineScriptComplexTokens {
		if tok == "" {
			return compiledShellHazardRules{}, fmt.Errorf("shell.inline_script_complex_tokens[%d] must not be empty", i)
		}
	}
	if len(cfg.InlineScriptControlKeywords) == 0 {
		return compiledShellHazardRules{}, fmt.Errorf("shell.inline_script_control_keywords must not be empty")
	}
	for i, kw := range cfg.InlineScriptControlKeywords {
		if kw == "" {
			return compiledShellHazardRules{}, fmt.Errorf("shell.inline_script_control_keywords[%d] must not be empty", i)
		}
	}
	return compiledShellHazardRules{
		shellNames:                  shellNames,
		denseTextEngines:            engines,
		inlineScriptComplexTokens:   cfg.InlineScriptComplexTokens,
		inlineScriptControlKeywords: cfg.InlineScriptControlKeywords,
	}, nil
}

func compileGoHazardRules(cfg goHazardRulesConfig) (compiledGoHazardRules, error) {
	if len(cfg.UnsafeImports) == 0 {
		return compiledGoHazardRules{}, fmt.Errorf("go.unsafe_imports must not be empty")
	}
	unsafeImports := make(map[string]string, len(cfg.UnsafeImports))
	for k, v := range cfg.UnsafeImports {
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		if key == "" || val == "" {
			return compiledGoHazardRules{}, fmt.Errorf("go.unsafe_imports entries must have non-empty key and detail")
		}
		unsafeImports[key] = val
	}
	execCalls := set.WithCap[string](len(cfg.LowLevelExecCalls))
	for i, c := range cfg.LowLevelExecCalls {
		q := strings.TrimSpace(c.Qualifier)
		n := strings.TrimSpace(c.Name)
		if q == "" || n == "" {
			return compiledGoHazardRules{}, fmt.Errorf("go.low_level_exec_calls[%d] must have qualifier and name", i)
		}
		execCalls.Add(qualifiedCallKey(q, n))
	}
	if execCalls.Len() == 0 {
		return compiledGoHazardRules{}, fmt.Errorf("go.low_level_exec_calls must not be empty")
	}
	return compiledGoHazardRules{
		unsafeImports:     unsafeImports,
		lowLevelExecCalls: execCalls,
	}, nil
}

func compilePythonHazardRules(cfg pythonHazardRulesConfig) (compiledPythonHazardRules, error) {
	evalBuiltins := toTrimmedSet(cfg.EvalBuiltins)
	if evalBuiltins.Len() == 0 {
		return compiledPythonHazardRules{}, fmt.Errorf("python.eval_builtins must not be empty")
	}
	subproc := toTrimmedSet(cfg.SubprocessExecFuncs)
	if subproc.Len() == 0 {
		return compiledPythonHazardRules{}, fmt.Errorf("python.subprocess_exec_funcs must not be empty")
	}
	osExact := toTrimmedSet(cfg.OSExecExact)
	if osExact.Len() == 0 {
		return compiledPythonHazardRules{}, fmt.Errorf("python.os_exec_exact must not be empty")
	}
	var prefixes []string
	for _, p := range cfg.OSExecPrefixes {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			prefixes = append(prefixes, trimmed)
		}
	}
	if len(prefixes) == 0 {
		return compiledPythonHazardRules{}, fmt.Errorf("python.os_exec_prefixes must not be empty")
	}
	asyncCalls := make(map[string]set.Set[string], len(cfg.AsyncCalls))
	for mod, funcs := range cfg.AsyncCalls {
		m := strings.TrimSpace(mod)
		fnSet := toTrimmedSet(funcs)
		if m == "" || fnSet.Len() == 0 {
			return compiledPythonHazardRules{}, fmt.Errorf("python.async_calls[%q] must have non-empty module and functions", mod)
		}
		asyncCalls[m] = fnSet
	}
	if len(asyncCalls) == 0 {
		return compiledPythonHazardRules{}, fmt.Errorf("python.async_calls must not be empty")
	}
	return compiledPythonHazardRules{
		evalBuiltins:        evalBuiltins,
		subprocessExecFuncs: subproc,
		osExecExact:         osExact,
		osExecPrefixes:      prefixes,
		asyncCalls:          asyncCalls,
	}, nil
}

func toTrimmedSet(items []string) set.Set[string] {
	s := set.WithCap[string](len(items))
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			s.Add(trimmed)
		}
	}
	return s
}

func qualifiedCallKey(qualifier, name string) string {
	return qualifier + "." + name
}
