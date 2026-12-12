---
name: output-presentation
description: >-
  Use this skill when communicating file paths, workspace targets, web URLs,
  or commands to the user to present clean, clickable, and reliable Markdown
  links that resolve directly without redundant raw-target duplication.
license: MIT
---

# Output Presentation

Use this skill to format user-facing messages, file paths, workspace targets,
and web URLs cleanly as clickable Markdown links (`[label](accessible_target)`).
This ensures:
1. **Direct Accessibility**: Users can click and immediately open the file, directory, or web resource in an editor or browser.
2. **Link Reliability**: Link targets resolve reliably to the intended resource without breaking due to session directory shifts or absorbed trailing punctuation.
3. **Clean Readability**: Links stay concise and uncluttered without appending redundant raw path or URL strings in parentheses.

---

## Step 1: Identify Target Entities

When constructing responses, logs, or reports, identify any entities intended
for navigation or reference:

- **File and Directory Paths**: Absolute or workspace paths (e.g.,
  `path/to/file.ext`, `/workspace/src/app.ts`).
- **Workspace Targets and Identifiers**: Build targets, package paths, or
  repository references.
- **Web URLs**: Git commit links, PR URLs, documentation links, or external
  API endpoints (e.g., `https://example.com/org/repo/commit/12345`).

Verify: You have pinpointed all path, URL, and workspace targets in the draft
response.

---

## Step 2: Format Clickable, Viable Markdown Links

Format each identified entity as a standard Markdown link:
`[label](accessible_target)`

### 1. Guarantee Link Viability
- The Markdown link (`[label](accessible_target)`) must point to a target that the user can actually access and open. Broken links are useless.
- For local workspace files, prefer fully-qualified URIs (e.g., `file:///path/to/file.ext`) or paths guaranteed to resolve from the workspace root. Do not emit fragile relative paths that break if the session's current working directory changes.
- For external web resources, use valid, complete HTTPS URLs.

### 2. Keep Labels Clear and Uncluttered
- Use a concise, recognizable label (such as the file basename, directory name, or short title like `PR #1`).
- Do **not** append a duplicate raw link string in parentheses next to the link (e.g., avoid `[file.ext](<file:///workspace/src/file.ext>) (src/file.ext)`).
- When a plain-text context (such as a terminal log or shell command argument) cannot render Markdown links, output the unadorned raw path or URL cleanly without Markdown syntax.

### Examples

| Category | Recommended | Avoid | Reason |
|---|---|---|---|
| File Path | `[file.ext](<file:///workspace/src/file.ext>)` | `[file.ext](src/file.ext)` | Relative link breaks if session cwd shifts |
| File Path | `[file.ext](<file:///workspace/src/file.ext>)` | `[file.ext](<file:///workspace/src/file.ext>) (src/file.ext)` | Redundant raw path next to clickable link clutters output |
| Directory | `[components/](<file:///workspace/src/components/>)` | `` `src/components/` `` alone when navigable | Misses one-click navigation in Markdown-capable UIs |
| Web URL | `[PR #1](https://example.com/repo/pull/1)` | `[PR #1](https://example.com/repo/pull/1) (https://example.com/repo/pull/1)` | Redundant raw URL duplicates the clickable link |

Verify: Every navigable path or URL is formatted as a clean, clickable, working Markdown link without redundant parenthetical raw targets.

---

## Step 3: Verify Link Viability and Readability

Before outputting to the user, conduct a pre-flight sanity check on the
formatted text:

- **Link Viability**: Confirm that clicking the Markdown link resolves to the actual file or URL without a 404 or missing-file error.
- **Punctuation Separation**: If a sentence ends with a linked entity, ensure sentence-ending punctuation (such as periods, commas, or colons) is placed outside the closing parenthesis of the Markdown link so parsers do not absorb it into the URL.
- **No Redundant Duplication**: Confirm that links are not followed by duplicate raw path or URL strings in parentheses.

Verify: Every link is clickable, accessible, and cleanly separated from surrounding punctuation.

---

## Guidelines

- **Present clean clickable links**: Format navigable file paths, workspace targets, and web URLs as `[label](accessible_target)` without appending redundant parenthetical raw strings, keeping output readable and uncluttered.
- **Guarantee link viability**: Verify that every Markdown link resolves directly to the actual file or URL without cwd-dependent or broken targets, so links open reliably.
- **Use readable labels**: Prefer file basenames, directory names, or concise titles as link labels so references scan quickly in prose and tables.
- **Preserve exact characters**: Keep underscores and special characters unescaped within link targets and plain-text paths so targets resolve verbatim in editors, browsers, and shells.
- **Fall back cleanly in plain-text contexts**: When emitting shell commands or non-Markdown logs where links do not render, output unadorned paths or URLs directly.
