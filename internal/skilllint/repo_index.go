package skilllint

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/berquerant/agent-skills/internal/set"
)

// repoIndex caches repository-wide metadata across multi-skill lint runs
// so Checks G, H, and I avoid O(N^2) filesystem reads and regex compilations.
type cachedDoc struct {
	content string
	exists  bool
}

type repoIndex struct {
	allSkills   map[string][]string
	siblingRe   map[string]*regexp.Regexp
	repoDocs    map[string]map[string]cachedDoc
	refHeadings map[string]map[string][]string
}

func newRepoIndex() *repoIndex {
	return &repoIndex{
		allSkills:   make(map[string][]string),
		siblingRe:   make(map[string]*regexp.Regexp),
		repoDocs:    make(map[string]map[string]cachedDoc),
		refHeadings: make(map[string]map[string][]string),
	}
}

func scopeCacheKey(skillsRoot, repoRoot string) string {
	return skillsRoot + "\x00" + repoRoot
}

func (idx *repoIndex) siblingNames(skillsRoot, repoRoot, currentSkill string) []string {
	key := scopeCacheKey(skillsRoot, repoRoot)
	all, ok := idx.allSkills[key]
	if !ok {
		all = scanSkillNames(skillsRoot, repoRoot)
		idx.allSkills[key] = all
	}
	siblings := make([]string, 0, len(all))
	for _, name := range all {
		if name != currentSkill {
			siblings = append(siblings, name)
		}
	}
	return siblings
}

func (idx *repoIndex) siblingRegex(name string) *regexp.Regexp {
	if re, ok := idx.siblingRe[name]; ok {
		return re
	}
	re := regexp.MustCompile(`(^|[^a-zA-Z0-9_-])` + regexp.QuoteMeta(name) + `([^a-zA-Z0-9_-]|$)`)
	idx.siblingRe[name] = re
	return re
}

func (idx *repoIndex) repoDoc(repoRoot, relDoc string) (string, bool) {
	docs, ok := idx.repoDocs[repoRoot]
	if !ok {
		docs = make(map[string]cachedDoc)
		idx.repoDocs[repoRoot] = docs
	}
	if entry, cached := docs[relDoc]; cached {
		return entry.content, entry.exists
	}
	raw, err := readFileInRoot(repoRoot, relDoc)
	if err != nil {
		docs[relDoc] = cachedDoc{exists: false}
		return "", false
	}
	entry := cachedDoc{content: string(raw), exists: true}
	docs[relDoc] = entry
	return entry.content, true
}

func (idx *repoIndex) referenceHeadings(skillsRoot, repoRoot string) map[string][]string {
	key := scopeCacheKey(skillsRoot, repoRoot)
	if cached, ok := idx.refHeadings[key]; ok {
		return cached
	}
	headingSkills := make(map[string][]string)
	for _, refFile := range collectReferenceMarkdownFiles(skillsRoot, repoRoot) {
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
		}
	}
	idx.refHeadings[key] = headingSkills
	return headingSkills
}

func scanSkillNames(skillsRoot, repoRoot string) []string {
	seen := set.New[string]()
	for _, parent := range []string{filepath.Join(repoRoot, "skills"), filepath.Join(repoRoot, ".agent", "skills"), skillsRoot} {
		entries, err := os.ReadDir(parent)
		if err != nil {
			continue
		}
		for _, d := range entries {
			name := d.Name()
			if !d.IsDir() || !skillNameRegex.MatchString(name) {
				continue
			}
			seen.Add(name)
		}
	}
	return set.Sorted(seen)
}
