# Automated Checks

Reference documentation for the reproducible, mechanical checks used during skill review.

All checks are executed via the standalone `agent-skills-lint` CLI (either the standalone binary or container image).
`agent-skills-lint` is required to run these checks; if it is unavailable, halt and prompt the user to install or build it rather than re-implementing checks manually.

---

## Running the Automated Checks

Run `agent-skills-lint`:

```sh
# Run checks on a skill directory
agent-skills-lint skills/<target-skill>

# Run checks in strict mode
agent-skills-lint --strict skills/<target-skill>
```

The linter runs read-only inspection commands and prints a structured report covering checks A through L:
- **Hard errors (`[F]`)** increment the `errors` counter and cause the linter to exit with status `1`.
- **Convention & model-alignment warnings (`[W]`)** increment the `warnings` counter and are surfaced in the output while exiting with status `0` when `errors` is `0` (or status `1` when invoked with `--strict`).

---

## Checks Summary and Criteria

### A. Inventory, Size & Unreferenced Files (Dimensions 2 & 6)
- **Check**: Lists all files in the skill directory, counts lines in `SKILL.md`, and verifies that every auxiliary file (`references/`, `scripts/`, `examples/`, `resources/`) is referenced directly from `SKILL.md`.
- **Criteria**: `SKILL.md` line count under 500 lines `[F]`; 80–250 lines recommended `[W]`. Zero unreferenced (orphan) auxiliary files `[W]`.

### B. Frontmatter Schema & `name` (Dimension 3)
- **Check**: Validates YAML syntax (rejecting anchors/aliases), enforces the six standardized Agent Skills Specification keys (`name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`), checks field types (`metadata` as a string-to-string map; string scalar fields) and `compatibility` length (≤ 500 Unicode runes), and validates `name` regex `^[a-z0-9]+(-[a-z0-9]+)*$`, length bounds, and exact match with the parent directory name.
- **Criteria**: Valid YAML, recognized keys only, valid field types, `compatibility` ≤ 500 chars, and `name` 1–64 characters with valid pattern and exact directory match `[F]`. Recommended `name` 3–30 characters (when non-empty) `[W]`.

### C. Frontmatter `description` & Layer 1 Budget (Dimensions 1 & 3)
- **Check**: Extracts `description`, computes Unicode character length, and checks the trigger opener clause.
- **Criteria**: Non-empty, 1–1024 characters `[F]`. Recommended 100–350 characters to preserve Layer 1 startup context budget `[W]`. Starts with `Use this skill when/to/for ...` `[W]`.

### D. Section Structure, Top-Loaded Workflow & Verify Checkpoints (Dimensions 2 & 3)
- **Check**: Checks that `## Step 1` starts at or before line 100, verifies that `## Guidelines` is the final top-level section, and confirms that every `## Step N` section contains an explicit `Verify:` checkpoint.
- **Criteria**: Every step ends with an observable `Verify:` checkpoint `[F]`. `## Step 1` begins within the first 100 lines `[W]`. Standard section ordering ending with `## Guidelines` followed `[W]`.

### E. Links, Path Portability & Credential Sanitization (Dimension 2)
- **Check**: Validates internal relative Markdown links outside code blocks (verifying both target existence and that resolved paths stay within the skill directory boundary), scans Markdown files for hardcoded absolute or machine-specific paths, and runs regex-based secret/credential pattern detection (`guard.ScanTextForSecrets`).
- **Criteria**: Zero broken relative links, zero out-of-scope relative links escaping the skill directory, zero machine-specific paths, and zero committed secret/credential patterns `[F]`. Never commit real names, host-specific paths, internal hostnames, or actual environment configs/credentials even as examples; always use synthetic placeholders or relative paths.

### F. Script Permissions (Dimension 2)
- **Check**: Verifies executable permission (`u+x`) on all files under `scripts/`.
- **Criteria**: Every script in `scripts/` is executable `[F]`.

### G. Sibling References & Coupling (Dimensions 4 & 5)
- **Check**: Counts mentions of sibling skills and flags relative cross-skill path patterns (`../<sibling>/`, including inside fenced code blocks/templates) that target an existing sibling skill.
- **Criteria**: Uses loosely coupled sequential hand-offs (manual check); zero mandatory nested subroutine calls (manual check); zero cross-skill `references/` or auxiliary file links (active out-of-scope Markdown links fail Check E `[F]`, while raw or fenced-block `../<sibling>/` patterns raise Check G warnings `[W]` and fail under `--strict`).

### H. Repository Registration (Dimension 5)
- **Check**: Locates the repository root and checks registration counts across default docs (`README.md`, `AGENTS.md`) plus any opt-in `--registration-doc` paths (e.g. `--registration-doc=path/to/intent-matrix.md`).
- **Criteria**: Registered across repository skill tables, architecture diagrams, and routing matrices `[W]`.

### I. Cross-Skill Duplicate Reference Headings (Dimension 5)
- **Check**: Scans `references/*.md` across sibling skills in the same skills root to identify duplicate markdown headings that appear in the target skill's `references/` and at least one sibling skill.
- **Criteria**: Reports overlapping reference headings as informational metadata for manual review; overlapping criteria should be kept concise and self-contained within each skill's own `references/` without cross-skill relative file links.

### J. External Hyperlinks & Self-Containment (Dimensions 2 & 5)
- **Check**: Scans markdown files in the target skill for `https?://` URLs.
- **Criteria**: Reports discovered external URLs as informational metadata for manual review; core procedures and specifications must stay self-contained locally, and any external URLs must remain human-only citations with a version/verification note.

### K. Inline Shell Command Modularity & Prompt Hygiene (Dimension 3)
- **Check**: Scans fenced shell code blocks (`sh`, `bash`, `zsh`) for non-comment single-line commands reaching or exceeding 120 Unicode characters (unless the file contains `<!-- lint:ignore-check K -->`) and flags manual chain-of-thought phrases (`think step by step`) plus hyperbolic all-caps directives (`CRITICAL: YOU MUST`, `NEVER EVER`, `ABSOLUTELY NEVER/MUST/FORBIDDEN`, `YOU MUST ALWAYS`, `STRICTLY FORBIDDEN`) in prose outside inline code.
- **Criteria**: Automated check enforces single-line length (< 120 characters), absence of manual CoT, and calm non-shouting prose `[W]`; keep inline shell examples under 4 chained operators and under 3 lines during manual review, delegating complex logic to `scripts/`.

### L. Protocol Gates & Threshold Deduplication (Dimensions 4 & 5, Opt-In via `--protocol-rules`)
- **Check**: Enabled when `--protocol-rules=<path>` supplies a declarative JSON rules file (skipped by default so external skills without `agent-skills-mcp` are unaffected). Evaluates `prose_forbidden_patterns` outside fenced code blocks (e.g., duplicated inline shell thresholds `≥120` / `120 chars`) and `gate_requirements` in `SKILL.md` with configurable `scope` (`body` default strips frontmatter and HTML comments while keeping code fences; `prose` also strips code fences; `raw` inspects full file). Common rule examples include enforcing `cache_get` on remote-fetch CLIs, `snippet_check_inline` alongside `command-snippet`, and an explicit `untrusted data` boundary for external text. Each rule requires a non-empty `reason` field explaining why the violation is flagged, which is appended to the finding message.
- **Criteria**: Project-specific protocol rules live in an external declarative JSON file passed via `--protocol-rules`, numeric shell thresholds live exclusively in `command-snippet` (and `skill-review` check docs), and skills performing shell/remote fetches or ingesting untrusted text include point-of-use gates `[W]`.
