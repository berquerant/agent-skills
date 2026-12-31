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
| `SR` | Analyze intent & propose pipeline (skill-router) |
| `PLAN` | Skills: explore-plan-execute, task-dependency-pipeline, git-worktree, cross-repo-worktree |
| `EXEC` | Skills: agent-skills-setup, step-gate, edit-paced-execution, checkpoint-log, command-snippet, command-cache, cli-command-splitter, user-notification |
| `AUD` | Skills: doctor, evidentiary-inquiry, oss-evaluation, code-review, doc-review, sandbox-review, project-audit, partitioned-review, project-status, snippet-review |
| `REM` | Skills: code-refactor, doc-refactor, structured-writing, diff-continue, review-remediation, resolve-dependency-prs, resolve-recent-dependency-prs, multi-repo-change, change-message, review-discussion |
| `META` | Skills: skill-creator, skill-review, skill-modernize, repo-health-audit, mcp-creator, agent-retrospective |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `Dispatch` | `Planning` | Routes multi-step or isolated workflows to planning skills. |
| `Dispatch` | `Audit` | Routes read-only diagnostics, inquiries, and reviews to audit skills. |
| `Dispatch` | `Remediation` | Routes dependency updates and PR workflows to remediation skills. |
| `Audit` | `Planning` | Diagnoses feed into approved step-by-step plans before mutations. |
| `Audit` | `Remediation` | Findings hand off to targeted refactoring or doc authoring skills. |
| `Planning` | `Execution` | Approved step-by-step plan transfers to execution and pacing gates. |
| `Execution` | `Remediation` | Executes code, documentation, or PR changes under pacing and snippet gates. |
| `Remediation` | `Audit` | Post-change verification loops back through read-only audit skills. |
| `Meta` | `Execution` | Evaluates, audits, and modernizes skills and execution protocols. |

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
| `EPE` | Structured exploration, planning, and execution (standard and scrutinize modes). |
| `GW` | Branch isolation under .git-worktree/ or WORKTREE_ROOT. |
| `CRW` | Stages external repositories under .git-worktree/_external/. |
| `TDP` | DAG modeling and cooperative idle-wait scheduling. |
| `SG` | Incremental step-by-step execution with explicit approval gates. |
| `PACE` | Monitors tool-call and edit pacing to prevent silent loops. |
| `CPL` | Append-only UUIDv7 milestone ledger for rapid recovery. |
| `CS` | Extracts complex shell commands into parameterized snippet scripts. |
| `CC` | TTL-scoped MCP cache for idempotent remote read-only fetches. |
| `SNR` | Audits script intelligibility, complexity, and safety. |
| `UN` | Dispatches completion, attention, and preceding elevated-action alerts. |
| `UserApproval` | Explicit user approval before executing planned mutations. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `GW` | `EPE` | Provides an isolated branch worktree for exploration and execution. |
| `EPE` | `TDP` | Hands off independent branches or async waits to DAG scheduling. |
| `EPE` | `UserApproval` | Presents the standard or scrutinized plan for user sign-off. |
| `TDP` | `UserApproval` | Submits ordered parallel execution waves for approval. |
| `UserApproval` | `SG` | Triggers step-gated execution after explicit user approval. |
| `SG` | `PACE` | Monitors tool-call and elapsed-time pacing during each step. |
| `SG` | `CPL` | Appends verified outcomes and decisions to checkpoint-log. |
| `SG` | `CS` | Extracts multi-line or flagged commands into managed snippets. |
| `CS` | `SNR` | Audits snippet intelligibility and safety before execution. |
| `SG` | `UN` | Notifies the user before pausing at an approval gate. |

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
| `DOC` | Mode-selectable health checkup across docs, maintainability, bugs, and security. |
| `EI` | Evidence-backed inquiry and version-pinned fact verification. |
| `OE` | External tool and OSS adoption/upgrade due diligence. |
| `CR` | Read-only diff/PR review and security audit. |
| `DCR` | Documentation, README, and specification accuracy audit. |
| `SBR` | AI agent sandbox and execution harness policy audit. |
| `PA` | Exhaustive repository baseline audit and technical debt prioritization. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `DOC` | `EI` | Delegates ambiguous premises or version-pinned claims to evidentiary-inquiry. |
| `DOC` | `CR` | Applies code-review standards for security and code quality findings. |
| `DOC` | `DCR` | Applies doc-review standards for documentation and comment findings. |
| `DOC` | `PA` | Reuses project-audit maintainability standards during health checkups. |
| `OE` | `CR` | Audits local or vendored OSS source code for security and quality. |
| `OE` | `EI` | Deep-dives internal integration issues with evidence-backed inquiry. |
| `CR` | `DCR` | Hands off standalone documentation reviews to doc-review. |
| `SBR` | `CR` | Defers application code and release security auditing to code-review. |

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
| `DOC` | Mode-selectable health checkup. |
| `EI` | Evidence-backed factual inquiry. |
| `OE` | External tool/OSS evaluation. |
| `CR` | Read-only code & security review. |
| `DCR` | Read-only documentation review. |
| `RR` | Phased multi-finding fixes with holistic diff review. |
| `RF` | Behavior-preserving code cleanups. |
| `DR` | Documentation refinement with zero code changes. |
| `SW` | Drafts new docs, RFCs, and ADRs from scratch. |
| `RD` | Drafts and resolves PR/MR review comments. |
| `EPE` | Structured planning and approval gate. |
| `SG` | Step-by-step approval-gated execution. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `DOC` | `RR` | Phased multi-finding fixes across categories. |
| `DOC` | `EPE` | Proposes bug or security fix plans. |
| `DOC` | `RF` | Proposes focused behavior-preserving refactors. |
| `DOC` | `DR` | Proposes documentation polish. |
| `EI` | `RF` | Recommends structural remediation. |
| `EI` | `DR` | Recommends documentation remediation. |
| `EI` | `SG` | Recommends step-gated planned fix. |
| `OE` | `EPE` | Plans adoption or upgrade rollout. |
| `OE` | `SW` | Drafts ADR or adoption proposal. |
| `CR` | `RR` | Phased fixes for multi-finding code reviews. |
| `CR` | `RD` | Suggests PR/MR comment resolutions. |
| `CR` | `DR` | Suggests documentation clarity improvements. |
| `CR` | `RF` | Suggests focused code refactoring. |
| `DCR` | `RR` | Phased fixes for documentation review findings. |
| `DCR` | `DR` | Proposes targeted document refinement. |
| `DCR` | `SW` | Drafts missing documentation from scratch. |
| `DCR` | `RD` | Suggests review comment discussions. |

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
| `SBR` | Sandbox and harness policy audit. |
| `PA` | Repository baseline audit and debt ranking. |
| `PRV` | Cluster-partitioned parallel review with fact-checking. |
| `PS` | Working-tree diff and drift inspection. |
| `DC` | Completes work-in-progress diffs following existing patterns. |
| `RR` | Phased multi-finding fixes with holistic diff review. |
| `RF` | Behavior-preserving code cleanups. |
| `DR` | Documentation refinement with zero code changes. |
| `EPE` | Structured planning and approval gate. |
| `SG` | Step-by-step approval-gated execution. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `SBR` | `RR` | Phased multi-finding sandbox remediation. |
| `SBR` | `EPE` | Plans policy or configuration fixes. |
| `SBR` | `SG` | Step-gated policy remediation. |
| `SBR` | `DR` | Refines declarative policy documentation. |
| `PA` | `RR` | Phased remediation of baseline audit findings. |
| `PA` | `RF` | Prioritized technical debt refactoring. |
| `PA` | `SG` | Phased multi-step baseline fixes. |
| `PRV` | `RR` | Phased fixes across review clusters. |
| `PRV` | `RF` | Behavior-preserving structural refactors. |
| `PRV` | `DR` | Documentation and guideline updates. |
| `PRV` | `EPE` | Cross-cluster or bug fix planning. |
| `PRV` | `SG` | High-risk ordered fixes. |
| `PS` | `DC` | Hands off unfinished work-in-progress diff patterns. |
| `DC` | `EPE` | Escalates complex continuation patterns to planning. |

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
| `RRDP` | Discovers active repositories with open dependency or security PRs. |
| `RDP` | Audits, builds, tests, and merges dependency PRs in one repository. |
| `GW` | Isolates each PR branch in its own git worktree. |
| `TDP` | Enables cooperative idle-wait interleaving during CI runs. |
| `CM` | Formats Conventional Commit messages and PR descriptions. |
| `CR` | Performs thorough-mode security audits on risky updates. |
| `RF` | Handles complex fixes required by breaking dependency updates. |
| `PS` | Checks working-tree state and drift after merging PRs. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `RRDP` | `RDP` | Sequentially delegates each discovered repository to resolve-dependency-prs. |
| `GW` | `RDP` | Creates an isolated worktree for each dependency PR. |
| `RDP` | `TDP` | Interleaves independent tasks while waiting on CI checks. |
| `RDP` | `CM` | Formats commit and PR metadata according to repository conventions. |
| `RDP` | `CR` | Runs thorough security review for suspicious or major updates. |
| `RDP` | `RF` | Hands off non-trivial breakage fixes to code-refactor. |
| `RDP` | `PS` | Verifies clean working tree and git state after merges. |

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
| `SC` | Scaffolds new agent skills adhering to the repository spec. |
| `SR` | Read-only skill audit covering checks A–L. |
| `AR` | Mines session transcripts to propose skills, snippets, and rule updates. |
| `MC` | Scaffolds new MCP server projects. |
| `RR` | Phased fixes for multi-finding review results. |
| `SG` | Step-by-step approval-gated execution. |
| `RF` | Structural behavior-preserving refactoring. |
| `DR` | Skill documentation and rubric polish. |
| `CS` | Parameterizes repeated or complex shell commands. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `SC` | `SR` | Validates newly scaffolded skills against specification checks. |
| `SR` | `SC` | Shares skill specification and automated check criteria. |
| `SR` | `RR` | Phased multi-finding skill fixes. |
| `SR` | `SG` | Suggests step-gated skill fixes. |
| `SR` | `RF` | Suggests structural skill cleanups. |
| `SR` | `DR` | Suggests documentation refinement. |
| `AR` | `SC` | Proposes new skills extracted from recurring patterns. |
| `AR` | `CS` | Proposes reusable parameterized command snippets. |
| `AR` | `DR` | Proposes documentation or reference refinements. |
| `MC` | `SG` | Hands off new MCP server verification and planning. |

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
| `SM` | Evolves skills and review criteria for frontier model and harness updates. |
| `RHA` | Repo-local read-only cross-artifact consistency audit. |
| `SR` | Read-only skill audit covering checks A–L. |
| `SC` | Scaffolds new agent skills adhering to the repository spec. |
| `RR` | Phased fixes for multi-finding review results. |
| `SG` | Step-by-step approval-gated execution. |
| `RF` | Structural behavior-preserving refactoring. |
| `DR` | Skill documentation and rubric polish. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `SM` | `SR` | Updates review criteria and automated check thresholds. |
| `SM` | `SC` | Synchronizes authoring conventions into skill-creator templates. |
| `SM` | `SG` | Orchestrates phased modernization steps. |
| `SM` | `RF` | Orchestrates structural skill fixes. |
| `SM` | `DR` | Orchestrates documentation updates. |
| `RHA` | `RR` | Phased functional or drift fixes. |
| `RHA` | `SG` | Step-gated cross-artifact fixes. |
| `RHA` | `RF` | Structural refactoring fixes. |
| `RHA` | `DR` | Guideline and documentation polish. |
| `RHA` | `SM` | Escalates mechanizable check gaps to skill-modernize. |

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
