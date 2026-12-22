package skilllint

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	duplicatedThresholdRegex = regexp.MustCompile(`(?i)(?:≥|>=)\s*120\b|\b120\s*char(?:acter)?s?\b`)
	remoteFetchCLIRegex      = regexp.MustCompile(`(?m)(?:^|[\s` + "`" + `|(])(?:gh|glab|curl|wget)\s+[a-z]`)
)

func checkLProtocolGatesAndThresholds(skillName string, skillContent string, mdContents map[string]string) []Finding {
	var findings []Finding
	findings = append(findings, checkThresholdDuplication(skillName, mdContents)...)
	findings = append(findings, checkProtocolGatePresence(skillName, skillContent)...)
	return findings
}

func checkThresholdDuplication(skillName string, mdContents map[string]string) []Finding {
	if skillName == "command-snippet" || skillName == "skill-review" {
		return nil
	}
	var findings []Finding
	for _, rel := range sortedMapKeys(mdContents) {
		inCode := false
		for idx, line := range splitLines(mdContents[rel]) {
			if isFenceDelimiter(line) {
				inCode = !inCode
				continue
			}
			if inCode {
				continue
			}
			if duplicatedThresholdRegex.MatchString(line) {
				findings = append(findings, Finding{
					Check:    CheckL,
					Severity: SeverityWarning,
					File:     rel,
					Line:     idx + 1,
					Message:  fmt.Sprintf("duplicated inline shell threshold in %s:%d; delegate to snippet_check_inline and command-snippet", rel, idx+1),
				})
			}
		}
	}
	return findings
}

func checkProtocolGatePresence(skillName string, skillContent string) []Finding {
	switch skillName {
	case "command-snippet", "command-cache", "snippet-review", "cli-command-splitter", "skill-review", "agent-skills-setup", "skill-creator", "user-notification":
		return nil
	}
	var findings []Finding
	if remoteFetchCLIRegex.MatchString(skillContent) && !strings.Contains(skillContent, "cache_get") {
		findings = append(findings, Finding{
			Check:    CheckL,
			Severity: SeverityWarning,
			File:     "SKILL.md",
			Message:  "SKILL.md invokes remote fetch CLIs without a point-of-use cache_get / command-cache gate",
		})
	}
	if strings.Contains(skillContent, "command-snippet") && !strings.Contains(skillContent, "snippet_check_inline") {
		findings = append(findings, Finding{
			Check:    CheckL,
			Severity: SeverityWarning,
			File:     "SKILL.md",
			Message:  "SKILL.md references command-snippet without a point-of-use snippet_check_inline gate",
		})
	}
	return findings
}
