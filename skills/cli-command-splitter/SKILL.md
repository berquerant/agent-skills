---
name: cli-command-splitter
description: Use this skill when decomposing multi-purpose CLI tools into focused, single-subcommand snippets classified by operation type and side-effect nature (readonly, write, destructive). Delegates snippet storage and lifecycle to command-snippet with structured discovery metadata.
---

# CLI Command Splitter

Decompose broad, multi-purpose CLI binaries (e.g., `gh`, `git`, `docker`, `kubectl`) into small, single-purpose snippets classified by **operation type** (subcommand/domain) and **side-effect nature** (`readonly`, `write`, `destructive`).

Instead of granting blanket approval to an entire CLI binary or maintaining static `README.md` catalogs, this skill creates argument-constrained snippets via [command-snippet](../command-snippet/SKILL.md) (../command-snippet/SKILL.md) and attaches structured metadata so snippets remain safely discoverable through `snippet_list` filters.

---

## Prerequisites

- Target CLI tool(s) to decompose (or a user request to reduce approval friction for a broad CLI).
- Access to [command-snippet](../command-snippet/SKILL.md) (../command-snippet/SKILL.md) (and optionally `agent-skills-mcp` tools `snippet_create` / `snippet_list`).
- Optional: [agent-retrospective](../agent-retrospective/SKILL.md) (../agent-retrospective/SKILL.md) when prioritizing frequently used subcommands from past interaction logs.

---

## Step 1: Select Target CLI and Scope

1. **Identify Target Binary**: Confirm which multi-purpose CLI tool(s) to split (e.g., `gh`, `kubectl`, `docker`).
2. **Optional History Lookup**: If the user wants to prioritize high-frequency or high-friction subcommands, consult [agent-retrospective](../agent-retrospective/SKILL.md) (../agent-retrospective/SKILL.md) to extract recurring subcommands; otherwise, proceed directly with the subcommands needed for the current workflow.

Verify: The target CLI binary and the list of subcommands to split are clearly identified.

---

## Step 2: Classify by Operation Type and Side-Effect Nature

For each target subcommand, classify:

1. **Side-Effect Nature (`access_mode`)**:
   - `readonly`: Queries state without modifying local or remote resources (e.g., `gh pr view`, `gh run view`).
   - `write`: Creates or mutates state in a controlled, reversible, or additive way (e.g., `gh pr create`).
   - `destructive`: Deletes, force-overwrites, or performs irreversible state changes (e.g., `gh repo delete`).
2. **Domain Categories (`categories`)**:
   - Assign one or more applicable categories: `vcs`, `ci`, `container`, `cloud`, `fs`, `build`, `pkg`, `net`, `sys`, `text`, `other`.
3. **Flexible Tags (`tags`)**:
   - Record subcommand-level or domain-specific attributes as `{key, value}` pairs (e.g., `{key: "subcommand", value: "pr-view"}`).
   - Ensure all identifier values (`tools`, `tags`, `args.name`) use only `[a-zA-Z0-9_:/-]+` without regex metacharacters.

Verify: Every candidate subcommand has an explicit `access_mode`, `categories`, `tools`, and `tags` mapping.

---

## Step 3: Design Constrained Snippets and Delegate to `command-snippet`

For each classified operation, design a dedicated snippet and delegate creation to [command-snippet](../command-snippet/SKILL.md) (../command-snippet/SKILL.md):

1. **Prefix-Friendly Naming**:
   - Prefix the snippet `name` with its nature (e.g., `ro_gh_pr_view`, `rw_gh_pr_create`) so path-based or prefix-based approval rules can distinguish `readonly` from `write`/`destructive` snippets at a glance.
2. **Strict Argument Constraints**:
   - Do **not** pass arbitrary flags through `"$@"`.
   - Accept only explicit positional arguments (or an explicit allowlisted flag parser), validate each input format (e.g., numeric IDs with `^[0-9]+$`), and place `--` before positional arguments to prevent flag injection.
   - Include `set -euo pipefail` and a documentation header (`Description`, `Usage`).
3. **Delegate Storage with Structured Metadata**:
   - Hand off to [command-snippet](../command-snippet/SKILL.md) (../command-snippet/SKILL.md) (`scope: "reusable"`).
   - When `snippet_create` is available, pass `tools`, `access_mode`, `categories`, `args`, `output`, and `tags`.

Verify: Each snippet is saved as an immutable `reusable` snippet with strict argument validation and structured metadata.

---

## Step 4: Verify Discoverability via `snippet_list`

1. **Query by Metadata**: Run `snippet_list` with an `expr-lang` `filter` combining `tools`, `access_mode`, `categories`, or `tags` (e.g., `access_mode == "readonly" && "gh" in tools`).
2. **Confirm Summary Completeness**: Verify that the returned `SnippetSummary` entries expose `purpose`, `tools`, `access_mode`, `categories`, `args`, `output`, and `tags` clearly enough for agents to invoke the snippet without reading its source file.

Verify: All newly created snippets are discoverable via `snippet_list` using structured filters.

---

## Guidelines

- **One Subcommand, One Responsibility**: Never build a generalized wrapper that accepts an arbitrary subcommand or action verb as an argument.
- **No Static README Catalogs**: Rely on `snippet_list` and structured metadata as the single source of truth rather than generating separate `README.md` index files.
- **Least Privilege by Default**: Separate `readonly` operations from `write` and `destructive` operations so users can approve read-only snippets with minimal friction while reviewing mutating operations carefully.
