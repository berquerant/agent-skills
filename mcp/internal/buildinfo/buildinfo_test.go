package buildinfo

import (
	"runtime/debug"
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

func TestResolveVersion(t *testing.T) {
	tests := []struct {
		name    string
		stamped string
		info    *debug.BuildInfo
		ok      bool
		want    string
	}{
		{name: "stamped takes precedence", stamped: "v2.0.0", want: "v2.0.0"},
		{name: "unavailable build info falls back to dev", ok: false, want: "dev"},
		{name: "nil build info falls back to dev", ok: true, info: nil, want: "dev"},
		{
			name: "module version used when not devel",
			ok:   true,
			info: &debug.BuildInfo{Main: debug.Module{Version: "v0.23.0"}},
			want: "v0.23.0",
		},
		{
			name: "vcs revision shortened to 7 chars",
			ok:   true,
			info: &debug.BuildInfo{
				Main:     debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abcdef1234567890"}},
			},
			want: "dev-abcdef1",
		},
		{
			name: "short vcs revision ignored",
			ok:   true,
			info: &debug.BuildInfo{
				Main:     debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abc"}},
			},
			want: "dev",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, resolveVersion(tt.stamped, tt.info, tt.ok))
		})
	}
}
