package skilllint

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/set"
)

const maxLintFileBytes = 2 * 1024 * 1024

// Options configures skill linting behavior.
type Options struct {
	// Strict treats warnings as failures.
	Strict bool
	// RegistrationDocs lists optional repo-root-relative Markdown files checked by Check H
	// in addition to README.md and AGENTS.md.
	RegistrationDocs []string
	// ProtocolRulesFile is an optional path to a JSON rules file enabling Check L
	// (prose forbidden patterns and point-of-use protocol gates). When empty, Check L is skipped.
	ProtocolRulesFile string
}

// LintSkill runs automated quality checks A through L on a single skill directory.
func LintSkill(skillDir string, strict bool) (SkillReport, error) {
	return LintSkillWithOptions(skillDir, Options{Strict: strict})
}

// LintSkillWithOptions runs automated quality checks A through L on a single skill directory with custom options.
func LintSkillWithOptions(skillDir string, opts Options) (SkillReport, error) {
	extraDocs, err := validateRegistrationDocs(opts.RegistrationDocs)
	if err != nil {
		return SkillReport{}, err
	}
	protocolRules, err := loadProtocolRules(opts.ProtocolRulesFile)
	if err != nil {
		return SkillReport{}, err
	}
	opts.RegistrationDocs = extraDocs
	return lintSkillWithIndex(skillDir, opts, newRepoIndex(), protocolRules)
}

func lintSkillWithIndex(skillDir string, opts Options, idx *repoIndex, protocolRules *compiledProtocolRules) (SkillReport, error) {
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
	findings = append(findings, checkBFrontmatter(fm, skillName)...)
	findings = append(findings, checkCFrontmatterDesc(fm.Description)...)
	findings = append(findings, checkDStructureAndVerify(lines)...)
	findings = append(findings, checkELinksAndPortability(skillDirAbs, loaded.mdContents)...)
	findings = append(findings, checkFScriptPermissions(skillDirAbs, loaded.relFiles)...)
	findings = append(findings, checkHRepoRegistration(repoRegCheckInput{
		repoRoot:    repoRoot,
		skillDirAbs: skillDirAbs,
		skillName:   skillName,
		extraDocs:   opts.RegistrationDocs,
		index:       idx,
	})...)
	findings = append(findings, checkKCommandAndPromptHygiene(loaded.mdContents)...)
	findings = append(findings, checkLProtocolGatesAndThresholds(protocolRules, skillName, skillContent, loaded.mdContents)...)

	siblingRes := checkGSiblingReferences(siblingCheckInput{
		skillsRoot:  skillsRoot,
		repoRoot:    repoRoot,
		skillName:   skillName,
		allContents: loaded.allContents,
		index:       idx,
	})
	findings = append(findings, siblingRes.findings...)
	dupHeadings := checkIDuplicateHeadings(duplicateHeadingInput{
		skillDirAbs: skillDirAbs,
		skillsRoot:  skillsRoot,
		repoRoot:    repoRoot,
		skillName:   skillName,
		index:       idx,
	})
	extURLs := checkJExternalURLs(loaded.allContents)

	counts := countSeverities(findings)
	passed := counts.errors == 0 && (!opts.Strict || counts.warnings == 0)

	if findings == nil {
		findings = []Finding{}
	}
	return SkillReport{
		OK:                true,
		Passed:            passed,
		Strict:            opts.Strict,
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
	return LintTargetsWithOptions(targets, Options{Strict: strict})
}

// LintTargetsWithOptions discovers and lints skill directories for the specified targets with custom options.
func LintTargetsWithOptions(targets []string, opts Options) (BatchReport, error) {
	extraDocs, err := validateRegistrationDocs(opts.RegistrationDocs)
	if err != nil {
		return BatchReport{}, err
	}
	protocolRules, err := loadProtocolRules(opts.ProtocolRulesFile)
	if err != nil {
		return BatchReport{}, err
	}
	opts.RegistrationDocs = extraDocs

	if len(targets) == 0 {
		targets = []string{"."}
	}

	idx := newRepoIndex()
	allReports := []SkillReport{}
	seenDirs := set.New[string]()

	for _, target := range targets {
		skillDirs, err := resolveTargetSkillDirs(target)
		if err != nil {
			return BatchReport{}, err
		}
		for _, dirAbs := range skillDirs {
			canon := canonicalPath(dirAbs)
			if seenDirs.Has(canon) {
				continue
			}
			seenDirs.Add(canon)
			rep, lintErr := lintSkillWithIndex(dirAbs, opts, idx, protocolRules)
			if lintErr != nil {
				return BatchReport{}, lintErr
			}
			allReports = append(allReports, rep)
		}
	}

	rootDir := strings.Join(targets, ", ")
	return BuildBatchReport(allReports, rootDir, opts.Strict), nil
}

func validateRegistrationDocs(docs []string) ([]string, error) {
	out := make([]string, 0, len(docs))
	for _, raw := range docs {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		clean := filepath.Clean(trimmed)
		if clean == "." || !filepath.IsLocal(clean) {
			return nil, fmt.Errorf("invalid registration_doc %q: must be a repo-relative path", raw)
		}
		if err := guard.CheckPathAllowed(clean); err != nil {
			return nil, fmt.Errorf("registration_doc %q: %w", raw, err)
		}
		out = append(out, clean)
	}
	return out, nil
}

func resolveTargetSkillDirs(target string) ([]string, error) {
	if err := guard.CheckPathAllowed(target); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(target)
	if err != nil {
		return nil, fmt.Errorf("resolve path %s: %w", target, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("stat target %s: %w", target, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("target is not a directory: %s", target)
	}
	if _, err := os.Stat(filepath.Join(abs, "SKILL.md")); err == nil {
		return []string{abs}, nil
	}
	skillDirs, err := discoverSkillDirs(abs)
	if err != nil {
		return nil, err
	}
	resolved := make([]string, 0, len(skillDirs))
	for _, dir := range skillDirs {
		dirAbs, absErr := filepath.Abs(dir)
		if absErr != nil {
			return nil, fmt.Errorf("resolve skill dir %s: %w", dir, absErr)
		}
		resolved = append(resolved, dirAbs)
	}
	return resolved, nil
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

	candidates := skillSearchParents(rootAbs, rootAbs)
	seen := set.New[string]()
	var dirs []string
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
				canon := canonicalPath(cand)
				if seen.Has(canon) {
					continue
				}
				seen.Add(canon)
				dirs = append(dirs, cand)
			}
		}
	}
	slices.Sort(dirs)
	return dirs, nil
}

func skillSearchParents(repoRoot string, extra ...string) []string {
	parents := make([]string, 0, 3+len(extra))
	parents = append(parents,
		filepath.Join(repoRoot, "skills"),
		filepath.Join(repoRoot, ".agent", "skills"),
		filepath.Join(repoRoot, ".agents", "skills"),
	)
	return append(parents, extra...)
}

func canonicalPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(path)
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
