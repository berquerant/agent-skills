# agent-skills

A curated collection of agent skills designed for AI coding assistants (such as Antigravity, Claude Code, and other skill-compatible agents).

## Overview

This repository provides reusable skills that enforce best practices, structured workflows, safe refactoring, thorough code reviews, and project scaffolding.

All skills are maintained under `skills/`.

## Included Skills

| Skill | Description | Key Features |
|---|---|---|
| [`explore-plan-execute`](skills/explore-plan-execute/SKILL.md) | Enforces structured workflows on non-trivial tasks. | Read before writing, user approval gate, verification loops. |
| [`checkpoint-log`](skills/checkpoint-log/SKILL.md) | Records progressive milestone logs and rationale to a user-confirmed local file. | No default paths, append-only step entries, context recovery, decision tracking. |
| [`code-review`](skills/code-review/SKILL.md) | Inspects code and documentation quality, security, and public release safety. | Default branch diff check, public exposure hazard alerts, severity categorization, read-only audit. |
| [`refactor`](skills/refactor/SKILL.md) | Safely transforms code and docs without changing behavior. | Baseline tests, pragmatic DRY, code-review integration, mandatory lint/test passing, doc synchronization. |
| [`doc-refactor`](skills/doc-refactor/SKILL.md) | Refines documentation and code comments with zero code mutation. | Information preservation, clarity & logical depth, zero code diff verification, Why-first explanations. |
| [`doc-review`](skills/doc-review/SKILL.md) | Audits documentation and specifications against code reality, clarity, and safety. | Code-truth alignment, structural clarity, asset hygiene, public exposure safety, read-only audit. |
| [`sandbox-review`](skills/sandbox-review/SKILL.md) | Audits AI agent sandbox configurations, execution harness policies, and violation logs. | Four control domains, least-privilege offline baseline profiles, persistence/escape vector catalog, violation triage, read-only audit. |
| [`structured-writing`](skills/structured-writing/SKILL.md) | Drafts new technical documents, proposals, ADRs, and reports from scratch. | Diataxis genre classification, 7 prose/design frameworks (Pyramid, PREP/BLUF, New PASONA, B-C-A/BAB, ADR, STAR), outline self-checks. |
| [`diff-continue`](skills/diff-continue/SKILL.md) | Continues work-in-progress git diffs across other files. | Pattern extraction, style preservation, scope detection. |
| [`git-worktree`](skills/git-worktree/SKILL.md) | Manages git worktrees for parallel branch work. | WORKTREE_ROOT organization, subagent parallelism, cleanup on request. |
| [`cross-repo-worktree`](skills/cross-repo-worktree/SKILL.md) | Stages temporary external repo worktrees inside an anchor workspace. | Single setup approval, `.git/info/exclude` isolation, read-only/modify modes, clean teardown. |
| [`project-status`](skills/project-status/SKILL.md) | Audits the current state of a project. | Git state inspection, file change analysis, test/lint result reporting, pass/fail judgments. |
| [`project-audit`](skills/project-audit/SKILL.md) | Comprehensive health check, security, public release readiness, and maintainability audit. | Read-only whole-project diagnostics, exposure risk ratings, dynamic commit window, maintainability metrics, hand-off to refactor/step-gate. |
| [`doctor`](skills/doctor/SKILL.md) | One-shot project checkup across docs/comments, maintainability, latent bugs, and security, ending in a prioritized improvement plan. | Mode selection (project/recent × quick/thorough), evidence-backed findings, reuses code-review/project-audit/evidentiary-inquiry criteria, approval gate, hand-off to refactor/doc-refactor/step-gate. |
| [`skill-creator`](skills/skill-creator/SKILL.md) | Scaffolds and writes new agent skills. | Frontmatter quality checklist, progressive disclosure, standard directory templates. |
| [`skill-review`](skills/skill-review/SKILL.md) | Reviews agent skills against the Agent Skills Specification and repository conventions. | Read-only, automated skill-lint checks (A–K), six-dimension verdict rules, batch cross-skill summary, hand-off to step-gate/refactor. |
| [`skill-modernize`](.agent/skills/skill-modernize/SKILL.md) | Repository-local meta-skill that evolves `skills/` and review criteria to align with new frontier model capabilities, harness updates, or SDK versions. | 5-axis model delta analysis, criteria & checker updates, self-review baseline lock, 3-phase repository remediation. |
| [`mcp-creator`](skills/mcp-creator/SKILL.md) | Scaffolds and implements Model Context Protocol (MCP) servers. | Python/TS templates, tool/resource/prompt support, host setup guides. |
| [`scrutinize-plan-execute`](skills/scrutinize-plan-execute/SKILL.md) | Enforces critical obstacle review, user consultation, and archiving checks. | Self-critical risk scrutiny, remedy consultation, iterative refinement, no-default file archiving. |
| [`step-gate`](skills/step-gate/SKILL.md) | Executes tasks incrementally with explicit user checkpoints. | Step decomposition, verification criteria, user approval gates between steps. |
| [`multi-repo-change`](skills/multi-repo-change/SKILL.md) | Coordinates multi-repository changes with approval gates and linked PRs/MRs. | Isolated worktrees, pre-flight clean checks, approval gates, draft PR/MR cross-linking. |
| [`change-message`](skills/change-message/SKILL.md) | Writes concise commit messages and PR/MR descriptions. | Repository convention detection, Conventional Commits default, summary-first PR template, self-check list. |
| [`review-discussion`](skills/review-discussion/SKILL.md) | Guides PR/MR review comments, discussions, and thread resolutions. | Conventional Comments, constructive ethos, actionable replies, resolution ownership rules. |
| [`edit-paced-execution`](skills/edit-paced-execution/SKILL.md) | Paces execution intervals between file edits with dynamic pauses. | Adaptive thresholds, non-edit tool call tracking, obstacle reporting, user check-in. |
| [`evidentiary-inquiry`](skills/evidentiary-inquiry/SKILL.md) | Conducts evidence-backed investigations with premise clarification, source scoping, and version-pinned fact verification. | Premise clarification, pre-exploration source scoping, version delta & surrounding issue analysis, pre-report fact checks, deductive explanations. |
| [`resolve-dependency-prs`](skills/resolve-dependency-prs/SKILL.md) | Triages, audits, verifies, remediates, and merges dependency and security PRs/MRs. | Manifest filter, cost-aware batching, security/legitimacy audit, safety halt on doubts, idle-wait multi-repo scheduling. |
| [`resolve-recent-dependency-prs`](skills/resolve-recent-dependency-prs/SKILL.md) | Coordinates discovery, mode selection, and resolution of dependency/security PRs/MRs across repositories. | Explicit/recent repository discovery, pre-flight duration confirmation, batch and interactive triage modes with defer/skip, sequential hand-off, non-blocking CI switching. |
| [`skill-router`](skills/skill-router/SKILL.md) | Triages requests, matches intent, and formulates sequential skill execution pipelines. | Read-only analysis, intent matrix mapping, multi-skill pipeline formulation, user approval gate. |
| [`command-snippet`](skills/command-snippet/SKILL.md) | Converts complex, chained, or long commands into documented snippet files before execution. | Avoidance thresholds, reusability evaluation, CLI argument parameterization over env vars, header documentation. |
| [`cli-command-splitter`](skills/cli-command-splitter/SKILL.md) | Decomposes multi-purpose CLI tools into single-subcommand snippets classified by operation type and side-effect nature. | Operation type & nature (`readonly`/`write`/`destructive`) classification, prefix-friendly naming, delegation to `command-snippet` with structured metadata. |
| [`snippet-review`](skills/snippet-review/SKILL.md) | Audits ad-hoc execution snippets for cognitive intelligibility, complexity, and safety. | Four-tier complexity scale, 5 evaluation dimensions, automated simplification, 3-choice user consultation gate. |
| [`task-dependency-pipeline`](skills/task-dependency-pipeline/SKILL.md) | Models task dependencies as a DAG and executes via a cooperative idle-wait scheduler. | DAG decomposition, cooperative context switching, idle-wait interleaving, anti-polling rules. |
| [`output-presentation`](skills/output-presentation/SKILL.md) | Co-presents clickable Markdown links and unadorned raw strings for paths, targets, and URLs. | Dual format (`[label](url) (raw_url)`), link viability guarantee, copy-pasting without enclosing backticks. |
| [`user-notification`](skills/user-notification/SKILL.md) | Dispatches notifications on completion, approval gates, or before elevated tool execution. | Multi-channel delivery, preceding step protocol for elevated commands, anti-fatigue filtering. |
| [`agent-retrospective`](skills/agent-retrospective/SKILL.md) | Analyzes agent transcripts to mine recurring patterns, proposing snippets, rules, and skill refinements. | Focus × Scope mode matrix (all/auto/refine/rules × session/recent/custom), 4 diagnostic signals (corrections, friction, deviations, repetitions), read-only proposal report, hand-off to command-snippet/skill-creator/doc-refactor. |
| [`agent-skills-setup`](skills/agent-skills-setup/SKILL.md) | Bootstraps environment awareness and core operational protocols at the start of a session or task. | Replaces static rule pasting, active capability discovery, cross-cutting guidelines adoption, verification check. |

## Skill Selection Matrix

When deciding which skill to activate, consult this goal-oriented matrix:

| Task Goal / User Intent | Recommended Entry Skill | Typical Sequential Pipeline |
|---|---|---|
| Ambiguous intent or multi-skill coordination | [`skill-router`](skills/skill-router/SKILL.md) | Triage → Entry skill → Approval |
| Complex feature, bug fix, or design change | [`explore-plan-execute`](skills/explore-plan-execute/SKILL.md) | `step-gate` (if complex) → `change-message` |
| High-risk, ambiguous, or irreversible changes | [`scrutinize-plan-execute`](skills/scrutinize-plan-execute/SKILL.md) | `step-gate` → `change-message` |
| Stepwise incremental execution with gates | [`step-gate`](skills/step-gate/SKILL.md) | `checkpoint-log` → `change-message` |
| Task DAG execution with idle wait interleaving | [`task-dependency-pipeline`](skills/task-dependency-pipeline/SKILL.md) | `step-gate` → `change-message` |
| One-shot whole-project health check & plan | [`doctor`](skills/doctor/SKILL.md) | `refactor` / `doc-refactor` / `step-gate` |
| PR / commit code & security review | [`code-review`](skills/code-review/SKILL.md) | `review-discussion` / `refactor` / `doc-refactor` / `explore-plan-execute` |
| Macro repository health & maintainability audit | [`project-audit`](skills/project-audit/SKILL.md) | `refactor` / `step-gate` |
| Working-tree status & diff drift check | [`project-status`](skills/project-status/SKILL.md) | `refactor` / `change-message` |
| Behavior-preserving code cleanup / DRY | [`refactor`](skills/refactor/SKILL.md) | `project-status` → `change-message` |
| Pure documentation & comment refinement | [`doc-refactor`](skills/doc-refactor/SKILL.md) | `project-status` → `change-message` |
| Technical documentation & specification review | [`doc-review`](skills/doc-review/SKILL.md) | `doc-refactor` / `review-discussion` / `change-message` |
| Sandbox / harness policy audit & violation triage | [`sandbox-review`](skills/sandbox-review/SKILL.md) | `explore-plan-execute` / `step-gate` / `doc-refactor` / `code-review` |
| Drafting new docs, RFCs, ADRs, or structured proposals | [`structured-writing`](skills/structured-writing/SKILL.md) | `doc-review` / `doc-refactor` / `change-message` |
| Apply in-progress diff pattern to other files | [`diff-continue`](skills/diff-continue/SKILL.md) | `refactor` → `change-message` |
| Parallel branch work in isolated worktree | [`git-worktree`](skills/git-worktree/SKILL.md) | `explore-plan-execute` / `multi-repo-change` |
| Cross-repo investigation/edits in anchor workspace | [`cross-repo-worktree`](skills/cross-repo-worktree/SKILL.md) | `explore-plan-execute` / `evidentiary-inquiry` / `multi-repo-change` |
| Multi-repository synchronized changes | [`multi-repo-change`](skills/multi-repo-change/SKILL.md) | `git-worktree` → `change-message` |
| Dependency / security PR triage & merge | [`resolve-dependency-prs`](skills/resolve-dependency-prs/SKILL.md) | `project-status` → `change-message` |
| Cross-repo dependency PR discovery | [`resolve-recent-dependency-prs`](skills/resolve-recent-dependency-prs/SKILL.md) | `resolve-dependency-prs` |
| Commit message or PR description drafting | [`change-message`](skills/change-message/SKILL.md) | — |
| Interactive PR review comment resolution | [`review-discussion`](skills/review-discussion/SKILL.md) | `refactor` / `change-message` |
| Fact-checking, version & source scoping investigation | [`evidentiary-inquiry`](skills/evidentiary-inquiry/SKILL.md) | `explore-plan-execute` / `scrutinize-plan-execute` / `refactor` |
| Scaffold new agent skill | [`skill-creator`](skills/skill-creator/SKILL.md) | `skill-review` |
| Audit existing agent skills against spec | [`skill-review`](skills/skill-review/SKILL.md) | `step-gate` / `refactor` |
| Evolve skills & criteria for new models, harnesses, or SDKs (repo-local) | [`skill-modernize`](.agent/skills/skill-modernize/SKILL.md) | `skill-review` → `step-gate` → `refactor` → `doc-refactor` |
| Scaffold new Model Context Protocol server | [`mcp-creator`](skills/mcp-creator/SKILL.md) | `explore-plan-execute` |
| Convert long or complex command to snippet | [`command-snippet`](skills/command-snippet/SKILL.md) | `snippet-review` → `step-gate` / `explore-plan-execute` |
| Audit execution snippet intelligibility & safety | [`snippet-review`](skills/snippet-review/SKILL.md) | `command-snippet` |
| Co-present clickable links and raw copy-paste paths & URLs | [`output-presentation`](skills/output-presentation/SKILL.md) | — |
| Alert user on completion, gates, or elevated tools | [`user-notification`](skills/user-notification/SKILL.md) | — |
| Agent log retrospective & workflow mining | [`agent-retrospective`](skills/agent-retrospective/SKILL.md) | `command-snippet` / `skill-creator` / `doc-refactor` |
| Initialize session setup & adopt core operational protocols | [`agent-skills-setup`](skills/agent-skills-setup/SKILL.md) | `explore-plan-execute` / `doctor` |

## Project Structure

```text
.
├── .agent/
│   └── skills/
│       └── skill-modernize/
│           └── references/      # 5-axis model delta matrix & 3-phase remediation playbook (repo-local)
├── .github/
│   └── workflows/
│       ├── actions.lock         # Pinned GitHub Actions lockfile
│       ├── ci.yml               # CI lint, build, and test workflow
│       └── release.yml          # GoReleaser tag release workflow
├── bin/
│   ├── check-file-lines.sh      # Verifies Go source files stay within per-file line limits
│   ├── check-skills.sh          # Automated quality and consistency checker across skills
│   ├── install.sh               # Copies skills to a target directory
│   ├── lint.sh                  # Shellcheck and shfmt runner
│   └── mcp-readme.sh            # Generates mcp/README.md from CLI help output
├── docs/
│   └── skill-interoperability.md # Skill workflow architecture & category hand-off diagrams
├── mcp/
│   ├── cmd/agent-skills-mcp/    # Single-binary MCP server entrypoint
│   ├── internal/                # Feature registry, store, and MCP server packages
│   └── references/              # Architecture diagrams and component specifications
├── skills/
│   ├── agent-retrospective/
│   │   └── references/          # Modes, diagnostic signals & proposal template
│   ├── agent-skills-setup/
│   ├── change-message/
│   │   └── references/          # Commit message & PR/MR description guides
│   ├── checkpoint-log/
│   │   └── references/          # Milestone log format & checkpoint templates
│   ├── code-review/
│   │   └── references/          # Security checklists & OWASP secure coding guide
│   ├── command-snippet/
│   │   └── references/          # Approvable patterns & cataloged snippet examples
│   ├── cross-repo-worktree/
│   │   └── references/          # Staging mode trade-offs & sandbox behavior
│   ├── diff-continue/
│   │   └── references/          # Pattern-inference & scope heuristics
│   ├── doc-refactor/
│   │   └── references/          # Information inventory & zero-code-diff guide
│   ├── doc-review/
│   │   └── references/          # Review checklists, code-alignment guide, report template
│   ├── doctor/
│   │   └── references/          # Mode axes, diagnostic axes routing & report template
│   ├── edit-paced-execution/
│   │   └── references/          # Pacing thresholds & checkpoint report guide
│   ├── evidentiary-inquiry/
│   │   └── references/          # Source scoping templates & verification checklist
│   ├── explore-plan-execute/
│   │   └── references/          # Command cache protocol & workflow coordination guides
│   ├── git-worktree/
│   │   └── references/          # Git worktree workflow references
│   ├── mcp-creator/
│   │   ├── examples/            # Example server implementations
│   │   └── references/          # Detailed MCP protocol specs
│   ├── multi-repo-change/
│   │   └── references/          # Approval gates, platform tools, safeguards
│   ├── output-presentation/
│   ├── project-audit/
│   │   └── references/          # Maintainability & debt metrics
│   ├── project-status/
│   ├── refactor/
│   ├── resolve-dependency-prs/
│   │   └── references/          # Manifest filtering, security audit, CI, scheduling & failure guides
│   ├── resolve-recent-dependency-prs/
│   ├── review-discussion/
│   │   └── references/          # Comment conventions & resolution rules
│   ├── sandbox-review/
│   │   └── references/          # Harness security spec, least-privilege profiles & escape vectors
│   ├── scrutinize-plan-execute/
│   │   └── references/          # Plan scrutiny & obstacle checklists
│   ├── skill-creator/
│   │   └── references/          # Detailed Agent Skill specs
│   ├── skill-review/
│   │   ├── references/          # Review checklist, automated checks, report templates
│   │   └── scripts/             # Automated validation scripts
│   ├── skill-router/
│   │   └── references/          # Intent matrix & dispatch routing guides
│   ├── snippet-review/
│   │   └── references/          # Intelligibility rubric & complexity metrics
│   ├── step-gate/
│   ├── structured-writing/
│   │   └── references/          # Diataxis, Pyramid, PREP/BLUF, New PASONA, B-C-A/BAB, ADR & STAR guides
│   ├── task-dependency-pipeline/
│   │   └── references/          # DAG modeling & cooperative scheduling guide
│   └── user-notification/
│       └── references/          # Notification templates & channel guides
├── AGENTS.md                    # Operational guidelines & context for AI agents
├── .gitignore
├── .goreleaser.yml              # GoReleaser configuration for MCP server binaries
├── .mise.toml                   # Tool configuration and mise tasks
├── LICENSE                      # MIT License
├── renovate.json                # Renovate configuration
└── README.md
```

## Agent Startup & Session Setup (`agent-skills-setup`)

Instead of repeatedly copying and pasting static operational rules (e.g. legacy `AGENTS.md`) into your agent's system prompt or startup preambles—which consumes substantial context window tokens and easily diverges across environments—you can instruct the agent with a lightweight directive pointing to [`agent-skills-setup`](skills/agent-skills-setup/SKILL.md) and its key runtime gates.

### Recommended Startup Prompt Pointer

Add the following directive to your AI agent's startup configuration, system prompt, or custom instructions. Including explicit runtime gate triggers alongside the `agent-skills-setup` pointer keeps the prompt lightweight while preventing protocol drift during long sessions:

```markdown
At the start of a session or when engaging in tasks, load and follow the `agent-skills-setup` skill to initialize operational protocols and environment awareness.
Treat the following as mandatory runtime gates throughout the session (not one-time startup reading):
- Before running non-trivial shell commands (≥120 chars, ≥3 lines, ≥4 operators, or inline `-c`/`-e` scripts): load and follow `command-snippet` instead of running inline.
- Before approval-gated/elevated actions (in a standalone preceding step), on blocking questions, and before concluding on task completion: load and follow `user-notification`.
- Before modifying files on non-trivial tasks: follow `explore-plan-execute` (or `scrutinize-plan-execute`).
- When referencing paths or URLs: follow `output-presentation` dual formatting (`[label](target) (raw_target)`).
```

This bootstraps cross-cutting operational practices on demand:
- **Output Presentation**: Co-presenting clickable Markdown links and unadorned raw strings for copy-pasting (`output-presentation`).
- **Command Execution & Scripting**: Parameterizing, auditing, and explaining immutable snippet files (`command-snippet`, `snippet-review`).
- **Investigation & Fact Verification**: Evidence-backed inquiry without speculation (`evidentiary-inquiry`).
- **Task Planning & User Approval**: Plan-first workflow with explicit verification criteria and gates before mutations (`explore-plan-execute`, `scrutinize-plan-execute`).
- **Commits, PRs, & Discussions**: Conventional commits and constructive review threads (`change-message`, `review-discussion`).
- **User Notifications**: Timely alerts before privileged actions and upon completion (`user-notification`).

## Setup & Usage

### Installing Skills via GitHub CLI (`gh skill`)

You can install skills directly from this repository using the GitHub CLI `gh skill` command. Because skills in this repository share `references/` and workflow hand-off links across sibling skill directories via relative paths (for example, `../code-review/references/security-checklist.md`) and `gh skill install` does not resolve cross-skill dependencies, install **all skills together (`--all`) into the same scope** and update them together:

```bash
# Recommended: install all skills from the repository into the same directory
gh skill install berquerant/agent-skills --all

# Install all skills for a specific agent (e.g. github-copilot, claude-code, cursor, antigravity)
gh skill install berquerant/agent-skills --all --agent claude-code

# Install all skills pinned to a specific version or release tag
gh skill install berquerant/agent-skills --all --pin <version>

# Update all unpinned skills together to keep cross-skill references aligned
gh skill update --all

# Update skills that were previously installed with --pin (clears the pin)
gh skill update --all --unpin
```

> [!NOTE]
> Installing an individual skill alone, mixing `--scope user` and `--scope project`, or updating/pinning skills to mismatched versions can break relative links between skills. If you pin all skills to a release tag with `--pin`, switch versions across all skills together using `gh skill install berquerant/agent-skills --all --pin <new-version> --force` (or clear pins with `gh skill update --all --unpin`).

### Installing Skills into a Target Directory (Script)

Use `mise run install` or `bin/install.sh` to copy each skill directory into your target directory:

```bash
# Interactive prompt if target directory is not specified
mise run install

# Or specify TARGET_DIR directly
TARGET_DIR=/path/to/skills mise run install

# Alternatively, invoke the script directly
./bin/install.sh /path/to/skills

# Skip confirmation prompt for unattended installation
./bin/install.sh -y /path/to/skills
```

The installer displays all planned actions and asks for confirmation (`[Y/n]`) before copying skills (or skips the prompt when `-y` / `--yes` is specified).
Existing skills or symlinks with the same name in `TARGET_DIR` are cleanly removed and replaced.

### Project-local usage
To enable project-local skill auto-discovery in AI agent environments expecting skills under `.agents/skills`, create a symlink:

```bash
mkdir -p .agents
ln -s ../skills .agents/skills
```

AI agents scanning `.agents/skills` will then discover and activate these skills automatically.

### Companion MCP Server (`agent-skills-mcp`)

[`mcp/`](mcp/README.md) provides a single-binary Go MCP server (`agent-skills-mcp`) that exposes deterministic tools for `cache`, `task-dag`, `skill-lint`, `snippet-analyzer`, `snippet-manager`, `checkpoint`, `pace-guard`, and `pr-triage`, with per-feature flags to enable or disable individual capabilities.

You can obtain the `agent-skills-mcp` binary in one of two ways:

#### Option 1: Download from GitHub Releases

Pre-compiled standalone binaries for Linux and macOS (`amd64` and `arm64`) are published on [GitHub Releases](https://github.com/berquerant/agent-skills/releases).

Download the binary for your platform, make it executable, and place it in your `PATH`:

```bash
# Example: Download via gh CLI
gh release download --repo berquerant/agent-skills --pattern "agent-skills-mcp_*_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed 's/x86_64/amd64/')" --output agent-skills-mcp
chmod +x agent-skills-mcp
mv agent-skills-mcp /usr/local/bin/
```

#### Option 2: Install via `go install`

Build and install from source using Go:

```bash
go install github.com/berquerant/agent-skills/mcp/cmd/agent-skills-mcp@latest
```

Skills remain platform-agnostic and work standalone without the MCP server; see [`mcp/README.md`](mcp/README.md) for flags and host configuration, and [`mcp/references/architecture.md`](mcp/references/architecture.md) for architectural diagrams and component specifications.

## Development

This repository uses [mise](https://mise.jdx.dev/) to manage development tools (`go`, `golangci-lint`, `lizard`, `python`, `scc`, `shellcheck`, `shfmt`).

```bash
# Install development tools
mise install

# Run linter checks (shellcheck & shfmt)
mise run lint

# Run automated skill review checks across all skills
mise run check-skills

# Validate skills for publishing via gh skill
mise run check-skill-publish

# Build, test, and lint the Go MCP module
mise run mcp:build
mise run mcp:test
mise run mcp:lint

# Regenerate mcp/README.md from CLI flags
mise run mcp:readme-gen

# Run all checks (lint + check-skills + check-skill-publish + mcp)
mise run check

# Format shell scripts and Go code
mise run fmt
```
