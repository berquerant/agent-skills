package skillinstall

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/set"
	"github.com/berquerant/agent-skills/internal/store"
)

const (
	// ActionCreate indicates a bundled skill directory does not yet exist in TargetDir.
	ActionCreate = "create"
	// ActionReplace indicates an existing bundled skill directory will be replaced cleanly.
	ActionReplace = "replace"

	// Standard POSIX permissions for extracted skills; scripts/ needs execute bits because
	// Go embed.FS does not retain Unix executable flags.
	dirPerm    os.FileMode = 0o755
	filePerm   os.FileMode = 0o644
	scriptPerm os.FileMode = 0o755

	tmpPrefix = ".tmp-agent-skills-"
	bakPrefix = ".bak-agent-skills-"
)

// Options configures embedded skill extraction into a destination directory.
type Options struct {
	SkillsFS  fs.FS  // Filesystem rooted at the skills directory (each skill is a child dir).
	TargetDir string // Destination directory where skill subdirectories are created or replaced.
	DryRun    bool   // When true, inspects TargetDir and returns the plan without mutating disk.
}

// SkillResult records the planned or completed action for a single bundled skill.
type SkillResult struct {
	Name   string // Skill directory name.
	Action string // ActionCreate or ActionReplace.
}

// Result summarizes an Install execution or dry-run plan.
type Result struct {
	TargetDir string        // Cleaned destination directory path.
	DryRun    bool          // True when no filesystem mutations were performed.
	Skills    []SkillResult // Sorted bundled skills created/replaced (or planned).
	Preserved []string      // Sorted pre-existing non-bundled entries left untouched.
	Warnings  []string      // Non-fatal warnings (e.g. leftover staging/backup entries).
}

// ListSkills returns sorted directory names directly under skillsFS that contain SKILL.md.
func ListSkills(skillsFS fs.FS) ([]string, error) {
	if skillsFS == nil {
		return nil, errors.New("skills filesystem is nil")
	}
	entries, err := fs.ReadDir(skillsFS, ".")
	if err != nil {
		return nil, fmt.Errorf("read embedded skills directory: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		skillMD := path.Join(entry.Name(), "SKILL.md")
		info, statErr := fs.Stat(skillsFS, skillMD)
		if statErr != nil || info.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	slices.Sort(names)
	return names, nil
}

// Install validates TargetDir, computes create/replace actions for every bundled skill,
// and unless DryRun is true, atomically stages and swaps each skill directory inside os.OpenRoot.
// Pre-existing entries not present in SkillsFS are left untouched.
func Install(opts Options) (Result, error) {
	skills, err := ListSkills(opts.SkillsFS)
	if err != nil {
		return Result{}, err
	}
	targetDir, err := validateTargetDir(opts.TargetDir)
	if err != nil {
		return Result{}, err
	}

	targetExists, err := inspectTargetDir(targetDir)
	if err != nil {
		return Result{}, err
	}

	if !targetExists {
		res := Result{
			TargetDir: targetDir,
			DryRun:    opts.DryRun,
			Skills:    make([]SkillResult, 0, len(skills)),
		}
		for _, name := range skills {
			res.Skills = append(res.Skills, SkillResult{Name: name, Action: ActionCreate})
		}
		if opts.DryRun {
			return res, nil
		}
		if err := os.MkdirAll(targetDir, dirPerm); err != nil {
			return Result{}, fmt.Errorf("create target directory %q: %w", targetDir, err)
		}
	}

	return installIntoExistingRoot(opts, targetDir, skills)
}

func validateTargetDir(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("target directory must not be empty")
	}
	clean := filepath.Clean(trimmed)
	if err := guard.CheckPathAllowed(clean); err != nil {
		return "", err
	}
	return clean, nil
}

func inspectTargetDir(targetDir string) (bool, error) {
	info, err := os.Stat(targetDir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("stat target directory %q: %w", targetDir, err)
	}
	if !info.IsDir() {
		return false, fmt.Errorf("target path %q exists and is not a directory", targetDir)
	}
	// Guard against accidentally pointing install at a single skill directory.
	if _, skillErr := os.Stat(filepath.Join(targetDir, "SKILL.md")); skillErr == nil {
		return false, fmt.Errorf("target directory %q contains SKILL.md directly; specify the parent skills directory instead", targetDir)
	}
	return true, nil
}

// installPlan holds the sorted deploy actions, preserved entries, and leftover warnings for TargetDir.
type installPlan struct {
	skills    []SkillResult
	preserved []string
	warnings  []string
}

func installIntoExistingRoot(opts Options, targetDir string, skills []string) (Result, error) {
	root, err := os.OpenRoot(targetDir)
	if err != nil {
		return Result{}, fmt.Errorf("open target directory %q: %w", targetDir, err)
	}
	defer func() { _ = root.Close() }()

	skillSet := set.New(skills...)

	plan, err := buildPlan(root, skills, skillSet)
	if err != nil {
		return Result{}, err
	}

	res := Result{
		TargetDir: targetDir,
		DryRun:    opts.DryRun,
		Skills:    plan.skills,
		Preserved: plan.preserved,
		Warnings:  plan.warnings,
	}
	if opts.DryRun {
		return res, nil
	}

	for _, item := range plan.skills {
		if err := deploySkill(root, opts.SkillsFS, item); err != nil {
			return Result{}, err
		}
	}
	return res, nil
}

func buildPlan(root *os.Root, skills []string, skillSet set.Set[string]) (installPlan, error) {
	actions := make([]SkillResult, 0, len(skills))
	for _, name := range skills {
		info, err := root.Lstat(name)
		if err != nil {
			if os.IsNotExist(err) {
				actions = append(actions, SkillResult{Name: name, Action: ActionCreate})
				continue
			}
			return installPlan{}, fmt.Errorf("inspect existing entry %q: %w", name, err)
		}
		// Never follow symlinks or wipe non-directory files that collide with a skill name.
		if info.Mode()&os.ModeSymlink != 0 {
			return installPlan{}, fmt.Errorf("existing entry %q is a symlink; refusing to replace", name)
		}
		if !info.IsDir() {
			return installPlan{}, fmt.Errorf("existing entry %q is not a directory; refusing to replace", name)
		}
		actions = append(actions, SkillResult{Name: name, Action: ActionReplace})
	}

	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return installPlan{}, fmt.Errorf("read target directory entries: %w", err)
	}
	var preserved, leftovers []string
	for _, entry := range entries {
		name := entry.Name()
		if skillSet.Has(name) {
			continue
		}
		if strings.HasPrefix(name, tmpPrefix) || strings.HasPrefix(name, bakPrefix) {
			leftovers = append(leftovers, name)
			continue
		}
		preserved = append(preserved, name)
	}
	slices.Sort(preserved)
	slices.Sort(leftovers)
	warnings := make([]string, 0, len(leftovers))
	for _, name := range leftovers {
		// Avoid auto-deleting because concurrent installs do not share a lock file.
		warnings = append(warnings, fmt.Sprintf("leftover temporary or backup entry %q found in target directory (remove manually if no install is running)", name))
	}
	return installPlan{
		skills:    actions,
		preserved: preserved,
		warnings:  warnings,
	}, nil
}

// deployOps abstracts rename and recursive removal inside os.Root so white-box tests
// can inject failures without mutating package-level state.
type deployOps struct {
	rename    func(oldname, newname string) error
	removeAll func(name string) error
}

func defaultDeployOps(root *os.Root) deployOps {
	return deployOps{
		rename:    root.Rename,
		removeAll: root.RemoveAll,
	}
}

func deploySkill(root *os.Root, skillsFS fs.FS, item SkillResult) error {
	return deploySkillWithOps(root, skillsFS, item, defaultDeployOps(root))
}

func deploySkillWithOps(root *os.Root, skillsFS fs.FS, item SkillResult, ops deployOps) error {
	stageName := tmpPrefix + item.Name + "-" + store.GenerateID()
	if err := stageSkillDir(root, skillsFS, item.Name, stageName); err != nil {
		_ = ops.removeAll(stageName)
		return fmt.Errorf("stage skill %q: %w", item.Name, err)
	}

	if item.Action == ActionCreate {
		if err := ops.rename(stageName, item.Name); err != nil {
			_ = ops.removeAll(stageName)
			return fmt.Errorf("install skill %q: %w", item.Name, err)
		}
		return nil
	}

	bakName := bakPrefix + item.Name + "-" + store.GenerateID()
	if err := ops.rename(item.Name, bakName); err != nil {
		_ = ops.removeAll(stageName)
		return fmt.Errorf("backup existing skill %q: %w", item.Name, err)
	}
	if err := ops.rename(stageName, item.Name); err != nil {
		_ = ops.removeAll(stageName)
		if rbErr := ops.rename(bakName, item.Name); rbErr != nil {
			return fmt.Errorf("replace skill %q: %w (rollback from %q also failed: %v)", item.Name, err, bakName, rbErr)
		}
		return fmt.Errorf("replace skill %q: %w", item.Name, err)
	}
	if err := ops.removeAll(bakName); err != nil {
		return fmt.Errorf("remove backup for skill %q (%s): %w", item.Name, bakName, err)
	}
	return nil
}

func stageSkillDir(root *os.Root, skillsFS fs.FS, skillName, stageName string) error {
	if err := root.Mkdir(stageName, dirPerm); err != nil {
		return err
	}
	return fs.WalkDir(skillsFS, skillName, func(srcPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if srcPath == skillName {
			return nil
		}
		relInSkill := strings.TrimPrefix(srcPath, skillName+"/")
		destRel := filepath.Join(stageName, filepath.FromSlash(relInSkill))
		if d.IsDir() {
			return root.MkdirAll(destRel, dirPerm)
		}
		data, err := fs.ReadFile(skillsFS, srcPath)
		if err != nil {
			return err
		}
		if strings.HasSuffix(relInSkill, ".md") {
			data = []byte(RewriteLintCommand(string(data)))
		}
		perm := filePerm
		if strings.HasPrefix(relInSkill, "scripts/") {
			perm = scriptPerm
		}
		parent := filepath.Dir(destRel)
		if err := root.MkdirAll(parent, dirPerm); err != nil {
			return err
		}
		return root.WriteFile(destRel, data, perm)
	})
}
