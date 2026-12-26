package checkpoint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/pathutil"
	"github.com/berquerant/agent-skills/internal/store"
)

// Size limits cap individual append entries (16 KiB), header text fields (2 KiB), and full log files (256 KiB)
// so logs remain readable in a single MCP round-trip; timestamp layout is compact UTC human-readable text.
const (
	maxEntryBytes             = 16 * 1024
	maxHeaderTextBytes        = 2 * 1024
	maxLogFileBytes           = 256 * 1024
	checkpointTimestampLayout = "2006-01-02 15:04:05"
)

// Manager handles opaque UUIDv7 checkpoint log initialization, append-only milestone entries,
// full reading, and context recovery under rootDir.
type Manager struct {
	rootDir string
	locks   *store.LockPool
}

// NewManager creates a checkpoint Manager rooted at rootDir.
func NewManager(rootDir string) (*Manager, error) {
	trimmed := strings.TrimSpace(rootDir)
	if trimmed == "" {
		return nil, fmt.Errorf("checkpoint root directory is required")
	}
	if err := guard.CheckPathAllowed(trimmed); err != nil {
		return nil, err
	}
	absRoot, err := filepath.Abs(trimmed)
	if err != nil {
		return nil, fmt.Errorf("resolve checkpoint root: %w", err)
	}
	if err := store.EnsurePrivateDir(absRoot); err != nil {
		return nil, fmt.Errorf("create checkpoint root: %w", err)
	}
	locksDir := filepath.Join(absRoot, ".locks")
	if err := store.EnsurePrivateDir(locksDir); err != nil {
		return nil, fmt.Errorf("create checkpoint locks dir: %w", err)
	}
	return &Manager{
		rootDir: absRoot,
		locks:   store.NewLockPool(locksDir, store.DefaultLockTimeout),
	}, nil
}

func (m *Manager) withLockedRoot(id string, fn func(root *os.Root) error) error {
	return m.locks.WithLock(id, func() error {
		return m.withRoot(fn)
	})
}

func (m *Manager) withRLockedRoot(id string, fn func(root *os.Root) error) error {
	return m.locks.WithRLock(id, func() error {
		return m.withRoot(fn)
	})
}

func (m *Manager) withRoot(fn func(root *os.Root) error) error {
	return store.WithRoot(m.rootDir, fn)
}

// Init creates a new UUIDv7-keyed checkpoint log with its Markdown header block.
func (m *Manager) Init(in InitInput, now time.Time) (InitOutput, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Objective) == "" {
		return InitOutput{}, fmt.Errorf("title and objective are required")
	}
	if len(in.Title) > maxHeaderTextBytes || len(in.Objective) > maxHeaderTextBytes {
		return InitOutput{}, fmt.Errorf("title and objective must each be <= %d bytes", maxHeaderTextBytes)
	}
	if err := checkNoSecrets(in.Title, in.Objective, in.Project, in.Branch, in.Context); err != nil {
		return InitOutput{}, err
	}
	docType, err := NormalizeDocType(in.DocType)
	if err != nil {
		return InitOutput{}, err
	}
	ctxSlug, err := pathutil.SanitizeSlug(in.Context)
	if err != nil {
		return InitOutput{}, fmt.Errorf("invalid context: %w", err)
	}
	pb, err := pathutil.ResolveProjectBranch(pathutil.ProjectBranchInput{
		Project: in.Project,
		Branch:  in.Branch,
	})
	if err != nil {
		return InitOutput{}, err
	}

	// Best-effort lookup for informational previous_checkpoint_id; non-fatal if no prior logs exist.
	prevID, _ := m.findLatestID(latestQuery{
		Project: pb.Project,
		Branch:  pb.Branch,
		Context: ctxSlug,
		DocType: docType,
	})

	id := store.GenerateID()
	if err := m.writeHeaderFile(headerWriteParams{
		id:         id,
		docType:    docType,
		projSlug:   pb.Project,
		branchSlug: pb.Branch,
		ctxSlug:    ctxSlug,
		in:         in,
		now:        now,
	}); err != nil {
		return InitOutput{}, err
	}

	return InitOutput{
		OK:                   true,
		CheckpointID:         id,
		Project:              pb.Project,
		Branch:               pb.Branch,
		Context:              ctxSlug,
		DocType:              string(docType),
		Created:              true,
		PreviousCheckpointID: prevID,
	}, nil
}

type headerWriteParams struct {
	id         string
	docType    DocType
	projSlug   string
	branchSlug string
	ctxSlug    string
	in         InitInput
	now        time.Time
}

func (m *Manager) writeHeaderFile(p headerWriteParams) error {
	relPath := checkpointRelPath(p.id)
	return m.withLockedRoot(p.id, func(root *os.Root) error {
		if _, err := root.Stat(relPath); err == nil {
			return fmt.Errorf("checkpoint %q already exists", p.id)
		}

		var b strings.Builder
		_, _ = fmt.Fprintf(&b, "# Task Checkpoint Log: %s\n\n", pathutil.SanitizeSingleLine(p.in.Title))
		_, _ = fmt.Fprintf(&b, "- **Checkpoint ID**: `%s`\n", p.id)
		_, _ = fmt.Fprintf(&b, "- **Doc Type**: `%s`\n", p.docType)
		_, _ = fmt.Fprintf(&b, "- **Created**: %s\n", p.now.UTC().Format(checkpointTimestampLayout))
		_, _ = fmt.Fprintf(&b, "- **Project**: `%s`\n", p.projSlug)
		_, _ = fmt.Fprintf(&b, "- **Branch**: `%s`\n", p.branchSlug)
		_, _ = fmt.Fprintf(&b, "- **Context**: `%s`\n", p.ctxSlug)
		_, _ = fmt.Fprintf(&b, "- **Objective**: %s\n", pathutil.SanitizeSingleLine(p.in.Objective))
		_, _ = fmt.Fprintf(&b, "- **Status**: %s\n\n---\n", LogStatusInProgress)

		return store.WriteAtomicInRoot(root, relPath, []byte(b.String()), 0o600)
	})
}

// Append appends a milestone entry to an existing checkpoint log identified by UUIDv7.
func (m *Manager) Append(in AppendInput, now time.Time) (AppendOutput, error) {
	id, err := ValidateCheckpointID(in.CheckpointID)
	if err != nil {
		return AppendOutput{}, err
	}
	if err := validateAppendInput(in); err != nil {
		return AppendOutput{}, err
	}
	relPath := checkpointRelPath(id)

	var out AppendOutput
	err = m.withLockedRoot(id, func(root *os.Root) error {
		existingBytes, err := root.ReadFile(relPath)
		if err != nil {
			return fmt.Errorf("read existing checkpoint log %q: %w", id, err)
		}

		stepNum := in.Step
		if stepNum < 0 {
			return fmt.Errorf("step must be >= 0 (got %d)", stepNum)
		}
		if stepNum == 0 {
			parsed := ParseLogMarkdown(string(existingBytes))
			stepNum = len(parsed.Entries) + 1
			for _, e := range parsed.Entries {
				if e.Step >= stepNum {
					stepNum = e.Step + 1
				}
			}
		}

		tsStr := now.UTC().Format(checkpointTimestampLayout)
		block := formatStepEntryMarkdown(stepEntryParams{step: stepNum, tsStr: tsStr, in: in})
		if len(block) > maxEntryBytes {
			return fmt.Errorf("checkpoint entry size (%d bytes) exceeds maximum (%d bytes)", len(block), maxEntryBytes)
		}
		if len(existingBytes)+len(block) > maxLogFileBytes {
			return fmt.Errorf("checkpoint log size (%d bytes) exceeds maximum (%d bytes)", len(existingBytes)+len(block), maxLogFileBytes)
		}

		updated := make([]byte, 0, len(existingBytes)+len(block))
		updated = append(updated, existingBytes...)
		updated = append(updated, block...)
		if err := store.WriteAtomicInRoot(root, relPath, updated, 0o600); err != nil {
			return fmt.Errorf("write checkpoint log %q: %w", id, err)
		}

		out = AppendOutput{
			OK:           true,
			CheckpointID: id,
			Step:         stepNum,
			Timestamp:    tsStr,
			Status:       in.Status,
		}
		return nil
	})
	return out, err
}

func validateAppendInput(in AppendInput) error {
	if strings.TrimSpace(in.Title) == "" {
		return fmt.Errorf("step title is required")
	}
	switch in.Status {
	case StepStatusCompleted, StepStatusFailed, StepStatusBlocked, StepStatusAdjusted:
	default:
		return fmt.Errorf("invalid step status %q (expected COMPLETED, FAILED, BLOCKED, or ADJUSTED)", in.Status)
	}
	allTexts := []string{in.Title}
	allTexts = append(allTexts, in.Actions...)
	allTexts = append(allTexts, in.Findings...)
	allTexts = append(allTexts, in.Decisions...)
	allTexts = append(allTexts, in.NextSteps...)
	return checkNoSecrets(allTexts...)
}

type stepEntryParams struct {
	step  int
	tsStr string
	in    AppendInput
}

type bulletSection struct {
	heading string
	items   []string
}

func formatStepEntryMarkdown(p stepEntryParams) string {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "\n## [%s] Step %d: %s\n\n", p.tsStr, p.step, pathutil.SanitizeSingleLine(p.in.Title))
	_, _ = fmt.Fprintf(&b, "- **Status**: %s\n", p.in.Status)
	writeBulletSection(&b, bulletSection{heading: "Executed Actions", items: p.in.Actions})
	writeBulletSection(&b, bulletSection{heading: "Verification & Findings", items: p.in.Findings})
	writeBulletSection(&b, bulletSection{heading: "Decisions & Rationale", items: p.in.Decisions})
	writeBulletSection(&b, bulletSection{heading: "Next Step", items: p.in.NextSteps})
	b.WriteString("\n---\n")
	return b.String()
}

func writeBulletSection(b *strings.Builder, sec bulletSection) {
	_, _ = fmt.Fprintf(b, "- **%s**:\n", sec.heading)
	if len(sec.items) == 0 {
		b.WriteString("  - (none)\n")
		return
	}
	for _, item := range sec.items {
		_, _ = fmt.Fprintf(b, "  - %s\n", pathutil.SanitizeSingleLine(item))
	}
}

// SetStatus updates only the - **Status**: line in the header block of an existing checkpoint log.
func (m *Manager) SetStatus(in SetStatusInput) (SetStatusOutput, error) {
	id, err := ValidateCheckpointID(in.CheckpointID)
	if err != nil {
		return SetStatusOutput{}, err
	}
	switch in.Status {
	case LogStatusInProgress, LogStatusCompleted, LogStatusAborted:
	default:
		return SetStatusOutput{}, fmt.Errorf("invalid log status %q (expected IN_PROGRESS, COMPLETED, or ABORTED)", in.Status)
	}
	relPath := checkpointRelPath(id)

	var out SetStatusOutput
	err = m.withLockedRoot(id, func(root *os.Root) error {
		raw, err := root.ReadFile(relPath)
		if err != nil {
			return fmt.Errorf("read checkpoint log %q: %w", id, err)
		}
		updated, replaced := replaceHeaderStatusLine(string(raw), in.Status)
		if !replaced {
			return fmt.Errorf("header Status line not found in checkpoint %q", id)
		}
		if err := store.WriteAtomicInRoot(root, relPath, []byte(updated), 0o600); err != nil {
			return err
		}
		out = SetStatusOutput{
			OK:           true,
			CheckpointID: id,
			Status:       in.Status,
		}
		return nil
	})
	return out, err
}

func replaceHeaderStatusLine(content string, newStatus LogStatus) (string, bool) {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "---" {
			break
		}
		if strings.HasPrefix(strings.TrimSpace(line), "- **Status**:") {
			lines[i] = fmt.Sprintf("- **Status**: %s", newStatus)
			return strings.Join(lines, "\n"), true
		}
	}
	return content, false
}

func checkNoSecrets(texts ...string) error {
	if err := guard.CheckNoSecrets(texts...); err != nil {
		return fmt.Errorf("secret or credential token pattern detected in checkpoint content; omit sensitive values per log-format.md §5: %w", err)
	}
	return nil
}
