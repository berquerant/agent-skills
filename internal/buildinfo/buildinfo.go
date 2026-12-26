package buildinfo

import "runtime/debug"

const (
	// shortRevisionChars matches the standard 7-character Git short-SHA prefix.
	shortRevisionChars = 7
	// devVersion is returned when no link-time version tag or VCS revision is available.
	devVersion = "dev"
)

// version is optionally set at build time via -ldflags "-X .../internal/buildinfo.version=v1.2.3".
var version string

// Version returns the build version stamped at link time or extracted from
// runtime/debug.ReadBuildInfo, falling back to "dev" when built from a local workspace without version stamping.
func Version() string {
	info, ok := debug.ReadBuildInfo()
	return resolveVersion(version, info, ok)
}

func resolveVersion(stamped string, info *debug.BuildInfo, ok bool) string {
	if stamped != "" {
		return stamped
	}
	if !ok || info == nil {
		return devVersion
	}
	// "(devel)" is runtime/debug's sentinel for unstamped local module builds.
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && len(s.Value) >= shortRevisionChars {
			return devVersion + "-" + s.Value[:shortRevisionChars]
		}
	}
	return devVersion
}
