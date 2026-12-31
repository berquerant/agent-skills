package snippet

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/set"
	"github.com/berquerant/agent-skills/internal/syntaxtree"
)

// inlinePayloadMinChars flags static inline -c/-e payloads >= 50 chars as complex enough to extract.
const inlinePayloadMinChars = 50

func callArgsWithCallee(call *syntaxtree.CallDetail) []syntaxtree.ArgInfo {
	if call == nil {
		return nil
	}
	args := make([]syntaxtree.ArgInfo, 0, 1+len(call.Args))
	args = append(args, syntaxtree.ArgInfo{
		Value:     call.Name,
		IsDynamic: call.IsDynamicCallee,
	})
	args = append(args, call.Args...)
	return args
}

// checkDynamicCommand flags calls whose executable, inline script payload,
// or multi-action CLI subcommand is supplied dynamically.
func (c *treeCollector) checkDynamicCommand(args []syntaxtree.ArgInfo, cmdIdx, line int) {
	if cmdIdx < 0 || cmdIdx >= len(args) {
		return
	}
	cmdArg := args[cmdIdx]

	// 1. Reject dynamic command names (e.g. `"$1" status`, `exec "${cmd[@]}"`, `env -S "$1"`).
	if cmdArg.IsDynamic {
		c.addHazard(Hazard{
			Kind:    HazardDynamicCommand,
			Line:    line,
			Detail:  fmt.Sprintf("dynamic command invocation via %s", cmdArg.Value),
			HighSev: true,
		})
		return
	}

	// 2. Inspect inline interpreter calls (e.g. `bash -c "$1"`, `sudo python3 -c "..."`).
	cmdName := filepath.Base(cmdArg.Value)
	c.checkInlineInterpreter(cmdName, cmdIdx, args, line)

	// 3. For known multi-subcommand CLIs (git, gh, kubectl, etc.), skip value-taking flags
	//    and reject dynamic first-level subcommands (e.g. `git -C "$1" "$2"`).
	spec, isMulti := guard.DynamicCommandRules.MultiSubcommandCLIs[cmdName]
	if !isMulti {
		return
	}
	subIdx := resolveSubcommandIndex(cmdName, args, cmdIdx+1, spec.ValueFlags)
	if subIdx < 0 || subIdx >= len(args) {
		return
	}
	subArg := args[subIdx]
	if subArg.IsDynamic {
		c.addHazard(Hazard{
			Kind:    HazardDynamicCommand,
			Line:    line,
			Detail:  fmt.Sprintf("dynamic subcommand for %s via %s", cmdName, subArg.Value),
			HighSev: true,
		})
		return
	}

	// 4. For CLIs with resource-group subcommands (e.g. `gh pr "$1"`, `aws s3 "$1"`),
	//    also check the second-level action verb.
	c.checkSecondLevelSubcommand(secondLevelCheckInput{
		cmdName:  cmdName,
		firstSub: subArg.Value,
		spec:     spec,
		args:     args,
		start:    subIdx + 1,
		line:     line,
	})
}

type secondLevelCheckInput struct {
	cmdName  string
	firstSub string
	spec     guard.MultiSubcommandCLISpec
	args     []syntaxtree.ArgInfo
	start    int
	line     int
}

func (c *treeCollector) checkSecondLevelSubcommand(in secondLevelCheckInput) {
	if !in.spec.AnyTwoLevel && !in.spec.TwoLevelGroups.Has(in.firstSub) {
		return
	}
	sub2Idx := resolveSubcommandIndex("", in.args, in.start, in.spec.ValueFlags)
	if sub2Idx < 0 || sub2Idx >= len(in.args) {
		return
	}
	if in.args[sub2Idx].IsDynamic {
		c.addHazard(Hazard{
			Kind:    HazardDynamicCommand,
			Line:    in.line,
			Detail:  fmt.Sprintf("dynamic subcommand for %s %s via %s", in.cmdName, in.firstSub, in.args[sub2Idx].Value),
			HighSev: true,
		})
	}
}

// resolveEffectiveCommandIndex iteratively unwraps transparent command wrappers
// (such as env, sudo, command, and exec) and their options to find the index of
// the actual executable being invoked, or returns -1 if none (e.g., `command -v`).
func resolveEffectiveCommandIndex(args []syntaxtree.ArgInfo) int {
	for i := 0; i < len(args); i++ {
		if args[i].IsDynamic {
			return i
		}
		w := filepath.Base(args[i].Value)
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

// skipWrapperOptions advances past wrapper flags and assignments.
// When stop is true, the returned index is the final resolved command index (or -1 to abort).
func skipWrapperOptions(wrapper string, valueOpts set.Set[string], args []syntaxtree.ArgInfo, idx int) (int, bool) {
	for idx+1 < len(args) {
		next := args[idx+1].Value
		if next == "--" {
			return idx + 1, false
		}
		if targetIdx, handled := handleWrapperSpecialOption(wrapper, next, idx+1, len(args)); handled {
			return targetIdx, true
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

func handleWrapperSpecialOption(wrapper, opt string, optIdx, total int) (int, bool) {
	if wrapper == "command" && isCommandLookupFlag(opt) {
		return -1, true
	}
	if wrapper == "env" && isEnvSplitStringFlag(opt) {
		return resolveEnvSplitStringTarget(opt, optIdx, total), true
	}
	return 0, false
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

// resolveSubcommandIndex advances past leading flags (skipping the argument of
// known value-taking flags and static `cargo +toolchain` overrides) to locate
// the first positional subcommand verb, stopping at `--`.
func resolveSubcommandIndex(cmdName string, args []syntaxtree.ArgInfo, start int, valueFlags set.Set[string]) int {
	for i := start; i < len(args); i++ {
		raw := args[i].Value
		if raw == "--" {
			return -1
		}
		if cmdName == "cargo" && strings.HasPrefix(raw, "+") && !args[i].IsDynamic {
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

func isCommandLookupFlag(opt string) bool {
	if !strings.HasPrefix(opt, "-") || strings.HasPrefix(opt, "--") || len(opt) < 2 {
		return false
	}
	return strings.ContainsAny(opt[1:], "vV")
}

// shortFlagTokenBytes is the byte length of a single-letter short flag token (e.g. "-c", "-e").
const shortFlagTokenBytes = 2

// longExecMatch captures a matched long inline-execution flag and an optional '=' value.
type longExecMatch struct {
	flagName  string
	inlineVal string
	hasInline bool
}

// inlinePayloadMatch captures a matched inline-execution flag, its script argument,
// and the last argument index consumed from the call's argument slice.
type inlinePayloadMatch struct {
	flagName string
	payload  syntaxtree.ArgInfo
	nextIdx  int
}

func isShortFlagToken(opt string) bool {
	return strings.HasPrefix(opt, "-") && !strings.HasPrefix(opt, "--") && len(opt) >= shortFlagTokenBytes
}

func matchLongExecFlag(spec guard.InlineInterpreterSpec, flag string) (longExecMatch, bool) {
	if !strings.HasPrefix(flag, "--") || spec.LongFlags.Len() == 0 {
		return longExecMatch{}, false
	}
	if spec.LongFlags.Has(flag) {
		return longExecMatch{flagName: flag}, true
	}
	if eqIdx := strings.IndexByte(flag, '='); eqIdx > 0 {
		name := flag[:eqIdx]
		if spec.LongFlags.Has(name) {
			return longExecMatch{flagName: name, inlineVal: flag[eqIdx+1:], hasInline: true}, true
		}
	}
	return longExecMatch{}, false
}

func matchShortExecFlag(spec guard.InlineInterpreterSpec, opt string) bool {
	if !isShortFlagToken(opt) {
		return false
	}
	if spec.MatchShortAnywhere {
		for _, r := range opt[1:] {
			if spec.ShortFlags.Has(string(r)) {
				return true
			}
		}
		return false
	}
	return spec.ShortFlags.Has(opt[len(opt)-1:])
}

func (c *treeCollector) checkInlineInterpreter(cmdName string, cmdIdx int, args []syntaxtree.ArgInfo, line int) {
	spec, ok := guard.DynamicCommandRules.InlineInterpreters[cmdName]
	if !ok {
		return
	}
	for i := cmdIdx + 1; i < len(args); i++ {
		if args[i].Value == "--" {
			return
		}
		match, matched := matchInlinePayload(spec, args, i)
		if !matched {
			continue
		}
		if c.recordInlinePayload(cmdName, match.flagName, match.payload, line) {
			return
		}
		i = match.nextIdx
	}
}

func matchInlinePayload(spec guard.InlineInterpreterSpec, args []syntaxtree.ArgInfo, idx int) (inlinePayloadMatch, bool) {
	flag := args[idx].Value
	if m, matched := matchLongExecFlag(spec, flag); matched {
		if m.hasInline {
			return inlinePayloadMatch{
				flagName: m.flagName,
				payload:  syntaxtree.ArgInfo{Value: m.inlineVal, IsDynamic: args[idx].IsDynamic},
				nextIdx:  idx,
			}, true
		}
		if idx+1 < len(args) {
			return inlinePayloadMatch{flagName: m.flagName, payload: args[idx+1], nextIdx: idx + 1}, true
		}
		return inlinePayloadMatch{}, false
	}
	if spec.AllowAttached && isAttachedShortExecFlag(spec, flag) {
		return inlinePayloadMatch{
			flagName: flag[:shortFlagTokenBytes],
			payload:  syntaxtree.ArgInfo{Value: flag[shortFlagTokenBytes:], IsDynamic: args[idx].IsDynamic},
			nextIdx:  idx,
		}, true
	}
	if !matchShortExecFlag(spec, flag) {
		return inlinePayloadMatch{}, false
	}
	payloadIdx := idx + 1
	if spec.AllowDoubleDashAfterFlag && payloadIdx < len(args) && args[payloadIdx].Value == "--" {
		payloadIdx++
	}
	if payloadIdx >= len(args) {
		return inlinePayloadMatch{}, false
	}
	return inlinePayloadMatch{flagName: flag, payload: args[payloadIdx], nextIdx: payloadIdx}, true
}

func isAttachedShortExecFlag(spec guard.InlineInterpreterSpec, flag string) bool {
	// Require at least one payload byte immediately following the "-<flag>" prefix.
	return isShortFlagToken(flag) && len(flag) > shortFlagTokenBytes && spec.ShortFlags.Has(flag[1:shortFlagTokenBytes])
}

func (c *treeCollector) recordInlinePayload(cmdName, flag string, payloadArg syntaxtree.ArgInfo, line int) bool {
	if payloadArg.IsDynamic {
		c.addHazard(Hazard{
			Kind:    HazardDynamicCommand,
			Line:    line,
			Detail:  fmt.Sprintf("dynamic %s %s script via %s", cmdName, flag, payloadArg.Value),
			HighSev: true,
		})
		return true
	}
	if isComplexInlinePayload(payloadArg.Value) {
		c.addHazard(Hazard{
			Kind:   HazardInlineInterpreter,
			Line:   line,
			Detail: fmt.Sprintf("inline %s %s script (%d chars)", cmdName, flag, len(payloadArg.Value)),
		})
	}
	return false
}

func isComplexInlinePayload(payload string) bool {
	if len(payload) >= inlinePayloadMinChars {
		return true
	}
	for _, tok := range hazardRules.shell.inlineScriptComplexTokens {
		if strings.Contains(payload, tok) {
			return true
		}
	}
	padded := " " + payload + " "
	for _, kw := range hazardRules.shell.inlineScriptControlKeywords {
		if strings.Contains(padded, kw) {
			return true
		}
	}
	return false
}
