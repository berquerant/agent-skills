package checkpoint

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/pathutil"
)

var uuidV7Regex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// NormalizeDocType validates and normalizes a DocType, defaulting to DocTypeCheckpoint.
func NormalizeDocType(dt DocType) (DocType, error) {
	s := strings.ToLower(strings.TrimSpace(string(dt)))
	if s == "" {
		return DocTypeCheckpoint, nil
	}
	switch DocType(s) {
	case DocTypeCheckpoint, DocTypeRunbook, DocTypeReport:
		return DocType(s), nil
	default:
		return "", fmt.Errorf("unsupported doc_type %q (expected checkpoint, runbook, or report)", dt)
	}
}

// ValidateCheckpointID validates that id is a canonical lowercase RFC 9562 UUIDv7 string.
func ValidateCheckpointID(id string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(id))
	if trimmed == "" {
		return "", fmt.Errorf("checkpoint_id is required")
	}
	if !uuidV7Regex.MatchString(trimmed) {
		return "", fmt.Errorf("invalid checkpoint_id %q (expected UUIDv7)", id)
	}
	return trimmed, nil
}

func checkpointRelPath(id string) string {
	return id + ".md"
}

type latestQuery struct {
	Project string
	Branch  string
	Context string
	DocType DocType
}

func (m *Manager) findLatestID(q latestQuery) (string, error) {
	listed, err := m.List(ListInput{
		Project: q.Project,
		Branch:  q.Branch,
		Context: q.Context,
		DocType: q.DocType,
	})
	if err != nil {
		return "", err
	}
	if len(listed.Logs) == 0 {
		return "", nil
	}
	latest := listed.Logs[0].CheckpointID
	for _, entry := range listed.Logs[1:] {
		if entry.CheckpointID > latest {
			latest = entry.CheckpointID
		}
	}
	return latest, nil
}

// List discovers UUIDv7 checkpoint log files under rootDir matching optional filters.
func (m *Manager) List(in ListInput) (ListOutput, error) {
	root, err := os.OpenRoot(m.rootDir)
	if err != nil {
		if os.IsNotExist(err) {
			return ListOutput{OK: true, Logs: []LogSummary{}}, nil
		}
		return ListOutput{}, err
	}
	defer func() { _ = root.Close() }()

	entries, err := os.ReadDir(m.rootDir)
	if err != nil {
		if os.IsNotExist(err) {
			return ListOutput{OK: true, Logs: []LogSummary{}}, nil
		}
		return ListOutput{}, err
	}

	logs := []LogSummary{}
	for _, d := range entries {
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			continue
		}
		id, idErr := ValidateCheckpointID(strings.TrimSuffix(d.Name(), ".md"))
		if idErr != nil {
			continue
		}
		summary, ok := m.inspectLogSummary(logInspectContext{root: root, id: id, entry: d}, in)
		if ok {
			logs = append(logs, summary)
		}
	}

	slices.SortFunc(logs, func(a, b LogSummary) int {
		if c := strings.Compare(b.UpdatedAt, a.UpdatedAt); c != 0 {
			return c
		}
		return strings.Compare(b.CheckpointID, a.CheckpointID)
	})
	return ListOutput{OK: true, Logs: logs}, nil
}

type logInspectContext struct {
	root  *os.Root
	id    string
	entry fs.DirEntry
}

func (m *Manager) inspectLogSummary(ctx logInspectContext, in ListInput) (LogSummary, bool) {
	relPath := checkpointRelPath(ctx.id)
	var raw []byte
	err := m.locks.WithRLock(ctx.id, func() error {
		var readErr error
		raw, readErr = ctx.root.ReadFile(relPath)
		return readErr
	})
	if err != nil {
		return LogSummary{}, false
	}
	parsed := ParseLogMarkdown(string(raw))
	if !matchesListFilter(parsed.Header, in) {
		return LogSummary{}, false
	}
	updatedAt := parsed.Header.Created
	if info, statErr := ctx.entry.Info(); statErr == nil {
		updatedAt = info.ModTime().UTC().Format(time.RFC3339)
	}
	return LogSummary{
		CheckpointID: ctx.id,
		DocType:      parsed.Header.DocType,
		Project:      parsed.Header.Project,
		Branch:       parsed.Header.Branch,
		Context:      parsed.Header.Context,
		Title:        parsed.Header.Title,
		Status:       parsed.Header.Status,
		StepCount:    len(parsed.Entries),
		UpdatedAt:    updatedAt,
	}, true
}

func matchesListFilter(h Header, in ListInput) bool {
	if in.DocType != "" && h.DocType != in.DocType {
		return false
	}
	return matchesSlugFilter(h.Project, in.Project) &&
		matchesSlugFilter(h.Branch, in.Branch) &&
		matchesSlugFilter(h.Context, in.Context)
}

func matchesSlugFilter(actual, filter string) bool {
	trimmed := strings.TrimSpace(filter)
	if trimmed == "" {
		return true
	}
	if actual == trimmed {
		return true
	}
	slug, err := pathutil.SanitizeSlug(trimmed)
	return err == nil && actual == slug
}
