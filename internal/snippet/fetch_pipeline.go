package snippet

import (
	"fmt"
	"path/filepath"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
	"github.com/berquerant/agent-skills/internal/syntaxtree/parsers"
)

// FetchFilterPipeline identifies an upstream remote fetch command piped into
// a downstream local filtering/projection command.
type FetchFilterPipeline struct {
	FetchCmd  string
	FilterCmd string
}

// IsShellName reports whether the base name of cmd is a known shell interpreter
// from the embedded hazard rules catalog.
func IsShellName(cmd string) bool {
	return hazardRules.shell.shellNames.Has(filepath.Base(cmd))
}

// DetectFetchFilterPipeline inspects a shell command's AST for pipelines where
// an upstream remote fetch CLI (e.g. curl, gh) feeds into a downstream local
// filter CLI (e.g. grep, jq, tail).
func DetectFetchFilterPipeline(code, lang string) (FetchFilterPipeline, bool) {
	if !IsShellLanguage(lang) {
		return FetchFilterPipeline{}, false
	}
	p, err := parsers.ForLanguage(lang)
	if err != nil {
		return FetchFilterPipeline{}, false
	}
	tree, err := p.Parse(code)
	if err != nil {
		return FetchFilterPipeline{}, false
	}
	return findFetchFilterInNode(tree.Root(), 0)
}

// FormatCacheFilterAdvisory formats an actionable non-blocking advisory
// recommending raw upstream fetch caching over caching a locally filtered pipe.
func FormatCacheFilterAdvisory(match FetchFilterPipeline) string {
	return fmt.Sprintf(
		"Detected downstream local filter (%s) piped from upstream fetch (%s). "+
			"Separate them: cache the raw upstream fetch (%s) via command-cache, "+
			"then filter the cached payload locally so follow-up queries reuse the same cache entry.",
		match.FilterCmd,
		match.FetchCmd,
		match.FetchCmd,
	)
}

func findFetchFilterInNode(n syntaxtree.Node, depth int) (FetchFilterPipeline, bool) {
	if n == nil || depth > maxASTWalkDepth {
		return FetchFilterPipeline{}, false
	}
	if n.Kind() == syntaxtree.KindPipeline {
		if match, ok := matchFetchFilterPipeline(n); ok {
			return match, true
		}
	}
	for _, ch := range n.Children() {
		if match, ok := findFetchFilterInNode(ch, depth+1); ok {
			return match, true
		}
	}
	return FetchFilterPipeline{}, false
}

func matchFetchFilterPipeline(n syntaxtree.Node) (FetchFilterPipeline, bool) {
	children := n.Children()
	if len(children) < 2 {
		return FetchFilterPipeline{}, false
	}
	fetchCmd := ""
	for _, stage := range children {
		cmd := extractStageCommandName(stage, 0)
		if cmd == "" {
			continue
		}
		if fetchCmd == "" {
			if hazardRules.shell.remoteFetchCommands.Has(cmd) {
				fetchCmd = cmd
			}
			continue
		}
		if hazardRules.shell.localFilterCommands.Has(cmd) {
			return FetchFilterPipeline{
				FetchCmd:  fetchCmd,
				FilterCmd: cmd,
			}, true
		}
	}
	return FetchFilterPipeline{}, false
}

func extractStageCommandName(stage syntaxtree.Node, depth int) string {
	if stage == nil || depth > maxASTWalkDepth {
		return ""
	}
	if stage.Kind() == syntaxtree.KindCall {
		if name := effectiveCommandNameFromCall(stage.Detail().Call); name != "" {
			return name
		}
	}
	for _, ch := range stage.Children() {
		if name := extractStageCommandName(ch, depth+1); name != "" {
			return name
		}
	}
	return ""
}

func effectiveCommandNameFromCall(call *syntaxtree.CallDetail) string {
	if call == nil {
		return ""
	}
	args := callArgsWithCallee(call)
	cmdIdx := resolveEffectiveCommandIndex(args)
	if cmdIdx < 0 || cmdIdx >= len(args) || args[cmdIdx].IsDynamic {
		return ""
	}
	return filepath.Base(args[cmdIdx].Value)
}
