package snippetmgr

import (
	"fmt"
	"os"
	"path/filepath"
)

// Get retrieves metadata, verifies integrity (status, read-only immutability, SHA-256),
// and by default returns the snippet body with a fixed-prefix temp_script_path.
func (m *Manager) Get(in GetInput) (GetOutput, error) {
	target, err := resolveSnippetTarget(targetRefInput{
		Name:    in.Name,
		Scope:   in.Scope,
		Project: in.Project,
		Branch:  in.Branch,
	})
	if err != nil {
		return GetOutput{}, err
	}

	var out GetOutput
	err = m.locks.WithRLock(target.lockKey(), func() error {
		res, err := m.loadTargetVersion(target, in.Version)
		if err != nil {
			return err
		}
		out = m.buildVerifiedGetOutput(res.Meta, *res.Version, getOutputOpts{
			excludeBody:        in.ExcludeBody,
			includeHistory:     in.IncludeHistory,
			includeInvocations: in.IncludeInvocations,
		})
		return nil
	})
	return out, err
}

type getOutputOpts struct {
	excludeBody        bool
	includeHistory     bool
	includeInvocations bool
}

func (m *Manager) buildVerifiedGetOutput(meta SnippetMeta, ver VersionRecord, opts getOutputOpts) GetOutput {
	out := GetOutput{
		Name:           meta.Name,
		Project:        meta.Project,
		Branch:         meta.Branch,
		Scope:          meta.Scope,
		Language:       meta.Language,
		Extension:      meta.Extension,
		Purpose:        meta.Purpose,
		AccessMode:     meta.AccessMode,
		LatestVersion:  meta.LatestVersion,
		Version:        ver.Version,
		Status:         ver.Status,
		AuditLevel:     ver.AuditLevel,
		AuditRating:    ver.AuditRating,
		Filename:       ver.Filename,
		CreatedAt:      ver.CreatedAt,
		UpdatedAt:      meta.UpdatedAt,
		ExpectedSHA256: ver.SHA256,
		Issues:         []string{},
	}
	if opts.includeHistory {
		out.Versions = meta.Versions
	}
	if opts.includeInvocations {
		out.Invocations = meta.Invocations
	}
	if _, langErr := NormalizeLanguage(meta.Language); langErr != nil {
		out.Issues = append(out.Issues, fmt.Sprintf("unsupported language %q (supported: bash, sh, zsh, mksh, go, python)", meta.Language))
	}
	if ver.Status != StatusActive {
		out.Issues = append(out.Issues, fmt.Sprintf("version %d status is %q (expected active)", ver.Version, ver.Status))
	}

	if ver.Status != StatusCleaned {
		m.verifyStoredSnippetFile(&out, meta, ver, opts.excludeBody)
	}

	out.Valid = len(out.Issues) == 0
	if out.Valid {
		guidance := buildExecutionGuidance(meta, ver)
		out.TempScriptPath = guidance.tempScriptPath
		out.TempBinaryPath = guidance.tempBinaryPath
		out.BuildCommand = guidance.buildCommand
		out.VerifyCommand = guidance.verifyCommand
		out.PreExecutionNotice = guidance.preExecutionNotice
	}
	return out
}

func (m *Manager) verifyStoredSnippetFile(out *GetOutput, meta SnippetMeta, ver VersionRecord, excludeBody bool) {
	relPath := filepath.Join(meta.Project, meta.Branch, string(meta.Scope), filepath.Base(ver.Filename))
	err := m.withRoot(func(root *os.Root) error {
		info, statErr := root.Lstat(relPath)
		if statErr != nil {
			out.Issues = append(out.Issues, "snippet file missing or unreadable")
			return nil
		}
		if !info.Mode().IsRegular() {
			out.Issues = append(out.Issues, "snippet file is not a regular file")
			return nil
		}
		integrityOK := true
		if mode := info.Mode().Perm(); mode&anyWriteBits != 0 {
			integrityOK = false
			out.Issues = append(out.Issues, fmt.Sprintf("snippet file is writable (mode %04o; expected read-only 0400)", mode))
		}
		raw, readErr := root.ReadFile(relPath)
		if readErr != nil {
			out.Issues = append(out.Issues, "read snippet file failed")
			return nil
		}
		out.ActualSHA256 = sha256Hex(raw)
		if out.ActualSHA256 != ver.SHA256 {
			integrityOK = false
			out.Issues = append(out.Issues, "SHA-256 digest mismatch (file modified outside snippet-manager)")
		}
		if integrityOK {
			out.BodyAvailable = true
			if !excludeBody {
				out.Body = string(raw)
			}
		}
		return nil
	})
	if err != nil {
		out.Issues = append(out.Issues, "open snippet root failed")
	}
}
