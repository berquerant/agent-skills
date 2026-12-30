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

func TestGetAndFormat(t *testing.T) {
	origVer, origCommit, origTime := version, commit, buildTime
	t.Cleanup(func() {
		version, commit, buildTime = origVer, origCommit, origTime
	})

	version = "v1.2.3"
	commit = "0123456789abcdef0123456789abcdef01234567"
	buildTime = "2026-12-30T02:05:52Z"

	info := Get()
	assert.Equal(t, "v1.2.3", info.Version)
	assert.Equal(t, commit, info.Commit)
	assert.Equal(t, buildTime, info.BuildTime)
	assert.NotEmpty(t, info.GoVersion)
	assert.Equal(
		t,
		"my-cli v1.2.3 (commit: 0123456789abcdef0123456789abcdef01234567, built: 2026-12-30T02:05:52Z, go: "+info.GoVersion+")",
		info.Format("my-cli"),
	)
}

func TestResolveInfo(t *testing.T) {
	const fullSHA = "abcdef1234567890abcdef1234567890abcdef12"

	tests := []struct {
		name             string
		stamped          stampedBuildInfo
		info             *debug.BuildInfo
		ok               bool
		runtimeGoVersion string
		want             Info
	}{
		{
			name: "all stamped values take precedence",
			stamped: stampedBuildInfo{
				version:   "v2.0.0",
				commit:    fullSHA,
				buildTime: "2026-12-30T02:05:52Z",
			},
			info: &debug.BuildInfo{
				GoVersion: "go1.27.5",
				Settings:  []debug.BuildSetting{{Key: "vcs.revision", Value: "1111111111111111"}},
			},
			ok:               true,
			runtimeGoVersion: "go1.26.0",
			want: Info{
				Version:   "v2.0.0",
				Commit:    fullSHA,
				BuildTime: "2026-12-30T02:05:52Z",
				GoVersion: "go1.27.5",
			},
		},
		{
			name: "falls back to vcs.revision and leaves buildTime unknown",
			info: &debug.BuildInfo{
				Main:      debug.Module{Version: "(devel)"},
				GoVersion: "go1.27.5",
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: fullSHA},
					{Key: "vcs.time", Value: "2026-12-29T00:00:00Z"},
				},
			},
			ok:               true,
			runtimeGoVersion: "go1.27.5",
			want: Info{
				Version:   "dev-abcdef1",
				Commit:    fullSHA,
				BuildTime: unknownValue,
				GoVersion: "go1.27.5",
			},
		},
		{
			name:             "unavailable build info uses fallbacks",
			ok:               false,
			runtimeGoVersion: "go1.27.5",
			want: Info{
				Version:   "dev",
				Commit:    unknownValue,
				BuildTime: unknownValue,
				GoVersion: "go1.27.5",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, resolveInfo(tt.stamped, tt.info, tt.ok, tt.runtimeGoVersion))
		})
	}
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
