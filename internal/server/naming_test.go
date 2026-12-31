package server_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	featureNameRe = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	toolNameRe    = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)+$`)
)

// allowedToolPrefixes locks each built-in feature's tool prefix so new tools cannot
// drift silently while preserving documented legacy prefixes (e.g., task-dag -> dag_,
// shared snippet_ across snippet-analyzer and snippet-manager).
var allowedToolPrefixes = map[string]string{
	"cache":            "cache_",
	"task-dag":         "dag_",
	"snippet-analyzer": "snippet_",
	"snippet-manager":  "snippet_",
	"checkpoint":       "checkpoint_",
	"pace-guard":       "pace_",
	"worktree":         "worktree_",
}

func validateNamingPatterns(featureName string, tools []string, prefixMap map[string]string) []string {
	var issues []string
	if !featureNameRe.MatchString(featureName) {
		issues = append(issues, "feature name violates kebab-case: "+featureName)
	}
	wantPrefix, hasPrefix := prefixMap[featureName]
	if !hasPrefix {
		issues = append(issues, "feature missing allowed tool prefix entry: "+featureName)
	}
	for _, tool := range tools {
		if !toolNameRe.MatchString(tool) {
			issues = append(issues, "tool name violates snake_case <prefix>_<action>: "+tool)
		}
		if hasPrefix && !strings.HasPrefix(tool, wantPrefix) {
			issues = append(issues, "tool "+tool+" does not match required prefix "+wantPrefix+" for feature "+featureName)
		}
	}
	return issues
}

func TestRegisteredNamingConventions(t *testing.T) {
	reg, err := server.DefaultRegistry()
	require.NoError(t, err)

	feats := reg.Features()
	require.Equal(t, len(feature.FeatureNames), len(feats), "DefaultRegistry feature count must match feature.FeatureNames")

	for _, f := range feats {
		t.Run(f.Name(), func(t *testing.T) {
			issues := validateNamingPatterns(f.Name(), f.Tools(), allowedToolPrefixes)
			assert.Empty(t, issues)
		})
	}
}

func TestValidateNamingPatterns(t *testing.T) {
	tests := []struct {
		name        string
		featureName string
		tools       []string
		wantIssues  int
	}{
		{
			name:        "valid feature and matching tools",
			featureName: "cache",
			tools:       []string{"cache_get", "cache_set"},
			wantIssues:  0,
		},
		{
			name:        "invalid uppercase feature name",
			featureName: "Cache",
			tools:       []string{"cache_get"},
			wantIssues:  2, // invalid kebab-case + missing prefix entry
		},
		{
			name:        "invalid camelCase tool name",
			featureName: "cache",
			tools:       []string{"cacheGet"},
			wantIssues:  2, // invalid snake_case + prefix mismatch
		},
		{
			name:        "tool missing prefix for feature",
			featureName: "task-dag",
			tools:       []string{"task_create"},
			wantIssues:  1,
		},
		{
			name:        "unregistered feature missing prefix entry",
			featureName: "new-feature",
			tools:       []string{"new_action"},
			wantIssues:  1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			issues := validateNamingPatterns(tc.featureName, tc.tools, allowedToolPrefixes)
			assert.Len(t, issues, tc.wantIssues, "issues: %v", issues)
		})
	}
}
