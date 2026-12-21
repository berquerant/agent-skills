package snippetmgr_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/snippetmgr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const samplePythonV1 = `#!/usr/bin/env python3
# Description: Inspect git status for a repository.
# Usage: inspect_py.py <repo_dir>
import subprocess
import sys

if __name__ == "__main__":
    subprocess.run(["git", "status", "-sb"], cwd=sys.argv[1], check=True)
`

const sampleGoV1 = `// Description: Print target argument using Go standard library.
// Usage: inspect_go <arg>
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(os.Args[1])
}
`

func TestMultiLanguageCreateGetAndNotice(t *testing.T) {
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)
	t0 := time.Date(2026, 12, 21, 7, 0, 0, 0, time.UTC)

	t.Run("python snippet saves .py and stages directly executable .py", func(t *testing.T) {
		out, err := mgr.Create(snippetmgr.CreateInput{
			Name:       "inspect_py",
			Code:       samplePythonV1,
			Language:   "python3",
			Scope:      snippetmgr.ScopeReusable,
			Purpose:    "Inspect git status via Python",
			AccessMode: snippetmgr.AccessModeReadOnly,
			Project:    "demo",
			Branch:     "main",
		}, t0)
		require.NoError(t, err)
		assert.True(t, out.Saved)
		assert.Equal(t, "python", out.Language)
		assert.True(t, strings.HasSuffix(out.TempScriptPath, ".py"))
		assert.Empty(t, out.TempBinaryPath)
		assert.Empty(t, out.BuildCommand)
		assert.Empty(t, out.VerifyCommand)
		assert.Contains(t, out.PreExecutionNotice, "file://"+out.TempScriptPath)
		assert.Contains(t, out.PreExecutionNotice, "- **Invocation**: `"+out.TempScriptPath+" [arguments...]`")
		assert.Equal(t, snippetmgr.NextActionExecuteSnippet, out.NextAction)

		_, statErr := os.Stat(filepath.Join(root, "demo", "main", "reusable", "inspect_py_v1.py"))
		require.NoError(t, statErr)

		got, err := mgr.Get(snippetmgr.GetInput{
			Name:    "inspect_py",
			Scope:   snippetmgr.ScopeReusable,
			Project: "demo",
			Branch:  "main",
		})
		require.NoError(t, err)
		assert.True(t, got.Valid)
		assert.Equal(t, out.TempScriptPath, got.TempScriptPath)
	})

	t.Run("go snippet saves .go, links .go source, and invokes compiled fixed-prefix binary", func(t *testing.T) {
		out, err := mgr.Create(snippetmgr.CreateInput{
			Name:       "inspect_go",
			Code:       sampleGoV1,
			Language:   "go",
			Scope:      snippetmgr.ScopeReusable,
			Purpose:    "Print arg via Go",
			AccessMode: snippetmgr.AccessModeReadOnly,
			Project:    "demo",
			Branch:     "main",
		}, t0)
		require.NoError(t, err)
		assert.True(t, out.Saved)
		assert.Equal(t, "go", out.Language)
		assert.True(t, strings.HasSuffix(out.TempScriptPath, ".go"))

		wantBin := snippetmgr.FormatTempBinaryPath(out.TempScriptPath)
		assert.False(t, strings.HasSuffix(wantBin, ".go"))
		assert.Equal(t, wantBin, out.TempBinaryPath)
		assert.Equal(t, snippetmgr.FormatGoBuildCommand(out.TempScriptPath, wantBin, out.SHA256), out.BuildCommand)
		assert.Equal(t, snippetmgr.FormatGoVerifyCommand(wantBin), out.VerifyCommand)
		assert.Contains(t, out.PreExecutionNotice, "file://"+out.TempScriptPath)
		assert.Contains(t, out.PreExecutionNotice, "buildid/SHA-256: `"+out.SHA256+"`")
		assert.Contains(t, out.PreExecutionNotice, "- **Invocation**: `"+wantBin+" [arguments...]`")
		assert.Equal(t, snippetmgr.NextActionExecuteGoSnippet, out.NextAction)

		got, err := mgr.Get(snippetmgr.GetInput{
			Name:    "inspect_go",
			Scope:   snippetmgr.ScopeReusable,
			Project: "demo",
			Branch:  "main",
		})
		require.NoError(t, err)
		assert.True(t, got.Valid)
		assert.Equal(t, out.TempScriptPath, got.TempScriptPath)
		assert.Equal(t, out.TempBinaryPath, got.TempBinaryPath)
		assert.Equal(t, out.BuildCommand, got.BuildCommand)
		assert.Equal(t, out.VerifyCommand, got.VerifyCommand)
		assert.Equal(t, snippetmgr.NextActionExecuteGoSnippet, got.NextAction)
	})
}

func TestLanguageFamilyImmutabilityAcrossVersions(t *testing.T) {
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)
	t0 := time.Date(2026, 12, 21, 7, 0, 0, 0, time.UTC)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name:     "fixed_lang",
		Code:     sampleBashV1,
		Language: "bash",
		Scope:    snippetmgr.ScopeReusable,
		Project:  "demo",
		Branch:   "main",
	}, t0)
	require.NoError(t, err)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name:     "fixed_lang",
		Code:     samplePythonV1,
		Language: "python",
		Scope:    snippetmgr.ScopeReusable,
		Project:  "demo",
		Branch:   "main",
	}, t0.Add(time.Minute))
	require.ErrorContains(t, err, "cannot change snippet language family")

	shCode := strings.Replace(sampleBashV1, "set -euo pipefail", "set -eu", 1)
	v2, err := mgr.Create(snippetmgr.CreateInput{
		Name:     "fixed_lang",
		Code:     shCode,
		Language: "sh",
		Scope:    snippetmgr.ScopeReusable,
		Project:  "demo",
		Branch:   "main",
	}, t0.Add(2*time.Minute))
	require.NoError(t, err)
	assert.True(t, v2.Saved)
	assert.Equal(t, 2, v2.Version)
}

func TestValidateContentMultiLanguage(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		lang    string
		wantErr string
	}{
		{name: "valid python snippet", code: samplePythonV1, lang: "python"},
		{name: "python missing python shebang", code: "#!/usr/bin/env bash\n# Description: a\n# Usage: b\nprint(1)\n", lang: "python", wantErr: "python shebang"},
		{name: "valid go snippet", code: sampleGoV1, lang: "go"},
		{name: "go rejects shebang", code: "#!/usr/bin/env go\n// Description: a\n// Usage: b\npackage main\nfunc main() {}\n", lang: "go", wantErr: "must not start with a #! shebang"},
		{name: "go requires package main", code: "// Description: a\n// Usage: b\npackage util\nfunc main() {}\n", lang: "go", wantErr: "package main"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := snippetmgr.ValidateContent(tt.code, tt.lang)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestCheckInlineNonShellDoesNotCountChainedShellCommands(t *testing.T) {
	out, err := snippetmgr.CheckInline(snippetmgr.CheckInlineInput{
		Command:  "print(1)\nprint(2)",
		Language: "python",
	})
	require.NoError(t, err)
	assert.False(t, out.ShouldExtract)
	assert.Equal(t, 0, out.ChainedCommands)
	assert.Equal(t, "python", out.SuggestedLanguage)
}

func TestGoBinaryBuildIDAndReproducibleBuild(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go toolchain not available")
	}

	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)
	out, err := mgr.Create(snippetmgr.CreateInput{
		Name:       "repro_go",
		Code:       sampleGoV1,
		Language:   "go",
		Scope:      snippetmgr.ScopeOneOff,
		Purpose:    "Verify reproducible Go build and buildid provenance",
		AccessMode: snippetmgr.AccessModeReadOnly,
		Project:    "demo",
		Branch:     "main",
	}, time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC))
	require.NoError(t, err)

	stageDir := t.TempDir()
	srcPath := filepath.Join(stageDir, "repro_go.go")
	bin1Path := filepath.Join(stageDir, "repro_go_1")
	bin2Path := filepath.Join(stageDir, "repro_go_2")
	require.NoError(t, os.WriteFile(srcPath, []byte(sampleGoV1), 0o400))

	ldflags := "-buildid=" + out.SHA256
	for _, binPath := range []string{bin1Path, bin2Path} {
		cmd := exec.Command(goBin, "build", "-trimpath", "-buildvcs=false", "-ldflags="+ldflags, "-o", binPath, srcPath)
		buildOut, buildErr := cmd.CombinedOutput()
		require.NoError(t, buildErr, "go build failed: %s", string(buildOut))
	}

	bidOut, err := exec.Command(goBin, "tool", "buildid", bin1Path).CombinedOutput()
	require.NoError(t, err, "go tool buildid failed: %s", string(bidOut))
	assert.Equal(t, out.SHA256, strings.TrimSpace(string(bidOut)))

	b1, err := os.ReadFile(bin1Path)
	require.NoError(t, err)
	b2, err := os.ReadFile(bin2Path)
	require.NoError(t, err)
	sum1 := sha256.Sum256(b1)
	sum2 := sha256.Sum256(b2)
	assert.Equal(t, hex.EncodeToString(sum1[:]), hex.EncodeToString(sum2[:]))
}
