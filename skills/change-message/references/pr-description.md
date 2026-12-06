# PR / MR Description Guide

Use the repository's PR/MR template if one exists, filling each section concisely
with the principles below. Otherwise select one of the three verbosity tiers below
(`compact` by default).

## Title

- Same rules as a commit subject (Conventional Commits by default).
- For a single-commit PR/MR, reuse the commit subject.
- For multiple commits, summarize the overall outcome, not the last commit.

## Verbosity Tiers

Select the tier that matches the user's request or the change's scope. Default to **`compact`** unless the user asks for `minimal` or `detailed`, or the change introduces breaking changes / complex architecture.

### 1. `minimal` (1 section — Summary only)

Use for small fixes, typos, narrow config/doc tweaks, or when the user requests a minimal description.

```markdown
## Summary

<1–2 sentences: what changed, why, and key verification result if relevant.>
```

### 2. `compact` (Default — 3 sections)

Use by default for standard PRs/MRs. Omit `## Impact & Risks` unless breaking changes, migrations, or operational/security risks exist (do not add a section just to write "None").

```markdown
## Summary

<1–2 sentences: what this changes and why. A reviewer should be able to stop here.>

## Changes

- <Change grouped by meaning, not by file>
- <2–4 concise bullets>

## Verification

- <Commands actually run and their result, e.g. `make test` passed>
```

### 3. `detailed` (Full — 6 sections)

Use for large diffs, architectural changes, breaking changes, or when the user explicitly requests a detailed description.

```markdown
## Summary

<1–2 sentences: what this changes and the outcome. A reviewer should be able to stop here.>

## Background

<Why this is needed. Link issues or related PRs/MRs if they exist.>

## Changes

- <Change grouped by meaning, not by file>
- <3–5 bullets maximum>

## Impact & Risks

<Compatibility, performance, security, operational impact, migrations. Write "None" if none.>

## Verification

- <Commands actually run and their result, e.g. `make test` passed>
- <Steps a reviewer can follow to reproduce>

## Review Focus (optional)

<Areas where reviewer attention is most valuable.>
```

## Principles

- **Summary first.** The first section must stand alone in every tier.
- **Compact by default.** Start with `compact` (3 sections) and omit empty/none sections rather than padding with boilerplate.
- **Concise.** Prefer bullets over prose; scale up to `detailed` only when context or risk requires it.
- **Accurate.** Every statement must match the diff; mark unrun verification as "not run".
- **Explicit risk.** Never hide breaking changes or migrations—add `## Impact & Risks` in `compact` mode (or switch to `detailed`) whenever risks apply.
- **Cross-links.** For multi-repository changes, add a `## Related PRs/MRs` section listing each counterpart.
