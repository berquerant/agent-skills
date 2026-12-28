package cache

import (
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/snippet"
)

// detectSetAdvisory inspects a cache_set invocation for remote-fetch pipelines
// with downstream local filters (e.g. `sh -c "curl ... | grep ..."`). It is
// strictly non-blocking and returns an empty string when no anti-pattern applies.
func detectSetAdvisory(in SetInput) string {
	if in.Type != "" && in.Type != "command" {
		return ""
	}
	for _, candidate := range extractPipelineCandidates(in.Name, in.Args) {
		if match, ok := snippet.DetectFetchFilterPipeline(candidate, "bash"); ok {
			return snippet.FormatCacheFilterAdvisory(match)
		}
	}
	return ""
}

func extractPipelineCandidates(name string, args []string) []string {
	var candidates []string
	if strings.Contains(name, "|") {
		candidates = append(candidates, name)
	}
	if snippet.IsShellName(name) {
		candidates = append(candidates, extractShellPayloadArgs(args)...)
	}
	if slices.Contains(args, "|") {
		parts := make([]string, 0, len(args)+1)
		parts = append(parts, quoteShellToken(name))
		for _, a := range args {
			if a == "|" {
				parts = append(parts, a)
			} else {
				parts = append(parts, quoteShellToken(a))
			}
		}
		candidates = append(candidates, strings.Join(parts, " "))
	}
	return candidates
}

func quoteShellToken(tok string) string {
	if !strings.ContainsAny(tok, " \t\n'\"") {
		return tok
	}
	return "'" + strings.ReplaceAll(tok, "'", `'\''`) + "'"
}

func extractShellPayloadArgs(args []string) []string {
	var payloads []string
	for i := 0; i < len(args); i++ {
		if isShellExecFlag(args[i]) && i+1 < len(args) {
			payloads = append(payloads, args[i+1])
			i++
			continue
		}
		if strings.Contains(args[i], "|") {
			payloads = append(payloads, args[i])
		}
	}
	return payloads
}

func isShellExecFlag(opt string) bool {
	if opt == "-c" {
		return true
	}
	if !strings.HasPrefix(opt, "-") || strings.HasPrefix(opt, "--") || len(opt) < 2 {
		return false
	}
	return opt[len(opt)-1] == 'c'
}
