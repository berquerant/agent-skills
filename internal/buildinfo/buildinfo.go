package buildinfo

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

// RepoURL is the canonical upstream repository URL displayed in CLI help output.
const RepoURL = "https://github.com/berquerant/agent-skills"

const (
	// shortRevisionChars matches the standard 7-character Git short-SHA prefix.
	shortRevisionChars = 7
	// devVersion is returned when no link-time version tag or VCS revision is available.
	devVersion = "dev"
	// unknownValue is returned when optional build metadata (commit or build time) is unavailable.
	unknownValue = "unknown"
)

// version, commit, and buildTime are optionally set at build time via -ldflags "-X .../internal/buildinfo.<var>=<value>".
var (
	version   string
	commit    string
	buildTime string
)

// Info bundles resolved version and build metadata for CLI version banners.
type Info struct {
	Version   string // Clean version string matching Version().
	Commit    string // Full VCS commit SHA from -ldflags or vcs.revision, or "unknown".
	BuildTime string // Build timestamp from -ldflags (UTC RFC3339 by convention), or "unknown".
	GoVersion string // Go toolchain version from debug.BuildInfo or runtime.Version().
}

// Format renders Info as a single-line CLI version banner for the given binary name.
func (i Info) Format(name string) string {
	return fmt.Sprintf("%s %s (commit: %s, built: %s, go: %s)", name, i.Version, i.Commit, i.BuildTime, i.GoVersion)
}

type stampedBuildInfo struct {
	version   string
	commit    string
	buildTime string
}

// Version returns the build version stamped at link time or extracted from
// runtime/debug.ReadBuildInfo, falling back to "dev" when built from a local workspace without version stamping.
func Version() string {
	info, ok := debug.ReadBuildInfo()
	return resolveVersion(version, info, ok)
}

// Get returns the full build metadata resolved from link-time ldflags and runtime/debug.ReadBuildInfo.
func Get() Info {
	info, ok := debug.ReadBuildInfo()
	return resolveInfo(stampedBuildInfo{
		version:   version,
		commit:    commit,
		buildTime: buildTime,
	}, info, ok, runtime.Version())
}

func resolveInfo(stamped stampedBuildInfo, info *debug.BuildInfo, ok bool, runtimeGoVersion string) Info {
	ver := resolveVersion(stamped.version, info, ok)
	rev := stamped.commit
	if rev == "" {
		rev = vcsSetting(info, ok, "vcs.revision")
	}
	if rev == "" {
		rev = unknownValue
	}
	built := stamped.buildTime
	if built == "" {
		built = unknownValue
	}
	goVer := runtimeGoVersion
	if ok && info != nil && info.GoVersion != "" {
		goVer = info.GoVersion
	}
	return Info{
		Version:   ver,
		Commit:    rev,
		BuildTime: built,
		GoVersion: goVer,
	}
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
	if rev := vcsSetting(info, ok, "vcs.revision"); len(rev) >= shortRevisionChars {
		return devVersion + "-" + rev[:shortRevisionChars]
	}
	return devVersion
}

func vcsSetting(info *debug.BuildInfo, ok bool, key string) string {
	if !ok || info == nil {
		return ""
	}
	for _, s := range info.Settings {
		if s.Key == key {
			return s.Value
		}
	}
	return ""
}
