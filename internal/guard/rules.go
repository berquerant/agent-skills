package guard

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

//go:embed rules.json
var embeddedRulesJSON []byte

type reasonedListConfig struct {
	Reason string   `json:"reason"`
	Items  []string `json:"items"`
}

type namedPatternConfig struct {
	Name    string `json:"name"`
	Pattern string `json:"pattern"`
	Reason  string `json:"reason"`
}

type multiSubcommandCLIConfig struct {
	ValueFlags     []string `json:"value_flags"`
	TwoLevelGroups []string `json:"two_level_groups"`
	AnyTwoLevel    bool     `json:"any_two_level"`
}

const (
	// longFlagPrefix identifies GNU-style long options (e.g. "--eval") in rules.json validation.
	longFlagPrefix = "--"
	// shortFlagChars is the exact rune/byte length of an unprefixed short flag entry (e.g. "c").
	shortFlagChars = 1
)

type inlineInterpreterConfig struct {
	ShortFlags               []string `json:"short_flags"`
	LongFlags                []string `json:"long_flags"`
	AllowAttached            bool     `json:"allow_attached"`
	AllowDoubleDashAfterFlag bool     `json:"allow_double_dash_after_flag"`
	MatchShortAnywhere       bool     `json:"match_short_anywhere"`
}

type dynamicCommandRulesConfig struct {
	TransparentWrappers map[string][]string                 `json:"transparent_wrappers"`
	MultiSubcommandCLIs map[string]multiSubcommandCLIConfig `json:"multi_subcommand_clis"`
	InlineInterpreters  map[string]inlineInterpreterConfig  `json:"inline_interpreters"`
}

// InlineInterpreterSpec describes inline script execution flags for an interpreter CLI.
type InlineInterpreterSpec struct {
	ShortFlags               set.Set[string] // Single-letter short flags without leading '-' (e.g. "c", "e", "p").
	LongFlags                set.Set[string] // Long flags with leading '--' (e.g. "--eval", "--print").
	AllowAttached            bool            // True when code may immediately follow a short flag (e.g. -cCODE).
	AllowDoubleDashAfterFlag bool            // True when '--' between the flag and payload is skipped (e.g. bash -c -- cmd).
	MatchShortAnywhere       bool            // True when any char in a combined short flag bundle triggers (e.g. -xcu, -pe).
}

// MultiSubcommandCLISpec describes value-taking flags and two-level subcommand groups for a CLI.
type MultiSubcommandCLISpec struct {
	ValueFlags     set.Set[string] // Flags that consume the following argument token (e.g. git -C <dir>).
	TwoLevelGroups set.Set[string] // Top-level groups requiring a second subcommand token (e.g. gh pr list).
	AnyTwoLevel    bool            // True when any two tokens form a subcommand pair (e.g. aws s3 ls).
}

// DynamicCommandRuleSet holds compiled rules loaded from rules.json for dynamic_command detection.
type DynamicCommandRuleSet struct {
	TransparentWrappers map[string]set.Set[string] // Wrapper CLI name mapped to its value-taking flags.
	MultiSubcommandCLIs map[string]MultiSubcommandCLISpec
	InlineInterpreters  map[string]InlineInterpreterSpec // Interpreter CLI name mapped to its inline execution flags.
}

type rulesConfig struct {
	SensitiveFilenames     reasonedListConfig        `json:"sensitive_filenames"`
	SensitiveExtensions    reasonedListConfig        `json:"sensitive_extensions"`
	SensitivePathPatterns  []namedPatternConfig      `json:"sensitive_path_patterns"`
	SensitiveKeySubstrings []string                  `json:"sensitive_key_substrings"`
	SecretValuePatterns    []namedPatternConfig      `json:"secret_value_patterns"`
	DynamicCommandRules    dynamicCommandRulesConfig `json:"dynamic_command_rules"`
}

type compiledRule struct {
	name    string
	pattern *regexp.Regexp
	reason  string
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

	sensitiveFilenamesReason  string
	sensitiveExtensionsReason string
	sensitivePathPatterns     []compiledRule
	secretValuePatterns       []compiledRule
	sensitiveKeyRegex         *regexp.Regexp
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
	return applyRulesConfig(cfg)
}

func applyRulesConfig(cfg rulesConfig) error {
	filenames, filenamesReason, err := compileReasonedSet("sensitive_filenames", cfg.SensitiveFilenames, true)
	if err != nil {
		return err
	}
	extensions, extensionsReason, err := compileReasonedSet("sensitive_extensions", cfg.SensitiveExtensions, true)
	if err != nil {
		return err
	}
	pathPatterns, err := compileNamedRules("sensitive_path_patterns", cfg.SensitivePathPatterns)
	if err != nil {
		return err
	}
	secretPatterns, err := compileNamedRules("secret_value_patterns", cfg.SecretValuePatterns)
	if err != nil {
		return err
	}
	if len(pathPatterns) == 0 {
		return fmt.Errorf("sensitive_path_patterns must not be empty")
	}
	if len(secretPatterns) == 0 {
		return fmt.Errorf("secret_value_patterns must not be empty")
	}
	if len(cfg.SensitiveKeySubstrings) == 0 {
		return fmt.Errorf("sensitive_key_substrings must not be empty")
	}
	for i, s := range cfg.SensitiveKeySubstrings {
		if strings.TrimSpace(s) == "" {
			return fmt.Errorf("sensitive_key_substrings[%d]: must not be empty", i)
		}
	}
	dynRules, err := compileDynamicCommandRules(cfg.DynamicCommandRules)
	if err != nil {
		return err
	}

	SensitiveFilenames = filenames
	sensitiveFilenamesReason = filenamesReason
	SensitiveExtensions = extensions
	sensitiveExtensionsReason = extensionsReason
	SensitiveKeySubstrings = cfg.SensitiveKeySubstrings
	sensitivePathPatterns = pathPatterns
	secretValuePatterns = secretPatterns
	sensitiveKeyRegex = compileSensitiveKeyRegex(SensitiveKeySubstrings)
	DynamicCommandRules = dynRules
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

	interpreters, err := compileInlineInterpreters(cfg.InlineInterpreters)
	if err != nil {
		return DynamicCommandRuleSet{}, err
	}

	return DynamicCommandRuleSet{
		TransparentWrappers: wrappers,
		MultiSubcommandCLIs: clis,
		InlineInterpreters:  interpreters,
	}, nil
}

func compileInlineInterpreters(raw map[string]inlineInterpreterConfig) (map[string]InlineInterpreterSpec, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("dynamic_command_rules.inline_interpreters must not be empty")
	}
	// Iterate in sorted key order so validation errors are deterministic across runs.
	names := make([]string, 0, len(raw))
	for name := range raw {
		names = append(names, name)
	}
	slices.Sort(names)

	out := make(map[string]InlineInterpreterSpec, len(raw))
	for _, name := range names {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			return nil, fmt.Errorf("dynamic_command_rules.inline_interpreters: key must not be empty")
		}
		compiled, err := compileInlineInterpreterSpec(trimmed, raw[name])
		if err != nil {
			return nil, err
		}
		out[trimmed] = compiled
	}
	return out, nil
}

func compileInlineInterpreterSpec(name string, spec inlineInterpreterConfig) (InlineInterpreterSpec, error) {
	shortFlags := set.WithCap[string](len(spec.ShortFlags))
	for _, f := range spec.ShortFlags {
		t := strings.TrimSpace(f)
		if len(t) != shortFlagChars || t == "-" {
			return InlineInterpreterSpec{}, fmt.Errorf("dynamic_command_rules.inline_interpreters[%s].short_flags: %q must be a single flag character", name, f)
		}
		shortFlags.Add(t)
	}
	longFlags := set.WithCap[string](len(spec.LongFlags))
	for _, f := range spec.LongFlags {
		t := strings.TrimSpace(f)
		if !strings.HasPrefix(t, longFlagPrefix) || len(t) <= len(longFlagPrefix) || strings.Contains(t, "=") {
			return InlineInterpreterSpec{}, fmt.Errorf("dynamic_command_rules.inline_interpreters[%s].long_flags: %q must start with '--' and contain no '='", name, f)
		}
		longFlags.Add(t)
	}
	if shortFlags.Len() == 0 && longFlags.Len() == 0 {
		return InlineInterpreterSpec{}, fmt.Errorf("dynamic_command_rules.inline_interpreters[%s]: must define at least one short or long flag", name)
	}
	return InlineInterpreterSpec{
		ShortFlags:               shortFlags,
		LongFlags:                longFlags,
		AllowAttached:            spec.AllowAttached,
		AllowDoubleDashAfterFlag: spec.AllowDoubleDashAfterFlag,
		MatchShortAnywhere:       spec.MatchShortAnywhere,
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

func compileReasonedSet(section string, cfg reasonedListConfig, lower bool) (set.Set[string], string, error) {
	reason := strings.TrimSpace(cfg.Reason)
	if reason == "" {
		return nil, "", fmt.Errorf("%s: reason must not be empty", section)
	}
	items := toNormalizedSet(cfg.Items, lower)
	if items.Len() == 0 {
		return nil, "", fmt.Errorf("%s: items must not be empty", section)
	}
	return items, reason, nil
}

func compileNamedRules(section string, items []namedPatternConfig) ([]compiledRule, error) {
	rules := make([]compiledRule, 0, len(items))
	for i, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			return nil, fmt.Errorf("%s[%d]: name must not be empty", section, i)
		}
		reason := strings.TrimSpace(item.Reason)
		if reason == "" {
			return nil, fmt.Errorf("%s[%d] (%s): reason must not be empty", section, i, name)
		}
		if strings.TrimSpace(item.Pattern) == "" {
			return nil, fmt.Errorf("%s[%d] (%s): pattern must not be empty", section, i, name)
		}
		re, err := regexp.Compile(item.Pattern)
		if err != nil {
			return nil, fmt.Errorf("%s[%d] (%s): compile pattern: %w", section, i, name, err)
		}
		rules = append(rules, compiledRule{name: name, pattern: re, reason: reason})
	}
	return rules, nil
}

func formatRuleReason(label, reason string) string {
	if reason == "" {
		return label
	}
	return fmt.Sprintf("%s: %s", label, reason)
}
