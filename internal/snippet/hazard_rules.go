package snippet

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

//go:embed hazard_rules.json
var embeddedHazardRulesJSON []byte

type hazardRulesConfig struct {
	Shell  shellHazardRulesConfig  `json:"shell"`
	Go     goHazardRulesConfig     `json:"go"`
	Python pythonHazardRulesConfig `json:"python"`
}

type reasonedListConfig struct {
	Reason string   `json:"reason"`
	Items  []string `json:"items"`
}

type shellHazardRulesConfig struct {
	ShellNames                  []string           `json:"shell_names"`
	RemoteFetchCommands         []string           `json:"remote_fetch_commands"`
	LocalFilterCommands         []string           `json:"local_filter_commands"`
	DenseTextEngines            reasonedListConfig `json:"dense_text_engines"`
	InlineScriptComplexTokens   []string           `json:"inline_script_complex_tokens"`
	InlineScriptControlKeywords []string           `json:"inline_script_control_keywords"`
}

type unsafeImportRuleConfig struct {
	Detail string `json:"detail"`
	Reason string `json:"reason"`
}

type qualifiedCallConfig struct {
	Qualifier string `json:"qualifier"`
	Name      string `json:"name"`
	Reason    string `json:"reason"`
}

type goHazardRulesConfig struct {
	UnsafeImports     map[string]unsafeImportRuleConfig `json:"unsafe_imports"`
	LowLevelExecCalls []qualifiedCallConfig             `json:"low_level_exec_calls"`
}

type pythonHazardRulesConfig struct {
	EvalBuiltins        reasonedListConfig  `json:"eval_builtins"`
	SubprocessExecFuncs []string            `json:"subprocess_exec_funcs"`
	OSExecExact         reasonedListConfig  `json:"os_exec_exact"`
	OSExecPrefixes      reasonedListConfig  `json:"os_exec_prefixes"`
	AsyncCalls          map[string][]string `json:"async_calls"`
}

type compiledHazardRules struct {
	shell  compiledShellHazardRules
	goLang compiledGoHazardRules
	python compiledPythonHazardRules
}

type compiledShellHazardRules struct {
	shellNames                  set.Set[string]
	remoteFetchCommands         set.Set[string]
	localFilterCommands         set.Set[string]
	denseTextEngines            set.Set[string]
	denseTextEnginesReason      string
	inlineScriptComplexTokens   []string
	inlineScriptControlKeywords []string
}

type compiledUnsafeImport struct {
	detail string
	reason string
}

type compiledGoHazardRules struct {
	unsafeImports     map[string]compiledUnsafeImport
	lowLevelExecCalls map[string]string
}

type compiledPythonHazardRules struct {
	evalBuiltins         set.Set[string]
	evalBuiltinsReason   string
	subprocessExecFuncs  set.Set[string]
	osExecExact          set.Set[string]
	osExecExactReason    string
	osExecPrefixes       []string
	osExecPrefixesReason string
	asyncCalls           map[string]set.Set[string]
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
	remoteFetch := toTrimmedSet(cfg.RemoteFetchCommands)
	if remoteFetch.Len() == 0 {
		return compiledShellHazardRules{}, fmt.Errorf("shell.remote_fetch_commands must not be empty")
	}
	localFilter := toTrimmedSet(cfg.LocalFilterCommands)
	if localFilter.Len() == 0 {
		return compiledShellHazardRules{}, fmt.Errorf("shell.local_filter_commands must not be empty")
	}
	engines, enginesReason, err := compileReasonedSet("shell.dense_text_engines", cfg.DenseTextEngines)
	if err != nil {
		return compiledShellHazardRules{}, err
	}
	if err := validateNonEmptyStrings("shell.inline_script_complex_tokens", cfg.InlineScriptComplexTokens); err != nil {
		return compiledShellHazardRules{}, err
	}
	if err := validateNonEmptyStrings("shell.inline_script_control_keywords", cfg.InlineScriptControlKeywords); err != nil {
		return compiledShellHazardRules{}, err
	}
	return compiledShellHazardRules{
		shellNames:                  shellNames,
		remoteFetchCommands:         remoteFetch,
		localFilterCommands:         localFilter,
		denseTextEngines:            engines,
		denseTextEnginesReason:      enginesReason,
		inlineScriptComplexTokens:   cfg.InlineScriptComplexTokens,
		inlineScriptControlKeywords: cfg.InlineScriptControlKeywords,
	}, nil
}

func compileGoHazardRules(cfg goHazardRulesConfig) (compiledGoHazardRules, error) {
	if len(cfg.UnsafeImports) == 0 {
		return compiledGoHazardRules{}, fmt.Errorf("go.unsafe_imports must not be empty")
	}
	unsafeImports := make(map[string]compiledUnsafeImport, len(cfg.UnsafeImports))
	for k, v := range cfg.UnsafeImports {
		key := strings.TrimSpace(k)
		detail := strings.TrimSpace(v.Detail)
		reason := strings.TrimSpace(v.Reason)
		if key == "" || detail == "" || reason == "" {
			return compiledGoHazardRules{}, fmt.Errorf("go.unsafe_imports entries must have non-empty key, detail, and reason")
		}
		unsafeImports[key] = compiledUnsafeImport{detail: detail, reason: reason}
	}
	execCalls := make(map[string]string, len(cfg.LowLevelExecCalls))
	for i, c := range cfg.LowLevelExecCalls {
		q := strings.TrimSpace(c.Qualifier)
		n := strings.TrimSpace(c.Name)
		r := strings.TrimSpace(c.Reason)
		if q == "" || n == "" || r == "" {
			return compiledGoHazardRules{}, fmt.Errorf("go.low_level_exec_calls[%d] must have qualifier, name, and reason", i)
		}
		execCalls[qualifiedCallKey(q, n)] = r
	}
	if len(execCalls) == 0 {
		return compiledGoHazardRules{}, fmt.Errorf("go.low_level_exec_calls must not be empty")
	}
	return compiledGoHazardRules{
		unsafeImports:     unsafeImports,
		lowLevelExecCalls: execCalls,
	}, nil
}

func compilePythonHazardRules(cfg pythonHazardRulesConfig) (compiledPythonHazardRules, error) {
	evalBuiltins, evalReason, err := compileReasonedSet("python.eval_builtins", cfg.EvalBuiltins)
	if err != nil {
		return compiledPythonHazardRules{}, err
	}
	subproc := toTrimmedSet(cfg.SubprocessExecFuncs)
	if subproc.Len() == 0 {
		return compiledPythonHazardRules{}, fmt.Errorf("python.subprocess_exec_funcs must not be empty")
	}
	osExact, osExactReason, err := compileReasonedSet("python.os_exec_exact", cfg.OSExecExact)
	if err != nil {
		return compiledPythonHazardRules{}, err
	}
	prefixes, prefixesReason, err := compileReasonedList("python.os_exec_prefixes", cfg.OSExecPrefixes)
	if err != nil {
		return compiledPythonHazardRules{}, err
	}
	asyncCalls, err := compilePythonAsyncCalls(cfg.AsyncCalls)
	if err != nil {
		return compiledPythonHazardRules{}, err
	}
	return compiledPythonHazardRules{
		evalBuiltins:         evalBuiltins,
		evalBuiltinsReason:   evalReason,
		subprocessExecFuncs:  subproc,
		osExecExact:          osExact,
		osExecExactReason:    osExactReason,
		osExecPrefixes:       prefixes,
		osExecPrefixesReason: prefixesReason,
		asyncCalls:           asyncCalls,
	}, nil
}

func compilePythonAsyncCalls(raw map[string][]string) (map[string]set.Set[string], error) {
	asyncCalls := make(map[string]set.Set[string], len(raw))
	for mod, funcs := range raw {
		m := strings.TrimSpace(mod)
		fnSet := toTrimmedSet(funcs)
		if m == "" || fnSet.Len() == 0 {
			return nil, fmt.Errorf("python.async_calls[%q] must have non-empty module and functions", mod)
		}
		asyncCalls[m] = fnSet
	}
	if len(asyncCalls) == 0 {
		return nil, fmt.Errorf("python.async_calls must not be empty")
	}
	return asyncCalls, nil
}

func compileReasonedSet(section string, cfg reasonedListConfig) (set.Set[string], string, error) {
	reason := strings.TrimSpace(cfg.Reason)
	if reason == "" {
		return nil, "", fmt.Errorf("%s: reason must not be empty", section)
	}
	items := toTrimmedSet(cfg.Items)
	if items.Len() == 0 {
		return nil, "", fmt.Errorf("%s: items must not be empty", section)
	}
	return items, reason, nil
}

func compileReasonedList(section string, cfg reasonedListConfig) ([]string, string, error) {
	reason := strings.TrimSpace(cfg.Reason)
	if reason == "" {
		return nil, "", fmt.Errorf("%s: reason must not be empty", section)
	}
	var items []string
	for _, p := range cfg.Items {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	if len(items) == 0 {
		return nil, "", fmt.Errorf("%s: items must not be empty", section)
	}
	return items, reason, nil
}

func validateNonEmptyStrings(section string, items []string) error {
	if len(items) == 0 {
		return fmt.Errorf("%s must not be empty", section)
	}
	for i, item := range items {
		if item == "" {
			return fmt.Errorf("%s[%d] must not be empty", section, i)
		}
	}
	return nil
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
