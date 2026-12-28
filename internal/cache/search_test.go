package cache_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/berquerant/agent-skills/internal/cache"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type serviceSearchTestCase struct {
	name           string
	in             cache.SearchInput
	wantHit        bool
	wantReason     string
	wantMatched    int
	wantLen        int
	wantTruncated  bool
	wantFirstLine  int
	wantFirstSub   string
	wantBeforeLen  int
	wantAfterLen   int
	wantTotalLines int
}

func serviceSearchTestCases() []serviceSearchTestCase {
	return []serviceSearchTestCase{
		{
			name:           "regex search matches case-sensitive by default",
			in:             cache.SearchInput{Key: "raw_fetch_key", Pattern: "timeout"},
			wantHit:        true,
			wantMatched:    1,
			wantLen:        1,
			wantFirstLine:  2,
			wantFirstSub:   "timeout=30s",
			wantTotalLines: 5,
		},
		{
			name:           "regex search with ignore_case and context_lines",
			in:             cache.SearchInput{Key: "raw_fetch_key", Pattern: "timeout", IgnoreCase: true, ContextLines: 1},
			wantHit:        true,
			wantMatched:    2,
			wantLen:        2,
			wantFirstLine:  2,
			wantFirstSub:   "timeout=30s",
			wantBeforeLen:  1,
			wantAfterLen:   1,
			wantTotalLines: 5,
		},
		{
			name:           "regex search with max_matches sets truncated",
			in:             cache.SearchInput{Key: "raw_fetch_key", Pattern: "line", MaxMatches: 2},
			wantHit:        true,
			wantMatched:    5,
			wantLen:        2,
			wantTruncated:  true,
			wantFirstLine:  1,
			wantFirstSub:   "alpha",
			wantTotalLines: 5,
		},
		{
			name:           "slice mode without pattern returns range from start_line",
			in:             cache.SearchInput{Key: "raw_fetch_key", StartLine: 2, MaxLines: 2},
			wantHit:        true,
			wantMatched:    2,
			wantLen:        2,
			wantTruncated:  true,
			wantFirstLine:  2,
			wantFirstSub:   "timeout=30s",
			wantTotalLines: 5,
		},
		{
			name:           "search stderr stream",
			in:             cache.SearchInput{Key: "raw_fetch_key", Stream: "stderr", Pattern: "warn"},
			wantHit:        true,
			wantMatched:    1,
			wantLen:        1,
			wantFirstLine:  1,
			wantFirstSub:   "deprecated header",
			wantTotalLines: 2,
		},
		{
			name:       "invalid stream rejected",
			in:         cache.SearchInput{Key: "raw_fetch_key", Stream: "stdin"},
			wantHit:    false,
			wantReason: "invalid_stream",
		},
		{
			name:       "invalid regex rejected",
			in:         cache.SearchInput{Key: "raw_fetch_key", Pattern: "[unclosed"},
			wantHit:    false,
			wantReason: "invalid_pattern",
		},
		{
			name:       "missing key returns miss",
			in:         cache.SearchInput{Key: "does_not_exist", Pattern: "foo"},
			wantHit:    false,
			wantReason: "miss",
		},
	}
}

func TestServiceSearch(t *testing.T) {
	svc := newTestService(t)
	sampleStdout := strings.Join([]string{
		"line1: alpha start",
		"line2: timeout=30s",
		"line3: retry=3",
		"line4: Timeout=60s",
		"line5: omega end",
	}, "\n") + "\n"
	setOut := svc.Set(cache.SetInput{
		Key:     "raw_fetch_key",
		Type:    "command",
		Name:    "curl",
		Dir:     "/tmp",
		Args:    []string{"-s", "https://example.com/spec"},
		TTL:     300,
		Stdout:  sampleStdout,
		Stderr:  "warn: deprecated header\ninfo: ok\n",
		Success: true,
	})
	require.True(t, setOut.Success)

	for _, tt := range serviceSearchTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			out := svc.Search(tt.in)
			assert.Equal(t, tt.wantHit, out.Hit)
			if tt.wantReason != "" {
				assert.Equal(t, tt.wantReason, out.Reason)
				return
			}
			assert.Equal(t, tt.wantMatched, out.MatchedCount)
			assert.Len(t, out.Matches, tt.wantLen)
			assert.Equal(t, tt.wantTruncated, out.Truncated)
			assert.Equal(t, tt.wantTotalLines, out.TotalLines)
			if tt.wantLen > 0 {
				assert.Equal(t, tt.wantFirstLine, out.Matches[0].LineNumber)
				assert.Contains(t, out.Matches[0].Line, tt.wantFirstSub)
				assert.Len(t, out.Matches[0].Before, tt.wantBeforeLen)
				assert.Len(t, out.Matches[0].After, tt.wantAfterLen)
			}
		})
	}
}

func TestServiceSearchClipsLongLines(t *testing.T) {
	svc := newTestService(t)
	longLine := "prefix:" + strings.Repeat("あ", 1000)
	setOut := svc.Set(cache.SetInput{
		Key:     "long_line_key",
		Type:    "command",
		Name:    "curl",
		Dir:     "/tmp",
		TTL:     300,
		Stdout:  longLine,
		Success: true,
	})
	require.True(t, setOut.Success)

	out := svc.Search(cache.SearchInput{Key: "long_line_key", Pattern: "prefix"})
	assert.True(t, out.Hit)
	assert.True(t, out.Truncated)
	require.Len(t, out.Matches, 1)
	assert.True(t, utf8.ValidString(out.Matches[0].Line))
	assert.True(t, strings.HasSuffix(out.Matches[0].Line, "..."))
	assert.Less(t, len(out.Matches[0].Line), len(longLine))
}

func TestServiceSearchByteBudgetBoundaries(t *testing.T) {
	t.Run("stops collecting matches without gaps once byte budget is exhausted", func(t *testing.T) {
		svc := newTestService(t)
		var lines []string
		// 14 large matching lines (~1900 bytes each) exceed the 24 KiB budget; trailing short matches must not be appended after truncation.
		for range 14 {
			lines = append(lines, "HIT:"+strings.Repeat("a", 1900))
		}
		lines = append(lines, "HIT:short1", "HIT:short2")
		setOut := svc.Set(cache.SetInput{
			Key:     "budget_gap_key",
			Type:    "command",
			Name:    "curl",
			Dir:     "/tmp",
			TTL:     300,
			Stdout:  strings.Join(lines, "\n") + "\n",
			Success: true,
		})
		require.True(t, setOut.Success)

		out := svc.Search(cache.SearchInput{Key: "budget_gap_key", Pattern: "^HIT:"})
		assert.True(t, out.Hit)
		assert.True(t, out.Truncated)
		assert.Equal(t, 16, out.MatchedCount)
		require.NotEmpty(t, out.Matches)
		assert.Less(t, len(out.Matches), 16)
		for idx, m := range out.Matches {
			assert.Equal(t, idx+1, m.LineNumber, "matches must remain contiguous from the first match without gaps")
		}
	})

	t.Run("caps single match context lines within default output limit", func(t *testing.T) {
		svc := newTestService(t)
		var lines []string
		for range 20 {
			lines = append(lines, "ctx:"+strings.Repeat("b", 1800))
		}
		lines = append(lines, "TARGET:"+strings.Repeat("c", 1800))
		for range 20 {
			lines = append(lines, "ctx:"+strings.Repeat("d", 1800))
		}
		setOut := svc.Set(cache.SetInput{
			Key:     "budget_ctx_key",
			Type:    "command",
			Name:    "curl",
			Dir:     "/tmp",
			TTL:     300,
			Stdout:  strings.Join(lines, "\n") + "\n",
			Success: true,
		})
		require.True(t, setOut.Success)

		out := svc.Search(cache.SearchInput{Key: "budget_ctx_key", Pattern: "^TARGET:", ContextLines: 20})
		assert.True(t, out.Hit)
		assert.True(t, out.Truncated)
		require.Len(t, out.Matches, 1)
		assert.NotEmpty(t, out.Matches[0].Before)
		assert.NotEmpty(t, out.Matches[0].After)
		// Nearest context lines around line 21 must be preserved in ascending order.
		assert.Equal(t, 20, out.Matches[0].Before[len(out.Matches[0].Before)-1].LineNumber)
		assert.Equal(t, 22, out.Matches[0].After[0].LineNumber)

		raw, err := json.Marshal(out)
		require.NoError(t, err)
		assert.Less(t, len(raw), 32*1024, "serialized SearchOutput must stay below default AddSafeTool 32 KiB limit")
	})
}
