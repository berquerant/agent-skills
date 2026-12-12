package snippet

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/guard"
	"github.com/berquerant/agent-skills/mcp/internal/set"
	"mvdan.cc/sh/v3/syntax"
)

// checkDynamicCommand flags shell calls whose executable, inline script payload,
// or multi-action CLI subcommand is supplied via parameter expansion or command substitution.
func (c *astCollector) checkDynamicCommand(call *syntax.CallExpr) {
	// 1. Unwrap transparent wrappers (sudo, env, exec, etc.) to locate the actual command word.
	//    Non-executing lookups such as `command -v` return -1 and exit early.
	cmdIdx := resolveEffectiveCommandIndex(call.Args)
	if cmdIdx < 0 || cmdIdx >= len(call.Args) {
		return
	}
	line := int(call.Pos().Line())
	cmdWord := call.Args[cmdIdx]

	// 2. Reject dynamic command names (e.g. `"$1" status`, `exec "${cmd[@]}"`, `env -S "$1"`).
	if wordHasDynamicExpansion(cmdWord) {
		c.addHazard(Hazard{
			Kind:    HazardDynamicCommand,
			Line:    line,
			Detail:  fmt.Sprintf("dynamic command invocation via %s", wordToString(cmdWord)),
			HighSev: true,
		})
		return
	}

	// 3. Inspect inline interpreter calls (e.g. `bash -c "$1"`, `sudo python3 -c "..."`).
	cmdName := filepath.Base(wordToString(cmdWord))
	c.checkInlineInterpreter(cmdName, cmdIdx, call, line)

	// 4. For known multi-subcommand CLIs (git, gh, kubectl, etc.), skip value-taking flags
	//    and reject dynamic first-level subcommands (e.g. `git -C "$1" "$2"`).
	spec, isMulti := guard.DynamicCommandRules.MultiSubcommandCLIs[cmdName]
	if !isMulti {
		return
	}
	subIdx := resolveSubcommandIndex(cmdName, call.Args, cmdIdx+1, spec.ValueFlags)
	if subIdx < 0 || subIdx >= len(call.Args) {
		return
	}
	subWord := call.Args[subIdx]
	if wordHasDynamicExpansion(subWord) {
		c.addHazard(Hazard{
			Kind:    HazardDynamicCommand,
			Line:    line,
			Detail:  fmt.Sprintf("dynamic subcommand for %s via %s", cmdName, wordToString(subWord)),
			HighSev: true,
		})
		return
	}

	// 5. For CLIs with resource-group subcommands (e.g. `gh pr "$1"`, `aws s3 "$1"`),
	//    also check the second-level action verb.
	c.checkSecondLevelSubcommand(secondLevelCheckInput{
		cmdName:  cmdName,
		firstSub: wordToString(subWord),
		spec:     spec,
		args:     call.Args,
		start:    subIdx + 1,
		line:     line,
	})
}

type secondLevelCheckInput struct {
	cmdName  string
	firstSub string
	spec     guard.MultiSubcommandCLISpec
	args     []*syntax.Word
	start    int
	line     int
}

func (c *astCollector) checkSecondLevelSubcommand(in secondLevelCheckInput) {
	if !in.spec.AnyTwoLevel && !in.spec.TwoLevelGroups.Has(in.firstSub) {
		return
	}
	sub2Idx := resolveSubcommandIndex("", in.args, in.start, in.spec.ValueFlags)
	if sub2Idx < 0 || sub2Idx >= len(in.args) {
		return
	}
	if wordHasDynamicExpansion(in.args[sub2Idx]) {
		c.addHazard(Hazard{
			Kind:    HazardDynamicCommand,
			Line:    in.line,
			Detail:  fmt.Sprintf("dynamic subcommand for %s %s via %s", in.cmdName, in.firstSub, wordToString(in.args[sub2Idx])),
			HighSev: true,
		})
	}
}

func resolveEffectiveCommandIndex(args []*syntax.Word) int {
	for i := 0; i < len(args); i++ {
		if wordHasDynamicExpansion(args[i]) {
			return i
		}
		w := filepath.Base(wordToString(args[i]))
		valueOpts, isWrapper := guard.DynamicCommandRules.TransparentWrappers[w]
		if !isWrapper {
			return i
		}
		nextIdx, stop := skipWrapperOptions(w, valueOpts, args, i)
		if stop {
			return nextIdx
		}
		i = nextIdx
	}
	return -1
}

func skipWrapperOptions(wrapper string, valueOpts set.Set[string], args []*syntax.Word, idx int) (int, bool) {
	for idx+1 < len(args) {
		next := wordToString(args[idx+1])
		if next == "--" {
			return idx + 1, false
		}
		if wrapper == "command" && isCommandLookupFlag(next) {
			return -1, true
		}
		if wrapper == "env" && isEnvSplitStringFlag(next) {
			return resolveEnvSplitStringTarget(next, idx+1, len(args)), true
		}
		if strings.HasPrefix(next, "-") {
			idx++
			if !strings.Contains(next, "=") && valueOpts.Has(next) && idx+1 < len(args) {
				idx++
			}
			continue
		}
		if wrapper == "env" && strings.Contains(next, "=") {
			idx++
			continue
		}
		break
	}
	return idx, false
}

func isEnvSplitStringFlag(opt string) bool {
	return opt == "-S" || opt == "--split-string" || strings.HasPrefix(opt, "--split-string=")
}

func resolveEnvSplitStringTarget(opt string, optIdx, total int) int {
	if strings.HasPrefix(opt, "--split-string=") {
		return optIdx
	}
	if optIdx+1 < total {
		return optIdx + 1
	}
	return -1
}

func resolveSubcommandIndex(cmdName string, args []*syntax.Word, start int, valueFlags set.Set[string]) int {
	for i := start; i < len(args); i++ {
		raw := wordToString(args[i])
		if raw == "--" {
			return -1
		}
		if cmdName == "cargo" && strings.HasPrefix(raw, "+") && !wordHasDynamicExpansion(args[i]) {
			continue
		}
		if strings.HasPrefix(raw, "-") {
			if !strings.Contains(raw, "=") && valueFlags.Has(raw) && i+1 < len(args) {
				i++
			}
			continue
		}
		return i
	}
	return -1
}

func wordHasDynamicExpansion(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(node syntax.Node) bool {
		if found {
			return false
		}
		switch node.(type) {
		case *syntax.ParamExp, *syntax.CmdSubst:
			found = true
			return false
		}
		return true
	})
	return found
}

func isCommandLookupFlag(opt string) bool {
	if !strings.HasPrefix(opt, "-") || strings.HasPrefix(opt, "--") || len(opt) < 2 {
		return false
	}
	return strings.ContainsAny(opt[1:], "vV")
}

func isInlineExecFlag(opt string) bool {
	if opt == "-c" || opt == "-e" {
		return true
	}
	if !strings.HasPrefix(opt, "-") || strings.HasPrefix(opt, "--") || len(opt) < 2 {
		return false
	}
	last := opt[len(opt)-1]
	return last == 'c' || last == 'e'
}

func (c *astCollector) checkInlineInterpreter(cmdName string, cmdIdx int, call *syntax.CallExpr, line int) {
	if !slices.Contains(guard.DynamicCommandRules.InlineInterpreters, cmdName) {
		return
	}
	for i := cmdIdx + 1; i < len(call.Args)-1; i++ {
		flag := wordToString(call.Args[i])
		if !isInlineExecFlag(flag) {
			continue
		}
		payloadWord := call.Args[i+1]
		payloadStr := wordToString(payloadWord)
		if wordHasDynamicExpansion(payloadWord) {
			c.addHazard(Hazard{
				Kind:    HazardDynamicCommand,
				Line:    line,
				Detail:  fmt.Sprintf("dynamic %s %s script via %s", cmdName, flag, payloadStr),
				HighSev: true,
			})
			return
		}
		if isComplexInlinePayload(payloadStr) {
			c.addHazard(Hazard{
				Kind:   HazardInlineInterpreter,
				Line:   line,
				Detail: fmt.Sprintf("inline %s %s script (%d chars)", cmdName, flag, len(payloadStr)),
			})
			return
		}
	}
}

func isComplexInlinePayload(payload string) bool {
	if len(payload) >= inlinePayloadMinChars ||
		strings.Contains(payload, ";") ||
		strings.Contains(payload, "\n") ||
		strings.Contains(payload, "import ") ||
		strings.Contains(payload, "require(") ||
		strings.Contains(payload, `\"`) ||
		strings.Contains(payload, `\'`) {
		return true
	}
	padded := " " + payload + " "
	for _, kw := range []string{" for ", " while ", " if ", " elif ", " else "} {
		if strings.Contains(padded, kw) {
			return true
		}
	}
	return false
}
