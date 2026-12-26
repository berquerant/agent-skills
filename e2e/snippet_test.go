//go:build e2e

package e2e_test

import (
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/internal/snippet"
	"github.com/berquerant/agent-skills/internal/snippetmgr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Minimal Level 1 (Transparent) fixtures for Bash, Python, and Go E2E snippet lifecycle tests.
const sampleSnippetCode = `#!/usr/bin/env bash
# Purpose: List repository files for E2E verification.
# Usage: e2e_snippet.sh <dir>
set -euo pipefail

target_dir="${1:?missing target dir}"
printf 'checked: %s\n' "${target_dir}"
`

const samplePythonSnippetCode = `#!/usr/bin/env python3
# Purpose: Print target arg in Python for E2E verification.
# Usage: e2e_py.py <arg>
import sys

if __name__ == "__main__":
    print(sys.argv[1])
`

const sampleGoSnippetCode = `// Purpose: Print target arg in Go for E2E verification.
// Usage: e2e_go <arg>
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(os.Args[1])
}
`

// runSnippetE2E exercises all 8 snippet tools (snippet-analyzer + snippet-manager):
//   - Audit a hazardous shell snippet (snippet_audit) and evaluate extraction thresholds (snippet_check_inline).
//   - Create a temporary one-off snippet and a reusable persisted snippet.
//   - Verify SHA-256 integrity on get, filtered list, invocation logging, deprecation, and cleanup
//     on the temporary snippet while leaving the reusable snippet intact for restart persistence.
func runSnippetE2E(t *testing.T, h *mcpHarness) string {
	t.Helper()

	// Step 1: Exercise stateless syntax-tree auditing (bash, python, go) and inline extraction threshold checks.
	verifySnippetAuditAndInline(t, h)

	// Step 2: Save one temporary one-off snippet (to test deprecate/cleanup) and one reusable snippet (for restart persistence).
	tempCreate := callToolJSON[snippetmgr.CreateOutput](t, h, "snippet_create", map[string]any{
		"name":        "e2e_temp_check",
		"code":        sampleSnippetCode,
		"language":    "bash",
		"scope":       "one-off",
		"purpose":     "Temporary snippet for container E2E lifecycle test",
		"tools":       []string{"printf"},
		"access_mode": "readonly",
		"categories":  []string{"fs"},
		"project":     "e2e-proj",
		"branch":      "main",
	})
	require.True(t, tempCreate.Saved)
	assert.Equal(t, 1, tempCreate.Version)
	assert.NotEmpty(t, tempCreate.SHA256)

	persistCreate := callToolJSON[snippetmgr.CreateOutput](t, h, "snippet_create", map[string]any{
		"name":        "e2e_persist_check",
		"code":        sampleSnippetCode,
		"language":    "bash",
		"scope":       "reusable",
		"purpose":     "Reusable snippet persisted across container restart",
		"tools":       []string{"printf"},
		"access_mode": "readonly",
		"categories":  []string{"fs"},
		"project":     "e2e-proj",
		"branch":      "main",
	})
	require.True(t, persistCreate.Saved)

	// Step 3: Retrieve with SHA-256 verification, list project snippets, and record a host invocation.
	getOut := callToolJSON[snippetmgr.GetOutput](t, h, "snippet_get", map[string]any{
		"name":    "e2e_temp_check",
		"scope":   "one-off",
		"project": "e2e-proj",
		"branch":  "main",
	})
	assert.True(t, getOut.Valid)
	assert.True(t, getOut.BodyAvailable)
	assert.Equal(t, tempCreate.SHA256, getOut.ActualSHA256)
	assert.Equal(t, sampleSnippetCode, getOut.Body)
	assert.NotEmpty(t, getOut.TempScriptPath)

	listOut := callToolJSON[snippetmgr.ListOutput](t, h, "snippet_list", map[string]any{
		"project": "e2e-proj",
	})
	names := snippetNames(listOut.Snippets)
	assert.Contains(t, names, "e2e_temp_check")
	assert.Contains(t, names, "e2e_persist_check")

	invOut := callToolJSON[snippetmgr.RecordInvocationOutput](t, h, "snippet_record_invocation", map[string]any{
		"name":        "e2e_temp_check",
		"scope":       "one-off",
		"args":        []string{"/workspace/sample"},
		"exit_code":   0,
		"duration_ms": 12,
		"note":        "e2e invocation recorded",
		"project":     "e2e-proj",
		"branch":      "main",
	})
	assert.True(t, invOut.Recorded)
	assert.Equal(t, 1, invOut.TotalRecorded)

	// Step 4: Deprecate and clean up the temporary one-off snippet, then verify its body is removed.
	verifySnippetDeprecateAndCleanup(t, h)

	// Step 5: Verify Python and Go snippet create/get lifecycle and execution guidance.
	verifyMultiLangSnippetLifecycle(t, h)

	return "e2e_persist_check"
}

func verifySnippetAuditAndInline(t *testing.T, h *mcpHarness) {
	t.Helper()

	auditOut := callToolJSON[snippet.AuditReport](t, h, "snippet_audit", map[string]any{
		"code":     `eval "$UNSAFE_CMD"`,
		"language": "bash",
	})
	assert.True(t, auditOut.OK)
	assert.Equal(t, snippet.LevelOpaque, auditOut.Level)

	pyAudit := callToolJSON[snippet.AuditReport](t, h, "snippet_audit", map[string]any{
		"code":     samplePythonSnippetCode,
		"language": "python",
	})
	assert.True(t, pyAudit.OK)
	assert.Equal(t, snippet.LevelTransparent, pyAudit.Level)

	goAudit := callToolJSON[snippet.AuditReport](t, h, "snippet_audit", map[string]any{
		"code":     sampleGoSnippetCode,
		"language": "go",
	})
	assert.True(t, goAudit.OK)
	assert.Equal(t, snippet.LevelTransparent, goAudit.Level)

	inlineOut := callToolJSON[snippetmgr.CheckInlineOutput](t, h, "snippet_check_inline", map[string]any{
		"command":  "git fetch origin && git status -sb && git diff --stat && git log -n 5 --oneline",
		"language": "bash",
	})
	assert.True(t, inlineOut.ShouldExtract)
}

func verifyMultiLangSnippetLifecycle(t *testing.T, h *mcpHarness) {
	t.Helper()

	pyCreate := callToolJSON[snippetmgr.CreateOutput](t, h, "snippet_create", map[string]any{
		"name":        "e2e_py_check",
		"code":        samplePythonSnippetCode,
		"language":    "python",
		"scope":       "one-off",
		"purpose":     "Python snippet lifecycle E2E test",
		"access_mode": "readonly",
		"project":     "e2e-proj",
		"branch":      "main",
	})
	require.True(t, pyCreate.Saved)
	assert.True(t, strings.HasSuffix(pyCreate.TempScriptPath, ".py"))
	assert.Empty(t, pyCreate.TempBinaryPath)
	assert.Empty(t, pyCreate.BuildCommand)
	assert.Empty(t, pyCreate.VerifyCommand)
	assert.Equal(t, snippetmgr.NextActionExecuteSnippet, pyCreate.NextAction)

	pyGet := callToolJSON[snippetmgr.GetOutput](t, h, "snippet_get", map[string]any{
		"name":    "e2e_py_check",
		"scope":   "one-off",
		"project": "e2e-proj",
		"branch":  "main",
	})
	assert.True(t, pyGet.Valid)
	assert.Equal(t, pyCreate.TempScriptPath, pyGet.TempScriptPath)

	goCreate := callToolJSON[snippetmgr.CreateOutput](t, h, "snippet_create", map[string]any{
		"name":        "e2e_go_check",
		"code":        sampleGoSnippetCode,
		"language":    "go",
		"scope":       "one-off",
		"purpose":     "Go snippet lifecycle E2E test",
		"access_mode": "readonly",
		"project":     "e2e-proj",
		"branch":      "main",
	})
	require.True(t, goCreate.Saved)
	assert.True(t, strings.HasSuffix(goCreate.TempScriptPath, ".go"))
	assert.NotEmpty(t, goCreate.TempBinaryPath)
	assert.Contains(t, goCreate.BuildCommand, "-buildid="+goCreate.SHA256)
	assert.Equal(t, snippetmgr.FormatGoVerifyCommand(goCreate.TempBinaryPath), goCreate.VerifyCommand)
	assert.Equal(t, snippetmgr.NextActionExecuteGoSnippet, goCreate.NextAction)

	goGet := callToolJSON[snippetmgr.GetOutput](t, h, "snippet_get", map[string]any{
		"name":    "e2e_go_check",
		"scope":   "one-off",
		"project": "e2e-proj",
		"branch":  "main",
	})
	assert.True(t, goGet.Valid)
	assert.Equal(t, goCreate.TempScriptPath, goGet.TempScriptPath)
	assert.Equal(t, goCreate.TempBinaryPath, goGet.TempBinaryPath)
	assert.Equal(t, goCreate.BuildCommand, goGet.BuildCommand)
	assert.Equal(t, goCreate.VerifyCommand, goGet.VerifyCommand)
	assert.Equal(t, snippetmgr.NextActionExecuteGoSnippet, goGet.NextAction)
}

func verifySnippetDeprecateAndCleanup(t *testing.T, h *mcpHarness) {
	t.Helper()

	depOut := callToolJSON[snippetmgr.DeprecateOutput](t, h, "snippet_deprecate", map[string]any{
		"name":    "e2e_temp_check",
		"scope":   "one-off",
		"project": "e2e-proj",
		"branch":  "main",
	})
	assert.Equal(t, []int{1}, depOut.DeprecatedVersions)

	cleanOut := callToolJSON[snippetmgr.CleanupOutput](t, h, "snippet_cleanup", map[string]any{
		"project": "e2e-proj",
		"branch":  "main",
		"scope":   "one-off",
		"name":    "e2e_temp_check",
	})
	assert.False(t, cleanOut.DryRun)
	assert.GreaterOrEqual(t, cleanOut.RemovedCount, 1)

	// Confirm the cleaned snippet body is gone while metadata history records StatusCleaned.
	afterClean := callToolJSON[snippetmgr.GetOutput](t, h, "snippet_get", map[string]any{
		"name":    "e2e_temp_check",
		"scope":   "one-off",
		"project": "e2e-proj",
		"branch":  "main",
	})
	assert.False(t, afterClean.BodyAvailable)
	require.NotNil(t, afterClean.SelectedVersion)
	assert.Equal(t, snippetmgr.StatusCleaned, afterClean.SelectedVersion.Status)
}

func snippetNames(snippets []snippetmgr.SnippetSummary) []string {
	names := make([]string, 0, len(snippets))
	for _, s := range snippets {
		names = append(names, s.Name)
	}
	return names
}
