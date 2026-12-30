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

func TestServiceSetSensitivityDoesNotEchoKey(t *testing.T) {
	svc, err := NewService(Config{
		Dir:                         t.TempDir(),
		MaxTTL:                      3600,
		MaxCacheSize:                1024 * 1024,
		MaxTotalCompressedCacheSize: 4 * 1024 * 1024,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = svc.Close() })

	secretKey := "ghp_1234567890abcdefghijklmnopqrstuvwxyz12"
	out := svc.Set(SetInput{
		Key:    secretKey,
		Type:   "text",
		Name:   "safe-name",
		Dir:    "/tmp/example",
		TTL:    0, // also ensures sensitivity check runs before TTL error echoes Key
		Stdout: "ok",
	})
	assert.False(t, out.Success)
	assert.Nil(t, out.Key)
	require.NotNil(t, out.Message)
	assert.NotContains(t, *out.Message, secretKey)
}

func TestEstimateJSONStringBytes(t *testing.T) {
	assert.Equal(t, 5, estimateJSONStringBytes("hello"))
	assert.Greater(t, estimateJSONStringBytes("\"\\\n\t"), 4)
	assert.Equal(t, 6, estimateJSONStringBytes("\x1b"))
}
