package snippet

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

const denseTextEngineMinChars = 40

func (c *astCollector) inspectBinaryCmd(b *syntax.BinaryCmd, depth int) bool {
	switch b.Op {
	case syntax.AndStmt, syntax.OrStmt:
		c.metrics.BranchCount++
	case syntax.Pipe, syntax.PipeAll:
		pipeLen, rhsCmd := measurePipeline(b)
		if pipeLen > c.metrics.MaxPipelineLength {
			c.metrics.MaxPipelineLength = pipeLen
		}
		if isShellName(rhsCmd) {
			c.addHazard(Hazard{
				Kind:    HazardPipeToShell,
				Line:    int(b.Pos().Line()),
				Detail:  fmt.Sprintf("pipeline into shell (%s)", rhsCmd),
				HighSev: true,
			})
		}
	}
	c.walkFile(b.X, depth)
	c.walkFile(b.Y, depth)
	return false
}

func measurePipeline(b *syntax.BinaryCmd) (int, string) {
	pipes := 0
	var curr syntax.Node = b
	shellTarget := ""
	for {
		bin, ok := curr.(*syntax.BinaryCmd)
		if !ok || (bin.Op != syntax.Pipe && bin.Op != syntax.PipeAll) {
			break
		}
		pipes++
		if shellTarget == "" {
			if target := extractShellTarget(bin.Y); target != "" {
				shellTarget = target
			}
		}
		curr = bin.X.Cmd
	}
	return pipes, shellTarget
}

func extractShellTarget(stmt *syntax.Stmt) string {
	if stmt == nil {
		return ""
	}
	call, ok := stmt.Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) == 0 {
		return ""
	}
	cmdIdx := resolveEffectiveCommandIndex(call.Args)
	if cmdIdx < 0 || cmdIdx >= len(call.Args) {
		return ""
	}
	w := filepath.Base(wordToString(call.Args[cmdIdx]))
	if isShellName(w) {
		return w
	}
	return ""
}

type callContext struct {
	cmd  string
	args []string
	line int
}

func (c *astCollector) inspectCallExpr(call *syntax.CallExpr) {
	if len(call.Args) == 0 {
		return
	}
	c.metrics.CommandCount++
	words := make([]string, 0, len(call.Args))
	for _, w := range call.Args {
		words = append(words, wordToString(w))
	}
	effectiveIdx := resolveEffectiveCommandIndex(call.Args)
	c.checkDynamicCommand(call, effectiveIdx)

	cmdIdx := effectiveIdx
	if cmdIdx < 0 || cmdIdx >= len(words) {
		cmdIdx = 0
	}
	ctx := callContext{
		cmd:  filepath.Base(words[cmdIdx]),
		args: words[cmdIdx+1:],
		line: int(call.Pos().Line()),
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
	case "awk", "sed", "perl", "jq":
		c.checkDenseTextEngine(ctx)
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

func (c *astCollector) checkDenseTextEngine(ctx callContext) {
	for _, arg := range ctx.args {
		if len(arg) >= denseTextEngineMinChars {
			c.addHazard(Hazard{
				Kind:   HazardDenseTextEngine,
				Line:   ctx.line,
				Detail: fmt.Sprintf("dense %s expression (%d chars)", ctx.cmd, len(arg)),
			})
			return
		}
	}
}

func (c *astCollector) inspectParamExp(pe *syntax.ParamExp) {
	if pe.Param == nil {
		return
	}
	if n, err := strconv.Atoi(pe.Param.Value); err == nil && n > c.metrics.MaxPositionalArg {
		c.metrics.MaxPositionalArg = n
	}
	if pe.Repl != nil || pe.Excl || isObscureExpansion(pe.Exp) {
		c.addHazard(Hazard{
			Kind:   HazardObscureParamExpansion,
			Line:   int(pe.Pos().Line()),
			Detail: fmt.Sprintf("complex parameter expansion ${%s...}", pe.Param.Value),
		})
	}
}

func isObscureExpansion(exp *syntax.Expansion) bool {
	if exp == nil {
		return false
	}
	// Standard required-arg (${1:?msg}, ${1?msg}) and default-value (${var:-def}, ${var-def})
	// guards are recommended by command-snippet and are transparent to human reviewers.
	switch exp.Op.String() {
	case ":?", "?", ":-", "-":
		return false
	default:
		return true
	}
}

func wordToString(w *syntax.Word) string {
	var b strings.Builder
	printer := syntax.NewPrinter()
	_ = printer.Print(&b, w)
	s := strings.TrimSpace(b.String())
	s = strings.TrimPrefix(strings.TrimPrefix(s, `"`), `'`)
	s = strings.TrimSuffix(strings.TrimSuffix(s, `"`), `'`)
	return s
}

func isShellName(cmd string) bool {
	switch cmd {
	case "sh", "bash", "zsh", "mksh", "dash", "ksh":
		return true
	default:
		return false
	}
}
