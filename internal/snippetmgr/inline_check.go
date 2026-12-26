package snippetmgr

import (
	"fmt"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/snippet"
)

// Inline command avoidance thresholds matching the command-snippet skill specification.
const (
	maxInlineChars       = 120
	maxInlineLines       = 3
	maxInlineChainedCmds = 4
)

// CheckInline evaluates an inline command against objective structural thresholds
// (character length, line count, chained command count) and delegates syntax-tree
// complexity and hazard analysis to snippet.Analyze for supported languages.
func CheckInline(in CheckInlineInput) (CheckInlineOutput, error) {
	langSpec, err := NormalizeLanguage(in.Language)
	if err != nil {
		return CheckInlineOutput{}, err
	}
	lang := langSpec.Name

	if len(in.Command) > MaxInlineCommandBytes {
		return CheckInlineOutput{}, fmt.Errorf("inline command exceeds max size %d bytes", MaxInlineCommandBytes)
	}

	cmd := strings.TrimSpace(in.Command)
	if cmd == "" {
		return CheckInlineOutput{
			ShouldExtract:     false,
			Reasons:           []string{},
			SuggestedLanguage: lang,
		}, nil
	}

	charCount := len(cmd)
	lineCount := countNonEmptyLines(cmd)
	reasons := []string{}
	if charCount >= maxInlineChars {
		reasons = append(reasons, fmt.Sprintf("character length %d >= %d", charCount, maxInlineChars))
	}
	if lineCount >= maxInlineLines {
		reasons = append(reasons, fmt.Sprintf("line count %d >= %d (multi-line)", lineCount, maxInlineLines))
	}

	audit, chained, reasons := evaluateInlineAudit(cmd, lang, reasons)
	out := CheckInlineOutput{
		ShouldExtract:     len(reasons) > 0,
		Reasons:           reasons,
		CharCount:         charCount,
		LineCount:         lineCount,
		ChainedCommands:   chained,
		SuggestedLanguage: lang,
		Audit:             audit,
	}
	if out.ShouldExtract && audit.Level < snippet.LevelComplex {
		out.LightweightHint = fmt.Sprintf("If strictly read-only and local, consider splitting into simple <%d-char commands first; otherwise create a snippet.", maxInlineChars)
	}
	if match, ok := snippet.DetectFetchFilterPipeline(cmd, lang); ok {
		out.CacheHint = snippet.FormatCacheFilterAdvisory(match)
	}
	return out, nil
}

func evaluateInlineAudit(cmd, lang string, reasons []string) (snippet.AuditReport, int, []string) {
	audit := snippet.Analyze(cmd, lang)
	if !audit.OK {
		reasons = appendUnique(reasons, fmt.Sprintf("syntax analysis failed: %s", audit.ParseError))
	} else if audit.Level >= snippet.LevelComplex {
		for _, d := range audit.Drivers {
			reasons = appendUnique(reasons, fmt.Sprintf("complexity Level %d (%s): %s", audit.Level, audit.Rating, d))
		}
	}

	chained := 0
	if snippet.IsShellLanguage(lang) {
		chained = countHeuristicChains(cmd)
		if audit.Confidence == snippet.ConfidenceAST {
			chained = audit.Metrics.CommandCount
		}
		if chained >= maxInlineChainedCmds {
			reasons = appendUnique(reasons, fmt.Sprintf("chained commands %d >= %d", chained, maxInlineChainedCmds))
		}
	}
	return audit, chained, reasons
}

func countNonEmptyLines(s string) int {
	count := 0
	for line := range strings.SplitSeq(s, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

func countHeuristicChains(cmd string) int {
	orCount := strings.Count(cmd, "||")
	pipeCount := strings.Count(cmd, "|") - 2*orCount
	return 1 + strings.Count(cmd, "&&") + orCount + pipeCount + strings.Count(cmd, ";")
}

func appendUnique(dst []string, item string) []string {
	if slices.Contains(dst, item) {
		return dst
	}
	return append(dst, item)
}
