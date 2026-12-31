---
name: snippet-review
description: >-
  Use this skill when auditing ad-hoc or on-the-fly execution snippets for
  intelligibility, cognitive complexity, and safety. Evaluates snippet length,
  functions, interface complexity, branching, async constructs, and shell
  idiosyncrasies across a four-tier scale, driving simplification or guided
  user consultation before execution.
license: MIT
---

# Snippet Review

Audit ad-hoc, temporary, or task-generated execution snippets (`bash`, `sh`, `zsh`, `mksh`, `go`, `python`) for on-the-fly cognitive intelligibility and safety before execution.

This skill is a specialized branch of code review, specifically tailored for code generated on the fly during agent workflows. Unlike standard codebase reviews that focus on long-term maintainability, this skill ensures that human users and reviewers can immediately understand the snippet's intent, control flow, and side-effects without cognitive friction.

---

## Prerequisites

- An execution snippet has been drafted or saved to a file (e.g. via `command-snippet`).
- The snippet code is accessible for read-only inspection.
- **Required**: Access to the companion MCP server (`agent-skills-mcp`) providing the `snippet_audit` tool. If `agent-skills-mcp` is unavailable, halt and prompt the user to install or connect it rather than scoring snippets manually. See [intelligibility-rubric.md](references/intelligibility-rubric.md) for complexity tier definitions, simplification strategies, and the consultation template.

---

## Step 1: Inventory Snippet Structure & Metrics

Audit the candidate snippet by invoking the `snippet_audit` MCP tool with the inline `code` and `language` (`bash`, `sh`, `zsh`, `mksh`, `go`, or `python`; default `bash`). The tool parses the snippet through a fail-closed syntax tree (syntax errors immediately return `ok: false`, `status: "analysis_failed"`), measures the five structural dimensions (SLOC, interface, control flow, concurrency, and language/shell hazards), and evaluates the complexity tier using language-appropriate rubric profiles.

Verify: All five structural metrics are measured and recorded for the candidate snippet.

---

## Step 2: Rate Intelligibility & Complexity Tier

Record the complexity tier and driver reasons directly from `snippet_audit` (`level` and `drivers[]`), using [intelligibility-rubric.md](references/intelligibility-rubric.md) to interpret tier thresholds and remediation criteria.

Verify: The snippet is assigned an explicit rating (Level 1, Level 2, Level 3, or Level 4) with documented evidence.

---

## Step 3: Handle Outcome & Drive Remediation

Determine the workflow path based on the tier assigned in Step 2:

### Path A: Low Complexity (Level 1 or Level 2)
The snippet is sufficiently intelligible and **auto-cleared for execution** (no chat confirmation needed):
1. Ensure all non-obvious blocks contain concise "Why" comments.
2. Formulate the compact 5-line **Pre-Execution Notice** block (`### 📋 Snippet Pre-Execution Notice`) detailing `Script`, `Invocation`, `Purpose`, `Arguments`, and `Side-Effects & Safety` per `command-snippet`, linking the host-staged `Script` (`temp_script_path`) and all file/directory paths used or affected by the invocation as clickable Markdown links.
3. Hand off immediately to `command-snippet` Step 6 to emit the notice and execute without yielding a plain-text turn to the user.

### Path B: High Complexity (Level 3 or Level 4)
The snippet requires intervention to prevent black-box execution:
1. **Attempt Simplification under Immutability Rule**:
   - Apply simplification strategies from [intelligibility-rubric.md](references/intelligibility-rubric.md) (inlining single-use helpers, breaking dense pipes into temporary variables, adding explanatory comments).
   - **Snippet Immutability**: Preserve write-once immutability by never editing an existing snippet in place (avoiding TOCTOU drift against prior approvals). Save the simplified logic via `snippet_create` using the **same base `name`** (never manually appending `_vN`; the server auto-increments to `v2`, `v3`, ...). Any prior audit rating or user notice for the previous version is void; re-evaluate the new version from Step 1.
   - If the score drops to Level 1 or Level 2, transition to Path A.
2. **Open User Consultation Gate (If Simplification Fails)**:
   - If the task's inherent nature prevents reducing complexity to Level 1 or 2, do NOT execute silently.
   - Present the **Snippet Intelligibility Consultation** using the template in [intelligibility-rubric.md](references/intelligibility-rubric.md):
     - Explain why the snippet is complex.
     - Detail the intended logic, arguments, and potential side-effects.
     - Present the three user choices:
       1. **Split into Smaller Steps (Recommended)**: Divide the snippet into smaller, step-by-step executions.
       2. **Proceed as-is**: Execute after explicit user acknowledgment.
       3. **Alternative Approach**: Discard the snippet in favor of standard commands or manual action.
   - Await user instruction before proceeding.

Verify: The snippet is either confirmed intelligible (Level 1/2) with pre-execution explanations prepared, or successfully simplified, or gated under explicit user consultation.

---

## Step 4: Present Audit Findings & Hand Off

1. Present the audit summary in the conversation:
   ```markdown
   ### Snippet Intelligibility Audit: `<project>/<branch>/<scope>/<name>` (or `<script-name>`)
   - **Complexity Tier**: Level 1 (Transparent) / Level 2 (Moderate) / Level 3 (Complex) / Level 4 (Opaque)
   - **Key Metrics**: <SLOC>, <functions count>, <max nesting depth>, <branching points>
   - **Intelligibility Status**: Auto-cleared for execution / Simplified / Awaiting consultation
   ```
2. If user consultation was required (Level 3/4 only), present the consultation options and wait for direction.
3. If rated Level 1/2 (auto-cleared; no chat confirmation required), proceed immediately to `command-snippet` Step 6 to emit the Pre-Execution Notice and execute without yielding the turn to the user.

Verify: The intelligibility evaluation report is communicated clearly to the user with no unverified assumptions.

---

## Guidelines

- **Audit intelligibility before execution**: Evaluate every generated execution snippet against the 4-tier rubric so human reviewers can verify its intent and side-effects without black-box friction.
- **Preserve snippet immutability**: Submit any simplification or revision via `snippet_create` with the same base `name` (auto-versioned to `v2`) and re-audit it rather than editing in place, preventing TOCTOU approval discrepancies.
- **Simplify before escalating to consultation**: Refactor Level 3/4 snippets toward Level 1/2 first, and open the 3-choice consultation gate only when complexity cannot be reduced further.
- **Require the compact Pre-Execution Notice without yielding**: Ensure every snippet execution is preceded by the 5-line `### 📋 Snippet Pre-Execution Notice` (linking the host-staged script and all invocation/affected file paths as clickable Markdown links) and proceeds to execution without yielding a plain-text turn for Level 1/2 snippets.
