package buildinfo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVersion(t *testing.T) {
	orig := version
	t.Cleanup(func() { version = orig })

	version = "v1.2.3"
	assert.Equal(t, "v1.2.3", Version())

	version = ""
	assert.NotEmpty(t, Version())
}
