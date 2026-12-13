package guard

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/set"
)

//go:embed rules.json
var embeddedRulesJSON []byte

type namedPatternConfig struct {
	Name    string `json:"name"`
	Pattern string `json:"pattern"`
}

type multiSubcommandCLIConfig struct {
	ValueFlags     []string `json:"value_flags"`
	TwoLevelGroups []string `json:"two_level_groups"`
	AnyTwoLevel    bool     `json:"any_two_level"`
}

type dynamicCommandRulesConfig struct {
	TransparentWrappers map[string][]string                 `json:"transparent_wrappers"`
	MultiSubcommandCLIs map[string]multiSubcommandCLIConfig `json:"multi_subcommand_clis"`
	InlineInterpreters  []string                            `json:"inline_interpreters"`
}

// MultiSubcommandCLISpec describes value-taking flags and two-level subcommand groups for a CLI.
type MultiSubcommandCLISpec struct {
	ValueFlags     set.Set[string]
	TwoLevelGroups set.Set[string]
	AnyTwoLevel    bool
}

// DynamicCommandRuleSet holds compiled rules loaded from rules.json for dynamic_command detection.
type DynamicCommandRuleSet struct {
	TransparentWrappers map[string]set.Set[string]
	MultiSubcommandCLIs map[string]MultiSubcommandCLISpec
	InlineInterpreters  []string
}

type rulesConfig struct {
	SensitiveFilenames     []string                  `json:"sensitive_filenames"`
	SensitiveExtensions    []string                  `json:"sensitive_extensions"`
	SensitivePathPatterns  []namedPatternConfig      `json:"sensitive_path_patterns"`
	SensitiveKeySubstrings []string                  `json:"sensitive_key_substrings"`
	SecretValuePatterns    []namedPatternConfig      `json:"secret_value_patterns"`
	DynamicCommandRules    dynamicCommandRulesConfig `json:"dynamic_command_rules"`
}

type compiledRule struct {
	name    string
	pattern *regexp.Regexp
}

// Loaded rule sets populated from embedded rules.json at package initialization.
var (
	// SensitiveFilenames lists exact filenames blocked from reading, caching, or writing.
	SensitiveFilenames set.Set[string]
	// SensitiveExtensions lists file extensions associated with private keys, certificates, and keystores.
	SensitiveExtensions set.Set[string]
	// SensitiveKeySubstrings lists key/variable name substrings treated as sensitive during log scrubbing.
	SensitiveKeySubstrings []string
	// DynamicCommandRules holds wrapper, multi-subcommand CLI, and interpreter rules from rules.json.
	DynamicCommandRules DynamicCommandRuleSet

	sensitivePathPatterns []compiledRule
	secretValuePatterns   []compiledRule
	sensitiveKeyRegex     *regexp.Regexp
)

func init() {
	if err := loadEmbeddedRules(); err != nil {
		panic(fmt.Sprintf("guard: failed to load embedded rules.json: %v", err))
	}
}

func loadEmbeddedRules() error {
	var cfg rulesConfig
	if err := json.Unmarshal(embeddedRulesJSON, &cfg); err != nil {
		return fmt.Errorf("decode rules.json: %w", err)
	}

	SensitiveFilenames = toNormalizedSet(cfg.SensitiveFilenames, true)
	SensitiveExtensions = toNormalizedSet(cfg.SensitiveExtensions, true)
	SensitiveKeySubstrings = cfg.SensitiveKeySubstrings

	var err error
	if sensitivePathPatterns, err = compileNamedRules("sensitive_path_patterns", cfg.SensitivePathPatterns); err != nil {
		return err
	}
	if secretValuePatterns, err = compileNamedRules("secret_value_patterns", cfg.SecretValuePatterns); err != nil {
		return err
	}
	if len(SensitiveKeySubstrings) == 0 {
		return fmt.Errorf("sensitive_key_substrings must not be empty")
	}
	sensitiveKeyRegex = compileSensitiveKeyRegex(SensitiveKeySubstrings)
	if DynamicCommandRules, err = compileDynamicCommandRules(cfg.DynamicCommandRules); err != nil {
		return err
	}
	return nil
}

func compileDynamicCommandRules(cfg dynamicCommandRulesConfig) (DynamicCommandRuleSet, error) {
	if len(cfg.TransparentWrappers) == 0 {
		return DynamicCommandRuleSet{}, fmt.Errorf("dynamic_command_rules.transparent_wrappers must not be empty")
	}
	if len(cfg.MultiSubcommandCLIs) == 0 {
		return DynamicCommandRuleSet{}, fmt.Errorf("dynamic_command_rules.multi_subcommand_clis must not be empty")
	}

	wrappers := make(map[string]set.Set[string], len(cfg.TransparentWrappers))
	for name, opts := range cfg.TransparentWrappers {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			return DynamicCommandRuleSet{}, fmt.Errorf("dynamic_command_rules.transparent_wrappers: key must not be empty")
		}
		wrappers[trimmed] = toNormalizedSet(opts, false)
	}

	clis := make(map[string]MultiSubcommandCLISpec, len(cfg.MultiSubcommandCLIs))
	for name, spec := range cfg.MultiSubcommandCLIs {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			return DynamicCommandRuleSet{}, fmt.Errorf("dynamic_command_rules.multi_subcommand_clis: key must not be empty")
		}
		clis[trimmed] = MultiSubcommandCLISpec{
			ValueFlags:     toNormalizedSet(spec.ValueFlags, false),
			TwoLevelGroups: toNormalizedSet(spec.TwoLevelGroups, false),
			AnyTwoLevel:    spec.AnyTwoLevel,
		}
	}

	var interpreters []string
	for _, item := range cfg.InlineInterpreters {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			interpreters = append(interpreters, trimmed)
		}
	}
	if len(interpreters) == 0 {
		return DynamicCommandRuleSet{}, fmt.Errorf("dynamic_command_rules.inline_interpreters must not be empty")
	}

	return DynamicCommandRuleSet{
		TransparentWrappers: wrappers,
		MultiSubcommandCLIs: clis,
		InlineInterpreters:  interpreters,
	}, nil
}

func toNormalizedSet(items []string, lower bool) set.Set[string] {
	s := set.WithCap[string](len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if lower {
			trimmed = strings.ToLower(trimmed)
		}
		if trimmed != "" {
			s.Add(trimmed)
		}
	}
	return s
}

func compileNamedRules(section string, items []namedPatternConfig) ([]compiledRule, error) {
	rules := make([]compiledRule, 0, len(items))
	for i, item := range items {
		if strings.TrimSpace(item.Name) == "" {
			return nil, fmt.Errorf("%s[%d]: name must not be empty", section, i)
		}
		re, err := regexp.Compile(item.Pattern)
		if err != nil {
			return nil, fmt.Errorf("%s[%d] (%s): compile pattern: %w", section, i, item.Name, err)
		}
		rules = append(rules, compiledRule{name: item.Name, pattern: re})
	}
	return rules, nil
}
