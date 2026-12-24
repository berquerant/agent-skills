package cache_test

import (
	"testing"

	"github.com/berquerant/agent-skills/internal/cache"
	"github.com/stretchr/testify/assert"
)

func TestServiceSetAdvisory(t *testing.T) {
	svc := newTestService(t)

	tests := []struct {
		name            string
		in              cache.SetInput
		wantAdvisorySub string
	}{
		{
			name: "sh -c curl piped to grep emits non-blocking advisory",
			in: cache.SetInput{
				Type:    "command",
				Name:    "sh",
				Dir:     "/tmp",
				Args:    []string{"-c", "curl -s https://example.com/spec.json | grep timeout"},
				TTL:     300,
				Stdout:  "timeout: 30",
				Success: true,
			},
			wantAdvisorySub: "cache the raw upstream fetch (curl)",
		},
		{
			name: "bash -lc gh api piped to jq emits non-blocking advisory",
			in: cache.SetInput{
				Type:    "command",
				Name:    "/bin/bash",
				Dir:     "/tmp",
				Args:    []string{"-lc", "gh api repos/org/repo/releases | jq '.[0].tag_name'"},
				TTL:     300,
				Stdout:  "v1.0.0",
				Success: true,
			},
			wantAdvisorySub: "cache the raw upstream fetch (gh)",
		},
		{
			name: "pipeline embedded in name emits non-blocking advisory",
			in: cache.SetInput{
				Type:    "command",
				Name:    "curl -s https://example.com/a | tail -n 10",
				Dir:     "/tmp",
				TTL:     300,
				Stdout:  "tail output",
				Success: true,
			},
			wantAdvisorySub: "local filter (tail)",
		},
		{
			name: "pipeline split across args emits non-blocking advisory",
			in: cache.SetInput{
				Type:    "command",
				Name:    "curl",
				Dir:     "/tmp",
				Args:    []string{"-s", "https://example.com/a", "|", "grep", "foo"},
				TTL:     300,
				Stdout:  "foo",
				Success: true,
			},
			wantAdvisorySub: "cache the raw upstream fetch (curl)",
		},
		{
			name: "raw curl without local filter produces no advisory",
			in: cache.SetInput{
				Type:    "command",
				Name:    "curl",
				Dir:     "/tmp",
				Args:    []string{"-s", "https://example.com/spec.json"},
				TTL:     300,
				Stdout:  `{"timeout": 30}`,
				Success: true,
			},
			wantAdvisorySub: "",
		},
		{
			name: "mcp type ignores shell pipeline heuristic",
			in: cache.SetInput{
				Type:    "mcp",
				Name:    "sh",
				Dir:     "/tmp",
				Args:    []string{"-c", "curl -s https://example.com | grep foo"},
				TTL:     300,
				Stdout:  "foo",
				Success: true,
			},
			wantAdvisorySub: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := svc.Set(tt.in)
			assert.True(t, res.Success)
			if tt.wantAdvisorySub != "" {
				assert.Contains(t, res.Advisory, tt.wantAdvisorySub)
			} else {
				assert.Empty(t, res.Advisory)
			}
		})
	}
}
