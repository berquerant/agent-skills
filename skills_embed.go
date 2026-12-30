package agentskills

import (
	"embed"
	"io/fs"
)

// Embed skills without the "all:" prefix so hidden dotfiles (such as .DS_Store)
// are excluded from release binaries. Repo-local .agent/skills is intentionally excluded.
//
//go:embed skills
var embeddedSkills embed.FS

// SkillsFS returns a read-only filesystem rooted at the embedded skills directory,
// containing each distributable skill as a direct child directory.
func SkillsFS() (fs.FS, error) {
	return fs.Sub(embeddedSkills, "skills")
}
