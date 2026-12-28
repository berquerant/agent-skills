package cache

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Bounds for cache_search keep bounded slices and regex matches well inside default MCP output
// caps (32 KiB) and LLM context windows while allowing callers to inspect large cached outputs.
const (
	defaultSearchMaxLines         = 100
	maxSearchLines                = 500
	defaultSearchMaxMatches       = 50
	maxSearchMatches              = 200
	maxSearchContextLines         = 20
	maxSearchLineBytes            = 2000
	maxSearchResultBytes          = 24 * 1024
	searchJSONObjectOverheadBytes = 64 // Estimated per-entry JSON key/delimiter overhead for budget accounting.
)

// SearchInput holds parameters for cache_search.
type SearchInput struct {
	Key          string   `json:"key,omitempty" jsonschema:"Cache key (optionally including @<version>)"`
	Version      *int     `json:"version,omitempty" jsonschema:"Target version number (integer >= 1)"`
	Type         string   `json:"type,omitempty" jsonschema:"Invocation type ('command', 'mcp', etc.)"`
	Name         string   `json:"name,omitempty" jsonschema:"Command or tool name"`
	Args         []string `json:"args,omitempty" jsonschema:"Ordered list of command or tool arguments"`
	Dir          string   `json:"dir,omitempty" jsonschema:"Working directory of the invocation"`
	Stdin        *string  `json:"stdin,omitempty" jsonschema:"Standard input string if provided"`
	Stream       string   `json:"stream,omitempty" jsonschema:"Target stream to search ('stdout' default, or 'stderr')"`
	Pattern      string   `json:"pattern,omitempty" jsonschema:"Optional Go RE2 regex pattern; omit to slice lines from start_line"`
	IgnoreCase   bool     `json:"ignore_case,omitempty" jsonschema:"When true, match pattern case-insensitively"`
	ContextLines int      `json:"context_lines,omitempty" jsonschema:"Number of context lines before and after each regex match (0-20)"`
	StartLine    int      `json:"start_line,omitempty" jsonschema:"1-based starting line number (default 1)"`
	MaxLines     int      `json:"max_lines,omitempty" jsonschema:"Maximum lines to return in slice mode when pattern is empty (default 100, max 500)"`
	MaxMatches   int      `json:"max_matches,omitempty" jsonschema:"Maximum regex matches to return when pattern is set (default 50, max 200)"`
}

func (in SearchInput) toQueryInput() QueryInput {
	return QueryInput{
		Key:     in.Key,
		Version: in.Version,
		Type:    in.Type,
		Name:    in.Name,
		Args:    in.Args,
		Dir:     in.Dir,
		Stdin:   in.Stdin,
	}
}

// SearchContextLine represents a neighboring context line around a match.
type SearchContextLine struct {
	LineNumber int    `json:"line_number"`
	Line       string `json:"line"`
}

// SearchMatch represents a single matched or sliced line from a cached stream.
type SearchMatch struct {
	LineNumber int                 `json:"line_number"`
	Line       string              `json:"line"`
	Before     []SearchContextLine `json:"before,omitempty"`
	After      []SearchContextLine `json:"after,omitempty"`
}

// SearchOutput is the typed output struct for cache_search.
type SearchOutput struct {
	Hit          bool          `json:"hit"`
	Key          string        `json:"key,omitempty"`
	Version      *int          `json:"version,omitempty"`
	Stream       string        `json:"stream,omitempty"`
	TotalLines   int           `json:"total_lines,omitempty"`
	TotalBytes   int           `json:"total_bytes,omitempty"`
	MatchedCount int           `json:"matched_count"`
	Truncated    bool          `json:"truncated,omitempty"`
	Matches      []SearchMatch `json:"matches"`
	Reason       string        `json:"reason,omitempty"`
	Error        string        `json:"error,omitempty"`
	Message      string        `json:"message,omitempty"`
}

type normalizedSearchOpts struct {
	stream       string
	re           *regexp.Regexp
	contextLines int
	startLine    int
	maxLines     int
	maxMatches   int
}

// Search queries a cached entry's stdout or stderr by RE2 regex or line slice
// without returning the entire payload.
func (s *Service) Search(in SearchInput) SearchOutput {
	opts, errOut := normalizeSearchOpts(in)
	if errOut != nil {
		return *errOut
	}

	getOut := s.Get(in.toQueryInput())
	if !getOut.Hit || getOut.Data == nil {
		return SearchOutput{
			Hit:     false,
			Key:     getOut.Key,
			Version: getOut.Version,
			Stream:  opts.stream,
			Matches: []SearchMatch{},
			Reason:  getOut.Reason,
			Error:   getOut.Error,
			Message: getOut.Message,
		}
	}

	payload := getOut.Data.Stdout
	if opts.stream == "stderr" {
		payload = getOut.Data.Stderr
	}
	lines := splitPayloadLines(payload)
	matches, totalMatched, truncated := executeLineSearch(lines, opts)

	return SearchOutput{
		Hit:          true,
		Key:          getOut.Key,
		Version:      getOut.Version,
		Stream:       opts.stream,
		TotalLines:   len(lines),
		TotalBytes:   len(payload),
		MatchedCount: totalMatched,
		Truncated:    truncated,
		Matches:      matches,
	}
}

func normalizeSearchOpts(in SearchInput) (normalizedSearchOpts, *SearchOutput) {
	stream := in.Stream
	if stream == "" {
		stream = "stdout"
	}
	if stream != "stdout" && stream != "stderr" {
		msg := fmt.Sprintf("invalid stream %q: must be 'stdout' or 'stderr'", stream)
		return normalizedSearchOpts{}, &SearchOutput{
			Hit:     false,
			Matches: []SearchMatch{},
			Reason:  "invalid_stream",
			Error:   msg,
			Message: msg,
		}
	}

	var re *regexp.Regexp
	if in.Pattern != "" {
		expr := in.Pattern
		if in.IgnoreCase {
			expr = "(?i)" + expr
		}
		compiled, err := regexp.Compile(expr)
		if err != nil {
			msg := fmt.Sprintf("invalid pattern: %v", err)
			return normalizedSearchOpts{}, &SearchOutput{
				Hit:     false,
				Stream:  stream,
				Matches: []SearchMatch{},
				Reason:  "invalid_pattern",
				Error:   msg,
				Message: msg,
			}
		}
		re = compiled
	}

	return normalizedSearchOpts{
		stream:       stream,
		re:           re,
		contextLines: clampInt(in.ContextLines, 0, maxSearchContextLines),
		startLine:    max(1, in.StartLine),
		maxLines:     clampDefault(in.MaxLines, defaultSearchMaxLines, maxSearchLines),
		maxMatches:   clampDefault(in.MaxMatches, defaultSearchMaxMatches, maxSearchMatches),
	}, nil
}

func executeLineSearch(lines []string, opts normalizedSearchOpts) ([]SearchMatch, int, bool) {
	if opts.startLine > len(lines) {
		return []SearchMatch{}, 0, false
	}
	if opts.re == nil {
		return sliceLines(lines, opts.startLine, opts.maxLines)
	}
	return regexSearchLines(lines, opts)
}

func estimateJSONStringBytes(s string) int {
	// Account for quotes, backslashes, newlines, control chars, and encoding/json HTML escapes (<, >, &).
	extra := 0
	for i := range len(s) {
		b := s[i]
		if b == '"' || b == '\\' || b == '\n' || b == '\r' || b == '\t' {
			extra++
		} else if b < 0x20 || b == '<' || b == '>' || b == '&' {
			extra += 5 // \u00XX
		}
	}
	return len(s) + extra
}

func sliceLines(lines []string, startLine, maxLines int) ([]SearchMatch, int, bool) {
	startIdx := startLine - 1
	endIdx := min(len(lines), startIdx+maxLines)
	truncated := endIdx < len(lines)
	matches := make([]SearchMatch, 0, endIdx-startIdx)
	usedBytes := 0
	for i := startIdx; i < endIdx; i++ {
		text, lineClipped := clipLineBytes(lines[i], maxSearchLineBytes)
		if lineClipped {
			truncated = true
		}
		escapedLen := estimateJSONStringBytes(text) + searchJSONObjectOverheadBytes
		if len(matches) > 0 && usedBytes+escapedLen > maxSearchResultBytes {
			truncated = true
			break
		}
		usedBytes += escapedLen
		matches = append(matches, SearchMatch{
			LineNumber: i + 1,
			Line:       text,
		})
	}
	return matches, len(matches), truncated
}

func regexSearchLines(lines []string, opts normalizedSearchOpts) ([]SearchMatch, int, bool) {
	matches := []SearchMatch{}
	totalMatched := 0
	truncated := false
	budgetExhausted := false
	usedBytes := 0

	for i := opts.startLine - 1; i < len(lines); i++ {
		if !opts.re.MatchString(lines[i]) {
			continue
		}
		totalMatched++
		if len(matches) >= opts.maxMatches || budgetExhausted {
			truncated = true
			continue
		}
		m, matchBytes, clipped := buildRegexMatch(lines, i, opts.contextLines)
		if len(matches) > 0 && usedBytes+matchBytes > maxSearchResultBytes {
			truncated = true
			budgetExhausted = true
			continue
		}
		if clipped {
			truncated = true
		}
		usedBytes += matchBytes
		matches = append(matches, m)
	}
	return matches, totalMatched, truncated
}

type contextCollectSpec struct {
	lines        []string
	matchIdx     int
	contextLines int
	budgetBytes  int
}

func buildRegexMatch(lines []string, idx, contextLines int) (SearchMatch, int, bool) {
	lineText, clipped := clipLineBytes(lines[idx], maxSearchLineBytes)
	totalBytes := estimateJSONStringBytes(lineText) + searchJSONObjectOverheadBytes
	m := SearchMatch{
		LineNumber: idx + 1,
		Line:       lineText,
	}
	if contextLines <= 0 {
		return m, totalBytes, clipped
	}

	remaining := maxSearchResultBytes - totalBytes
	if remaining <= 0 {
		return m, totalBytes, true
	}

	before, beforeBytes, beforeClipped := collectContextBefore(contextCollectSpec{
		lines:        lines,
		matchIdx:     idx,
		contextLines: contextLines,
		budgetBytes:  remaining / 2,
	})
	m.Before = before
	totalBytes += beforeBytes
	clipped = clipped || beforeClipped

	after, afterBytes, afterClipped := collectContextAfter(contextCollectSpec{
		lines:        lines,
		matchIdx:     idx,
		contextLines: contextLines,
		budgetBytes:  maxSearchResultBytes - totalBytes,
	})
	m.After = after
	totalBytes += afterBytes
	clipped = clipped || afterClipped

	return m, totalBytes, clipped
}

func collectContextBefore(spec contextCollectSpec) ([]SearchContextLine, int, bool) {
	beforeStart := max(0, spec.matchIdx-spec.contextLines)
	var before []SearchContextLine
	usedBytes := 0
	clipped := false
	// Collect from nearest preceding line outward so tight budgets keep closest context.
	for b := spec.matchIdx - 1; b >= beforeStart; b-- {
		t, c := clipLineBytes(spec.lines[b], maxSearchLineBytes)
		entryBytes := estimateJSONStringBytes(t) + searchJSONObjectOverheadBytes
		if usedBytes+entryBytes > spec.budgetBytes {
			clipped = true
			break
		}
		clipped = clipped || c
		usedBytes += entryBytes
		before = append(before, SearchContextLine{LineNumber: b + 1, Line: t})
	}
	slices.Reverse(before)
	return before, usedBytes, clipped
}

func collectContextAfter(spec contextCollectSpec) ([]SearchContextLine, int, bool) {
	afterEnd := min(len(spec.lines)-1, spec.matchIdx+spec.contextLines)
	var after []SearchContextLine
	usedBytes := 0
	clipped := false
	for a := spec.matchIdx + 1; a <= afterEnd; a++ {
		t, c := clipLineBytes(spec.lines[a], maxSearchLineBytes)
		entryBytes := estimateJSONStringBytes(t) + searchJSONObjectOverheadBytes
		if usedBytes+entryBytes > spec.budgetBytes {
			clipped = true
			break
		}
		clipped = clipped || c
		usedBytes += entryBytes
		after = append(after, SearchContextLine{LineNumber: a + 1, Line: t})
	}
	return after, usedBytes, clipped
}

func splitPayloadLines(payload string) []string {
	if payload == "" {
		return []string{}
	}
	trimmed := strings.TrimSuffix(payload, "\n")
	return strings.Split(trimmed, "\n")
}

func clipLineBytes(line string, limitBytes int) (string, bool) {
	if len(line) <= limitBytes {
		return line, false
	}
	cut := limitBytes
	for cut > 0 && !utf8.RuneStart(line[cut]) {
		cut--
	}
	return line[:cut] + "...", true
}

func clampInt(val, lo, hi int) int {
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}

func clampDefault(val, defVal, hi int) int {
	if val <= 0 {
		return defVal
	}
	return min(val, hi)
}
