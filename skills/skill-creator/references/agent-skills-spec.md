# Agent Skills Specification Reference (Condensed)

> [!NOTE] Local Reference Snapshot (v1 / AAIF, verified 2026-12)
> This document is a local, self-contained summary of the core principles from the Agent Skills Specification (stewarded by the Agentic AI Foundation).
> Originally derived from: `https://agentskills.io/specification` (for human citation only).
> **AI agents rely strictly on this local specification and do not fetch or access external URLs autonomously.**

---

## 1. Directory Structure

Every agent skill resides in its own self-contained directory named after the skill:

```text
skills/<skill-name>/
├── SKILL.md          # Required: Entrypoint and procedural workflow
├── references/       # Optional: In-depth domain manuals, checklists, schemas
├── scripts/          # Optional: Executable automation scripts
├── examples/         # Optional: Concrete code/pattern examples
└── assets/           # Optional: Reusable assets, templates, configurations (or resources/)
```

- **Single source of execution**: `SKILL.md` is the primary orchestrator loaded by the agent.
- **Progressive disclosure**: Detailed specifications and long checklists belong in `references/` and are read on demand.

---

## 2. SKILL.md Frontmatter

`SKILL.md` MUST start with a YAML frontmatter block containing `name` and `description`:

```markdown
---
name: my-skill
description: >-
  Use this skill when ...
---
```

### Constraints (Strict 6-Field Schema)

Standard validators (such as `skills-ref` and `agent-skills-lint`) allow **only** these six top-level frontmatter keys so skills stay portable across agent harnesses; unrecognized vendor-specific keys fail validation:

- **`name`** *(Required)*:
  - Length: 1–64 characters (recommended roughly 3–30 characters).
  - Format: Lowercase letters (`a-z`), digits (`0-9`), and single hyphens (`-`).
  - Restrictions: Must not begin or end with a hyphen, and consecutive hyphens (`--`) are disallowed.
  - Match: Must match the parent directory name exactly.
- **`description`** *(Required)*:
  - Length: 1–1024 characters (recommended roughly 100–350 characters).
  - Voice: Third person (e.g. starts with `Use this skill when ...`).
  - Content: Clearly defines both the **activation triggers** (when to run) and the **outcomes/effects** (what it does), avoiding vague language ("helps with various things").
- **`license`** *(Optional)*:
  - String naming the license (e.g., `MIT`, `Apache-2.0`) or referencing a bundled license file.
- **`compatibility`** *(Optional)*:
  - String of at most 500 characters describing environment requirements (target products, tool versions, system packages, or network assumptions).
- **`metadata`** *(Optional)*:
  - Arbitrary string-to-string key-value mapping for custom attributes (e.g., `author`, `version`).
- **`allowed-tools`** *(Optional, Experimental)*:
  - Space-separated string of pre-approved tools or tool patterns the skill may invoke (cross-agent support varies).

---

## 3. Structural Conventions

A standard `SKILL.md` adheres to the following structure:
1. **Frontmatter**: `name` and `description`.
2. **Title & Summary**: `# <Skill Title>` followed by 1–2 sentences summarizing the core responsibility.
3. **Prerequisites** (optional): Required tools, shell commands, or permissions.
4. **Step-by-Step Instructions**: Sequential steps (`## Step 1: ...`, `## Step 2: ...`).
   - Every procedural step MUST conclude with a measurable verification checkpoint (`Verify: ...`).
5. **Guidelines**: `## Guidelines` summarizing non-negotiable operational principles.

---

## 4. Self-Containment and Portability

- **Relative linking**: Internal cross-references must use relative file paths to real files:
  ```text
  [link text](references/spec.md)
  ```
- **Sanitization & Placeholder Hygiene**: Never commit real user names, machine-specific absolute paths, internal network hostnames, or actual credentials/configurations, even as examples. Always use generic placeholders or synthetic fixtures.
