package snippet

import (
	"fmt"
	"strings"
)

// maxSnippetCodeBytes caps analyzed source size at 1 MiB to bound parser CPU and memory usage.
const maxSnippetCodeBytes = 1024 * 1024

// rubricProfile parameterizes language-specific SLOC, helper-length, and branch
// thresholds. Go receives a higher allowance to account for explicit
// `if err != nil` error checks and mandatory `func main()` structure.
type rubricProfile struct {
	slocL2Min      int
	slocL2Max      int
	slocL3Min      int
	slocL3Max      int
	slocL4Min      int
	maxFuncLinesL2 int
	branchL2Min    int
	branchL2Max    int
	branchL3Min    int
	branchL3Max    int
	branchL4Min    int
}

var (
	defaultRubricProfile = rubricProfile{
		slocL2Min:      11,
		slocL2Max:      20,
		slocL3Min:      21,
		slocL3Max:      25,
		slocL4Min:      26,
		maxFuncLinesL2: 15,
		branchL2Min:    1,
		branchL2Max:    2,
		branchL3Min:    3,
		branchL3Max:    5,
		branchL4Min:    6,
	}

	goRubricProfile = rubricProfile{
		slocL2Min:      16,
		slocL2Max:      30,
		slocL3Min:      31,
		slocL3Max:      40,
		slocL4Min:      41,
		maxFuncLinesL2: 20,
		branchL2Min:    2,
		branchL2Max:    4,
		branchL3Min:    5,
		branchL3Max:    7,
		branchL4Min:    8,
	}
)

func profileForLanguage(lang string) rubricProfile {
	if lang == "go" {
		return goRubricProfile
	}
	return defaultRubricProfile
}

type scoreRule struct {
	level  int
	match  func(m Metrics, hazards []Hazard, p rubricProfile) bool
	driver func(m Metrics, hazards []Hazard, p rubricProfile) string
}

var levelRules = []scoreRule{
	{
		level: 4,
		match: func(m Metrics, _ []Hazard, p rubricProfile) bool { return m.SLOC >= p.slocL4Min },
		driver: func(m Metrics, _ []Hazard, p rubricProfile) string {
			return fmt.Sprintf("SLOC=%d (>= %d)", m.SLOC, p.slocL4Min)
		},
	},
	{
		level: 4,
		match: func(m Metrics, _ []Hazard, _ rubricProfile) bool { return m.FunctionCount >= 3 },
		driver: func(m Metrics, _ []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("functions=%d (>= 3)", m.FunctionCount)
		},
	},
	{
		level: 4,
		match: func(m Metrics, _ []Hazard, _ rubricProfile) bool { return m.MaxNestingDepth >= 3 },
		driver: func(m Metrics, _ []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("max_nesting_depth=%d (>= 3)", m.MaxNestingDepth)
		},
	},
	{
		level: 4,
		match: func(m Metrics, _ []Hazard, p rubricProfile) bool { return m.BranchCount >= p.branchL4Min },
		driver: func(m Metrics, _ []Hazard, p rubricProfile) string {
			return fmt.Sprintf("branch_count=%d (>= %d)", m.BranchCount, p.branchL4Min)
		},
	},
	{
		level: 4,
		match: func(m Metrics, _ []Hazard, _ rubricProfile) bool { return m.MaxPipelineLength >= 3 },
		driver: func(m Metrics, _ []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("max_pipeline_length=%d (>= 3 pipes)", m.MaxPipelineLength)
		},
	},
	{
		level: 4,
		match: func(m Metrics, _ []Hazard, _ rubricProfile) bool { return m.BackgroundCount > 0 || m.TrapCount > 0 },
		driver: func(m Metrics, _ []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("async/concurrency constructs (background=%d, traps=%d)", m.BackgroundCount, m.TrapCount)
		},
	},
	{
		level: 4,
		match: func(_ Metrics, h []Hazard, _ rubricProfile) bool { return hasHighSevHazard(h) },
		driver: func(_ Metrics, h []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("high-severity hazard (%s)", formatHazardKinds(h, true))
		},
	},
	{
		level: 3,
		match: func(m Metrics, _ []Hazard, p rubricProfile) bool {
			return m.SLOC >= p.slocL3Min && m.SLOC <= p.slocL3Max
		},
		driver: func(m Metrics, _ []Hazard, p rubricProfile) string {
			return fmt.Sprintf("SLOC=%d (%d-%d)", m.SLOC, p.slocL3Min, p.slocL3Max)
		},
	},
	{
		level: 3,
		match: func(m Metrics, _ []Hazard, p rubricProfile) bool {
			return m.FunctionCount == 2 || m.MaxFunctionLines > p.maxFuncLinesL2
		},
		driver: func(m Metrics, _ []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("functions=%d (max_lines=%d)", m.FunctionCount, m.MaxFunctionLines)
		},
	},
	{
		level: 3,
		match: func(m Metrics, _ []Hazard, _ rubricProfile) bool { return m.MaxNestingDepth == 2 },
		driver: func(m Metrics, _ []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("max_nesting_depth=%d", m.MaxNestingDepth)
		},
	},
	{
		level: 3,
		match: func(m Metrics, _ []Hazard, p rubricProfile) bool {
			return m.BranchCount >= p.branchL3Min && m.BranchCount <= p.branchL3Max
		},
		driver: func(m Metrics, _ []Hazard, p rubricProfile) string {
			return fmt.Sprintf("branch_count=%d (%d-%d)", m.BranchCount, p.branchL3Min, p.branchL3Max)
		},
	},
	{
		level: 3,
		match: func(m Metrics, _ []Hazard, _ rubricProfile) bool { return m.MaxPipelineLength == 2 },
		driver: func(m Metrics, _ []Hazard, _ rubricProfile) string {
			return "max_pipeline_length=2 (3 chained commands)"
		},
	},
	{
		level: 3,
		match: func(m Metrics, _ []Hazard, _ rubricProfile) bool { return m.SubshellCount > 0 },
		driver: func(m Metrics, _ []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("subshell_count=%d", m.SubshellCount)
		},
	},
	{
		level: 3,
		match: func(m Metrics, _ []Hazard, _ rubricProfile) bool { return m.MaxPositionalArg >= 4 },
		driver: func(m Metrics, _ []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("max_positional_arg=$%d (>= 4)", m.MaxPositionalArg)
		},
	},
	{
		level: 3,
		match: func(_ Metrics, h []Hazard, _ rubricProfile) bool { return len(h) > 0 && !hasHighSevHazard(h) },
		driver: func(_ Metrics, h []Hazard, _ rubricProfile) string {
			return fmt.Sprintf("language idiosyncrasies (%s)", formatHazardKinds(h, false))
		},
	},
	{
		level: 2,
		match: func(m Metrics, _ []Hazard, p rubricProfile) bool {
			return m.SLOC >= p.slocL2Min && m.SLOC <= p.slocL2Max
		},
		driver: func(m Metrics, _ []Hazard, p rubricProfile) string {
			return fmt.Sprintf("SLOC=%d (%d-%d)", m.SLOC, p.slocL2Min, p.slocL2Max)
		},
	},
	{
		level: 2,
		match: func(m Metrics, _ []Hazard, p rubricProfile) bool {
			return m.FunctionCount == 1 && m.MaxFunctionLines <= p.maxFuncLinesL2
		},
		driver: func(_ Metrics, _ []Hazard, _ rubricProfile) string { return "1 helper function" },
	},
	{
		level:  2,
		match:  func(m Metrics, _ []Hazard, _ rubricProfile) bool { return m.MaxNestingDepth == 1 },
		driver: func(_ Metrics, _ []Hazard, _ rubricProfile) string { return "max_nesting_depth=1" },
	},
	{
		level: 2,
		match: func(m Metrics, _ []Hazard, p rubricProfile) bool {
			return m.BranchCount >= p.branchL2Min && m.BranchCount <= p.branchL2Max
		},
		driver: func(m Metrics, _ []Hazard, p rubricProfile) string {
			return fmt.Sprintf("branch_count=%d (%d-%d)", m.BranchCount, p.branchL2Min, p.branchL2Max)
		},
	},
}

// NormalizeLanguage normalizes and validates a snippet language identifier, defaulting to "bash".
func NormalizeLanguage(raw string) (string, error) {
	lang := strings.ToLower(strings.TrimSpace(raw))
	if lang == "" {
		return "bash", nil
	}
	switch lang {
	case "bash", "sh", "zsh", "mksh":
		return lang, nil
	case "posix":
		return "sh", nil
	case "go", "golang":
		return "go", nil
	case "python", "python3", "py":
		return "python", nil
	default:
		return "", fmt.Errorf("unsupported language %q (supported: bash, sh, zsh, mksh, go, python)", lang)
	}
}

// IsShellLanguage reports whether a canonical language identifier is a POSIX/Bourne shell dialect.
func IsShellLanguage(lang string) bool {
	switch lang {
	case "bash", "sh", "zsh", "mksh":
		return true
	default:
		return false
	}
}

// Analyze evaluates inline snippet source code and returns a deterministic 4-tier AuditReport.
// Any syntax error fails immediately with OK=false and Status="analysis_failed".
func Analyze(code, language string) AuditReport {
	lang, err := NormalizeLanguage(language)
	if err != nil {
		return failedReport(strings.ToLower(strings.TrimSpace(language)), err.Error())
	}
	if len(code) > maxSnippetCodeBytes {
		return failedReport(lang, fmt.Sprintf("snippet code exceeds %d bytes: %d", maxSnippetCodeBytes, len(code)))
	}

	res, parseErr := analyzeWithLanguage(code, lang)
	if parseErr != nil {
		return failedReport(lang, parseErr.Error())
	}
	return buildReport(reportParams{
		lang: lang,
		conf: ConfidenceAST,
		res:  res,
	})
}

func failedReport(lang, parseErr string) AuditReport {
	return AuditReport{
		OK:         false,
		Status:     "analysis_failed",
		Language:   lang,
		ParseError: parseErr,
		Hazards:    []Hazard{},
		Drivers:    []string{},
	}
}

type reportParams struct {
	lang     string
	conf     Confidence
	parseErr string
	res      analysisResult
}

func buildReport(p reportParams) AuditReport {
	profile := profileForLanguage(p.lang)
	level, drivers := scoreMetricsAndHazards(p.res.metrics, p.res.hazards, profile)
	summary := ratingAndStatusForLevel(level)
	hazards := p.res.hazards
	if hazards == nil {
		hazards = []Hazard{}
	}
	if drivers == nil {
		drivers = []string{}
	}

	return AuditReport{
		OK:         true,
		Level:      level,
		Rating:     summary.rating,
		Status:     summary.status,
		Language:   p.lang,
		Confidence: p.conf,
		ParseError: p.parseErr,
		Metrics:    p.res.metrics,
		Hazards:    hazards,
		Drivers:    drivers,
	}
}

// scoreMetricsAndHazards evaluates all declarative levelRules and returns the
// highest (worst-case) complexity tier triggered along with every matching
// human-readable driver description.
func scoreMetricsAndHazards(m Metrics, hazards []Hazard, profile rubricProfile) (int, []string) {
	level := 1
	var drivers []string
	for _, r := range levelRules {
		if r.match(m, hazards, profile) {
			if r.level > level {
				level = r.level
			}
			drivers = append(drivers, r.driver(m, hazards, profile))
		}
	}
	return level, drivers
}

type levelSummary struct {
	rating string
	status string
}

func ratingAndStatusForLevel(level int) levelSummary {
	switch level {
	case 1:
		return levelSummary{rating: "Transparent", status: "approved"}
	case 2:
		return levelSummary{rating: "Moderate", status: "approved"}
	case 3:
		return levelSummary{rating: "Complex", status: "simplify_or_consult"}
	default:
		return levelSummary{rating: "Opaque", status: "halt_and_decompose"}
	}
}

func hasHighSevHazard(hazards []Hazard) bool {
	for _, h := range hazards {
		if h.HighSev {
			return true
		}
	}
	return false
}

func formatHazardKinds(hazards []Hazard, onlyHigh bool) string {
	var parts []string
	for _, h := range hazards {
		if onlyHigh && !h.HighSev {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s@L%d", h.Kind, h.Line))
	}
	return strings.Join(parts, ", ")
}
