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
				InlineInterpreters:  []string{"bash"},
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
