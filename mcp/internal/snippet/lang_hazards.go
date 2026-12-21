package snippet

import (
	"fmt"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
)

var (
	goUnsafeImports = map[string]string{
		"unsafe": "unsafe memory operations via import \"unsafe\"",
		"plugin": "dynamic code loading via import \"plugin\"",
		"C":      "CGo native code invocation via import \"C\"",
	}

	pythonEvalBuiltins = map[string]bool{
		"eval":       true,
		"exec":       true,
		"compile":    true,
		"__import__": true,
	}

	pythonSubprocessExec = map[string]bool{
		"run":          true,
		"Popen":        true,
		"call":         true,
		"check_call":   true,
		"check_output": true,
	}

	pythonAsyncCalls = map[string]map[string]bool{
		"threading":          {"Thread": true},
		"multiprocessing":    {"Process": true, "Pool": true},
		"asyncio":            {"create_task": true, "gather": true, "run": true},
		"concurrent.futures": {"ThreadPoolExecutor": true, "ProcessPoolExecutor": true},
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
	if (call.Qualifier == "" || call.Qualifier == "builtins") && pythonEvalBuiltins[call.Name] {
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
	if calls, ok := pythonAsyncCalls[call.Qualifier]; ok && calls[call.Name] {
		c.metrics.BackgroundCount++
		return true
	}
	return false
}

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
	if call.Qualifier == "subprocess" && pythonSubprocessExec[call.Name] {
		c.inspectPythonSubprocess(call, line)
	}
}

func isPythonOSExecFunc(name string) bool {
	return name == "system" || name == "popen" ||
		strings.HasPrefix(name, "exec") || strings.HasPrefix(name, "spawn")
}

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
