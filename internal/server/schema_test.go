// Package server_test contains integration and schema compliance tests for the MCP server.
package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/berquerant/agent-skills/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func checkProperty(subPath string, pVal any) []string {
	if b, isBool := pVal.(bool); isBool {
		return []string{fmt.Sprintf("%s is boolean schema (%v)", subPath, b)}
	}
	pMap, isMap := pVal.(map[string]any)
	if !isMap {
		return nil
	}
	var issues []string
	if !hasSchemaTypeKeyword(pMap) {
		issues = append(issues, fmt.Sprintf("%s has no type/anyOf/oneOf/allOf/$ref: %v", subPath, pMap))
	}
	return append(issues, findUntypedProperties(subPath, pVal)...)
}

func hasSchemaTypeKeyword(m map[string]any) bool {
	for _, k := range []string{"type", "anyOf", "oneOf", "allOf", "$ref"} {
		if _, ok := m[k]; ok {
			return true
		}
	}
	return false
}

func findUntypedProperties(path string, val any) []string {
	switch v := val.(type) {
	case bool:
		return []string{fmt.Sprintf("%s is boolean schema (%v)", path, v)}
	case map[string]any:
		var issues []string
		if len(v) == 0 {
			issues = append(issues, fmt.Sprintf("%s is empty schema {}", path))
		}
		if tArr, isArr := v["type"].([]any); isArr {
			issues = append(issues, fmt.Sprintf("%s has array type %v (use anyOf single-type branches)", path, tArr))
		}
		if props, ok := v["properties"].(map[string]any); ok {
			for pName, pVal := range props {
				issues = append(issues, checkProperty(path+"."+pName, pVal)...)
			}
		}
		if items, hasItems := v["items"]; hasItems {
			issues = append(issues, findUntypedProperties(path+"[]", items)...)
		}
		for _, keyword := range []string{"anyOf", "oneOf", "allOf"} {
			if branches, ok := v[keyword].([]any); ok {
				for i, branch := range branches {
					issues = append(issues, findUntypedProperties(fmt.Sprintf("%s.%s[%d]", path, keyword, i), branch)...)
				}
			}
		}
		return issues
	}
	return nil
}

// TestToolSchemas verifies that every registered MCP tool provides unambiguous input
// and output JSON schemas without untyped, empty, or boolean wildcard (any) properties.
func TestToolSchemas(t *testing.T) {
	ctx := t.Context()
	tmp := t.TempDir()

	args := []string{
		"--state-dir=" + tmp + "/state",
		"--cache-dir=" + tmp + "/cache",
		"--checkpoint-root=" + tmp + "/checkpoints",
		"--snippet-root=" + tmp + "/snippets",
	}
	cfg, err := feature.ParseConfig(args, tmp)
	require.NoError(t, err)

	var stderrBuf bytes.Buffer
	inst, err := server.New(cfg, server.Options{ErrOut: &stderrBuf})
	require.NoError(t, err)
	t.Cleanup(func() { _ = inst.Close() })

	session := testutil.ConnectInMemory(t, inst.MCPServer)

	listRes, err := session.ListTools(ctx, nil)
	require.NoError(t, err)

	var allIssues []string
	for _, tool := range listRes.Tools {
		if tool.InputSchema != nil {
			var inMap any
			inJSON, err := json.Marshal(tool.InputSchema)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(inJSON, &inMap))
			issues := findUntypedProperties(tool.Name+"(IN)", inMap)
			allIssues = append(allIssues, issues...)
		}
		if tool.OutputSchema != nil {
			var outMap any
			outJSON, err := json.Marshal(tool.OutputSchema)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(outJSON, &outMap))
			issues := findUntypedProperties(tool.Name+"(OUT)", outMap)
			allIssues = append(allIssues, issues...)
		}
	}

	for _, issue := range allIssues {
		t.Logf("SCHEMA ISSUE: %s", issue)
	}
	assert.Empty(t, allIssues, "all registered MCP tools must have strictly-typed schemas without ambiguous/any properties")
}

// maxToolsListWireBytes enforces Invariant I10 (Layer 0 tools/list token budget).
// With outputSchema omitted, 37 tools stay around ~34 KiB (down from 78 KiB).
const maxToolsListWireBytes = 40 * 1024

func TestToolsListWireBudget(t *testing.T) {
	ctx := t.Context()
	tmp := t.TempDir()
	args := []string{
		"--state-dir=" + tmp + "/state",
		"--cache-dir=" + tmp + "/cache",
		"--checkpoint-root=" + tmp + "/checkpoints",
		"--snippet-root=" + tmp + "/snippets",
	}
	cfg, err := feature.ParseConfig(args, tmp)
	require.NoError(t, err)

	var stderrBuf bytes.Buffer
	inst, err := server.New(cfg, server.Options{ErrOut: &stderrBuf})
	require.NoError(t, err)
	t.Cleanup(func() { _ = inst.Close() })

	session := testutil.ConnectInMemory(t, inst.MCPServer)
	listRes, err := session.ListTools(ctx, nil)
	require.NoError(t, err)

	raw, err := json.Marshal(listRes)
	require.NoError(t, err)
	t.Logf("tools/list wire size: %d bytes across %d tools", len(raw), len(listRes.Tools))
	assert.LessOrEqual(t, len(raw), maxToolsListWireBytes, "tools/list wire payload exceeds Invariant I10 budget")
	for _, tool := range listRes.Tools {
		assert.Nil(t, tool.OutputSchema, "tool %s must omit wire outputSchema per Invariant I10", tool.Name)
	}
}
