# agent-skills

A curated collection of agent skills designed for AI coding assistants (such as Antigravity, Claude Code, and other skill-compatible agents).

## Overview

This repository provides reusable skills that enforce best practices, structured workflows, safe refactoring, thorough code reviews, and project scaffolding.

Distributable skills are maintained under `skills/`; repository-local skills live under `.agent/skills/`.

## Included Skills

| Skill | Description | Key Features |
|---|---|---|
| [`explore-plan-execute`](skills/explore-plan-execute/SKILL.md) | Enforces structured workflows on non-trivial tasks (`standard` and `scrutinize` modes). | Opaque UUIDv7 checkpoint ledger initialization, read before writing, optional obstacle scrutiny & archiving, snippet reuse, artifact-matched review criteria, user approval gate. |
| [`checkpoint-log`](skills/checkpoint-log/SKILL.md) | Records progressive milestone logs and rationale in an opaque UUIDv7 ledger via `agent-skills-mcp`. | Explicit project/branch/context scoping, append-only step entries, full read & context recovery, decision tracking. |
| [`code-review`](skills/code-review/SKILL.md) | Inspects code and documentation quality, security, and public release safety. | Default branch diff check, public exposure hazard alerts, severity categorization, read-only audit. |
| [`code-refactor`](skills/code-refactor/SKILL.md) | Safely transforms code and docs without changing behavior. | Baseline tests, pragmatic DRY, code-review integration, mandatory lint/test passing, doc synchronization. |
| [`doc-refactor`](skills/doc-refactor/SKILL.md) | Refines documentation and code comments with zero code mutation. | Information preservation, clarity & logical depth, zero code diff verification, Why-first explanations. |
| [`doc-review`](skills/doc-review/SKILL.md) | Audits documentation and specifications against code reality, clarity, and safety. | Code-truth alignment, structural clarity, asset hygiene, public exposure safety, read-only audit. |
| [`sandbox-review`](skills/sandbox-review/SKILL.md) | Audits AI agent sandbox configurations, execution harness policies, and violation logs. | Four control domains, least-privilege offline baseline profiles, persistence/escape vector catalog, violation triage, read-only audit. |
| [`structured-writing`](skills/structured-writing/SKILL.md) | Drafts new technical documents, proposals, ADRs, and reports from scratch. | Diataxis genre classification, 7 prose/design frameworks (Pyramid, PREP/BLUF, New PASONA, B-C-A/BAB, ADR, STAR), outline self-checks. |
| [`diff-continue`](skills/diff-continue/SKILL.md) | Continues work-in-progress git diffs across other files. | Pattern extraction, style preservation, scope detection. |
| [`git-worktree`](skills/git-worktree/SKILL.md) | Manages git worktrees for parallel branch work. | WORKTREE_ROOT organization, subagent parallelism, cleanup on request. |
| [`cross-repo-worktree`](skills/cross-repo-worktree/SKILL.md) | Stages temporary external repo worktrees inside an anchor workspace. | Single setup approval, `.git/info/exclude` isolation, read-only/modify modes, clean teardown. |
| [`project-status`](skills/project-status/SKILL.md) | Audits the current state of a project. | Git state inspection, file change analysis, test/lint result reporting, pass/fail judgments. |
| [`project-audit`](skills/project-audit/SKILL.md) | Comprehensive health check, security, public release readiness, and maintainability audit. | Read-only whole-project diagnostics, exposure risk ratings, dynamic commit window, maintainability metrics, hand-off to refactor/step-gate. |
| [`partitioned-review`](skills/partitioned-review/SKILL.md) | Performs exhaustive, read-only multi-domain reviews via tightly-coupled cluster partitioning, parallel passes, cross-cluster synthesis, and independent fact-checking. | 3–8 balanced clusters with 100% coverage, shared pre-flight checks, boundary-fact synthesis, fresh-context parallel fact-checking, `review-remediation`-ready IDs. |
| [`doctor`](skills/doctor/SKILL.md) | One-shot project checkup across docs/comments, maintainability, latent bugs, and security, ending in a prioritized improvement plan. | Mode selection (recent/scoped/project × full/surface/dir-depth/call-depth × quick/standard/thorough), evidence-backed findings, reuses code-review/project-audit/evidentiary-inquiry criteria, approval gate, hand-off to refactor/doc-refactor/step-gate. |
| [`skill-creator`](skills/skill-creator/SKILL.md) | Scaffolds and writes new agent skills. | Frontmatter quality checklist, progressive disclosure, standard directory templates. |
| [`skill-review`](skills/skill-review/SKILL.md) | Reviews agent skills against the Agent Skills Specification and repository conventions. | Read-only, automated `agent-skills-lint` checks (A–L), six-dimension verdict rules, batch cross-skill summary, hand-off to step-gate/refactor. |
| [`skill-modernize`](.agent/skills/skill-modernize/SKILL.md) | Repository-local meta-skill that evolves `skills/` and review criteria to align with new frontier model capabilities, harness updates, or SDK versions. | 5-axis model delta analysis, criteria & checker updates, self-review baseline lock, 3-phase repository remediation. |
| [`repo-health-audit`](.agent/skills/repo-health-audit/SKILL.md) | Repository-local read-only skill that audits maintainability, functionality, robustness, and efficiency across skills, `agent-skills-mcp`, `agent-skills-lint`, `cmd/gen-docs`, and guidelines. | Mode selection (`Target × Depth`), 4×4 quality matrix, cross-artifact invariants (I1–I12), mechanization tagging, hand-off to remediation skills. |
| [`mcp-creator`](skills/mcp-creator/SKILL.md) | Scaffolds and implements Model Context Protocol (MCP) servers. | Python/TS templates, tool/resource/prompt support, host setup guides. |
| [`step-gate`](skills/step-gate/SKILL.md) | Executes tasks incrementally with explicit user checkpoints. | Step decomposition, verification criteria, user approval gates between steps. |
| [`multi-repo-change`](skills/multi-repo-change/SKILL.md) | Coordinates multi-repository changes with approval gates and linked PRs/MRs. | Isolated worktrees, pre-flight clean checks, approval gates, draft PR/MR cross-linking. |
| [`change-message`](skills/change-message/SKILL.md) | Writes concise commit messages and PR/MR descriptions. | Repository convention detection, Conventional Commits default, 3-tier PR description verbosity (`minimal`/`compact`/`detailed`), self-check list. |
| [`review-discussion`](skills/review-discussion/SKILL.md) | Guides PR/MR review comments, discussions, and thread resolutions. | Conventional Comments, constructive ethos, actionable replies, resolution ownership rules. |
| [`review-remediation`](skills/review-remediation/SKILL.md) | Plans and executes phased remediation of review findings with per-phase convergence and holistic review. | Severity normalization & selection, priority × efficiency phasing, continuous default (halt on anomaly), optional per-phase commits, final holistic review. |
| [`edit-paced-execution`](skills/edit-paced-execution/SKILL.md) | Paces execution intervals between file edits with dynamic pauses. | Adaptive thresholds, non-edit tool call tracking, obstacle reporting, user check-in. |
| [`evidentiary-inquiry`](skills/evidentiary-inquiry/SKILL.md) | Conducts evidence-backed investigations with premise clarification, source scoping, and version-pinned fact verification. | Premise clarification, pre-exploration source scoping, version delta & surrounding issue analysis, pre-report fact checks, deductive explanations. |
| [`oss-evaluation`](skills/oss-evaluation/SKILL.md) | Evaluates external tools, OSS projects, and libraries for features, version deltas, issues, security, and project health. | Version-axis comparison (2-version or latest vs. baseline), environment relevance filtering, user-approved online queries, 5-pillar security/health/license rubric, read-only Markdown report. |
| [`resolve-dependency-prs`](skills/resolve-dependency-prs/SKILL.md) | Triages, audits, verifies, remediates, and merges dependency and security PRs/MRs. | Manifest filter, cost-aware batching, security/legitimacy audit, safety halt on doubts, idle-wait multi-repo scheduling. |
| [`resolve-recent-dependency-prs`](skills/resolve-recent-dependency-prs/SKILL.md) | Coordinates discovery, mode selection, and resolution of dependency/security PRs/MRs across repositories. | Explicit/recent repository discovery, pre-flight duration confirmation, batch and interactive triage modes with defer/skip, sequential hand-off, non-blocking CI switching. |
| [`skill-router`](skills/skill-router/SKILL.md) | Triages requests, matches intent, and formulates sequential skill execution pipelines. | Read-only analysis, intent matrix mapping, multi-skill pipeline formulation, user approval gate. |
| [`command-snippet`](skills/command-snippet/SKILL.md) | Converts complex, chained, or long commands into documented snippet files before execution. | Avoidance thresholds, reusability evaluation, CLI argument parameterization over env vars, header documentation. |
| [`command-cache`](skills/command-cache/SKILL.md) | Caches idempotent, high-cost, or remote read-only fetch outputs with explicit TTLs via `agent-skills-mcp`. | Idempotency/cacheability check, scoped keys, tiered TTLs (60–3600s), fail-fast opaque MCP storage, invalidation hygiene. |
| [`cli-command-splitter`](skills/cli-command-splitter/SKILL.md) | Decomposes multi-purpose CLI tools into single-subcommand snippets classified by operation type and side-effect nature. | Operation type & nature (`readonly`/`write`/`destructive`) classification, prefix-friendly naming, delegation to `command-snippet` with structured metadata. |
| [`snippet-review`](skills/snippet-review/SKILL.md) | Audits ad-hoc execution snippets for cognitive intelligibility, complexity, and safety. | Four-tier complexity scale, 5 evaluation dimensions, automated simplification, 3-choice user consultation gate. |
| [`task-dependency-pipeline`](skills/task-dependency-pipeline/SKILL.md) | Models task dependencies as a DAG and executes via a cooperative idle-wait scheduler. | DAG decomposition, cooperative context switching, idle-wait interleaving, anti-polling rules. |
| [`user-notification`](skills/user-notification/SKILL.md) | Dispatches notifications on completion, approval gates, or before elevated tool execution. | Multi-channel delivery, preceding step protocol for elevated commands, anti-fatigue filtering. |
| [`agent-retrospective`](skills/agent-retrospective/SKILL.md) | Analyzes agent transcripts to mine recurring patterns, proposing snippets, rules, and skill refinements. | Focus × Scope mode matrix (all/auto/refine/rules × session/recent/custom), 4 diagnostic signals (corrections, friction, deviations, repetitions), read-only proposal report, hand-off to command-snippet/skill-creator/doc-refactor. |
| [`agent-skills-setup`](skills/agent-skills-setup/SKILL.md) | Bootstraps workspace awareness and a minimal runtime trigger table for core protocols. | On-demand skill loading, concise trigger table, zero rule duplication, opaque MCP storage rule. |

## Skill Selection Matrix

When deciding which skill to activate, consult this goal-oriented matrix:

| Task Goal / User Intent | Recommended Entry Skill | Typical Sequential Pipeline |
|---|---|---|
| Ambiguous intent or multi-skill coordination | [`skill-router`](skills/skill-router/SKILL.md) | Triage → Entry skill → Approval |
| Complex feature, bug fix, or design change | [`explore-plan-execute`](skills/explore-plan-execute/SKILL.md) | `step-gate` (if complex) → `change-message` |
| High-risk, ambiguous, or irreversible changes | [`explore-plan-execute`](skills/explore-plan-execute/SKILL.md) (`scrutinize` mode) | `step-gate` → `change-message` |
| Stepwise incremental execution with gates | [`step-gate`](skills/step-gate/SKILL.md) | `checkpoint-log` → `change-message` |
| Task DAG execution with idle wait interleaving | [`task-dependency-pipeline`](skills/task-dependency-pipeline/SKILL.md) | `step-gate` → `change-message` |
| Persistent milestone ledger & context recovery | [`checkpoint-log`](skills/checkpoint-log/SKILL.md) | — |
| Edit-paced execution & stall monitoring | [`edit-paced-execution`](skills/edit-paced-execution/SKILL.md) | `checkpoint-log` / `user-notification` |
| One-shot whole-project health check & plan | [`doctor`](skills/doctor/SKILL.md) | `review-remediation` / `code-refactor` / `doc-refactor` / `step-gate` |
| PR / commit code & security review | [`code-review`](skills/code-review/SKILL.md) | `review-remediation` / `review-discussion` / `code-refactor` / `doc-refactor` / `explore-plan-execute` |
| Macro repository health & maintainability audit | [`project-audit`](skills/project-audit/SKILL.md) | `review-remediation` / `code-refactor` / `step-gate` |
| Exhaustive multi-domain repository or large diff review | [`partitioned-review`](skills/partitioned-review/SKILL.md) | `review-remediation` / `code-refactor` / `doc-refactor` / `explore-plan-execute` / `step-gate` |
| Working-tree status & diff drift check | [`project-status`](skills/project-status/SKILL.md) | `code-refactor` / `change-message` |
| Behavior-preserving code cleanup / DRY | [`code-refactor`](skills/code-refactor/SKILL.md) | `project-status` → `change-message` |
| Pure documentation & comment refinement | [`doc-refactor`](skills/doc-refactor/SKILL.md) | `project-status` → `change-message` |
| Technical documentation & specification review | [`doc-review`](skills/doc-review/SKILL.md) | `review-remediation` / `doc-refactor` / `review-discussion` / `change-message` |
| Sandbox / harness policy audit & violation triage | [`sandbox-review`](skills/sandbox-review/SKILL.md) | `review-remediation` / `explore-plan-execute` / `step-gate` / `doc-refactor` / `code-review` |
| Drafting new docs, RFCs, ADRs, or structured proposals | [`structured-writing`](skills/structured-writing/SKILL.md) | `doc-review` / `doc-refactor` / `change-message` |
| Apply in-progress diff pattern to other files | [`diff-continue`](skills/diff-continue/SKILL.md) | `code-refactor` → `change-message` |
| Parallel branch work in isolated worktree | [`git-worktree`](skills/git-worktree/SKILL.md) | `explore-plan-execute` / `multi-repo-change` |
| Cross-repo investigation/edits in anchor workspace | [`cross-repo-worktree`](skills/cross-repo-worktree/SKILL.md) | `explore-plan-execute` / `evidentiary-inquiry` / `multi-repo-change` |
| Multi-repository synchronized changes | [`multi-repo-change`](skills/multi-repo-change/SKILL.md) | `git-worktree` → `change-message` |
| Dependency / security PR triage & merge | [`resolve-dependency-prs`](skills/resolve-dependency-prs/SKILL.md) | `project-status` → `change-message` |
| Cross-repo dependency PR discovery | [`resolve-recent-dependency-prs`](skills/resolve-recent-dependency-prs/SKILL.md) | `resolve-dependency-prs` |
| Commit message or PR description drafting | [`change-message`](skills/change-message/SKILL.md) | — |
| Interactive PR review comment resolution | [`review-discussion`](skills/review-discussion/SKILL.md) | `code-refactor` / `change-message` |
| Phased remediation of review findings | [`review-remediation`](skills/review-remediation/SKILL.md) | `project-status` / `change-message` / `review-discussion` |
| Fact-checking, version & source scoping investigation | [`evidentiary-inquiry`](skills/evidentiary-inquiry/SKILL.md) | `explore-plan-execute` / `code-refactor` |
| External tool / OSS adoption or upgrade evaluation | [`oss-evaluation`](skills/oss-evaluation/SKILL.md) | `explore-plan-execute` / `structured-writing` / `code-review` |
| Scaffold new agent skill | [`skill-creator`](skills/skill-creator/SKILL.md) | `skill-review` |
| Audit existing agent skills against spec | [`skill-review`](skills/skill-review/SKILL.md) | `review-remediation` / `step-gate` / `code-refactor` |
| Evolve skills & criteria for new models, harnesses, or SDKs (repo-local) | [`skill-modernize`](.agent/skills/skill-modernize/SKILL.md) | `skill-review` → `step-gate` → `code-refactor` → `doc-refactor` |
| Cross-cutting audit of this repo's skills, MCP, lint & guidelines (repo-local) | [`repo-health-audit`](.agent/skills/repo-health-audit/SKILL.md) | `review-remediation` / `step-gate` / `code-refactor` / `doc-refactor` / `skill-modernize` |
| Scaffold new Model Context Protocol server | [`mcp-creator`](skills/mcp-creator/SKILL.md) | `explore-plan-execute` |
| Convert long or complex command to snippet | [`command-snippet`](skills/command-snippet/SKILL.md) | `snippet-review` → `step-gate` / `explore-plan-execute` |
| Cache high-cost or remote read-only fetches with TTL | [`command-cache`](skills/command-cache/SKILL.md) | `explore-plan-execute` / `evidentiary-inquiry` / `oss-evaluation` |
| Split multi-purpose CLI into single-subcommand snippets | [`cli-command-splitter`](skills/cli-command-splitter/SKILL.md) | `command-snippet` → `snippet-review` |
| Audit execution snippet intelligibility & safety | [`snippet-review`](skills/snippet-review/SKILL.md) | `command-snippet` |
| Alert user on completion, gates, or elevated tools | [`user-notification`](skills/user-notification/SKILL.md) | — |
| Agent log retrospective & workflow mining | [`agent-retrospective`](skills/agent-retrospective/SKILL.md) | `command-snippet` / `skill-creator` / `doc-refactor` |
| Initialize session setup & adopt core operational protocols | [`agent-skills-setup`](skills/agent-skills-setup/SKILL.md) | `explore-plan-execute` / `doctor` |

## Project Structure

```text
.
├── .agent/
│   └── skills/
│       ├── repo-health-audit/    # Repository-local read-only cross-cutting audit skill
│       └── skill-modernize/      # Repository-local meta-skill
├── .github/
│   └── workflows/                # CI, release, and pinned GitHub Actions lockfile
├── bin/                          # Helper scripts for linting, skill checks, and doc generation
├── cmd/
│   ├── agent-skills/             # Unified standalone CLI bundling mcp, lint, and embedded skill install
│   ├── agent-skills-lint/        # Standalone CLI linter for Agent Skills Specification checks
│   ├── agent-skills-mcp/         # Single-binary MCP server entrypoint
│   └── gen-docs/                 # Internal CLI to generate docs/reference-graph/ and sync doc diagrams
├── docs/
│   ├── architecture.md           # Architecture diagrams and component specifications
│   ├── mcp.md                    # Generated CLI flags, host config, and install reference for agent-skills-mcp
│   ├── mcp-guidelines.md         # Operational guidelines & conventions for Go/MCP development
│   ├── reference-graph/          # Auto-generated User/Developer reference relationship graphs & indexes
│   ├── security-rules.md         # Security guardrail and static-analysis hazard rule criteria
│   └── skill-interoperability.md # Skill workflow architecture & category hand-off diagrams
├── e2e/                          # Rootless distroless container E2E test suite
├── internal/                     # Feature registry, store, guardrails, and MCP server packages
├── docker-bake.hcl               # Docker Buildx Bake config for distroless MCP and lint container images
├── Dockerfile                    # Multi-target digest-pinned distroless image definitions (MCP & lint)
├── go.mod                        # Root Go module (github.com/berquerant/agent-skills)
├── doc.go                        # Root package comment (package agentskills)
├── skills_embed.go               # //go:embed skills filesystem accessor for cmd/agent-skills
├── skills/                       # Distributable skills (each with SKILL.md and optional references/scripts)
├── AGENTS.md                     # Operational guidelines & conventions for AI agents in this repo
├── .gitignore
├── .goreleaser.yml               # GoReleaser configuration for MCP server and linter binaries
├── .mise.toml                    # Tool configuration and mise tasks
├── LICENSE                       # MIT License
├── NOTICE                        # Third-party licenses report for Go binaries (generated via go:notice)
├── renovate.json                 # Renovate configuration
└── README.md
```

## Agent Startup & Session Setup (`agent-skills-setup`)

Instead of pasting verbose static rules into your system prompt, add this 2-line directive pointing to [`agent-skills-setup`](skills/agent-skills-setup/SKILL.md). Naming the action categories in the prompt keeps startup overhead minimal while ensuring high trigger adherence throughout long sessions:

```markdown
At session start, load `agent-skills-setup` once and enforce its trigger table as mandatory pre-action gates:
Before **shell commands**, **remote/high-cost fetches**, **file edits**, **investigations**, **commits/PRs**, **path/URL outputs**, or **approvals/completion**, load and follow the matching skill first.
```

This routes on demand to six core operational protocols (while enforcing clean clickable Markdown link formatting inline):
- **Command Execution & Scripting**: `command-snippet`, `snippet-review`
- **Remote Fetch Caching**: `command-cache`
- **Investigation & Fact Verification**: `evidentiary-inquiry`
- **Task Planning & Approval**: `explore-plan-execute` (`standard` / `scrutinize` mode)
- **Commits, PRs, & Discussions**: `change-message`, `review-discussion`
- **User Notifications**: `user-notification`

## Setup & Usage

Choose the distribution option that fits your environment:

| Option | Artifacts | Best For |
|---|---|---|
| **Unified standalone binary (single download)** | `agent-skills` (binary only, no container image) | Fastest offline setup without `gh skill` or multiple downloads; embeds all distributable skills plus `mcp` and `lint`. |
| **Isolated containers + `gh skill`** | `gh skill` + `agent-skills-mcp` / `agent-skills-lint` GHCR images | Strongest runtime isolation for `agent-skills-mcp` (data-only `/data` mount, no workspace access). |
| **Standalone linter only** | `agent-skills-lint` | External repositories that only want static Agent Skills Specification linting. |

### Quick Start: Unified Binary (`agent-skills`)

Download a single `agent-skills` binary from [GitHub Releases](https://github.com/berquerant/agent-skills/releases) (Linux/macOS, `amd64`/`arm64`) — no `gh skill`, extra binaries, or container images required:

```bash
# Download and install the unified binary
os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')"
gh release download <version> --repo berquerant/agent-skills --pattern "agent-skills_*_${os}_${arch}" --output agent-skills
chmod +x agent-skills
mv agent-skills /usr/local/bin/

# Preview and install all embedded distributable skills into your agent's skills directory
agent-skills install --list
agent-skills install --dry-run /path/to/skills
agent-skills install /path/to/skills

# Print help (includes MCP host config JSON and the agent startup prompt)
agent-skills help
```

> [!NOTE]
> `agent-skills install` atomically replaces existing directories matching bundled skill names and leaves pre-existing non-bundled directories untouched (matching `gh skill`). Extracted skills reference `agent-skills lint` instead of `agent-skills-lint`.

To connect the bundled MCP server in your host config:

```json
{
  "mcpServers": {
    "agent-skills": {
      "command": "agent-skills",
      "args": ["mcp"]
    }
  }
}
```

### Installing Skills via GitHub CLI (`gh skill`)

You can install skills directly from this repository using the GitHub CLI `gh skill` command. Because skills coordinate via sequential workflow hand-offs and `agent-skills-setup` routes on demand to core protocol skills in the same scope (and `gh skill install` does not resolve cross-skill workflow dependencies), install **all skills together (`--all`) into the same scope** and update them together:

```bash
# Recommended: install all skills from the repository into the same directory
gh skill install berquerant/agent-skills --all

# Install all skills for a specific agent (e.g. github-copilot, claude-code, cursor, antigravity)
gh skill install berquerant/agent-skills --all --agent claude-code

# Install all skills pinned to a specific version or release tag
gh skill install berquerant/agent-skills --all --pin <version>

# Update all unpinned skills together to keep workflow hand-offs aligned
gh skill update --all

# Update skills that were previously installed with --pin (clears the pin)
gh skill update --all --unpin
```

> [!NOTE]
> Installing an individual skill alone, mixing `--scope user` and `--scope project`, or updating/pinning skills to mismatched versions can cause missing hand-off targets or inconsistent protocol behavior across skills. If you pin all skills to a release tag with `--pin`, switch versions across all skills together using `gh skill install berquerant/agent-skills --all --pin <new-version> --force` (or clear pins with `gh skill update --all --unpin`).

### Companion MCP Server (`agent-skills-mcp`) & Linter (`agent-skills-lint`)

[`docs/mcp.md`](docs/mcp.md) documents the single-binary Go MCP server (`agent-skills-mcp`) that exposes deterministic tools for `cache`, `task-dag`, `snippet-analyzer`, `snippet-manager`, `checkpoint`, `pace-guard`, and `worktree`, plus the standalone `agent-skills-lint` CLI for static skill conformance checks.

- **`agent-skills-mcp`**: Running via the **rootless distroless container image is recommended** for data-only isolation, though the standalone binary is also supported.
- **`agent-skills-lint`**: **Either** the rootless distroless container image or the standalone binary works equally well.

Install the **same release version (`<version>`) as your installed skills** so tool schemas and skill instructions stay aligned.

#### Option 1: Run as a Rootless Distroless Container (GHCR — Recommended for `agent-skills-mcp`)

Multi-architecture (`linux/amd64`, `linux/arm64`) Cosign-signed distroless images (`gcr.io/distroless/static-debian12:nonroot`, digest-pinned) are published to GHCR for both `agent-skills-mcp` and `agent-skills-lint`:

```bash
# agent-skills-mcp (recommended: data-only volume mount, no network, read-only rootfs)
docker pull ghcr.io/berquerant/agent-skills/agent-skills-mcp:<version>
docker run -i --rm --pull=never --network=none --read-only --cap-drop=ALL \
  --security-opt=no-new-privileges -v agent-skills-mcp-data:/data \
  ghcr.io/berquerant/agent-skills/agent-skills-mcp:<version>

# agent-skills-lint (mount target workspace read-only at /workspace; on Linux hosts with 0700 dirs, add --user "$(id -u):$(id -g)")
docker pull ghcr.io/berquerant/agent-skills/agent-skills-lint:<version>
docker run --rm --pull=never --network=none --read-only --cap-drop=ALL \
  --security-opt=no-new-privileges -v "$PWD:/workspace:ro" \
  ghcr.io/berquerant/agent-skills/agent-skills-lint:<version> --strict skills/

# Optional: verify Cosign keyless OIDC image signature
cosign verify \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com \
  --certificate-identity-regexp='^https://github\.com/berquerant/agent-skills/\.github/workflows/release\.yml@refs/tags/' \
  ghcr.io/berquerant/agent-skills/agent-skills-mcp:<version>
```

> [!TIP]
> To toggle features or override settings in container mode without overriding `CMD`, pass `-e AGENT_SKILLS_MCP_<FEATURE>=false` (e.g., `-e AGENT_SKILLS_MCP_PACE_GUARD=false`) or CLI flags after `serve` (all `/data/*` paths are configured via image `ENV`).

#### Option 2: Download Standalone Binaries from GitHub Releases

Pre-compiled standalone binaries (`agent-skills-mcp` and `agent-skills-lint`) for Linux and macOS (`amd64` and `arm64`) are published on [GitHub Releases](https://github.com/berquerant/agent-skills/releases).

Download the binaries for the matching release tag, make them executable, and place them in your `PATH`:

```bash
# Download the release binaries matching your skill version
os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')"
gh release download <version> --repo berquerant/agent-skills --pattern "agent-skills-mcp_*_${os}_${arch}" --output agent-skills-mcp
gh release download <version> --repo berquerant/agent-skills --pattern "agent-skills-lint_*_${os}_${arch}" --output agent-skills-lint
chmod +x agent-skills-mcp agent-skills-lint
mv agent-skills-mcp agent-skills-lint /usr/local/bin/
```

#### Option 3: Build from Source

Check out the matching release tag and build from source using Go (`1.27.5` or later):

```bash
git clone --depth 1 --branch <version> https://github.com/berquerant/agent-skills.git
(cd agent-skills && go install ./cmd/agent-skills ./cmd/agent-skills-mcp ./cmd/agent-skills-lint)
```

- **Skills requiring `agent-skills-mcp`**: `command-snippet`, `command-cache`, `cli-command-splitter`, `snippet-review`, `checkpoint-log`, `task-dependency-pipeline`, and `edit-paced-execution` (plus repo-local `.agent/skills/repo-health-audit` and `.agent/skills/skill-modernize`). If `agent-skills-mcp` is unavailable, these skills fail fast and prompt you to install or connect the server rather than running error-prone manual fallbacks.
- **Skill requiring `agent-skills-lint`**: `skill-review` runs `agent-skills-lint` (either standalone binary or container image) for static checks A through L (with Check L opt-in via `--protocol-rules`).
- **Optional MCP (`git` CLI fallback)**: `git-worktree` and `cross-repo-worktree` prefer `worktree_*` tools when available and fall back to standard `git` commands otherwise. All other skills in `skills/` remain standalone without MCP. See [`docs/mcp.md`](docs/mcp.md) for flags, host configuration, and architecture details.

## Development

For skill authoring, maintenance, and interoperability rules for AI agents operating in this repository, see [`AGENTS.md`](AGENTS.md).

This repository uses [mise](https://mise.jdx.dev/) to manage development tools (`go`, `golangci-lint`, `node`, `@modelcontextprotocol/inspector`, `lizard`, `python`, `shellcheck`, `shfmt`).

```bash
# Install development tools
mise install

# Run linter checks (shellcheck & shfmt)
mise run lint

# Run automated skill review checks across all skills
mise run check-skills

# Validate skills for publishing via gh skill
mise run check-skill-publish

# Build, test, and lint the Go binaries and MCP schemas
mise run go:build
mise run go:test
mise run go:lint

# Regenerate docs/reference-graph/ and sync generated diagram blocks in docs/
mise run docs:gen

# Regenerate docs/mcp.md from CLI flags
mise run mcp:readme-gen

# Regenerate NOTICE third-party licenses report
mise run go:notice

# Run all checks (lint + check-skills + check-skill-publish + check-guidelines + docs:diff + mcp)
mise run check

# Run offline-safe checks only (skips network-dependent publish & license report checks)
mise run check:offline

# Format shell scripts and Go code
mise run fmt
```
