package skilllint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

var (
	crossSkillRelRegex      = regexp.MustCompile(`\.\./([a-z0-9-]+)/`)
	defaultRegistrationDocs = []string{
		"README.md",
		"AGENTS.md",
	}
)

type siblingCheckInput struct {
	skillsRoot  string
	repoRoot    string
	skillName   string
	allContents map[string]string
	index       *repoIndex
}

type siblingCheckResult struct {
	siblingCounts map[string]int
	crossLinks    []string
	findings      []Finding
}

func checkGSiblingReferences(in siblingCheckInput) siblingCheckResult {
	idx := in.index
	if idx == nil {
		idx = newRepoIndex()
	}
	siblings := idx.siblingNames(in.skillsRoot, in.repoRoot, in.skillName)
	siblingSet := set.New(siblings...)
	res := siblingCheckResult{
		siblingCounts: make(map[string]int),
	}

	relKeys := sortedMapKeys(in.allContents)
	splitByFile := make([][]string, len(relKeys))
	for i, rel := range relKeys {
		splitByFile[i] = splitLines(in.allContents[rel])
	}

	for _, sib := range siblings {
		re := idx.siblingRegex(sib)
		count := 0
		for _, lines := range splitByFile {
			for _, line := range lines {
				if strings.Contains(line, sib) && re.MatchString(line) {
					count++
				}
			}
		}
		if count > 0 {
			res.siblingCounts[sib] = count
		}
	}

	for i, rel := range relKeys {
		for lineIdx, line := range splitByFile[i] {
			for _, m := range crossSkillRelRegex.FindAllStringSubmatch(line, -1) {
				if !siblingSet.Has(m[1]) {
					continue
				}
				entry := fmt.Sprintf("%s:%d:%s", rel, lineIdx+1, m[0])
				res.crossLinks = append(res.crossLinks, entry)
				res.findings = append(res.findings, Finding{
					Check:    CheckG,
					Severity: SeverityWarning,
					File:     rel,
					Line:     lineIdx + 1,
					Message:  fmt.Sprintf("CROSS-SKILL relative link (%s) in %s:%d; refer to sibling skills by name", m[0], rel, lineIdx+1),
				})
			}
		}
	}
	return res
}

type repoRegCheckInput struct {
	repoRoot    string
	skillDirAbs string
	skillName   string
	extraDocs   []string
	index       *repoIndex
}

func checkHRepoRegistration(in repoRegCheckInput) []Finding {
	idx := in.index
	if idx == nil {
		idx = newRepoIndex()
	}
	seen := set.New[string]()
	docs := make([]string, 0, len(defaultRegistrationDocs)+len(in.extraDocs))
	for _, doc := range append(slices.Clone(defaultRegistrationDocs), in.extraDocs...) {
		clean := filepath.Clean(doc)
		if seen.Has(clean) {
			continue
		}
		seen.Add(clean)
		docs = append(docs, clean)
	}

	skillWordRe := idx.siblingRegex(in.skillName)
	var findings []Finding
	for _, doc := range docs {
		if isPathInsideDir(in.skillDirAbs, filepath.Join(in.repoRoot, doc)) {
			continue
		}
		content, ok := idx.repoDoc(in.repoRoot, doc)
		if !ok || skillWordRe.MatchString(content) {
			continue
		}
		findings = append(findings, Finding{
			Check:    CheckH,
			Severity: SeverityWarning,
			File:     doc,
			Message:  fmt.Sprintf("WARN: %s is not registered in %s", in.skillName, filepath.ToSlash(doc)),
		})
	}
	return findings
}

func isPathInsideDir(dirAbs, targetAbs string) bool {
	rel, err := filepath.Rel(dirAbs, targetAbs)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

type duplicateHeadingInput struct {
	skillDirAbs string
	skillsRoot  string
	repoRoot    string
	skillName   string
	index       *repoIndex
}

func checkIDuplicateHeadings(in duplicateHeadingInput) []string {
	if _, err := os.Stat(filepath.Join(in.skillDirAbs, "references")); err != nil {
		return nil
	}
	idx := in.index
	if idx == nil {
		idx = newRepoIndex()
	}

	headingSkills := idx.referenceHeadings(in.skillsRoot, in.repoRoot)
	var duplicates []string
	for heading, owners := range headingSkills {
		if len(owners) > 1 && slices.Contains(owners, in.skillName) {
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
	var files []string
	for _, parent := range skillSearchParents(repoRoot, skillsRoot) {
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
				full := filepath.Clean(filepath.Join(refDir, re.Name()))
				canon := canonicalPath(full)
				if seen.Has(canon) {
					continue
				}
				seen.Add(canon)
				files = append(files, full)
			}
		}
	}
	slices.Sort(files)
	return files
}
