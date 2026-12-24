package snippet_test

import (
	"testing"

	"github.com/berquerant/agent-skills/internal/snippet"
	"github.com/stretchr/testify/assert"
)

func TestDetectFetchFilterPipeline(t *testing.T) {
	tests := []struct {
		name       string
		code       string
		lang       string
		wantOK     bool
		wantFetch  string
		wantFilter string
	}{
		{
			name:       "curl piped to grep",
			code:       "curl -s https://example.com/spec.json | grep timeout",
			lang:       "bash",
			wantOK:     true,
			wantFetch:  "curl",
			wantFilter: "grep",
		},
		{
			name:       "gh api piped to jq",
			code:       "gh api repos/org/repo/releases | jq '.[0].tag_name'",
			lang:       "bash",
			wantOK:     true,
			wantFetch:  "gh",
			wantFilter: "jq",
		},
		{
			name:       "glab piped through tee then tail",
			code:       "glab mr list | tee out.txt | tail -n 20",
			lang:       "sh",
			wantOK:     true,
			wantFetch:  "glab",
			wantFilter: "tail",
		},
		{
			name:       "wrapped curl with env piped to rg",
			code:       "env curl -fsSL https://example.com/data | rg pattern",
			lang:       "bash",
			wantOK:     true,
			wantFetch:  "curl",
			wantFilter: "rg",
		},
		{
			name:   "raw curl without pipe",
			code:   "curl -s https://example.com/spec.json",
			lang:   "bash",
			wantOK: false,
		},
		{
			name:   "local cat piped to grep is not remote fetch",
			code:   "cat README.md | grep cache",
			lang:   "bash",
			wantOK: false,
		},
		{
			name:   "non-shell language ignored",
			code:   "print('curl | grep')",
			lang:   "python",
			wantOK: false,
		},
		{
			name:   "invalid shell syntax returns false",
			code:   "curl https://example.com | | grep foo",
			lang:   "bash",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := snippet.DetectFetchFilterPipeline(tt.code, tt.lang)
			assert.Equal(t, tt.wantOK, ok)
			if tt.wantOK {
				assert.Equal(t, tt.wantFetch, got.FetchCmd)
				assert.Equal(t, tt.wantFilter, got.FilterCmd)
				advisory := snippet.FormatCacheFilterAdvisory(got)
				assert.Contains(t, advisory, tt.wantFetch)
				assert.Contains(t, advisory, tt.wantFilter)
			}
		})
	}
}
