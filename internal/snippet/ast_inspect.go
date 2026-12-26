package snippet

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
)

// denseTextEngineMinChars flags awk/sed/perl scripts >= 40 chars as dense enough to warrant extraction.
const denseTextEngineMinChars = 40

type callContext struct {
	cmd  string
	args []string
	line int
}

// inspectPipeline records MaxPipelineLength and checks downstream stages
// (index >= 1) for pipe-to-shell patterns (e.g., `curl ... | bash`). Stage 0 is
// excluded because piping output from a shell command is not pipe-to-shell.
func (c *treeCollector) inspectPipeline(n syntaxtree.Node) {
	pipeLen := n.Detail().PipeCount
	if pipeLen > c.metrics.MaxPipelineLength {
		c.metrics.MaxPipelineLength = pipeLen
	}
	children := n.Children()
	for i := 1; i < len(children); i++ {
		if target := extractStageShellTarget(children[i]); target != "" {
			c.addHazard(Hazard{
				Kind:    HazardPipeToShell,
				Line:    n.Span().StartLine,
				Detail:  fmt.Sprintf("pipeline into shell (%s)", target),
				HighSev: true,
			})
			return
		}
	}
}

func extractStageShellTarget(stage syntaxtree.Node) string {
	if stage == nil {
		return ""
	}
	if stage.Kind() == syntaxtree.KindCall {
		if target := shellTargetFromCall(stage.Detail().Call); target != "" {
			return target
		}
	}
	for _, ch := range stage.Children() {
		if target := extractStageShellTarget(ch); target != "" {
			return target
		}
	}
	return ""
}

func shellTargetFromCall(call *syntaxtree.CallDetail) string {
	if call == nil {
		return ""
	}
	args := callArgsWithCallee(call)
	cmdIdx := resolveEffectiveCommandIndex(args)
	if cmdIdx < 0 || cmdIdx >= len(args) {
		return ""
	}
	w := filepath.Base(args[cmdIdx].Value)
	if isShellName(w) {
		return w
	}
	return ""
}

func (c *treeCollector) inspectCall(n syntaxtree.Node) {
	call := n.Detail().Call
	if call == nil {
		return
	}
	line := n.Span().StartLine
	switch c.lang {
	case "go":
		c.inspectGoCall(call, line)
		return
	case "python":
		c.inspectPythonCall(call, line)
		return
	}
	c.inspectShellCall(call, line)
}

// inspectShellCall unwraps transparent command wrappers (sudo, env, exec, etc.)
// before auditing dynamic command/subcommand dispatch, eval/source, signal
// traps, parallel execution flags, and dense embedded text engines.
func (c *treeCollector) inspectShellCall(call *syntaxtree.CallDetail, line int) {
	c.metrics.CommandCount++
	args := callArgsWithCallee(call)
	if len(args) == 0 {
		return
	}
	effectiveIdx := resolveEffectiveCommandIndex(args)
	c.checkDynamicCommand(args, effectiveIdx, line)

	cmdIdx := effectiveIdx
	if cmdIdx < 0 || cmdIdx >= len(args) {
		cmdIdx = 0
	}
	rest := make([]string, 0, len(args)-cmdIdx-1)
	for _, a := range args[cmdIdx+1:] {
		rest = append(rest, a.Value)
	}
	ctx := callContext{
		cmd:  filepath.Base(args[cmdIdx].Value),
		args: rest,
		line: line,
	}

	switch ctx.cmd {
	case "eval":
		c.addHazard(Hazard{Kind: HazardEval, Line: ctx.line, Detail: "dynamic evaluation via eval", HighSev: true})
	case "source", ".":
		c.addHazard(Hazard{Kind: HazardSource, Line: ctx.line, Detail: fmt.Sprintf("external script sourcing via %s", ctx.cmd)})
	case "trap":
		c.metrics.TrapCount++
	case "wait", "parallel":
		c.metrics.BackgroundCount++
	case "xargs":
		if hasXargsParallelFlag(ctx.args) {
			c.metrics.BackgroundCount++
		}
	default:
		if hazardRules.shell.denseTextEngines.Has(ctx.cmd) {
			c.checkDenseTextEngine(ctx)
		}
	}
}

func (c *treeCollector) inspectConstruct(n syntaxtree.Node) {
	con := n.Detail().Construct
	if con == nil {
		return
	}
	line := n.Span().StartLine
	switch con.Kind {
	case syntaxtree.ConstructProcessSubst:
		c.addHazard(Hazard{
			Kind:   HazardProcessSubstitution,
			Line:   line,
			Detail: "process substitution <(...) or >(...)",
		})
	case syntaxtree.ConstructParamExpansion:
		if con.HasReplace || con.HasIndir || isObscureExpansionOp(con.Op) {
			c.addHazard(Hazard{
				Kind:   HazardObscureParamExpansion,
				Line:   line,
				Detail: fmt.Sprintf("complex parameter expansion ${%s...}", con.Name),
			})
		}
	case syntaxtree.ConstructImport:
		c.inspectImportConstruct(con.Name, line)
	}
}

func hasXargsParallelFlag(args []string) bool {
	for _, a := range args {
		if a == "-P" || (strings.HasPrefix(a, "-P") && len(a) > 2) || strings.HasPrefix(a, "--max-procs") {
			return true
		}
	}
	return false
}

func (c *treeCollector) checkDenseTextEngine(ctx callContext) {
	for _, arg := range ctx.args {
		if len(arg) >= denseTextEngineMinChars {
			c.addHazard(Hazard{
				Kind:   HazardDenseTextEngine,
				Line:   ctx.line,
				Detail: fmt.Sprintf("dense %s expression (%d chars)", ctx.cmd, len(arg)),
				Reason: hazardRules.shell.denseTextEnginesReason,
			})
			return
		}
	}
}

func isObscureExpansionOp(op string) bool {
	if op == "" {
		return false
	}
	// Standard required-arg (${1:?msg}, ${1?msg}) and default-value (${var:-def}, ${var-def})
	// guards are recommended by command-snippet and are transparent to human reviewers.
	switch op {
	case ":?", "?", ":-", "-":
		return false
	default:
		return true
	}
}

func isShellName(cmd string) bool {
	return hazardRules.shell.shellNames.Has(cmd)
}
