package buildinfo

import "runtime/debug"

// version is optionally set at build time via -ldflags "-X .../mcp/internal/buildinfo.version=v1.2.3".
var version string

// Version returns the build version stamped at link time or extracted from
// runtime/debug.ReadBuildInfo, falling back to "dev" when built from a local workspace without version stamping.
func Version() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && len(s.Value) >= 7 {
			return "dev-" + s.Value[:7]
		}
	}
	return "dev"
}
