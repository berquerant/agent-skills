package parsers_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree/parsers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForLanguage(t *testing.T) {
	tests := []struct {
		name    string
		lang    string
		wantErr bool
	}{
		{name: "bash", lang: "bash"},
		{name: "sh", lang: "sh"},
		{name: "zsh", lang: "zsh"},
		{name: "mksh", lang: "mksh"},
		{name: "go", lang: "go"},
		{name: "python", lang: "python"},
		{name: "unsupported language", lang: "ruby", wantErr: true},
		{name: "empty language", lang: "", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parsers.ForLanguage(tc.lang)
			if tc.wantErr {
				require.Error(t, err)
				assert.Nil(t, p)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, p)
		})
	}
}
