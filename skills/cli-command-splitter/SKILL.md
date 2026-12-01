---
name: cli-command-splitter
description: Use this skill when decomposing multi-purpose CLI tools into focused, single-subcommand snippets classified by operation type and side-effect nature (readonly, write, destructive). Delegates snippet storage and lifecycle to command-snippet with structured discovery metadata.
license: MIT
---

# CLI Command Splitter

Decompose broad, multi-purpose CLI binaries (e.g., `gh`, `git`, `docker`, `kubectl`) into small, single-purpose snippets classified by **operation type** (subcommand/domain) and **side-effect nature** (`readonly`, `write`, `destructive`).

Instead of granting blanket approval to an entire CLI binary, this skill creates argument-constrained snippets via [command-snippet](../command-snippet/SKILL.md) (../command-snippet/SKILL.md) and attaches structured metadata so snippets remain safely discoverable through `snippet_list` filters.

---

## Prerequisites

- Target CLI tool(s) to decompose (or a user request to reduce approval friction for a broad CLI).
- Access to [command-snippet](../command-snippet/SKILL.md) (../command-snippet/SKILL.md) (and optionally `agent-skills-mcp` tools `snippet_create` / `snippet_list`).
- Optional: [agent-retrospective](../agent-retrospective/SKILL.md) (../agent-retrospective/SKILL.md) when prioritizing frequently used subcommands from past interaction logs.

---

## Step 1: Select Target CLI and Scope

1. **Identify Target Binary**: Confirm which multi-purpose CLI tool(s) to split (e.g., `gh`, `kubectl`, `docker`).
2. **Optional History Lookup**: If the user wants to prioritize high-frequency or high-friction subcommands, consult [agent-retrospective](../agent-retrospective/SKILL.md) (../agent-retrospective/SKILL.md) to extract recurring subcommands; otherwise, proceed directly with the subcommands needed for the current workflow.
3. **Check Existing Split Snippets**: Before designing new snippets, search existing active snippets (via `snippet_list` with `filter` over `tools` and `tags`, or by inspecting the script directory as fallback) so subcommands already covered by reusable snippets are reused rather than duplicated.

Verify: The target CLI binary and the remaining subcommands to split are clearly identified.

---

## Step 2: Classify by Operation Type and Side-Effect Nature

For each target subcommand, classify:

1. **Side-Effect Nature (`access_mode`)**:
   - `readonly`: Queries state without modifying local or remote resources (e.g., `gh pr view`, `gh run view`).
   - `write`: Creates or mutates state in a controlled, reversible, or additive way (e.g., `gh pr create`).
   - `destructive`: Deletes, force-overwrites, or performs irreversible state changes (e.g., `gh repo delete`).
2. **Domain Categories (`categories`)**:
   - Assign one or more applicable domain categories defined in the `snippet_create` schema (e.g., `vcs`, `ci`, `build`, `text`).
3. **Flexible Tags (`tags`)**:
   - Record subcommand-level or domain-specific attributes as `{key, value}` pairs (e.g., `{key: "subcommand", value: "pr-view"}`), following the identifier constraints in the tool schema.

Verify: Every candidate subcommand has an explicit `access_mode`, `categories`, `tools`, and `tags` mapping.

---

## Step 3: Design Constrained Snippets and Delegate to `command-snippet`

For each classified operation, design a dedicated snippet and delegate creation to [command-snippet](../command-snippet/SKILL.md) (../command-snippet/SKILL.md):

1. **Prefix-Friendly Naming**:
   - Prefix the snippet `name` with its nature (e.g., `ro_gh_pr_view` for `readonly`, `rw_gh_pr_create` for `write`, `rm_gh_repo_delete` for `destructive`) so path-based or prefix-based approval rules can distinguish operation types at a glance.
2. **Strict Argument Constraints**:
   - Do **not** pass arbitrary flags through `"$@"`.
   - Accept only explicit positional arguments (or an explicit allowlisted flag parser), validate each input format (e.g., numeric IDs with `^[0-9]+$`), and place `--` before positional arguments to prevent flag injection.
   - Include `set -euo pipefail` and a documentation header (`Description`, `Usage`).
3. **Delegate Storage with Structured Metadata**:
   - Hand off to [command-snippet](../command-snippet/SKILL.md) (../command-snippet/SKILL.md) (`scope: "reusable"`).
   - When `snippet_create` is available, pass `tools`, `access_mode`, `categories`, `args`, `output`, and `tags`.

Verify: Each snippet is saved as an immutable `reusable` snippet with strict argument validation and structured metadata.

---

## Step 4: Verify Discoverability

- **With `agent-skills-mcp` (Preferred)**:
  1. **Query by Metadata**: Run `snippet_list` with an `expr-lang` `filter` combining `tools`, `access_mode`, `categories`, or `tags` (e.g., `access_mode == "readonly" && "gh" in tools`).
  2. **Confirm Summary Completeness**: Verify that the returned `SnippetSummary` entries expose `purpose`, `tools`, `access_mode`, `categories`, `args`, `output`, and `tags` clearly enough for agents to invoke the snippet without reading its source file.
- **Manual fallback**:
  1. **Inspect by Prefix and Header**: List saved snippets under the reusable snippet directory (e.g., via `find` or `ls`) and verify that filenames follow the nature prefix convention (`ro_*`, `rw_*`, `rm_*`).
  2. **Check Header Metadata**: Search snippet headers with `grep` (e.g., `Description` and `Usage`) to confirm each subcommand snippet is self-describing without reading its full body.

Verify: All newly created snippets are discoverable via `snippet_list` filters or naming/header conventions.

---

## Guidelines

- **One Subcommand, One Responsibility**: Never build a generalized wrapper that accepts an arbitrary subcommand or action verb as an argument.
- **Least Privilege by Default**: Separate `readonly` operations from `write` and `destructive` operations so users can approve read-only snippets with minimal friction while reviewing mutating operations carefully.
