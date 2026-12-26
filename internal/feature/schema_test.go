package feature_test

import (
	"encoding/json"
	"testing"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeSchemaEdgeCases(t *testing.T) {
	t.Run("nil schema is no-op", func(t *testing.T) {
		assert.NotPanics(t, func() {
			feature.NormalizeSchema(nil)
		})
	})

	t.Run("single element Types collapses to Type", func(t *testing.T) {
		s := &jsonschema.Schema{Types: []string{"string"}}
		feature.NormalizeSchema(s)
		assert.Equal(t, "string", s.Type)
		assert.Nil(t, s.Types)
		assert.Nil(t, s.AnyOf)
	})

	t.Run("existing anyOf is preserved without overwriting", func(t *testing.T) {
		existing := []*jsonschema.Schema{{Type: "string"}, {Type: "number"}}
		s := &jsonschema.Schema{
			Types: []string{"null", "string"},
			AnyOf: existing,
		}
		feature.NormalizeSchema(s)
		assert.Equal(t, existing, s.AnyOf)
		assert.Equal(t, []string{"null", "string"}, s.Types)
	})

	t.Run("cyclic schema terminates safely", func(t *testing.T) {
		s := &jsonschema.Schema{Types: []string{"null", "object"}}
		s.Properties = map[string]*jsonschema.Schema{"self": s}
		assert.NotPanics(t, func() {
			feature.NormalizeSchema(s)
		})
	})
}

func TestNormalizeSchemaSplitsNullableTypes(t *testing.T) {
	s := &jsonschema.Schema{
		Type: "object",
		Properties: map[string]*jsonschema.Schema{
			"tags": {
				Title:       "Tags",
				Description: "List of tags",
				Types:       []string{"null", "array"},
				Items:       &jsonschema.Schema{Type: "string"},
			},
			"nested": {
				Description: "Nested object",
				Types:       []string{"null", "object"},
				Properties: map[string]*jsonschema.Schema{
					"count": {
						Description: "Optional count",
						Types:       []string{"null", "integer"},
					},
				},
			},
		},
	}

	feature.NormalizeSchema(s)

	raw, err := json.Marshal(s)
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))

	props := got["properties"].(map[string]any)
	tags := props["tags"].(map[string]any)
	assert.Equal(t, "Tags", tags["title"])
	assert.Equal(t, "List of tags", tags["description"])
	assert.Nil(t, tags["type"])
	assert.Nil(t, tags["items"])
	assert.Equal(t, []any{
		map[string]any{"type": "null"},
		map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	}, tags["anyOf"])

	nested := props["nested"].(map[string]any)
	assert.Equal(t, "Nested object", nested["description"])
	nestedObj := nested["anyOf"].([]any)[1].(map[string]any)
	count := nestedObj["properties"].(map[string]any)["count"].(map[string]any)
	assert.Equal(t, "Optional count", count["description"])
	assert.Nil(t, count["type"])
	assert.Equal(t, []any{
		map[string]any{"type": "null"},
		map[string]any{"type": "integer"},
	}, count["anyOf"])
}

func TestNormalizeSchemaValidation(t *testing.T) {
	s := &jsonschema.Schema{
		Type: "object",
		Properties: map[string]*jsonschema.Schema{
			"items": {
				Types: []string{"null", "array"},
				Items: &jsonschema.Schema{Type: "string"},
			},
		},
	}
	feature.NormalizeSchema(s)
	resolved, err := s.Resolve(&jsonschema.ResolveOptions{ValidateDefaults: true})
	require.NoError(t, err)

	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{name: "null allowed", value: map[string]any{"items": nil}, wantErr: false},
		{name: "string array allowed", value: map[string]any{"items": []any{"a", "b"}}, wantErr: false},
		{name: "string rejected", value: map[string]any{"items": "not-an-array"}, wantErr: true},
		{name: "non-string element rejected", value: map[string]any{"items": []any{123}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := resolved.Validate(tt.value)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
