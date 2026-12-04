package feature_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/feature"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToolAnnotationsHelpers(t *testing.T) {
	tests := []struct {
		name            string
		got             *mcp.ToolAnnotations
		wantReadOnly    bool
		wantIdempotent  bool
		wantDestructive *bool
	}{
		{
			name:            "ReadOnlyAnnotations",
			got:             feature.ReadOnlyAnnotations(),
			wantReadOnly:    true,
			wantIdempotent:  true,
			wantDestructive: nil,
		},
		{
			name:            "WriteAnnotations non-idempotent",
			got:             feature.WriteAnnotations(false),
			wantReadOnly:    false,
			wantIdempotent:  false,
			wantDestructive: new(false),
		},
		{
			name:            "WriteAnnotations idempotent",
			got:             feature.WriteAnnotations(true),
			wantReadOnly:    false,
			wantIdempotent:  true,
			wantDestructive: new(false),
		},
		{
			name:            "DestructiveAnnotations non-idempotent",
			got:             feature.DestructiveAnnotations(false),
			wantReadOnly:    false,
			wantIdempotent:  false,
			wantDestructive: new(true),
		},
		{
			name:            "DestructiveAnnotations idempotent",
			got:             feature.DestructiveAnnotations(true),
			wantReadOnly:    false,
			wantIdempotent:  true,
			wantDestructive: new(true),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotNil(t, tt.got)
			require.NotNil(t, tt.got.OpenWorldHint)
			assert.False(t, *tt.got.OpenWorldHint)
			assert.Equal(t, tt.wantReadOnly, tt.got.ReadOnlyHint)
			assert.Equal(t, tt.wantIdempotent, tt.got.IdempotentHint)
			assert.Equal(t, tt.wantDestructive, tt.got.DestructiveHint)
		})
	}
}
