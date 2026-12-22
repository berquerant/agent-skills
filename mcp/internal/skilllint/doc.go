// Package skilllint implements automated static linting and quality conformance checks (A through L)
// for agent skills against the Agent Skills Specification and repository conventions.
//
// Automated Check Coverage:
//   - Checks A-C: Inventory completeness, frontmatter structure, and third-person trigger descriptions.
//   - Checks D-F: Standard SKILL.md sections (Step/Verify checkpoints), link portability/secret scanning, and script permissions.
//   - Checks G-L: Sibling/cross-skill references, repository index registration, duplicate headings, external URL inventory, prompt/command hygiene, and opt-in JSON protocol gate rules.
package skilllint
