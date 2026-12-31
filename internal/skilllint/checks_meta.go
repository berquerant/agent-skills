package skilllint

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Agent Skills Specification bounds (max*) and Layer 1/2 context-budget recommendations (*Recommended*).
const (
	maxSkillLines            = 500
	minRecommendedSkillLines = 80
	maxRecommendedSkillLines = 250

	maxSkillNameChars       = 64
	minRecommendedNameChars = 3
	maxRecommendedNameChars = 30

	maxDescChars            = 1024
	minRecommendedDescChars = 100
	maxRecommendedDescChars = 350

	maxCompatibilityChars = 500 // Agent Skills Specification cap on frontmatter compatibility.

	maxStep1Line = 100 // Keep primary workflow top-loaded for progressive disclosure.
)

var (
	skillNameRegex     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	triggerOpenerRegex = regexp.MustCompile(`^Use this skill (when|to|for) `)
	step1HeadingRegex  = regexp.MustCompile(`^## Step 1([:[:space:]]|$)`)
)

func checkAInventoryAndOrphans(
	skillLines int,
	skillContent string,
	relFiles []string,
	mdContents map[string]string,
) []Finding {
	var findings []Finding
	if skillLines > maxSkillLines {
		findings = append(findings, Finding{
			Check:    CheckA,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("size: FAIL (%d lines, exceeds %d)", skillLines, maxSkillLines),
		})
	} else if skillLines < minRecommendedSkillLines || skillLines > maxRecommendedSkillLines {
		findings = append(findings, Finding{
			Check:    CheckA,
			Severity: SeverityWarning,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("size: WARN (%d lines, recommended %d-%d)", skillLines, minRecommendedSkillLines, maxRecommendedSkillLines),
		})
	}

	sortedRel := slices.Clone(relFiles)
	slices.Sort(sortedRel)
	for _, rel := range sortedRel {
		if rel == "SKILL.md" {
			continue
		}
		if strings.Contains(skillContent, rel) {
			continue
		}
		base := filepath.Base(rel)
		if isReferencedInOtherMarkdown(rel, base, mdContents) {
			findings = append(findings, Finding{
				Check:    CheckA,
				Severity: SeverityWarning,
				File:     rel,
				Message:  fmt.Sprintf("multi-hop reference (not linked directly from SKILL.md): %s", rel),
			})
		} else {
			findings = append(findings, Finding{
				Check:    CheckA,
				Severity: SeverityWarning,
				File:     rel,
				Message:  fmt.Sprintf("unreferenced file: %s", rel),
			})
		}
	}
	return findings
}

func isReferencedInOtherMarkdown(targetRel, base string, mdContents map[string]string) bool {
	for rel, content := range mdContents {
		if rel == targetRel {
			continue
		}
		if strings.Contains(content, base) {
			return true
		}
	}
	return false
}

func checkBFrontmatter(fm frontmatterData, dirName string) []Finding {
	findings := checkBFrontmatterName(fm.Name, dirName)
	for _, key := range fm.UnknownKeys {
		findings = append(findings, Finding{
			Check:    CheckB,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("frontmatter key: FAIL (unrecognized key %q; allowed: name, description, license, compatibility, metadata, allowed-tools)", key),
		})
	}
	for _, msg := range fm.TypeErrors {
		findings = append(findings, Finding{
			Check:    CheckB,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("frontmatter field: FAIL (%s)", msg),
		})
	}
	if compatLen := utf8.RuneCountInString(fm.Compatibility); compatLen > maxCompatibilityChars {
		findings = append(findings, Finding{
			Check:    CheckB,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("compatibility: FAIL (exceeds %d chars: %d)", maxCompatibilityChars, compatLen),
		})
	}
	return findings
}

func checkBFrontmatterName(fmName, dirName string) []Finding {
	var findings []Finding
	nameLen := utf8.RuneCountInString(fmName)
	if fmName == "" {
		findings = append(findings, Finding{
			Check:    CheckB,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  "pattern: FAIL (missing or empty name)",
		})
	} else {
		if nameLen > maxSkillNameChars {
			findings = append(findings, Finding{
				Check:    CheckB,
				Severity: SeverityError,
				File:     "SKILL.md",
				Message:  fmt.Sprintf("pattern: FAIL (exceeds %d chars: %d)", maxSkillNameChars, nameLen),
			})
		} else if !skillNameRegex.MatchString(fmName) {
			findings = append(findings, Finding{
				Check:    CheckB,
				Severity: SeverityError,
				File:     "SKILL.md",
				Message:  "pattern: FAIL",
			})
		}
		if nameLen < minRecommendedNameChars || nameLen > maxRecommendedNameChars {
			findings = append(findings, Finding{
				Check:    CheckB,
				Severity: SeverityWarning,
				File:     "SKILL.md",
				Message:  fmt.Sprintf("name length: WARN (%d chars, recommended %d-%d)", nameLen, minRecommendedNameChars, maxRecommendedNameChars),
			})
		}
	}

	if fmName != dirName {
		findings = append(findings, Finding{
			Check:    CheckB,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("dir match: FAIL (expected %s)", dirName),
		})
	}
	return findings
}

func checkCFrontmatterDesc(desc string) []Finding {
	var findings []Finding
	descLen := utf8.RuneCountInString(desc)
	if descLen == 0 {
		findings = append(findings, Finding{
			Check:    CheckC,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  "description: FAIL (empty)",
		})
	} else if descLen > maxDescChars {
		findings = append(findings, Finding{
			Check:    CheckC,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("description: FAIL (exceeds %d chars: %d)", maxDescChars, descLen),
		})
	} else if descLen < minRecommendedDescChars || descLen > maxRecommendedDescChars {
		findings = append(findings, Finding{
			Check:    CheckC,
			Severity: SeverityWarning,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("description: WARN (%d chars, recommended %d-%d for Layer 1 token economy)", descLen, minRecommendedDescChars, maxRecommendedDescChars),
		})
	}

	if !triggerOpenerRegex.MatchString(desc) {
		findings = append(findings, Finding{
			Check:    CheckC,
			Severity: SeverityWarning,
			File:     "SKILL.md",
			Message:  "trigger opener: WARN (recommended opener: 'Use this skill when/to/for ...')",
		})
	}
	return findings
}

func checkDStructureAndVerify(lines []string) []Finding {
	structure := scanMarkdownHeadingsAndSteps(lines)
	var findings []Finding
	for _, step := range structure.missingVerifySteps {
		findings = append(findings, Finding{
			Check:    CheckD,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("MISSING Verify: %s", step),
		})
	}
	if structure.step1Line > maxStep1Line {
		findings = append(findings, Finding{
			Check:    CheckD,
			Severity: SeverityWarning,
			File:     "SKILL.md",
			Line:     structure.step1Line,
			Message:  fmt.Sprintf("top-loaded workflow: WARN (Step 1 at line %d > %d)", structure.step1Line, maxStep1Line),
		})
	}
	if structure.lastH2 != "## Guidelines" {
		shown := structure.lastH2
		if shown == "" {
			shown = "none"
		}
		findings = append(findings, Finding{
			Check:    CheckD,
			Severity: SeverityWarning,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("final section: WARN (expected '## Guidelines' as final ## section, found '%s')", shown),
		})
	}
	return findings
}

type markdownStructure struct {
	step1Line          int
	lastH2             string
	missingVerifySteps []string
}

func scanMarkdownHeadingsAndSteps(lines []string) markdownStructure {
	inCode := false
	var out markdownStructure
	currentStep := ""
	hasVerify := false

	for idx, line := range lines {
		if isFenceDelimiter(line) {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if out.step1Line == 0 && step1HeadingRegex.MatchString(line) {
			out.step1Line = idx + 1
		}
		if strings.HasPrefix(line, "## ") {
			if currentStep != "" && !hasVerify {
				out.missingVerifySteps = append(out.missingVerifySteps, currentStep)
			}
			out.lastH2 = line
			currentStep = ""
			if strings.HasPrefix(line, "## Step ") {
				currentStep = line
			}
			hasVerify = false
			continue
		}
		if strings.Contains(line, "Verify:") {
			hasVerify = true
		}
	}
	if currentStep != "" && !hasVerify {
		out.missingVerifySteps = append(out.missingVerifySteps, currentStep)
	}
	return out
}
