package snippetmgr

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompileExprFilterBlocksWrappedNestingBypass(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		wantErr string
	}{
		{
			name: "allowed depth 2",
			expr: `any(tags, any(tags, true))`,
		},
		{
			name:    "direct depth 3",
			expr:    `any(tags, any(tags, any(tags, true)))`,
			wantErr: "max predicate nesting depth",
		},
		{
			name:    "wrapped in array literal",
			expr:    `any(tags, [any(tags, any(tags, true))][0])`,
			wantErr: "max predicate nesting depth",
		},
		{
			name:    "wrapped in let binding",
			expr:    `any(tags, (let x = any(tags, any(tags, true)); x))`,
			wantErr: "max predicate nesting depth",
		},
		{
			name:    "wrapped in conditional",
			expr:    `any(tags, true ? any(tags, any(tags, true)) : false)`,
			wantErr: "max predicate nesting depth",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flt, err := compileExprFilter(tt.expr)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, flt)
		})
	}
}
