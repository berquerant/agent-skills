package refgraph

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func discoverSkills(absRoot string) (map[string]SkillInfo, error) {
	found := make(map[string]SkillInfo)
	roots := []struct {
		rel   string
		scope string
	}{
		{"skills", ScopeDistributable},
		{".agent/skills", ScopeRepoLocal},
	}
	for _, r := range roots {
		base := filepath.Join(absRoot, r.rel)
		entries, err := os.ReadDir(base)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", r.rel, err)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			skillDir := filepath.Join(base, entry.Name())
			skillMD := filepath.Join(skillDir, "SKILL.md")
			if _, err := os.Stat(skillMD); err != nil {
				continue
			}
			refs, err := collectMarkdownFiles(absRoot, filepath.Join(skillDir, "references"))
			if err != nil {
				return nil, err
			}
			relPath, err := relPOSIX(absRoot, skillMD)
			if err != nil {
				return nil, err
			}
			if prev, exists := found[entry.Name()]; exists {
				return nil, fmt.Errorf("duplicate skill name %q at %s and %s", entry.Name(), prev.RelPath, relPath)
			}
			found[entry.Name()] = SkillInfo{
				Name:       entry.Name(),
				RelPath:    relPath,
				Scope:      r.scope,
				References: refs,
			}
		}
	}
	return found, nil
}

func collectMarkdownFiles(absRoot, dir string) ([]string, error) {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, nil
	}
	var out []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			rel, err := relPOSIX(absRoot, path)
			if err != nil {
				return err
			}
			out = append(out, rel)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", dir, err)
	}
	slices.Sort(out)
	return out, nil
}

func parseAgentsCategories(agentsPath string) ([]CategoryGroup, error) {
	raw, err := os.ReadFile(agentsPath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read AGENTS.md: %w", err)
	}

	var groups []CategoryGroup
	inSection := false
	for line := range strings.SplitSeq(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			inSection = strings.Contains(trimmed, "Skill Interoperability")
			continue
		}
		if !inSection {
			continue
		}
		if strings.HasPrefix(trimmed, "### ") {
			break
		}
		m := categoryRowRE.FindStringSubmatch(trimmed)
		if len(m) != 3 {
			continue
		}
		var skills []string
		for _, tok := range backtickTokenRE.FindAllStringSubmatch(m[2], -1) {
			skills = append(skills, tok[1])
		}
		if len(skills) > 0 {
			groups = append(groups, CategoryGroup{
				Name:   strings.TrimSpace(m[1]),
				Skills: skills,
			})
		}
	}
	return groups, nil
}

func discoverRepoDocs(absRoot, excludePrefix string) ([]string, error) {
	var docs []string
	for _, name := range []string{"AGENTS.md", "README.md"} {
		if _, err := os.Stat(filepath.Join(absRoot, name)); err == nil {
			docs = append(docs, name)
		}
	}
	docFiles, err := collectMarkdownFiles(absRoot, filepath.Join(absRoot, docsDir))
	if err != nil {
		return nil, err
	}
	for _, f := range docFiles {
		if !strings.HasPrefix(f, excludePrefix) {
			docs = append(docs, f)
		}
	}
	slices.Sort(docs)
	return docs, nil
}

func relPOSIX(absRoot, target string) (string, error) {
	rel, err := filepath.Rel(absRoot, target)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}
