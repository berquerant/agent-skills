package guard

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompileGuardRulesValidation(t *testing.T) {
	valid := func() rulesConfig {
		return rulesConfig{
			SensitiveFilenames: reasonedListConfig{
				Reason: "stores credentials",
				Items:  []string{".env"},
			},
			SensitiveExtensions: reasonedListConfig{
				Reason: "contains private keys",
				Items:  []string{".pem"},
			},
			SensitivePathPatterns: []namedPatternConfig{
				{Name: "SSH directory", Pattern: "(?i)(^|/)\\.ssh/", Reason: "contains SSH keys"},
			},
			SensitiveKeySubstrings: []string{"secret"},
			SecretValuePatterns: []namedPatternConfig{
				{Name: "Demo Token", Pattern: "tok_[0-9]+", Reason: "authenticates API requests"},
			},
			DynamicCommandRules: dynamicCommandRulesConfig{
				TransparentWrappers: map[string][]string{"sudo": {"-u"}},
				MultiSubcommandCLIs: map[string]multiSubcommandCLIConfig{"git": {ValueFlags: []string{"-C"}}},
				InlineInterpreters: map[string]inlineInterpreterConfig{
					"bash": {ShortFlags: []string{"c"}, AllowDoubleDashAfterFlag: true, MatchShortAnywhere: true},
				},
			},
		}
	}

	tests := []struct {
		name    string
		mutate  func(*rulesConfig)
		wantErr string
	}{
		{
			name:    "empty sensitive_filenames reason",
			mutate:  func(c *rulesConfig) { c.SensitiveFilenames.Reason = "   " },
			wantErr: "sensitive_filenames: reason",
		},
		{
			name:    "empty sensitive_filenames items",
			mutate:  func(c *rulesConfig) { c.SensitiveFilenames.Items = nil },
			wantErr: "sensitive_filenames: items",
		},
		{
			name:    "empty sensitive_extensions reason",
			mutate:  func(c *rulesConfig) { c.SensitiveExtensions.Reason = "" },
			wantErr: "sensitive_extensions: reason",
		},
		{
			name:    "empty sensitive_path_patterns reason",
			mutate:  func(c *rulesConfig) { c.SensitivePathPatterns[0].Reason = "" },
			wantErr: "sensitive_path_patterns[0] (SSH directory): reason",
		},
		{
			name:    "empty secret_value_patterns reason",
			mutate:  func(c *rulesConfig) { c.SecretValuePatterns[0].Reason = "" },
			wantErr: "secret_value_patterns[0] (Demo Token): reason",
		},
		{
			name:    "empty inline_interpreters map",
			mutate:  func(c *rulesConfig) { c.DynamicCommandRules.InlineInterpreters = nil },
			wantErr: "dynamic_command_rules.inline_interpreters must not be empty",
		},
		{
			name: "inline_interpreters entry with no flags",
			mutate: func(c *rulesConfig) {
				c.DynamicCommandRules.InlineInterpreters["node"] = inlineInterpreterConfig{}
			},
			wantErr: "must define at least one short or long flag",
		},
		{
			name: "inline_interpreters invalid short flag",
			mutate: func(c *rulesConfig) {
				c.DynamicCommandRules.InlineInterpreters["bash"] = inlineInterpreterConfig{ShortFlags: []string{"-c"}}
			},
			wantErr: "must be a single flag character",
		},
		{
			name: "inline_interpreters invalid long flag",
			mutate: func(c *rulesConfig) {
				c.DynamicCommandRules.InlineInterpreters["node"] = inlineInterpreterConfig{LongFlags: []string{"eval"}}
			},
			wantErr: "must start with '--'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid()
			tt.mutate(&cfg)
			err := applyRulesConfig(cfg)
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
