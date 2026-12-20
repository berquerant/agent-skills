package worktree

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ParseListInput specifies parameters for worktree_parse_list.
type ParseListInput struct {
	PorcelainOutput string `json:"porcelain_output" jsonschema:"Raw stdout from 'git worktree list --porcelain'"`
	AnchorRoot      string `json:"anchor_root,omitempty" jsonschema:"Optional anchor repository root to flag staged external worktrees"`
}

// WorktreeEntry represents a single stanza from 'git worktree list --porcelain'.
type WorktreeEntry struct {
	Path             string `json:"path"`
	Head             string `json:"head,omitempty"`
	Branch           string `json:"branch,omitempty"`
	Detached         bool   `json:"detached,omitempty"`
	Bare             bool   `json:"bare,omitempty"`
	Locked           bool   `json:"locked,omitempty"`
	LockReason       string `json:"lock_reason,omitempty"`
	Prunable         bool   `json:"prunable,omitempty"`
	PrunableReason   string `json:"prunable_reason,omitempty"`
	IsExternalStaged bool   `json:"is_external_staged,omitempty"`
}

// ParseListOutput holds structured worktree entries and summary counts.
type ParseListOutput struct {
	Entries             []WorktreeEntry `json:"entries"`
	StaleCount          int             `json:"stale_count"`
	ExternalStagedCount int             `json:"external_staged_count"`
}

// ParseWorktreeList parses the stdout of 'git worktree list --porcelain' without executing git.
func ParseWorktreeList(in ParseListInput) (ParseListOutput, error) {
	if err := validatePathInput("anchor_root", in.AnchorRoot); err != nil {
		return ParseListOutput{}, err
	}

	var externalPrefix string
	if root := strings.TrimSpace(in.AnchorRoot); root != "" {
		externalPrefix = filepath.Clean(filepath.Join(root, ".git-worktree", "_external")) + string(filepath.Separator)
	}

	raw := strings.ReplaceAll(in.PorcelainOutput, "\r\n", "\n")
	out := ParseListOutput{Entries: []WorktreeEntry{}}
	var current *WorktreeEntry

	flush := func() {
		if current == nil {
			return
		}
		if externalPrefix != "" {
			cleanEntry := filepath.Clean(current.Path)
			if strings.HasPrefix(cleanEntry, externalPrefix) {
				current.IsExternalStaged = true
				out.ExternalStagedCount++
			}
		}
		if current.Prunable {
			out.StaleCount++
		}
		out.Entries = append(out.Entries, *current)
		current = nil
	}

	for line := range strings.SplitSeq(raw, "\n") {
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "worktree ") {
			flush()
			current = &WorktreeEntry{
				Path: strings.TrimPrefix(line, "worktree "),
			}
			continue
		}
		if current == nil {
			return ParseListOutput{}, fmt.Errorf("unexpected porcelain line before 'worktree ': %q", line)
		}
		applyPorcelainLine(current, line)
	}
	flush()

	return out, nil
}

func applyPorcelainLine(entry *WorktreeEntry, line string) {
	switch {
	case strings.HasPrefix(line, "HEAD "):
		entry.Head = strings.TrimPrefix(line, "HEAD ")
	case strings.HasPrefix(line, "branch "):
		br := strings.TrimPrefix(line, "branch ")
		entry.Branch = strings.TrimPrefix(br, "refs/heads/")
	case line == "detached":
		entry.Detached = true
	case line == "bare":
		entry.Bare = true
	case line == "locked":
		entry.Locked = true
	case strings.HasPrefix(line, "locked "):
		entry.Locked = true
		entry.LockReason = strings.TrimPrefix(line, "locked ")
	case line == "prunable":
		entry.Prunable = true
	case strings.HasPrefix(line, "prunable "):
		entry.Prunable = true
		entry.PrunableReason = strings.TrimPrefix(line, "prunable ")
	}
}
