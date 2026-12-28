package snippetmgr

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRecordInvocationEnforcesCaps(t *testing.T) {
	m, err := NewManager(t.TempDir())
	require.NoError(t, err)

	tests := []struct {
		name    string
		in      RecordInvocationInput
		wantErr string
	}{
		{
			name: "too many args",
			in: RecordInvocationInput{
				Name:    "demo",
				Project: "proj",
				Branch:  "main",
				Args:    make([]string, maxInvocationArgsCount+1),
			},
			wantErr: "invocation args count",
		},
		{
			name: "arg too large",
			in: RecordInvocationInput{
				Name:    "demo",
				Project: "proj",
				Branch:  "main",
				Args:    []string{strings.Repeat("a", maxInvocationArgBytes+1)},
			},
			wantErr: "invocation arg exceeds max length",
		},
		{
			name: "note too large",
			in: RecordInvocationInput{
				Name:    "demo",
				Project: "proj",
				Branch:  "main",
				Note:    strings.Repeat("n", maxInvocationNoteBytes+1),
			},
			wantErr: "invocation note exceeds max length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := m.RecordInvocation(tt.in, time.Now())
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
