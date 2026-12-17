package skilllint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/set"
)

var crossSkillRelRegex = regexp.MustCompile(`\.\./([a-z0-9-]+)/`)

type siblingCheckInput struct {
	skillsRoot  string
	repoRoot    string
	skillName   string
	allContents map[string]string
}

type siblingCheckResult struct {
	siblingCounts map[string]int
	crossLinks    []string
	findings      []Finding
}

func checkGSiblingReferences(in siblingCheckInput) siblingCheckResult {
	siblings := listSiblingSkillNames(in.skillsRoot, in.repoRoot, in.skillName)
	siblingSet := set.New(siblings...)
	res := siblingCheckResult{
		siblingCounts: make(map[string]int),
	}

	for _, sib := range siblings {
		re := regexp.MustCompile(`(^|[^a-zA-Z0-9_-])` + regexp.QuoteMeta(sib) + `([^a-zA-Z0-9_-]|$)`)
		count := 0
		for _, content := range in.allContents {
			for _, line := range splitLines(content) {
				if re.MatchString(line) {
					count++
				}
			}
		}
		if count > 0 {
			res.siblingCounts[sib] = count
		}
	}

	for _, rel := range sortedMapKeys(in.allContents) {
		for idx, line := range splitLines(in.allContents[rel]) {
			for _, m := range crossSkillRelRegex.FindAllStringSubmatch(line, -1) {
				if !siblingSet.Has(m[1]) {
					continue
				}
				entry := fmt.Sprintf("%s:%d:%s", rel, idx+1, m[0])
				res.crossLinks = append(res.crossLinks, entry)
				res.findings = append(res.findings, Finding{
					Check:    CheckG,
					Severity: SeverityWarning,
					File:     rel,
					Line:     idx + 1,
					Message:  fmt.Sprintf("CROSS-SKILL relative link (%s) in %s:%d; refer to sibling skills by name", m[0], rel, idx+1),
				})
			}
		}
	}
	return res
}

func listSiblingSkillNames(skillsRoot, repoRoot, currentSkill string) []string {
	seen := set.New[string]()
	for _, parent := range []string{filepath.Join(repoRoot, "skills"), skillsRoot} {
		entries, err := os.ReadDir(parent)
		if err != nil {
			continue
		}
		for _, d := range entries {
			name := d.Name()
			if !d.IsDir() || name == currentSkill || !skillNameRegex.MatchString(name) {
				continue
			}
			seen.Add(name)
		}
	}
	return set.Sorted(seen)
}

func checkHRepoRegistration(repoRoot, skillName string) []Finding {
	docs := []string{
		"README.md",
		"AGENTS.md",
		filepath.Join("skills", "skill-router", "references", "intent-matrix.md"),
	}
	var findings []Finding
	for _, doc := range docs {
		raw, err := readFileInRoot(repoRoot, doc)
		if err != nil {
			continue
		}
		if strings.Contains(string(raw), skillName) {
			continue
		}
		if doc == filepath.Join("skills", "skill-router", "references", "intent-matrix.md") {
			if skillName == "skill-router" {
				continue
			}
			findings = append(findings, Finding{
				Check:    CheckH,
				Severity: SeverityWarning,
				File:     doc,
				Message:  fmt.Sprintf("WARN: %s is not listed in %s", skillName, filepath.ToSlash(doc)),
			})
			continue
		}
		findings = append(findings, Finding{
			Check:    CheckH,
			Severity: SeverityWarning,
			File:     doc,
			Message:  fmt.Sprintf("WARN: %s is not registered in %s", skillName, filepath.ToSlash(doc)),
		})
	}
	return findings
}

type duplicateHeadingInput struct {
	skillDirAbs string
	skillsRoot  string
	repoRoot    string
	skillName   string
}

func checkIDuplicateHeadings(in duplicateHeadingInput) []string {
	if _, err := os.Stat(filepath.Join(in.skillDirAbs, "references")); err != nil {
		return nil
	}

	headingSkills := make(map[string][]string)
	inTarget := set.New[string]()

	for _, refFile := range collectReferenceMarkdownFiles(in.skillsRoot, in.repoRoot) {
		ownerSkill := filepath.Base(filepath.Dir(filepath.Dir(refFile)))
		parentDir := filepath.Dir(refFile)
		raw, err := readFileInRoot(parentDir, filepath.Base(refFile))
		if err != nil {
			continue
		}
		for _, line := range extractMarkdownH2H3Headings(splitLines(string(raw))) {
			if !slices.Contains(headingSkills[line], ownerSkill) {
				headingSkills[line] = append(headingSkills[line], ownerSkill)
			}
			if ownerSkill == in.skillName {
				inTarget.Add(line)
			}
		}
	}

	var duplicates []string
	for heading, owners := range headingSkills {
		if len(owners) > 1 && inTarget.Has(heading) {
			duplicates = append(duplicates, fmt.Sprintf("%s -> %s", heading, strings.Join(owners, " ")))
		}
	}
	slices.Sort(duplicates)
	return duplicates
}

func extractMarkdownH2H3Headings(lines []string) []string {
	inCode := false
	var headings []string
	for _, line := range lines {
		if isFenceDelimiter(line) {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ") {
			headings = append(headings, line)
		}
	}
	return headings
}

func collectReferenceMarkdownFiles(skillsRoot, repoRoot string) []string {
	seen := set.New[string]()
	for _, parent := range []string{filepath.Join(repoRoot, "skills"), skillsRoot} {
		skillDirs, err := os.ReadDir(parent)
		if err != nil {
			continue
		}
		for _, sd := range skillDirs {
			if !sd.IsDir() {
				continue
			}
			refDir := filepath.Join(parent, sd.Name(), "references")
			refEntries, err := os.ReadDir(refDir)
			if err != nil {
				continue
			}
			for _, re := range refEntries {
				if re.IsDir() || !strings.HasSuffix(re.Name(), ".md") {
					continue
				}
				seen.Add(filepath.Clean(filepath.Join(refDir, re.Name())))
			}
		}
	}
	return set.Sorted(seen)
}
