package cache

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateSetSensitivityChecksKey(t *testing.T) {
	err := validateSetSensitivity(SetInput{
		Key:  "ghp_1234567890abcdefghijklmnopqrstuvwxyz12",
		Type: "text",
		Name: "safe-name",
		Dir:  "/tmp/example",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "secret")
}

func TestEstimateJSONStringBytes(t *testing.T) {
	assert.Equal(t, 5, estimateJSONStringBytes("hello"))
	assert.Greater(t, estimateJSONStringBytes("\"\\\n\t"), 4)
	assert.Equal(t, 6, estimateJSONStringBytes("\x1b"))
}
