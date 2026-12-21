package snippet

import (
	"fmt"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/set"
	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
)

var (
	goUnsafeImports = map[string]string{
		"unsafe": "unsafe memory operations via import \"unsafe\"",
		"plugin": "dynamic code loading via import \"plugin\"",
		"C":      "CGo native code invocation via import \"C\"",
	}

	pythonEvalBuiltins = set.New("eval", "exec", "compile", "__import__")

	pythonSubprocessExec = set.New("run", "Popen", "call", "check_call", "check_output")

	pythonAsyncCalls = map[string]set.Set[string]{
		"threading":          set.New("Thread"),
		"multiprocessing":    set.New("Process", "Pool"),
		"asyncio":            set.New("create_task", "gather", "run"),
		"concurrent.futures": set.New("ThreadPoolExecutor", "ProcessPoolExecutor"),
	}
)

func (c *treeCollector) inspectImportConstruct(name string, line int) {
	if c.lang != "go" {
		return
	}
	if detail, unsafe := goUnsafeImports[name]; unsafe {
		c.addHazard(Hazard{
			Kind:    HazardUnsafeConstruct,
			Line:    line,
			Detail:  detail,
			HighSev: true,
		})
	}
}

// inspectGoCall audits Go calls against signal trapping (os/signal.Notify),
// low-level process replacement/spawning (syscall.Exec, os.StartProcess), and
// os/exec command construction.
func (c *treeCollector) inspectGoCall(call *syntaxtree.CallDetail, line int) {
	if call.Qualifier == "os/signal" && call.Name == "Notify" {
		c.metrics.TrapCount++
		return
	}
	if (call.Qualifier == "syscall" && call.Name == "Exec") ||
		(call.Qualifier == "os" && call.Name == "StartProcess") {
		c.addHazard(Hazard{
			Kind:    HazardDynamicCommand,
			Line:    line,
			Detail:  fmt.Sprintf("low-level process execution via %s.%s", call.Qualifier, call.Name),
			HighSev: true,
		})
		return
	}
	if call.Qualifier == "os/exec" {
		c.inspectGoExecCall(call, line)
	}
}

// inspectGoExecCall slices the command and argument vector from os/exec.Command
// (starting at arg 0) or os/exec.CommandContext (starting at arg 1, skipping
// the leading context.Context) and applies the shared dynamic-command rules.
func (c *treeCollector) inspectGoExecCall(call *syntaxtree.CallDetail, line int) {
	startIdx := 0
	switch call.Name {
	case "Command":
		startIdx = 0
	case "CommandContext":
		startIdx = 1
	default:
		return
	}
	if startIdx >= len(call.Args) {
		return
	}
	cmdArgs := call.Args[startIdx:]
	effectiveIdx := resolveEffectiveCommandIndex(cmdArgs)
	c.checkDynamicCommand(cmdArgs, effectiveIdx, line)
}

func (c *treeCollector) inspectPythonCall(call *syntaxtree.CallDetail, line int) {
	if c.inspectPythonDynamicEval(call, line) {
		return
	}
	if c.inspectPythonAsyncOrSignal(call) {
		return
	}
	c.inspectPythonProcessCall(call, line)
}

func (c *treeCollector) inspectPythonDynamicEval(call *syntaxtree.CallDetail, line int) bool {
	if (call.Qualifier == "" || call.Qualifier == "builtins") && pythonEvalBuiltins.Has(call.Name) {
		c.addHazard(Hazard{
			Kind:    HazardEval,
			Line:    line,
			Detail:  fmt.Sprintf("dynamic evaluation via %s()", call.Name),
			HighSev: true,
		})
		return true
	}
	if call.Qualifier == "importlib" && call.Name == "import_module" && len(call.Args) > 0 && call.Args[0].IsDynamic {
		c.addHazard(Hazard{
			Kind:    HazardEval,
			Line:    line,
			Detail:  "dynamic module import via importlib.import_module",
			HighSev: true,
		})
		return true
	}
	return false
}

func (c *treeCollector) inspectPythonAsyncOrSignal(call *syntaxtree.CallDetail) bool {
	if call.Qualifier == "signal" && call.Name == "signal" {
		c.metrics.TrapCount++
		return true
	}
	if calls, ok := pythonAsyncCalls[call.Qualifier]; ok && calls.Has(call.Name) {
		c.metrics.BackgroundCount++
		return true
	}
	return false
}

// inspectPythonProcessCall flags direct shell/process execution via os.*
// (system, popen, exec*, spawn*) and delegates subprocess.* calls to
// inspectPythonSubprocess.
func (c *treeCollector) inspectPythonProcessCall(call *syntaxtree.CallDetail, line int) {
	if call.Qualifier == "os" && isPythonOSExecFunc(call.Name) {
		c.addHazard(Hazard{
			Kind:    HazardDynamicCommand,
			Line:    line,
			Detail:  fmt.Sprintf("shell/process execution via os.%s()", call.Name),
			HighSev: true,
		})
		return
	}
	if call.Qualifier == "subprocess" && pythonSubprocessExec.Has(call.Name) {
		c.inspectPythonSubprocess(call, line)
	}
}

func isPythonOSExecFunc(name string) bool {
	return name == "system" || name == "popen" ||
		strings.HasPrefix(name, "exec") || strings.HasPrefix(name, "spawn")
}

// inspectPythonSubprocess fails closed on any non-falsy `shell=` keyword
// argument and runs the shared dynamic-command rules over the flattened
// positional command/argument list.
func (c *treeCollector) inspectPythonSubprocess(call *syntaxtree.CallDetail, line int) {
	var positional []syntaxtree.ArgInfo
	for _, a := range call.Args {
		if a.Keyword == "shell" {
			if !isPythonFalsyLiteral(a) {
				c.addHazard(Hazard{
					Kind:    HazardDynamicCommand,
					Line:    line,
					Detail:  fmt.Sprintf("subprocess.%s with shell=%s", call.Name, a.Value),
					HighSev: true,
				})
				return
			}
			continue
		}
		if a.Keyword == "" {
			positional = append(positional, a)
		}
	}
	if len(positional) == 0 {
		return
	}
	effectiveIdx := resolveEffectiveCommandIndex(positional)
	c.checkDynamicCommand(positional, effectiveIdx, line)
}

// isPythonFalsyLiteral reports whether a keyword argument is an explicit,
// statically known Python falsy literal. Dynamic expressions and truthy
// literals (e.g., shell=True, shell=1, shell="yes") return false so shell
// invocation checks fail closed.
func isPythonFalsyLiteral(a syntaxtree.ArgInfo) bool {
	if a.IsDynamic {
		return false
	}
	switch a.Value {
	case "False", "None", "0", "0.0", "":
		return true
	default:
		return false
	}
}
