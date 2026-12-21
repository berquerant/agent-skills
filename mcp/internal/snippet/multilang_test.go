package snippet_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnalyzeGoSnippets(t *testing.T) {
	tests := []struct {
		name       string
		code       string
		lang       string
		wantOK     bool
		wantLevel  int
		wantHazard snippet.HazardKind
	}{
		{
			name: "Level 1: linear Go snippet with main excluded and boilerplate excluded",
			lang: "go",
			code: `// Description: Print first arg
// Usage: snippet <arg>
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(os.Args[1])
}
`,
			wantOK:    true,
			wantLevel: snippet.LevelTransparent,
		},
		{
			name: "Level 2: Go snippet with fixed os/exec command and error checks",
			lang: "golang",
			code: `package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}
	cmd := exec.Command("git", "status", "-sb")
	cmd.Dir = os.Args[1]
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
`,
			wantOK:    true,
			wantLevel: snippet.LevelModerate,
		},
		{
			name: "Level 4: Go dynamic os/exec subcommand detected via alias",
			lang: "go",
			code: `package main

import (
	"os"
	osexec "os/exec"
)

func main() {
	_ = osexec.Command("git", os.Args[1]).Run()
}
`,
			wantOK:     true,
			wantLevel:  snippet.LevelOpaque,
			wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name: "Level 4: Go goroutine elevates to Opaque",
			lang: "go",
			code: `package main

import "fmt"

func main() {
	go fmt.Println("async")
}
`,
			wantOK:    true,
			wantLevel: snippet.LevelOpaque,
		},
		{
			name: "Level 4: Go unsafe import detected",
			lang: "go",
			code: `package main

import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println(unsafe.Sizeof(0))
}
`,
			wantOK:     true,
			wantLevel:  snippet.LevelOpaque,
			wantHazard: snippet.HazardUnsafeConstruct,
		},
		{
			name:   "Go syntax error fails immediately",
			lang:   "go",
			code:   "package main\nfunc main( {\n",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := snippet.Analyze(tt.code, tt.lang)
			assert.Equal(t, tt.wantOK, rep.OK)
			if !tt.wantOK {
				assert.Equal(t, "analysis_failed", rep.Status)
				assert.NotEmpty(t, rep.ParseError)
				return
			}
			assert.Equal(t, "go", rep.Language)
			assert.Equal(t, snippet.ConfidenceAST, rep.Confidence)
			assert.Equal(t, tt.wantLevel, rep.Level)
			if tt.wantHazard != "" {
				assertHasHazard(t, rep, tt.wantHazard)
			}
		})
	}
}

func TestAnalyzePythonSnippets(t *testing.T) {
	tests := []struct {
		name       string
		code       string
		lang       string
		wantOK     bool
		wantLevel  int
		wantHazard snippet.HazardKind
	}{
		{
			name: "Level 1: simple Python script with main guard normalized",
			lang: "python",
			code: `#!/usr/bin/env python3
# Description: Show git status
# Usage: script.py <dir>
import subprocess
import sys

if __name__ == "__main__":
    subprocess.run(["git", "status", "-sb"], cwd=sys.argv[1], check=True)
`,
			wantOK:    true,
			wantLevel: snippet.LevelTransparent,
		},
		{
			name: "Level 2: Python helper function and single if branch",
			lang: "python3",
			code: `import sys

def greet(name):
    print(f"hello {name}")

if len(sys.argv) > 1:
    greet(sys.argv[1])
`,
			wantOK:    true,
			wantLevel: snippet.LevelModerate,
		},
		{
			name: "Level 3: Python 4th positional sys.argv[4]",
			lang: "py",
			code: `import sys
print(sys.argv[4])
`,
			wantOK:    true,
			wantLevel: snippet.LevelComplex,
		},
		{
			name: "Level 4: Python eval hazard",
			lang: "python",
			code: `import sys
eval(sys.argv[1])
`,
			wantOK:     true,
			wantLevel:  snippet.LevelOpaque,
			wantHazard: snippet.HazardEval,
		},
		{
			name: "Level 4: Python subprocess shell=True hazard",
			lang: "python",
			code: `import subprocess
subprocess.run("git status", shell=True)
`,
			wantOK:     true,
			wantLevel:  snippet.LevelOpaque,
			wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name: "Level 4: Python subprocess dynamic multi-subcommand CLI via alias",
			lang: "python",
			code: `import subprocess as sp
import sys
sp.run(["git", sys.argv[1]], check=True)
`,
			wantOK:     true,
			wantLevel:  snippet.LevelOpaque,
			wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name: "Level 4: Python threading concurrency",
			lang: "python",
			code: `import threading
t = threading.Thread(target=print, args=("hi",))
t.start()
`,
			wantOK:    true,
			wantLevel: snippet.LevelOpaque,
		},
		{
			name:   "Python syntax error fails closed immediately",
			lang:   "python",
			code:   "def broken(:\n    pass\n",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := snippet.Analyze(tt.code, tt.lang)
			require.Equal(t, tt.wantOK, rep.OK)
			if !tt.wantOK {
				assert.Equal(t, "analysis_failed", rep.Status)
				assert.NotEmpty(t, rep.ParseError)
				return
			}
			assert.Equal(t, "python", rep.Language)
			assert.Equal(t, snippet.ConfidenceAST, rep.Confidence)
			assert.Equal(t, tt.wantLevel, rep.Level)
			if tt.wantHazard != "" {
				assertHasHazard(t, rep, tt.wantHazard)
			}
		})
	}
}
