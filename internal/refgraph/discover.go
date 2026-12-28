package refgraph

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

func discoverSkills(root *os.Root) (map[string]SkillInfo, error) {
	found := make(map[string]SkillInfo)
	roots := []struct {
		rel   string
		scope string
	}{
		{"skills", ScopeDistributable},
		{".agent/skills", ScopeRepoLocal},
	}
	for _, r := range roots {
		entries, err := fs.ReadDir(root.FS(), r.rel)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", r.rel, err)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			skillDir := path.Join(r.rel, entry.Name())
			skillMD := path.Join(skillDir, "SKILL.md")
			info, err := root.Stat(filepath.FromSlash(skillMD))
			if err != nil || info.IsDir() {
				continue
			}
			refs, err := collectMarkdownFiles(root, path.Join(skillDir, "references"))
			if err != nil {
				return nil, err
			}
			if prev, exists := found[entry.Name()]; exists {
				return nil, fmt.Errorf("duplicate skill name %q at %s and %s", entry.Name(), prev.RelPath, skillMD)
			}
			found[entry.Name()] = SkillInfo{
				Name:       entry.Name(),
				RelPath:    skillMD,
				Scope:      r.scope,
				References: refs,
			}
		}
	}
	return found, nil
}

func collectMarkdownFiles(root *os.Root, relDir string) ([]string, error) {
	if _, err := root.Stat(filepath.FromSlash(relDir)); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("stat %s: %w", relDir, err)
	}
	var out []string
	err := fs.WalkDir(root.FS(), relDir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			// Verify target via *os.Root so symlinks escaping the repository root are excluded.
			if info, statErr := root.Stat(filepath.FromSlash(p)); statErr == nil && info.Mode().IsRegular() {
				out = append(out, p)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", relDir, err)
	}
	slices.Sort(out)
	return out, nil
}

func parseAgentsCategories(root *os.Root) ([]CategoryGroup, error) {
	raw, err := root.ReadFile("AGENTS.md")
	if errors.Is(err, fs.ErrNotExist) {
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

func discoverRepoDocs(root *os.Root, excludePrefix string) ([]string, error) {
	var docs []string
	for _, name := range []string{"AGENTS.md", "README.md"} {
		if info, err := root.Stat(name); err == nil && !info.IsDir() {
			docs = append(docs, name)
		}
	}
	docFiles, err := collectMarkdownFiles(root, docsDir)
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
