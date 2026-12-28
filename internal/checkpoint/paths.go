package checkpoint

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/berquerant/agent-skills/internal/pathutil"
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

// Pagination caps for checkpoint_list prevent unbounded responses while returning useful history by default.
const (
	defaultListLimitEntries = 20
	maxListLimitEntries     = 100
)

// findLatestID scans UUIDv7 checkpoint files in descending timestamp order and reads only
// each file's header block, returning the first match without parsing full milestone bodies.
func (m *Manager) findLatestID(q latestQuery) (string, error) {
	filter := ListInput{
		Project: q.Project,
		Branch:  q.Branch,
		Context: q.Context,
		DocType: q.DocType,
	}
	var latest string
	err := m.withRoot(func(root *os.Root) error {
		entries, err := fs.ReadDir(root.FS(), ".")
		if err != nil {
			return err
		}
		var ids []string
		for _, d := range entries {
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
				continue
			}
			if id, idErr := ValidateCheckpointID(strings.TrimSuffix(d.Name(), ".md")); idErr == nil {
				ids = append(ids, id)
			}
		}
		slices.SortFunc(ids, func(a, b string) int { return strings.Compare(b, a) })
		for _, id := range ids {
			header, ok := m.readLogHeader(root, id)
			if ok && matchesListFilter(header, filter) {
				latest = id
				return nil
			}
		}
		return nil
	})
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return latest, nil
}

// maxHeaderScanBytes caps how much of a checkpoint file is read when inspecting only its header block.
const maxHeaderScanBytes = 8 * 1024

func (m *Manager) readLogHeader(root *os.Root, id string) (Header, bool) {
	var headerBuf strings.Builder
	err := m.locks.WithRLock(id, func() error {
		f, openErr := root.Open(checkpointRelPath(id))
		if openErr != nil {
			return openErr
		}
		defer func() { _ = f.Close() }()
		scanner := bufio.NewScanner(f)
		sepCount := 0
		for scanner.Scan() {
			line := scanner.Text()
			headerBuf.WriteString(line)
			headerBuf.WriteByte('\n')
			if strings.TrimSpace(line) == "---" {
				sepCount++
				if sepCount >= 1 {
					break
				}
			}
			if headerBuf.Len() >= maxHeaderScanBytes {
				break
			}
		}
		return scanner.Err()
	})
	if err != nil {
		return Header{}, false
	}
	return ParseLogMarkdown(headerBuf.String()).Header, true
}

// List discovers UUIDv7 checkpoint log files under rootDir matching optional filters.
func (m *Manager) List(in ListInput) (ListOutput, error) {
	if strings.TrimSpace(string(in.DocType)) != "" {
		dt, err := NormalizeDocType(in.DocType)
		if err != nil {
			return ListOutput{}, err
		}
		in.DocType = dt
	}

	logs, err := m.listAll(in)
	if err != nil {
		return ListOutput{}, err
	}

	limit := in.Limit
	if limit <= 0 {
		limit = defaultListLimitEntries
	} else if limit > maxListLimitEntries {
		limit = maxListLimitEntries
	}
	total := len(logs)
	truncated := total > limit
	if truncated {
		logs = logs[:limit]
	}
	return ListOutput{
		OK:        true,
		Logs:      logs,
		Total:     total,
		Truncated: truncated,
	}, nil
}

func (m *Manager) listAll(in ListInput) ([]LogSummary, error) {
	logs := []LogSummary{}
	err := m.withRoot(func(root *os.Root) error {
		entries, err := fs.ReadDir(root.FS(), ".")
		if err != nil {
			return err
		}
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
		return nil
	})
	if err != nil {
		if os.IsNotExist(err) {
			return []LogSummary{}, nil
		}
		return nil, err
	}

	slices.SortFunc(logs, func(a, b LogSummary) int {
		if c := strings.Compare(b.UpdatedAt, a.UpdatedAt); c != 0 {
			return c
		}
		return strings.Compare(b.CheckpointID, a.CheckpointID)
	})
	return logs, nil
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
