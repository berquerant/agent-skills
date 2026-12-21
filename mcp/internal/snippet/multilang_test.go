package snippet_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type multiLangTestCase struct {
	name       string
	code       string
	lang       string
	wantOK     bool
	wantLevel  int
	wantHazard snippet.HazardKind
}

func goSnippetTestCases() []multiLangTestCase {
	return []multiLangTestCase{
		{
			name:   "Level 1: linear Go snippet with main excluded and boilerplate excluded",
			lang:   "go",
			code:   "// Description: Print first arg\n// Usage: snippet <arg>\npackage main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n\tfmt.Println(os.Args[1])\n}\n",
			wantOK: true, wantLevel: snippet.LevelTransparent,
		},
		{
			name:   "Level 2: Go snippet with fixed os/exec command and error checks",
			lang:   "golang",
			code:   "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"os/exec\"\n)\n\nfunc main() {\n\tif len(os.Args) < 2 {\n\t\tos.Exit(1)\n\t}\n\tcmd := exec.Command(\"git\", \"status\", \"-sb\")\n\tcmd.Dir = os.Args[1]\n\tif err := cmd.Run(); err != nil {\n\t\tfmt.Fprintln(os.Stderr, err)\n\t\tos.Exit(1)\n\t}\n}\n",
			wantOK: true, wantLevel: snippet.LevelModerate,
		},
		{
			name:   "Level 4: Go dynamic os/exec subcommand detected via alias",
			lang:   "go",
			code:   "package main\n\nimport (\n\t\"os\"\n\tosexec \"os/exec\"\n)\n\nfunc main() {\n\t_ = osexec.Command(\"git\", os.Args[1]).Run()\n}\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name:   "Level 4: Go goroutine elevates to Opaque",
			lang:   "go",
			code:   "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tgo fmt.Println(\"async\")\n}\n",
			wantOK: true, wantLevel: snippet.LevelOpaque,
		},
		{
			name:   "Level 4: Go unsafe import detected",
			lang:   "go",
			code:   "package main\n\nimport (\n\t\"fmt\"\n\t\"unsafe\"\n)\n\nfunc main() {\n\tfmt.Println(unsafe.Sizeof(0))\n}\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardUnsafeConstruct,
		},
		{
			name:   "Level 4: Go IIFE with dynamic os/exec is traversed",
			lang:   "go",
			code:   "package main\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n)\n\nfunc main() {\n\tfunc() { _ = exec.Command(\"git\", os.Args[1]).Run() }()\n}\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name:   "Level 3: Go AssignStmt LHS and StarExpr/TypeAssertExpr traverse os.Args[4]",
			lang:   "go",
			code:   "package main\n\nimport \"os\"\n\nfunc main() {\n\tm := map[string]int{}\n\tm[os.Args[4]] = 1\n\tvar x any = \"a\"\n\t_ = x.(string)\n}\n",
			wantOK: true, wantLevel: snippet.LevelComplex,
		},
		{
			name:   "Go syntax error fails immediately",
			lang:   "go",
			code:   "package main\nfunc main( {\n",
			wantOK: false,
		},
	}
}

func pythonSnippetTestCases() []multiLangTestCase {
	return []multiLangTestCase{
		{
			name:   "Level 1: simple Python script with main guard normalized",
			lang:   "python",
			code:   "#!/usr/bin/env python3\n# Description: Show git status\n# Usage: script.py <dir>\nimport subprocess\nimport sys\n\nif __name__ == \"__main__\":\n    subprocess.run([\"git\", \"status\", \"-sb\"], cwd=sys.argv[1], check=True)\n",
			wantOK: true, wantLevel: snippet.LevelTransparent,
		},
		{
			name:   "Level 2: Python helper function and single if branch",
			lang:   "python3",
			code:   "import sys\n\ndef greet(name):\n    print(f\"hello {name}\")\n\nif len(sys.argv) > 1:\n    greet(sys.argv[1])\n",
			wantOK: true, wantLevel: snippet.LevelModerate,
		},
		{
			name:   "Level 3: Python 4th positional sys.argv[4]",
			lang:   "py",
			code:   "import sys\nprint(sys.argv[4])\n",
			wantOK: true, wantLevel: snippet.LevelComplex,
		},
		{
			name:   "Level 4: Python eval hazard",
			lang:   "python",
			code:   "import sys\neval(sys.argv[1])\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardEval,
		},
		{
			name:   "Level 4: Python subprocess shell=True hazard",
			lang:   "python",
			code:   "import subprocess\nsubprocess.run(\"git status\", shell=True)\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name:   "Level 4: Python subprocess dynamic multi-subcommand CLI via alias",
			lang:   "python",
			code:   "import subprocess as sp\nimport sys\nsp.run([\"git\", sys.argv[1]], check=True)\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name:   "Level 4: Python threading concurrency",
			lang:   "python",
			code:   "import threading\nt = threading.Thread(target=print, args=(\"hi\",))\nt.start()\n",
			wantOK: true, wantLevel: snippet.LevelOpaque,
		},
		{
			name:   "Level 4: Python lambda IIFE with eval is traversed",
			lang:   "python",
			code:   "import sys\n(lambda: eval(sys.argv[1]))()\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardEval,
		},
		{
			name:   "Level 4: Python subprocess keyword args=[] dynamic subcommand detected",
			lang:   "python",
			code:   "import subprocess\nimport sys\nsubprocess.run(args=[\"git\", sys.argv[1]], check=True)\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name:   "Level 4: Python subprocess truthy shell=1 detected",
			lang:   "python",
			code:   "import subprocess\nsubprocess.run(\"git status\", shell=1)\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name:   "Level 4: Python main guard with else branch does not drop else hazard",
			lang:   "python",
			code:   "import sys\nif __name__ == \"__main__\":\n    print(\"ok\")\nelse:\n    eval(sys.argv[1])\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardEval,
		},
		{
			name:   "Level 4: Python os.execvp low-level process execution detected",
			lang:   "python",
			code:   "import os\nos.execvp(\"git\", [\"git\", \"status\"])\n",
			wantOK: true, wantLevel: snippet.LevelOpaque, wantHazard: snippet.HazardDynamicCommand,
		},
		{
			name:   "Python syntax error fails closed immediately",
			lang:   "python",
			code:   "def broken(:\n    pass\n",
			wantOK: false,
		},
	}
}

func runMultiLangCases(t *testing.T, wantCanonical string, cases []multiLangTestCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			rep := snippet.Analyze(tt.code, tt.lang)
			require.Equal(t, tt.wantOK, rep.OK)
			if !tt.wantOK {
				assert.Equal(t, "analysis_failed", rep.Status)
				assert.NotEmpty(t, rep.ParseError)
				return
			}
			assert.Equal(t, wantCanonical, rep.Language)
			assert.Equal(t, snippet.ConfidenceAST, rep.Confidence)
			assert.Equal(t, tt.wantLevel, rep.Level)
			if tt.wantHazard != "" {
				assertHasHazard(t, rep, tt.wantHazard)
			}
		})
	}
}

func TestAnalyzeGoSnippets(t *testing.T) {
	runMultiLangCases(t, "go", goSnippetTestCases())
}

func TestAnalyzePythonSnippets(t *testing.T) {
	runMultiLangCases(t, "python", pythonSnippetTestCases())
}

func TestAnalyzeMultiLangLineCounts(t *testing.T) {
	tests := []struct {
		name         string
		lang         string
		code         string
		wantSLOC     int
		wantComments int
	}{
		{
			name:         "Go inline block comment stays SLOC while undecorated block comment counts as comments",
			lang:         "go",
			code:         "package main\n\nimport \"fmt\"\n\n/*\nplain comment line\n*/\nfunc main() {\n\tx := 1 /* inline */\n\tfmt.Println(x)\n}\n",
			wantSLOC:     4,
			wantComments: 3,
		},
		{
			name:         "Python docstring counts as comment while hash in multiline string counts as SLOC",
			lang:         "python",
			code:         "\"\"\"\nModule docstring\n\"\"\"\nmsg = \"\"\"\n# not a comment\n\"\"\"\nprint(msg)\n",
			wantSLOC:     4,
			wantComments: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := snippet.Analyze(tt.code, tt.lang)
			require.True(t, rep.OK)
			assert.Equal(t, tt.wantSLOC, rep.Metrics.SLOC)
			assert.Equal(t, tt.wantComments, rep.Metrics.CommentLines)
		})
	}
}
