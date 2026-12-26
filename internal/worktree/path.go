package worktree

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/pathutil"
)

var (
	sshSCPPattern = regexp.MustCompile(`^[^@]+@[^:]+:(.+)$`)
	schemePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://[^/]+/(.+)$`)
)

// RepoIdentity identifies a repository's owner (or group/subgroup) and repository name.
type RepoIdentity struct {
	Owner string
	Repo  string
}

// ParseRemoteURL extracts owner (or group/subgroup) and repo name from an SSH or HTTPS git remote URL.
func ParseRemoteURL(rawURL string) (RepoIdentity, error) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return RepoIdentity{}, fmt.Errorf("remote_url is empty")
	}

	var repoPath string
	if m := schemePattern.FindStringSubmatch(u); m != nil {
		repoPath = m[1]
	} else if m := sshSCPPattern.FindStringSubmatch(u); m != nil {
		repoPath = m[1]
	} else {
		return RepoIdentity{}, fmt.Errorf("unsupported remote_url format %q", rawURL)
	}

	repoPath = strings.TrimSuffix(strings.Trim(repoPath, "/"), ".git")
	idx := strings.LastIndex(repoPath, "/")
	if idx <= 0 || idx >= len(repoPath)-1 {
		return RepoIdentity{}, fmt.Errorf("cannot extract owner/repo from remote_url %q", rawURL)
	}

	owner := repoPath[:idx]
	repo := repoPath[idx+1:]
	if err := validateSegment("owner", owner); err != nil {
		return RepoIdentity{}, err
	}
	if err := validateSegment("repo", repo); err != nil {
		return RepoIdentity{}, err
	}
	return RepoIdentity{Owner: owner, Repo: repo}, nil
}

// ResolvePath computes a deterministic worktree path for shared, local, or external layouts.
func ResolvePath(in ResolvePathInput) (ResolvePathOutput, error) {
	root := strings.TrimSpace(in.RootDir)
	if root == "" {
		return ResolvePathOutput{}, fmt.Errorf("root_dir is required")
	}
	if err := validatePathInput("root_dir", root); err != nil {
		return ResolvePathOutput{}, err
	}

	rawBranch := strings.TrimSpace(in.BranchOrRef)
	if rawBranch == "" {
		return ResolvePathOutput{}, fmt.Errorf("branch_or_ref is required")
	}
	if err := validatePathInput("branch_or_ref", rawBranch); err != nil {
		return ResolvePathOutput{}, err
	}
	sanitizedBranch, err := pathutil.SanitizeSlug(rawBranch)
	if err != nil {
		return ResolvePathOutput{}, fmt.Errorf("invalid branch_or_ref: %w", err)
	}

	var warnings []string
	if sanitizedBranch != rawBranch {
		warnings = append(warnings, fmt.Sprintf("branch_or_ref %q normalized to %q", rawBranch, sanitizedBranch))
	}

	id, err := resolveOwnerRepo(in)
	if err != nil {
		return ResolvePathOutput{}, err
	}

	return formatModePath(modePathParams{
		mode:            in.Mode,
		cleanRoot:       filepath.Clean(root),
		id:              id,
		sanitizedBranch: sanitizedBranch,
		warnings:        warnings,
	})
}

type modePathParams struct {
	mode            PathMode
	cleanRoot       string
	id              RepoIdentity
	sanitizedBranch string
	warnings        []string
}

func formatModePath(p modePathParams) (ResolvePathOutput, error) {
	switch p.mode {
	case ModeShared:
		if p.id.Owner == "" || p.id.Repo == "" {
			return ResolvePathOutput{}, fmt.Errorf("owner and repo (or remote_url) are required for shared mode")
		}
		return ResolvePathOutput{
			Path:            filepath.Join(p.cleanRoot, filepath.FromSlash(p.id.Owner), p.id.Repo, p.sanitizedBranch),
			Owner:           p.id.Owner,
			Repo:            p.id.Repo,
			SanitizedBranch: p.sanitizedBranch,
			Warnings:        p.warnings,
		}, nil
	case ModeLocal:
		return ResolvePathOutput{
			Path:            filepath.Join(p.cleanRoot, ".git-worktree", p.sanitizedBranch),
			SanitizedBranch: p.sanitizedBranch,
			Warnings:        p.warnings,
		}, nil
	case ModeExternal:
		if p.id.Repo == "" {
			return ResolvePathOutput{}, fmt.Errorf("repo (or remote_url) are required for external mode")
		}
		return ResolvePathOutput{
			Path:            filepath.Join(p.cleanRoot, ".git-worktree", "_external", p.id.Repo, p.sanitizedBranch),
			Owner:           p.id.Owner,
			Repo:            p.id.Repo,
			SanitizedBranch: p.sanitizedBranch,
			Warnings:        p.warnings,
		}, nil
	default:
		return ResolvePathOutput{}, fmt.Errorf("invalid mode %q (expected shared, local, or external)", p.mode)
	}
}

func resolveOwnerRepo(in ResolvePathInput) (RepoIdentity, error) {
	id := RepoIdentity{
		Owner: strings.TrimSpace(in.Owner),
		Repo:  strings.TrimSpace(in.Repo),
	}
	if strings.TrimSpace(in.RemoteURL) != "" {
		parsed, err := ParseRemoteURL(in.RemoteURL)
		if err != nil {
			return RepoIdentity{}, err
		}
		if id.Owner == "" {
			id.Owner = parsed.Owner
		}
		if id.Repo == "" {
			id.Repo = parsed.Repo
		}
	}
	if id.Owner != "" {
		if err := validateSegment("owner", id.Owner); err != nil {
			return RepoIdentity{}, err
		}
	}
	if id.Repo != "" {
		if err := validateSegment("repo", id.Repo); err != nil {
			return RepoIdentity{}, err
		}
	}
	return id, nil
}

func validatePathInput(field, val string) error {
	if strings.ContainsRune(val, '\x00') {
		return fmt.Errorf("%s contains null byte", field)
	}
	for part := range strings.SplitSeq(filepath.ToSlash(val), "/") {
		if part == ".." {
			return fmt.Errorf("%s must not contain '..' traversal", field)
		}
	}
	if strings.HasPrefix(strings.TrimSpace(val), "-") {
		return fmt.Errorf("%s must not start with '-'", field)
	}
	if strings.TrimSpace(val) != "" {
		if err := guard.CheckPathAllowed(val); err != nil {
			return fmt.Errorf("%s: %w", field, err)
		}
	}
	return nil
}

func validateSegment(field, val string) error {
	if err := validatePathInput(field, val); err != nil {
		return err
	}
	if strings.HasPrefix(val, "-") {
		return fmt.Errorf("%s must not start with '-'", field)
	}
	return nil
}
