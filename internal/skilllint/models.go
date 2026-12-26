package skilllint

// Severity represents the severity of a skill lint finding.
type Severity string

const (
	SeverityError   Severity = "error"   // Hard failure regardless of --strict.
	SeverityWarning Severity = "warning" // Advisory unless --strict is enabled.
)

// CheckID identifies one of the automated skill checks (A through L).
type CheckID string

const (
	CheckA CheckID = "A" // Inventory, SKILL.md line budget, and orphan auxiliary files.
	CheckB CheckID = "B" // Frontmatter YAML validity and skill name constraints.
	CheckC CheckID = "C" // Frontmatter description length budget and trigger opener.
	CheckD CheckID = "D" // Section ordering, Step 1 position, and Verify: checkpoints.
	CheckE CheckID = "E" // Relative link containment/existence, machine paths, and secrets.
	CheckF CheckID = "F" // Executable permission checks for files under scripts/.
	CheckG CheckID = "G" // Sibling skill mentions and cross-skill ../<sibling>/ path checks.
	CheckH CheckID = "H" // Registration presence in README, AGENTS.md, and --registration-doc.
	CheckI CheckID = "I" // Duplicate reference headings across sibling skills (informational).
	CheckJ CheckID = "J" // External HTTP(S) URL discovery (informational).
	CheckK CheckID = "K" // Long inline shell commands and manual CoT phrase checks.
	CheckL CheckID = "L" // Opt-in external protocol rules (--protocol-rules).
)

// Finding represents a single lint error or warning in a skill directory.
type Finding struct {
	Check    CheckID  `json:"check"`
	Severity Severity `json:"severity"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Message  string   `json:"message"`
}

// SkillReport holds the full lint results for a single skill directory.
type SkillReport struct {
	OK                bool           `json:"ok"`
	Passed            bool           `json:"passed"`
	Strict            bool           `json:"strict"`
	SkillName         string         `json:"skill_name"`
	TargetDir         string         `json:"target_dir"`
	SkillLines        int            `json:"skill_lines"`
	Errors            int            `json:"errors"`
	Warnings          int            `json:"warnings"`
	Findings          []Finding      `json:"findings"`
	SiblingRefs       map[string]int `json:"sibling_refs,omitempty"`
	CrossSkillLinks   []string       `json:"cross_skill_links,omitempty"`
	DuplicateHeadings []string       `json:"duplicate_headings,omitempty"`
	ExternalURLs      []string       `json:"external_urls,omitempty"`
}

// BatchReport holds the aggregated lint results across multiple skill directories.
type BatchReport struct {
	OK            bool          `json:"ok"`
	Passed        bool          `json:"passed"`
	Strict        bool          `json:"strict"`
	RootDir       string        `json:"root_dir"`
	TotalSkills   int           `json:"total_skills"`
	PassedSkills  int           `json:"passed_skills"`
	FailedSkills  int           `json:"failed_skills"`
	TotalErrors   int           `json:"total_errors"`
	TotalWarnings int           `json:"total_warnings"`
	Reports       []SkillReport `json:"reports"`
}

// BuildBatchReport aggregates individual skill reports into a consolidated BatchReport.
func BuildBatchReport(reports []SkillReport, rootDir string, strict bool) BatchReport {
	passedSkills := 0
	failedSkills := 0
	totalErrors := 0
	totalWarnings := 0

	for _, rep := range reports {
		totalErrors += rep.Errors
		totalWarnings += rep.Warnings
		if rep.Passed {
			passedSkills++
		} else {
			failedSkills++
		}
	}

	return BatchReport{
		OK:            true,
		Passed:        failedSkills == 0,
		Strict:        strict,
		RootDir:       rootDir,
		TotalSkills:   len(reports),
		PassedSkills:  passedSkills,
		FailedSkills:  failedSkills,
		TotalErrors:   totalErrors,
		TotalWarnings: totalWarnings,
		Reports:       reports,
	}
}
