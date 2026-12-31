# Skill Interoperability & Workflow Architecture

This document details the modular interoperability, sequential hand-off patterns, and domain-specific workflow diagrams for skills across this repository.
For auto-generated direct/indirect reference graphs across skills, MCP tools, and original reference files (split into User and Developer views), see [reference-graph/README.md](reference-graph/README.md).

Skills adhere to a **loosely coupled, sequential hand-off architecture**. Skills operate independently without rigid subroutine nesting; instead, they output actionable artifacts and suggest the next logical skill for explicit user approval.

---

## 1. High-Level Category Architecture

The agent skills ecosystem is organized into six functional domains:

<!-- BEGIN GENERATED: category-overview -->
```mermaid
flowchart TD
    subgraph Dispatch ["1. Dispatch & Routing"]
        SR["skill-router"]
    end
    subgraph Planning ["2. Planning & Isolation"]
        PLAN["Planning & Scheduling"]
    end
    subgraph Execution ["3. Execution, Pacing & Presentation"]
        EXEC["Setup, Gating & Execution"]
    end
    subgraph Audit ["4. Audit & Inquiry (Read-Only)"]
        AUD["Audit & Diagnostics"]
    end
    subgraph Remediation ["5. Remediation & PR Lifecycle"]
        REM["Code & Doc Authoring"]
    end
    subgraph Meta ["6. Meta & Lifecycle"]
        META["Skill Development"]
    end
    Dispatch -->|"Complex intent"| Planning
    Dispatch -->|"Audit/review intent"| Audit
    Dispatch -->|"PR/dep triage"| Remediation
    Audit -->|"Planned fix"| Planning
    Audit -->|"Targeted cleanups"| Remediation
    Planning -->|"Approved plan"| Execution
    Execution -->|"Code mutations"| Remediation
    Remediation -->|"Verifies changes"| Audit
    Meta -->|"Updates skills"| Execution
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `skill-router` | Analyze intent & propose pipeline (skill-router) |
| `Planning & Scheduling` | Skills: explore-plan-execute, task-dependency-pipeline, git-worktree, cross-repo-worktree |
| `Setup, Gating & Execution` | Skills: agent-skills-setup, step-gate, edit-paced-execution, checkpoint-log, command-snippet, command-cache, cli-command-splitter, user-notification |
| `Audit & Diagnostics` | Skills: doctor, evidentiary-inquiry, oss-evaluation, code-review, doc-review, sandbox-review, project-audit, partitioned-review, project-status, snippet-review |
| `Code & Doc Authoring` | Skills: code-refactor, doc-refactor, structured-writing, diff-continue, review-remediation, resolve-dependency-prs, resolve-recent-dependency-prs, multi-repo-change, change-message, review-discussion |
| `Skill Development` | Skills: skill-creator, skill-review, skill-modernize, repo-health-audit, mcp-creator, agent-retrospective |
| `1. Dispatch & Routing` *(group)* | Entry-point routing and skill pipeline proposal layer. |
| `2. Planning & Isolation` *(group)* | Task decomposition, worktree isolation, and scheduling layer. |
| `3. Execution, Pacing & Presentation` *(group)* | Session setup, step gating, pacing, and command execution layer. |
| `4. Audit & Inquiry (Read-Only)` *(group)* | Read-only diagnostics, inquiries, and review layer. |
| `5. Remediation & PR Lifecycle` *(group)* | Code/doc authoring, remediation, and PR lifecycle layer. |
| `6. Meta & Lifecycle` *(group)* | Skill authoring, auditing, modernization, and retrospective layer. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `1. Dispatch & Routing` | `2. Planning & Isolation` | Routes multi-step or isolated workflows to planning skills. |
| `1. Dispatch & Routing` | `4. Audit & Inquiry (Read-Only)` | Routes read-only diagnostics, inquiries, and reviews to audit skills. |
| `1. Dispatch & Routing` | `5. Remediation & PR Lifecycle` | Routes dependency updates and PR workflows to remediation skills. |
| `4. Audit & Inquiry (Read-Only)` | `2. Planning & Isolation` | Diagnoses feed into approved step-by-step plans before mutations. |
| `4. Audit & Inquiry (Read-Only)` | `5. Remediation & PR Lifecycle` | Findings hand off to targeted refactoring or doc authoring skills. |
| `2. Planning & Isolation` | `3. Execution, Pacing & Presentation` | Approved step-by-step plan transfers to execution and pacing gates. |
| `3. Execution, Pacing & Presentation` | `5. Remediation & PR Lifecycle` | Executes code, documentation, or PR changes under pacing and snippet gates. |
| `5. Remediation & PR Lifecycle` | `4. Audit & Inquiry (Read-Only)` | Post-change verification loops back through read-only audit skills. |
| `6. Meta & Lifecycle` | `3. Execution, Pacing & Presentation` | Evaluates, audits, and modernizes skills and execution protocols. |

</details>
<!-- END GENERATED: category-overview -->

---

## 2. Planning & Step-Gated Execution Workflow

This workflow governs non-trivial tasks requiring structured investigation, plan scrutiny, incremental execution, and defensive pacing.

<!-- BEGIN GENERATED: diagram:interop-planning-execution -->
```mermaid
flowchart TD
    subgraph PlanningLayer ["Planning & Risk Assessment"]
        EPE["explore-plan-execute"]
        GW["git-worktree"]
        CRW["cross-repo-worktree"]
        TDP["task-dependency-pipeline"]
    end
    subgraph ExecutionLayer ["Incremental Execution & Guards"]
        SG["step-gate"]
        PACE["edit-paced-execution"]
        CPL["checkpoint-log"]
        CS["command-snippet"]
        CC["command-cache"]
        SNR["snippet-review"]
    end
    subgraph UserGate ["User Interaction"]
        UN["user-notification"]
        UserApproval(["User Sign-Off"])
    end
    GW -.->|"Isolated worktree"| EPE
    EPE -.->|"Parallel / idle wait"| TDP
    EPE -->|"Proposes plan"| UserApproval
    TDP -->|"Topological schedule"| UserApproval
    UserApproval -->|"Plan approved"| SG
    SG -->|"Step execution"| PACE
    SG -->|"Records milestones"| CPL
    SG -->|"Complex shell"| CS
    CS -->|"Audits complexity"| SNR
    SG -->|"Gate notification"| UN
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `explore-plan-execute` | Structured exploration, planning, and execution (standard and scrutinize modes). |
| `git-worktree` | Branch isolation under .git-worktree/ or WORKTREE_ROOT. |
| `cross-repo-worktree` | Stages external repositories under .git-worktree/_external/. |
| `task-dependency-pipeline` | DAG modeling and cooperative idle-wait scheduling. |
| `step-gate` | Incremental step-by-step execution with explicit approval gates. |
| `edit-paced-execution` | Monitors tool-call and edit pacing to prevent silent loops. |
| `checkpoint-log` | Append-only UUIDv7 milestone ledger for rapid recovery. |
| `command-snippet` | Extracts complex shell commands into parameterized snippet scripts. |
| `command-cache` | TTL-scoped MCP cache for idempotent remote read-only fetches. |
| `snippet-review` | Audits script intelligibility, complexity, and safety. |
| `user-notification` | Dispatches completion, attention, and preceding elevated-action alerts. |
| `User Sign-Off` | Explicit user approval before executing planned mutations. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `git-worktree` | `explore-plan-execute` | Provides an isolated branch worktree for exploration and execution. |
| `explore-plan-execute` | `task-dependency-pipeline` | Hands off independent branches or async waits to DAG scheduling. |
| `explore-plan-execute` | `User Sign-Off` | Presents the standard or scrutinized plan for user sign-off. |
| `task-dependency-pipeline` | `User Sign-Off` | Submits ordered parallel execution waves for approval. |
| `User Sign-Off` | `step-gate` | Triggers step-gated execution after explicit user approval. |
| `step-gate` | `edit-paced-execution` | Monitors tool-call and elapsed-time pacing during each step. |
| `step-gate` | `checkpoint-log` | Appends verified outcomes and decisions to checkpoint-log. |
| `step-gate` | `command-snippet` | Extracts multi-line or flagged commands into managed snippets. |
| `command-snippet` | `snippet-review` | Audits snippet intelligibility and safety before execution. |
| `step-gate` | `user-notification` | Notifies the user before pausing at an approval gate. |

</details>
<!-- END GENERATED: diagram:interop-planning-execution -->

---

## 3. Audit, Diagnostics & Remediation Workflow

This workflow handles read-only health evaluations, factual inquiries, and code reviews, handing off cleanly to mutation skills only when fixes are needed.

### 3.1 Cross-Audit & Inquiry Collaboration

<!-- BEGIN GENERATED: diagram:interop-audit-cross-checks -->
```mermaid
flowchart LR
    subgraph Auditors ["Read-Only Audit & Inquiry Skills"]
        DOC["doctor"]
        EI["evidentiary-inquiry"]
        OE["oss-evaluation"]
        CR["code-review"]
        DCR["doc-review"]
        SBR["sandbox-review"]
        PA["project-audit"]
    end
    DOC -->|"Factual uncertainty"| EI
    DOC -->|"Security / quality"| CR
    DOC -->|"Doc standards"| DCR
    DOC -->|"Maintainability"| PA
    OE -->|"Local/vendored code"| CR
    OE -->|"Integration bug"| EI
    CR -->|"Dedicated doc audit"| DCR
    SBR -->|"App security audit"| CR
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `doctor` | Mode-selectable health checkup across docs, maintainability, bugs, and security. |
| `evidentiary-inquiry` | Evidence-backed inquiry and version-pinned fact verification. |
| `oss-evaluation` | External tool and OSS adoption/upgrade due diligence. |
| `code-review` | Read-only diff/PR review and security audit. |
| `doc-review` | Documentation, README, and specification accuracy audit. |
| `sandbox-review` | AI agent sandbox and execution harness policy audit. |
| `project-audit` | Exhaustive repository baseline audit and technical debt prioritization. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `doctor` | `evidentiary-inquiry` | Delegates ambiguous premises or version-pinned claims to evidentiary-inquiry. |
| `doctor` | `code-review` | Applies code-review standards for security and code quality findings. |
| `doctor` | `doc-review` | Applies doc-review standards for documentation and comment findings. |
| `doctor` | `project-audit` | Reuses project-audit maintainability standards during health checkups. |
| `oss-evaluation` | `code-review` | Audits local or vendored OSS source code for security and quality. |
| `oss-evaluation` | `evidentiary-inquiry` | Deep-dives internal integration issues with evidence-backed inquiry. |
| `code-review` | `doc-review` | Hands off standalone documentation reviews to doc-review. |
| `sandbox-review` | `code-review` | Defers application code and release security auditing to code-review. |

</details>
<!-- END GENERATED: diagram:interop-audit-cross-checks -->

### 3.2 Hand-offs to Remediation & Planning (1/2)

<!-- BEGIN GENERATED: diagram:interop-audit-handoffs-a -->
```mermaid
flowchart LR
    subgraph AuditA ["Audit & Inquiry Sources (1/2)"]
        DOC["doctor"]
        EI["evidentiary-inquiry"]
        OE["oss-evaluation"]
        CR["code-review"]
        DCR["doc-review"]
    end
    subgraph TargetsA ["Remediation & Planning Targets"]
        RR["review-remediation"]
        RF["code-refactor"]
        DR["doc-refactor"]
        SW["structured-writing"]
        RD["review-discussion"]
        EPE["explore-plan-execute"]
        SG["step-gate"]
    end
    DOC --> RR
    DOC --> EPE
    DOC --> RF
    DOC --> DR
    EI --> RF
    EI --> DR
    EI --> SG
    OE --> EPE
    OE --> SW
    CR --> RR
    CR --> RD
    CR --> DR
    CR --> RF
    DCR --> RR
    DCR --> DR
    DCR --> SW
    DCR --> RD
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `doctor` | Mode-selectable health checkup. |
| `evidentiary-inquiry` | Evidence-backed factual inquiry. |
| `oss-evaluation` | External tool/OSS evaluation. |
| `code-review` | Read-only code & security review. |
| `doc-review` | Read-only documentation review. |
| `review-remediation` | Phased multi-finding fixes with holistic diff review. |
| `code-refactor` | Behavior-preserving code cleanups. |
| `doc-refactor` | Documentation refinement with zero code changes. |
| `structured-writing` | Drafts new docs, RFCs, and ADRs from scratch. |
| `review-discussion` | Drafts and resolves PR/MR review comments. |
| `explore-plan-execute` | Structured planning and approval gate. |
| `step-gate` | Step-by-step approval-gated execution. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `doctor` | `review-remediation` | Phased multi-finding fixes across categories. |
| `doctor` | `explore-plan-execute` | Proposes bug or security fix plans. |
| `doctor` | `code-refactor` | Proposes focused behavior-preserving refactors. |
| `doctor` | `doc-refactor` | Proposes documentation polish. |
| `evidentiary-inquiry` | `code-refactor` | Recommends structural remediation. |
| `evidentiary-inquiry` | `doc-refactor` | Recommends documentation remediation. |
| `evidentiary-inquiry` | `step-gate` | Recommends step-gated planned fix. |
| `oss-evaluation` | `explore-plan-execute` | Plans adoption or upgrade rollout. |
| `oss-evaluation` | `structured-writing` | Drafts ADR or adoption proposal. |
| `code-review` | `review-remediation` | Phased fixes for multi-finding code reviews. |
| `code-review` | `review-discussion` | Suggests PR/MR comment resolutions. |
| `code-review` | `doc-refactor` | Suggests documentation clarity improvements. |
| `code-review` | `code-refactor` | Suggests focused code refactoring. |
| `doc-review` | `review-remediation` | Phased fixes for documentation review findings. |
| `doc-review` | `doc-refactor` | Proposes targeted document refinement. |
| `doc-review` | `structured-writing` | Drafts missing documentation from scratch. |
| `doc-review` | `review-discussion` | Suggests review comment discussions. |

</details>
<!-- END GENERATED: diagram:interop-audit-handoffs-a -->

### 3.3 Hand-offs to Remediation & Planning (2/2)

<!-- BEGIN GENERATED: diagram:interop-audit-handoffs-b -->
```mermaid
flowchart LR
    subgraph AuditB ["Audit & Status Sources (2/2)"]
        SBR["sandbox-review"]
        PA["project-audit"]
        PRV["partitioned-review"]
        PS["project-status"]
        DC["diff-continue"]
    end
    subgraph TargetsB ["Remediation & Planning Targets"]
        RR["review-remediation"]
        RF["code-refactor"]
        DR["doc-refactor"]
        EPE["explore-plan-execute"]
        SG["step-gate"]
    end
    SBR --> RR
    SBR --> EPE
    SBR --> SG
    SBR --> DR
    PA --> RR
    PA --> RF
    PA --> SG
    PRV --> RR
    PRV --> RF
    PRV --> DR
    PRV --> EPE
    PRV --> SG
    PS -->|"Unfinished drift"| DC
    DC -->|"Requires planning"| EPE
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `sandbox-review` | Sandbox and harness policy audit. |
| `project-audit` | Repository baseline audit and debt ranking. |
| `partitioned-review` | Cluster-partitioned parallel review with fact-checking. |
| `project-status` | Working-tree diff and drift inspection. |
| `diff-continue` | Completes work-in-progress diffs following existing patterns. |
| `review-remediation` | Phased multi-finding fixes with holistic diff review. |
| `code-refactor` | Behavior-preserving code cleanups. |
| `doc-refactor` | Documentation refinement with zero code changes. |
| `explore-plan-execute` | Structured planning and approval gate. |
| `step-gate` | Step-by-step approval-gated execution. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `sandbox-review` | `review-remediation` | Phased multi-finding sandbox remediation. |
| `sandbox-review` | `explore-plan-execute` | Plans policy or configuration fixes. |
| `sandbox-review` | `step-gate` | Step-gated policy remediation. |
| `sandbox-review` | `doc-refactor` | Refines declarative policy documentation. |
| `project-audit` | `review-remediation` | Phased remediation of baseline audit findings. |
| `project-audit` | `code-refactor` | Prioritized technical debt refactoring. |
| `project-audit` | `step-gate` | Phased multi-step baseline fixes. |
| `partitioned-review` | `review-remediation` | Phased fixes across review clusters. |
| `partitioned-review` | `code-refactor` | Behavior-preserving structural refactors. |
| `partitioned-review` | `doc-refactor` | Documentation and guideline updates. |
| `partitioned-review` | `explore-plan-execute` | Cross-cluster or bug fix planning. |
| `partitioned-review` | `step-gate` | High-risk ordered fixes. |
| `project-status` | `diff-continue` | Hands off unfinished work-in-progress diff patterns. |
| `diff-continue` | `explore-plan-execute` | Escalates complex continuation patterns to planning. |

</details>
<!-- END GENERATED: diagram:interop-audit-handoffs-b -->

---

## 4. Multi-Repository & Dependency PR Triage Workflow

This workflow orchestrates dependency update audits, CI log matching, and automated PR merging across single or multiple repositories.

<!-- BEGIN GENERATED: diagram:interop-multi-repo-pr -->
```mermaid
flowchart TD
    subgraph Discovery ["Repository Discovery"]
        RRDP["resolve-recent-dependency-prs"]
    end
    subgraph Triage ["PR Triage & Verification"]
        RDP["resolve-dependency-prs"]
        GW["git-worktree"]
        TDP["task-dependency-pipeline"]
    end
    subgraph Actions ["PR Lifecycle & Actions"]
        CM["change-message"]
        CR["code-review"]
        RF["code-refactor"]
        PS["project-status"]
    end
    RRDP -->|"Delegates per repo"| RDP
    GW -.->|"Isolates PR branch"| RDP
    RDP -.->|"Parallel CI waits"| TDP
    RDP -.->|"Commit/PR metadata"| CM
    RDP -.->|"Security audit"| CR
    RDP -.->|"Broken updates"| RF
    RDP -.->|"Post-merge check"| PS
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `resolve-recent-dependency-prs` | Discovers active repositories with open dependency or security PRs. |
| `resolve-dependency-prs` | Audits, builds, tests, and merges dependency PRs in one repository. |
| `git-worktree` | Isolates each PR branch in its own git worktree. |
| `task-dependency-pipeline` | Enables cooperative idle-wait interleaving during CI runs. |
| `change-message` | Formats Conventional Commit messages and PR descriptions. |
| `code-review` | Performs thorough-mode security audits on risky updates. |
| `code-refactor` | Handles complex fixes required by breaking dependency updates. |
| `project-status` | Checks working-tree state and drift after merging PRs. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `resolve-recent-dependency-prs` | `resolve-dependency-prs` | Sequentially delegates each discovered repository to resolve-dependency-prs. |
| `git-worktree` | `resolve-dependency-prs` | Creates an isolated worktree for each dependency PR. |
| `resolve-dependency-prs` | `task-dependency-pipeline` | Interleaves independent tasks while waiting on CI checks. |
| `resolve-dependency-prs` | `change-message` | Formats commit and PR metadata according to repository conventions. |
| `resolve-dependency-prs` | `code-review` | Runs thorough security review for suspicious or major updates. |
| `resolve-dependency-prs` | `code-refactor` | Hands off non-trivial breakage fixes to code-refactor. |
| `resolve-dependency-prs` | `project-status` | Verifies clean working tree and git state after merges. |

</details>
<!-- END GENERATED: diagram:interop-multi-repo-pr -->

---

## 5. Skill Meta & Modernization Lifecycle

This workflow governs the creation, review, and evolution of agent skills to align with new model capabilities and harness conventions.

### 5.1 Authoring & Mining Hand-offs (1/2)

<!-- BEGIN GENERATED: diagram:interop-meta-lifecycle-a -->
```mermaid
flowchart LR
    subgraph MetaA ["Authoring & Mining (1/2)"]
        SC["skill-creator"]
        SR["skill-review"]
        AR["agent-retrospective"]
        MC["mcp-creator"]
    end
    subgraph TargetsA ["Remediation Hand-offs"]
        RR["review-remediation"]
        SG["step-gate"]
        RF["code-refactor"]
        DR["doc-refactor"]
        CS["command-snippet"]
    end
    SC -->|"Validates new skill"| SR
    SR -.->|"Shared spec/checks"| SC
    SR --> RR
    SR --> SG
    SR --> RF
    SR --> DR
    AR -->|"Proposes skills"| SC
    AR -->|"Proposes snippets"| CS
    AR -->|"Proposes doc fixes"| DR
    MC -.->|"Server audit/plan"| SG
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `skill-creator` | Scaffolds new agent skills adhering to the repository spec. |
| `skill-review` | Read-only skill audit covering checks A–L. |
| `agent-retrospective` | Mines session transcripts to propose skills, snippets, and rule updates. |
| `mcp-creator` | Scaffolds new MCP server projects. |
| `review-remediation` | Phased fixes for multi-finding review results. |
| `step-gate` | Step-by-step approval-gated execution. |
| `code-refactor` | Structural behavior-preserving refactoring. |
| `doc-refactor` | Skill documentation and rubric polish. |
| `command-snippet` | Parameterizes repeated or complex shell commands. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `skill-creator` | `skill-review` | Validates newly scaffolded skills against specification checks. |
| `skill-review` | `skill-creator` | Shares skill specification and automated check criteria. |
| `skill-review` | `review-remediation` | Phased multi-finding skill fixes. |
| `skill-review` | `step-gate` | Suggests step-gated skill fixes. |
| `skill-review` | `code-refactor` | Suggests structural skill cleanups. |
| `skill-review` | `doc-refactor` | Suggests documentation refinement. |
| `agent-retrospective` | `skill-creator` | Proposes new skills extracted from recurring patterns. |
| `agent-retrospective` | `command-snippet` | Proposes reusable parameterized command snippets. |
| `agent-retrospective` | `doc-refactor` | Proposes documentation or reference refinements. |
| `mcp-creator` | `step-gate` | Hands off new MCP server verification and planning. |

</details>
<!-- END GENERATED: diagram:interop-meta-lifecycle-a -->

### 5.2 Modernization & Repo Audit Hand-offs (2/2)

<!-- BEGIN GENERATED: diagram:interop-meta-lifecycle-b -->
```mermaid
flowchart LR
    subgraph MetaB ["Modernization & Repo Audit (2/2)"]
        SM["skill-modernize"]
        RHA["repo-health-audit"]
    end
    subgraph TargetsB ["Criteria & Remediation Targets"]
        SR["skill-review"]
        SC["skill-creator"]
        RR["review-remediation"]
        SG["step-gate"]
        RF["code-refactor"]
        DR["doc-refactor"]
    end
    SM -->|"Updates criteria"| SR
    SM -.->|"Syncs rules"| SC
    SM --> SG
    SM --> RF
    SM --> DR
    RHA --> RR
    RHA --> SG
    RHA --> RF
    RHA --> DR
    RHA -->|"Ruler gaps"| SM
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `skill-modernize` | Evolves skills and review criteria for frontier model and harness updates. |
| `repo-health-audit` | Repo-local read-only cross-artifact consistency audit. |
| `skill-review` | Read-only skill audit covering checks A–L. |
| `skill-creator` | Scaffolds new agent skills adhering to the repository spec. |
| `review-remediation` | Phased fixes for multi-finding review results. |
| `step-gate` | Step-by-step approval-gated execution. |
| `code-refactor` | Structural behavior-preserving refactoring. |
| `doc-refactor` | Skill documentation and rubric polish. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `skill-modernize` | `skill-review` | Updates review criteria and automated check thresholds. |
| `skill-modernize` | `skill-creator` | Synchronizes authoring conventions into skill-creator templates. |
| `skill-modernize` | `step-gate` | Orchestrates phased modernization steps. |
| `skill-modernize` | `code-refactor` | Orchestrates structural skill fixes. |
| `skill-modernize` | `doc-refactor` | Orchestrates documentation updates. |
| `repo-health-audit` | `review-remediation` | Phased functional or drift fixes. |
| `repo-health-audit` | `step-gate` | Step-gated cross-artifact fixes. |
| `repo-health-audit` | `code-refactor` | Structural refactoring fixes. |
| `repo-health-audit` | `doc-refactor` | Guideline and documentation polish. |
| `repo-health-audit` | `skill-modernize` | Escalates mechanizable check gaps to skill-modernize. |

</details>
<!-- END GENERATED: diagram:interop-meta-lifecycle-b -->

---

## 6. Interoperability Principles

1. **Intent-Driven Dispatch & Pipeline Routing**: `skill-router` acts as a read-only entrypoint dispatcher to analyze context, map user intent, and present an explicit sequential pipeline for user sign-off before executing any skill.
2. **Read-Only vs. Mutation Separation**: Audit and investigation skills (`project-audit`, `partitioned-review`, `project-status`, `code-review`, `doc-review`, `sandbox-review`, `skill-review`, `repo-health-audit`, `evidentiary-inquiry`, `oss-evaluation`, `doctor`, `snippet-review`, `skill-router`, `agent-retrospective`) are strictly read-only and never mutate files. When changes are required, they suggest mutation skills (`review-remediation`, `code-refactor`, `doc-refactor`, `step-gate`, `diff-continue`).
3. **Sequential Hand-off (User-in-the-Loop)**: Rather than calling other skills directly in a deep nested chain, skills present findings and recommend the next skill for the user to approve.
4. **Self-Contained References (No Cross-Skill File Links)**: Skills must never link to another skill's `references/`, `scripts/`, `examples/`, `resources/`, or internal files via relative paths (`../<sibling>/references/...`), because each skill must remain independently distributable and self-contained. When criteria overlap across skills, summarize the essential rules locally (or maintain a local `references/` file) and refer to sibling skills by name for sequential hand-off.
5. **Gate Ownership**: When a skill's guidance or artifact is used inside another workflow, the calling workflow owns the approval gates; avoid introducing duplicate or redundant approval checkpoints.
6. **Cross-Cutting Protocol Gates (Point-of-Use Exception)**: Lightweight MCP tool-call gates referencing `command-snippet` (`snippet_list` + `snippet_check_inline`) or `command-cache` (`cache_get` / `cache_set`) inside executing steps are an explicit exception to the prohibition on mandatory nested subroutine calls; writing to opaque `agent-skills-mcp` storage does not mutate the workspace and is compatible with read-only audit/investigation skills.
