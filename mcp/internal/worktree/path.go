package worktree

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/guard"
	"github.com/berquerant/agent-skills/mcp/internal/pathutil"
)

var (
	sshSCPPattern = regexp.MustCompile(`^[^@]+@[^:]+:(.+)$`)
	schemePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://[^/]+/(.+)$`)
)

// ParseRemoteURL extracts owner (or group/subgroup) and repo name from an SSH or HTTPS git remote URL.
func ParseRemoteURL(rawURL string) (string, string, error) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return "", "", fmt.Errorf("remote_url is empty")
	}

	var repoPath string
	switch {
	case schemePattern.MatchString(u):
		repoPath = schemePattern.FindStringSubmatch(u)[1]
	case sshSCPPattern.MatchString(u):
		repoPath = sshSCPPattern.FindStringSubmatch(u)[1]
	default:
		return "", "", fmt.Errorf("unsupported remote_url format %q", rawURL)
	}

	repoPath = strings.TrimSuffix(strings.Trim(repoPath, "/"), ".git")
	idx := strings.LastIndex(repoPath, "/")
	if idx <= 0 || idx >= len(repoPath)-1 {
		return "", "", fmt.Errorf("cannot extract owner/repo from remote_url %q", rawURL)
	}

	owner := repoPath[:idx]
	repo := repoPath[idx+1:]
	if err := validateSegment("owner", owner); err != nil {
		return "", "", err
	}
	if err := validateSegment("repo", repo); err != nil {
		return "", "", err
	}
	return owner, repo, nil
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

	owner, repo, err := resolveOwnerRepo(in)
	if err != nil {
		return ResolvePathOutput{}, err
	}

	cleanRoot := filepath.Clean(root)
	switch in.Mode {
	case ModeShared:
		if owner == "" || repo == "" {
			return ResolvePathOutput{}, fmt.Errorf("owner and repo (or remote_url) are required for shared mode")
		}
		return ResolvePathOutput{
			Path:            filepath.Join(cleanRoot, filepath.FromSlash(owner), repo, sanitizedBranch),
			Owner:           owner,
			Repo:            repo,
			SanitizedBranch: sanitizedBranch,
			Warnings:        warnings,
		}, nil
	case ModeLocal:
		return ResolvePathOutput{
			Path:            filepath.Join(cleanRoot, ".git-worktree", sanitizedBranch),
			SanitizedBranch: sanitizedBranch,
			Warnings:        warnings,
		}, nil
	case ModeExternal:
		if repo == "" {
			return ResolvePathOutput{}, fmt.Errorf("repo (or remote_url) is required for external mode")
		}
		return ResolvePathOutput{
			Path:            filepath.Join(cleanRoot, ".git-worktree", "_external", repo, sanitizedBranch),
			Owner:           owner,
			Repo:            repo,
			SanitizedBranch: sanitizedBranch,
			Warnings:        warnings,
		}, nil
	default:
		return ResolvePathOutput{}, fmt.Errorf("invalid mode %q (expected shared, local, or external)", in.Mode)
	}
}

func resolveOwnerRepo(in ResolvePathInput) (string, string, error) {
	owner := strings.TrimSpace(in.Owner)
	repo := strings.TrimSpace(in.Repo)
	if strings.TrimSpace(in.RemoteURL) != "" {
		parsedOwner, parsedRepo, err := ParseRemoteURL(in.RemoteURL)
		if err != nil {
			return "", "", err
		}
		if owner == "" {
			owner = parsedOwner
		}
		if repo == "" {
			repo = parsedRepo
		}
	}
	if owner != "" {
		if err := validateSegment("owner", owner); err != nil {
			return "", "", err
		}
	}
	if repo != "" {
		if err := validateSegment("repo", repo); err != nil {
			return "", "", err
		}
	}
	return owner, repo, nil
}

func validatePathInput(field, val string) error {
	if strings.ContainsRune(val, '\x00') {
		return fmt.Errorf("%s contains null byte", field)
	}
	for _, part := range strings.Split(filepath.ToSlash(val), "/") {
		if part == ".." {
			return fmt.Errorf("%s must not contain '..' traversal", field)
		}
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
