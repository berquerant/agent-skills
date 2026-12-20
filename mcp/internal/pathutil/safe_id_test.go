package pathutil_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/pathutil"
	"github.com/stretchr/testify/assert"
)

func TestIsSafeID(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{id: "dag-1", want: true},
		{id: "watch_01.a", want: true},
		{id: "", want: false},
		{id: "../escape", want: false},
		{id: "-leading-dash", want: false},
		{id: "has space", want: false},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, pathutil.IsSafeID(tt.id), "id=%q", tt.id)
	}
}

func TestSanitizeSingleLine(t *testing.T) {
	assert.Equal(t, "hello world again", pathutil.SanitizeSingleLine("  hello\r\nworld\nagain\r "))
}
