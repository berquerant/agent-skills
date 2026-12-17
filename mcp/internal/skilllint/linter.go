package skilllint

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/guard"
	"github.com/berquerant/agent-skills/mcp/internal/set"
)

const maxLintFileBytes = 2 * 1024 * 1024

// LintSkill runs automated quality checks A through K on a single skill directory.
func LintSkill(skillDir string, strict bool) (SkillReport, error) {
	if err := guard.CheckPathAllowed(skillDir); err != nil {
		return SkillReport{}, err
	}
	skillDirAbs, err := filepath.Abs(skillDir)
	if err != nil {
		return SkillReport{}, fmt.Errorf("resolve skill path: %w", err)
	}
	skillRaw, err := readFileInRoot(skillDirAbs, "SKILL.md")
	if err != nil {
		return SkillReport{}, fmt.Errorf("%s/SKILL.md does not exist: %w", skillDir, err)
	}

	skillName := filepath.Base(skillDirAbs)
	skillsRoot := filepath.Dir(skillDirAbs)
	repoRoot := resolveRepoRoot(skillDirAbs)

	loaded, err := loadSkillDirectoryFiles(skillDirAbs)
	if err != nil {
		return SkillReport{}, err
	}

	skillContent := string(skillRaw)
	skillLines := countNewlines(skillRaw)
	lines := splitLines(skillContent)

	fm, fmErr := parseFrontmatter(lines)

	var findings []Finding
	if fmErr != nil {
		findings = append(findings, Finding{
			Check:    CheckB,
			Severity: SeverityError,
			File:     "SKILL.md",
			Message:  fmt.Sprintf("frontmatter YAML syntax error: %v", fmErr),
		})
	}
	findings = append(findings, checkAInventoryAndOrphans(skillLines, skillContent, loaded.relFiles, loaded.mdContents)...)
	findings = append(findings, checkBFrontmatterName(fm.Name, skillName)...)
	findings = append(findings, checkCFrontmatterDesc(fm.Description)...)
	findings = append(findings, checkDStructureAndVerify(lines)...)
	findings = append(findings, checkELinksAndPortability(skillDirAbs, loaded.mdContents)...)
	findings = append(findings, checkFScriptPermissions(skillDirAbs, loaded.relFiles)...)
	findings = append(findings, checkHRepoRegistration(repoRoot, skillName)...)
	findings = append(findings, checkKCommandAndPromptHygiene(loaded.mdContents)...)

	siblingRes := checkGSiblingReferences(siblingCheckInput{
		skillsRoot:  skillsRoot,
		repoRoot:    repoRoot,
		skillName:   skillName,
		allContents: loaded.allContents,
	})
	findings = append(findings, siblingRes.findings...)
	dupHeadings := checkIDuplicateHeadings(duplicateHeadingInput{
		skillDirAbs: skillDirAbs,
		skillsRoot:  skillsRoot,
		repoRoot:    repoRoot,
		skillName:   skillName,
	})
	extURLs := checkJExternalURLs(loaded.allContents)

	counts := countSeverities(findings)
	passed := counts.errors == 0 && (!strict || counts.warnings == 0)

	if findings == nil {
		findings = []Finding{}
	}
	return SkillReport{
		OK:                true,
		Passed:            passed,
		Strict:            strict,
		SkillName:         skillName,
		TargetDir:         skillDir,
		SkillLines:        skillLines,
		Errors:            counts.errors,
		Warnings:          counts.warnings,
		Findings:          findings,
		SiblingRefs:       siblingRes.siblingCounts,
		CrossSkillLinks:   siblingRes.crossLinks,
		DuplicateHeadings: dupHeadings,
		ExternalURLs:      extURLs,
	}, nil
}

// LintTargets discovers and lints skill directories for the specified targets.
// If targets is empty, it defaults to the current working directory (".").
func LintTargets(targets []string, strict bool) (BatchReport, error) {
	if len(targets) == 0 {
		targets = []string{"."}
	}

	allReports := []SkillReport{}
	seenDirs := set.New[string]()

	for _, target := range targets {
		if err := guard.CheckPathAllowed(target); err != nil {
			return BatchReport{}, err
		}
		abs, err := filepath.Abs(target)
		if err != nil {
			return BatchReport{}, fmt.Errorf("resolve path %s: %w", target, err)
		}
		info, err := os.Stat(abs)
		if err != nil {
			return BatchReport{}, fmt.Errorf("stat target %s: %w", target, err)
		}
		if !info.IsDir() {
			return BatchReport{}, fmt.Errorf("target is not a directory: %s", target)
		}

		if _, err := os.Stat(filepath.Join(abs, "SKILL.md")); err == nil {
			if !seenDirs.Has(abs) {
				seenDirs.Add(abs)
				rep, lintErr := LintSkill(abs, strict)
				if lintErr != nil {
					return BatchReport{}, lintErr
				}
				allReports = append(allReports, rep)
			}
			continue
		}

		skillDirs, err := discoverSkillDirs(abs)
		if err != nil {
			return BatchReport{}, err
		}
		for _, dir := range skillDirs {
			dirAbs, absErr := filepath.Abs(dir)
			if absErr != nil {
				return BatchReport{}, fmt.Errorf("resolve skill dir %s: %w", dir, absErr)
			}
			if !seenDirs.Has(dirAbs) {
				seenDirs.Add(dirAbs)
				rep, lintErr := LintSkill(dirAbs, strict)
				if lintErr != nil {
					return BatchReport{}, lintErr
				}
				allReports = append(allReports, rep)
			}
		}
	}

	rootDir := strings.Join(targets, ", ")
	return BuildBatchReport(allReports, rootDir, strict), nil
}

// LintAll discovers and lints all skill directories under rootDir.
func LintAll(rootDir string, strict bool) (BatchReport, error) {
	return LintTargets([]string{rootDir}, strict)
}

type loadedSkillFiles struct {
	relFiles    []string
	allContents map[string]string
	mdContents  map[string]string
}

func loadSkillDirectoryFiles(skillDirAbs string) (loadedSkillFiles, error) {
	root, err := os.OpenRoot(skillDirAbs)
	if err != nil {
		return loadedSkillFiles{}, err
	}
	defer func() { _ = root.Close() }()

	out := loadedSkillFiles{
		allContents: make(map[string]string),
		mdContents:  make(map[string]string),
	}

	err = fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		out.relFiles = append(out.relFiles, relSlash)
		info, infoErr := d.Info()
		if infoErr != nil || !info.Mode().IsRegular() || info.Size() > maxLintFileBytes {
			return nil
		}
		raw, readErr := root.ReadFile(rel)
		if readErr == nil {
			content := string(raw)
			out.allContents[relSlash] = content
			if strings.HasSuffix(relSlash, ".md") {
				out.mdContents[relSlash] = content
			}
		}
		return nil
	})
	if err != nil {
		return loadedSkillFiles{}, err
	}
	slices.Sort(out.relFiles)
	return out, nil
}

func discoverSkillDirs(rootAbs string) ([]string, error) {
	info, err := os.Stat(rootAbs)
	if err != nil {
		return nil, fmt.Errorf("stat root dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", rootAbs)
	}

	if _, err := os.Stat(filepath.Join(rootAbs, "SKILL.md")); err == nil {
		return []string{rootAbs}, nil
	}

	candidates := []string{
		filepath.Join(rootAbs, "skills"),
		filepath.Join(rootAbs, ".agent", "skills"),
		rootAbs,
	}
	seen := set.New[string]()
	for _, parent := range candidates {
		entries, readErr := os.ReadDir(parent)
		if readErr != nil {
			continue
		}
		for _, d := range entries {
			if !d.IsDir() {
				continue
			}
			cand := filepath.Clean(filepath.Join(parent, d.Name()))
			if _, statErr := os.Stat(filepath.Join(cand, "SKILL.md")); statErr == nil {
				seen.Add(cand)
			}
		}
	}
	return set.Sorted(seen), nil
}

type severityCounts struct {
	errors   int
	warnings int
}

func countSeverities(findings []Finding) severityCounts {
	var counts severityCounts
	for _, f := range findings {
		switch f.Severity {
		case SeverityError:
			counts.errors++
		case SeverityWarning:
			counts.warnings++
		}
	}
	return counts
}
