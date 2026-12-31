# agent-skills-mcp Architecture

This document details the architectural design, component layers, interaction protocols, and security guardrails of `agent-skills-mcp` (`github.com/berquerant/agent-skills`), the companion Model Context Protocol (MCP) server for `agent-skills`.

---

## 1. High-Level System Architecture & Skill Integration

The repository integrates agent skills, deterministic Go MCP tools, and domain reference specifications under an explicit **Required MCP (Fail-Fast) vs. Optional Standard-CLI** contract.

<!-- BEGIN GENERATED: diagram:arch-system-overview -->
```mermaid
flowchart TD
    subgraph Host ["Host Environment & AI Agent"]
        Agent["AI Agent / LLM Client"]
    end
    subgraph Skills ["Agent Skills Layer (skills/)"]
        SK_REQ["Required MCP Skills"]
        SK_WT["Optional CLI Skills"]
    end
    subgraph MCPServer ["Companion MCP Server (agent-skills-mcp)"]
        direction TB
        Stdio["Stdio / HTTP Transport"]
        Dispatcher["Safe Tool Dispatcher"]
        Features["Feature Modules"]
    end
    subgraph References ["Domain References & Standard CLI"]
        REF_DOMAIN["Domain References"]
        CLI_WT["git CLI Fallback"]
    end
    Stdio --> Dispatcher
    Dispatcher --> Features
    Agent -->|"1. Executes skills"| Skills
    SK_REQ -->|"2a. MCP (fail-fast)"| MCPServer
    SK_REQ -.->|"Consults policies"| REF_DOMAIN
    SK_WT -->|"2b. worktree_*"| MCPServer
    SK_WT -.->|"2c. git fallback"| CLI_WT
    MCPServer -->|"Tool response"| Agent
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `AI Agent / LLM Client` | Host environment client (Antigravity, Claude Code, Cursor, Codex). |
| `Required MCP Skills` | Skills requiring agent-skills-mcp fail-fast (command-snippet, command-cache, cli-command-splitter, snippet-review, checkpoint-log, task-dependency-pipeline, edit-paced-execution). |
| `Optional CLI Skills` | Thin git CLI wrappers preferring worktree_* MCP tools (git-worktree, cross-repo-worktree). |
| `Stdio / HTTP Transport` | stdio uses stdout JSON-RPC only; HTTP serves /mcp and /healthz. |
| `Safe Tool Dispatcher` | Panic recovery, logging, and max output size truncation. |
| `Feature Modules` | Pluggable MCP feature modules toggleable via CLI flags or environment variables. |
| `Domain References` | Policies, rubrics, and templates (approvable-patterns, intelligibility-rubric, command-cache-protocol, dag-scheduling-guide, pace-monitoring-guide, path-conventions, log-format). |
| `git CLI Fallback` | Concise standard git CLI fallback docs (git-worktree-commands.md, staging-modes.md). |
| `Agent Skills Layer (skills/)` *(group)* | Distributable agent skills grouped by MCP requirement (fail-fast vs. optional git CLI). |
| `Companion MCP Server (agent-skills-mcp)` *(group)* | Local offline Go MCP server hosting transport, SafeTool dispatcher, and feature modules. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `Stdio / HTTP Transport` | `Safe Tool Dispatcher` | Routes parsed JSON-RPC tool calls through SafeTool. |
| `Safe Tool Dispatcher` | `Feature Modules` | Dispatches guarded calls to the registered feature handler. |
| `AI Agent / LLM Client` | `Agent Skills Layer (skills/)` | Executes skill instructions loaded into the agent context. |
| `Required MCP Skills` | `Companion MCP Server (agent-skills-mcp)` | Deterministic MCP tool call; fails fast when the server is unavailable. |
| `Required MCP Skills` | `Domain References` | Consults domain policies, rubrics, and templates under references/. |
| `Optional CLI Skills` | `Companion MCP Server (agent-skills-mcp)` | Preferred worktree path resolution and command planning via MCP. |
| `Optional CLI Skills` | `git CLI Fallback` | Falls back to standard git CLI commands when MCP is unavailable. |
| `Companion MCP Server (agent-skills-mcp)` | `AI Agent / LLM Client` | Returns structured JSON-RPC tool response to the host agent. |

</details>
<!-- END GENERATED: diagram:arch-system-overview -->

### Operational Principles
1. **Required MCP (Fail-Fast)**: Stateful, atomic, and deterministic skills (`cache`, `task-dag`, `snippet-analyzer`, `snippet-manager`, `checkpoint`, `pace-guard`) call `agent-skills-mcp` directly and do not maintain parallel manual fallback procedures. Static skill linting (`skill-review`) is separated into the standalone `agent-skills-lint` CLI binary so `agent-skills-mcp` requires zero workspace access and zero external binaries.
2. **Domain References as Specifications**: `references/` files for Required MCP skills document domain policies, scoring rubrics, reporting templates, and conceptual schemas rather than manual file/shell re-implementations.
3. **Optional Standard-CLI Fallback (`worktree`)**: `git-worktree` and `cross-repo-worktree` are thin planners over standard `git` commands; they prefer `worktree_*` MCP tools when available and retain concise `git` CLI fallbacks.

---

## 2. Internal Layered Architecture

`agent-skills-mcp` is structured into five distinct, decoupled layers to guarantee transport integrity, crash resilience, and strict containment.

### Layer Flow Overview

<!-- BEGIN GENERATED: diagram:arch-layers-overview -->
```mermaid
flowchart TD
    subgraph Layer1 ["1. Transport & CLI Entrypoints"]
        CLI["CLI Command Parser"]
        Signals["Signal Handler"]
        Transport["Stdio / HTTP Transport"]
    end
    subgraph Layer2 ["2. Server Core & Lifecycle"]
        Config["Config Resolver"]
        Registry["Feature Registry"]
        SafeTool["SafeTool Wrapper"]
    end
    L3["Feature Domain"]
    L4["Guardrails & Store"]
    L5["OS & XDG Storage"]
    CLI --> Config
    Signals --> Transport
    Config --> Registry
    Registry --> SafeTool
    SafeTool --> L3
    L3 --> L4
    L4 --> L5
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `CLI Command Parser` | Parses flags and subcommands (serve, version, help) across cmd/agent-skills, cmd/agent-skills-mcp, and cmd/agent-skills-lint. |
| `Signal Handler` | Handles SIGINT and SIGTERM for graceful server shutdown. |
| `Stdio / HTTP Transport` | Keeps stdout reserved for JSON-RPC protocol frames and routes diagnostics to stderr. |
| `Config Resolver` | Resolves configuration with precedence: CLI flags > AGENT_SKILLS_MCP_* env > defaults. |
| `Feature Registry` | Preserves deterministic registration order and detects tool-name collisions. |
| `SafeTool Wrapper` | Catches panics, caps response size (max_output_size), and logs invocations. |
| `Feature Domain` | Layer 3 modular MCP features (internal/cache, taskdag, snippet, snippetmgr, checkpoint, pace, worktree). |
| `Guardrails & Store` | Layer 4 shared security guards, atomic persistence, path utilities, sets, and os.OpenRoot containment. |
| `OS & XDG Storage` | Layer 5 local storage under XDG_CACHE_HOME and XDG_STATE_HOME (or container /data). |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `CLI Command Parser` | `Config Resolver` | Passes parsed CLI flags into configuration resolution. |
| `Signal Handler` | `Stdio / HTTP Transport` | Coordinates graceful shutdown of active transport listeners. |
| `Config Resolver` | `Feature Registry` | Enables or disables feature modules based on resolved config. |
| `Feature Registry` | `SafeTool Wrapper` | Registers each feature tool through the SafeTool wrapper. |
| `SafeTool Wrapper` | `Feature Domain` | Dispatches validated calls to Layer 3 feature handlers. |
| `Feature Domain` | `Guardrails & Store` | Calls shared guardrails, atomic storage, and containment helpers. |
| `Guardrails & Store` | `OS & XDG Storage` | Persists caches, checkpoints, and snippets under XDG/container directories. |

</details>
<!-- END GENERATED: diagram:arch-layers-overview -->

### Feature Modules & Shared Guardrails

<!-- BEGIN GENERATED: diagram:arch-features-guardrails -->
```mermaid
flowchart LR
    subgraph Features ["3. Modular Feature Domain"]
        F_Cache["cache"]
        F_TaskDAG["task-dag"]
        F_Snippet["snippet-analyzer"]
        F_SnippetMgr["snippet-manager"]
        F_Checkpoint["checkpoint"]
        F_Pace["pace-guard"]
        F_Worktree["worktree"]
    end
    subgraph Infra ["4. Shared Guardrails & Utilities"]
        Guard["Security Guard"]
        Store["Atomic Storage"]
        PathUtil["Path Utilities"]
        SetUtil["Generic Set"]
        Containment["os.OpenRoot"]
    end
    Features --> Guard
    Features --> Store
    Features --> PathUtil
    Features --> SetUtil
    Store --> Containment
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `cache` | TTL-scoped read-only fetch cache (cache_*). |
| `task-dag` | DAG task lifecycle and scheduling (dag_*). |
| `snippet-analyzer` | Static AST/CST snippet audit (snippet_audit). |
| `snippet-manager` | Managed snippet storage and inline checks (snippet_check_inline, snippet_create, ...). |
| `checkpoint` | UUIDv7 append-only milestone ledger (checkpoint_*). |
| `pace-guard` | Execution pacing and liveness guard (pace_*). |
| `worktree` | Deterministic git worktree path/command planner (worktree_*). |
| `Security Guard` | CheckPathAllowed and CheckNoSecrets backed by internal/guard/rules.json. |
| `Atomic Storage` | WriteAtomic, FileLock, and LockPool in internal/store. |
| `Path Utilities` | SanitizeSlug and ResolveProjectBranch in internal/pathutil. |
| `Generic Set` | Deterministic Set[T] and Sorted helpers in internal/set. |
| `os.OpenRoot` | OS-enforced directory containment preventing traversal and symlink escapes. |
| `3. Modular Feature Domain` *(group)* | Layer 3 MCP feature modules sharing guardrails, storage, and utility packages. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `3. Modular Feature Domain` | `Security Guard` | Screens paths, commands, and payloads before reading or persisting. |
| `3. Modular Feature Domain` | `Atomic Storage` | Persists state atomically with cross-process and in-process locks. |
| `3. Modular Feature Domain` | `Path Utilities` | Normalizes project/branch slugs and storage keys deterministically. |
| `3. Modular Feature Domain` | `Generic Set` | Maintains deterministic sorted sets across domain logic. |
| `Atomic Storage` | `os.OpenRoot` | Performs every filesystem read/write inside an os.OpenRoot boundary. |

</details>
<!-- END GENERATED: diagram:arch-features-guardrails -->

### Layer Responsibilities

| Layer | Go Packages | Primary Responsibilities |
|---|---|---|
| **1. Transport & CLI** | [`cmd/agent-skills`](../cmd/agent-skills/README.md), [`cmd/agent-skills-mcp`](../cmd/agent-skills-mcp/README.md), [`cmd/agent-skills-lint`](../cmd/agent-skills-lint/README.md), [`cmd/gen-diagrams`](../cmd/gen-diagrams/README.md), [`cmd/gen-docs`](../cmd/gen-docs/README.md), [`internal/cliflag`](../internal/cliflag/README.md), [`internal/mcpcli`](../internal/mcpcli/README.md), [`internal/lintcli`](../internal/lintcli/README.md), [`internal/skillinstall`](../internal/skillinstall/README.md), [`internal/buildinfo`](../internal/buildinfo/README.md) | Parses CLI flags/subcommands with Cobra, `pflag`, and `structconfig`, shares reusable MCP/lint runners across standalone and unified binaries, extracts embedded distributable skills offline (`skills_embed.go`), resolves build version metadata without coupling CLIs to the server, isolates `stdout` for JSON-RPC, routes logs to `stderr`, coordinates graceful shutdown, provides standalone skill linting CLI, generates JSON-driven Mermaid diagrams and legends, and generates synchronized repository reference graphs and doc diagrams. |
| **2. Server Core** | [`internal/server`](../internal/server/README.md), [`internal/feature`](../internal/feature/README.md) | Instantiates MCP server instance, validates storage directories, registers enabled capabilities, and wraps tool handlers in safety guards. |
| **3. Feature Domain** | [`internal/cache`](../internal/cache/README.md), [`internal/taskdag`](../internal/taskdag/README.md), [`internal/snippet`](../internal/snippet/README.md), [`internal/snippetmgr`](../internal/snippetmgr/README.md), [`internal/checkpoint`](../internal/checkpoint/README.md), [`internal/pace`](../internal/pace/README.md), [`internal/worktree`](../internal/worktree/README.md) | Implements discrete domain logic with zero network calls and zero `os/exec` subprocesses. Each module exposes tools conforming to the `feature.Feature` interface. ([`internal/skilllint`](../internal/skilllint/README.md) backs `cmd/agent-skills-lint`; [`internal/diagram`](../internal/diagram/README.md) backs `cmd/gen-diagrams` and `internal/refgraph`; [`internal/refgraph`](../internal/refgraph/README.md) backs `cmd/gen-docs`.) |
| **4. Guardrails, Syntax Trees & Store** | [`internal/guard`](../internal/guard/README.md), [`internal/syntaxtree`](../internal/syntaxtree/README.md) ([`parsers`](../internal/syntaxtree/parsers/README.md), [`shsyntax`](../internal/syntaxtree/shsyntax/README.md), [`gosyntax`](../internal/syntaxtree/gosyntax/README.md), [`pysyntax`](../internal/syntaxtree/pysyntax/README.md)), [`internal/store`](../internal/store/README.md), [`internal/pathutil`](../internal/pathutil/README.md), [`internal/set`](../internal/set/README.md) | Blocks access to forbidden system paths, prevents credential leaks, decouples snippet analysis from concrete AST/CST parser libraries (`mvdan.cc/sh/v3`, stdlib `go/ast`, `gotreesitter`), sanitizes slugs, provides deterministic generic sets, manages atomic file swaps, cross-process and in-process file locks, and directory root containment (`os.OpenRoot`). |
| **5. Storage & Test Helpers** | Standard Library (`os`, `io`), [`internal/testutil`](../internal/testutil/README.md), [`e2e`](../e2e/README.md) | Local non-volatile state and caches adhering to XDG base directory specifications, shared in-memory transport and clock test doubles, and rootless distroless Docker container E2E tests. |

---

## 3. Tool Invocation & Safe Execution Lifecycle

Every MCP tool invocation traverses a protected execution pipeline that intercepts panics, enforces memory/output limits, and guards against unauthorized system access.

<!-- BEGIN GENERATED: diagram:arch-tool-lifecycle -->
```mermaid
sequenceDiagram
    autonumber
    actor Agent as Host AI Agent
    participant Stdio as Stdio Transport
    participant Safe as SafeTool Wrapper
    participant Guard as Guardrails (internal/guard)
    participant Feature as Feature Domain Handler
    participant Store as Atomic Store (internal/store)
    Agent->>Stdio: JSON-RPC tools/call request
    Stdio->>Safe: Dispatch with context
    activate Safe
    Safe->>Feature: Execute tool logic (with panic recovery)
    activate Feature
    Feature->>Guard: Validate target path & secret boundaries
    alt Boundary Violation
        Guard-->>Feature: Error: forbidden path / sensitive credential detected
        Feature-->>Safe: Boundary error
        Safe-->>Stdio: Structured error response
        Stdio-->>Agent: JSON-RPC error payload
    else Validation Passed
        Guard-->>Feature: OK
        opt State Mutation / Persistence
            Feature->>Store: WriteAtomic / FileLock with os.OpenRoot
            Store-->>Feature: Written successfully
        end
        Feature-->>Safe: Raw Tool Response Struct
        deactivate Feature
    end
    Safe->>Safe: Truncate response if exceeding max_output_size (default: 32 KiB)
    Safe->>Stdio: Formatted MCP CallToolResult
    deactivate Safe
    Stdio-->>Agent: JSON-RPC response
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Participants

| Participant | Description |
| --- | --- |
| `Host AI Agent` | Host LLM client issuing MCP tool calls. |
| `Stdio Transport` | JSON-RPC transport over stdin/stdout (diagnostics on stderr). |
| `SafeTool Wrapper` | Wraps handlers with panic recovery, logging, and output size capping. |
| `Guardrails (internal/guard)` | Validates allowed paths and blocks sensitive credential patterns. |
| `Feature Domain Handler` | Implements the specific MCP tool business logic. |
| `Atomic Store (internal/store)` | Writes state atomically under os.OpenRoot with file locking. |

#### Messages

| # | From | To | Description |
| --- | --- | --- | --- |
| 1 | `Host AI Agent` | `Stdio Transport` | Client sends an MCP tool invocation request. |
| 2 | `Stdio Transport` | `SafeTool Wrapper` | Transport forwards the request context to SafeTool. |
| 3 | `SafeTool Wrapper` | `Feature Domain Handler` | SafeTool invokes the feature handler inside a panic-recovering wrapper. |
| 4 | `Feature Domain Handler` | `Guardrails (internal/guard)` | Handler validates paths and text payloads against security guardrails. |
| 5 | `Guardrails (internal/guard)` | `Feature Domain Handler` | Guard rejects forbidden path or secret pattern. |
| 6 | `Feature Domain Handler` | `SafeTool Wrapper` | Handler returns the boundary error. |
| 7 | `SafeTool Wrapper` | `Stdio Transport` | SafeTool encodes a structured MCP error result. |
| 8 | `Stdio Transport` | `Host AI Agent` | Transport returns the error payload to the client. |
| 9 | `Guardrails (internal/guard)` | `Feature Domain Handler` | Guard approves the validated input. |
| 10 | `Feature Domain Handler` | `Atomic Store (internal/store)` | Handler persists state atomically within os.OpenRoot. |
| 11 | `Atomic Store (internal/store)` | `Feature Domain Handler` | Store confirms atomic persistence succeeded. |
| 12 | `Feature Domain Handler` | `SafeTool Wrapper` | Handler returns its typed output struct. |
| 13 | `SafeTool Wrapper` | `SafeTool Wrapper` | Enforces the output size cap before serialization. |
| 14 | `SafeTool Wrapper` | `Stdio Transport` | Returns the formatted MCP tool result to transport. |
| 15 | `Stdio Transport` | `Host AI Agent` | Delivers the final JSON-RPC response to the host agent. |

</details>
<!-- END GENERATED: diagram:arch-tool-lifecycle -->

---

## 4. Feature Capabilities & Tool Mapping

All capabilities can be toggled via `--<feature-name>=true|false` or `AGENT_SKILLS_MCP_<FEATURE_NAME>=true|false`.

<!-- BEGIN GENERATED: feature-class-diagram -->
```mermaid
classDiagram
    class Feature {
        <<interface>>
        +Name() string
        +Tools() []string
        +Register(s *mcp.Server, env Env) error
        +Close() error
    }
    class CacheFeature {
        +cache_get
        +cache_search
        +cache_set
        +cache_exist
        +cache_delete
        +cache_version
        +cache_purge
    }
    class TaskDAGFeature {
        +dag_create
        +dag_next
        +dag_transition
        +dag_status
        +dag_render
        +dag_list
        +dag_delete
    }
    class SnippetAnalyzerFeature {
        +snippet_audit
    }
    class SnippetManagerFeature {
        +snippet_check_inline
        +snippet_create
        +snippet_get
        +snippet_list
        +snippet_record_invocation
        +snippet_deprecate
        +snippet_cleanup
    }
    class CheckpointFeature {
        +checkpoint_init
        +checkpoint_append
        +checkpoint_read
        +checkpoint_resume
        +checkpoint_set_status
        +checkpoint_list
    }
    class PaceGuardFeature {
        +pace_start
        +pace_tick
        +pace_status
        +pace_reset
        +pace_watch
        +pace_liveness
    }
    class WorktreeFeature {
        +worktree_resolve_path
        +worktree_plan_commands
        +worktree_parse_list
    }
    Feature <|.. CacheFeature
    Feature <|.. TaskDAGFeature
    Feature <|.. SnippetAnalyzerFeature
    Feature <|.. SnippetManagerFeature
    Feature <|.. CheckpointFeature
    Feature <|.. PaceGuardFeature
    Feature <|.. WorktreeFeature
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Classes

| Class | Description |
| --- | --- |
| `Feature` | Common interface implemented by all MCP feature modules. |
| `CacheFeature` | MCP feature module `cache` (7 tools). |
| `TaskDAGFeature` | MCP feature module `task-dag` (7 tools). |
| `SnippetAnalyzerFeature` | MCP feature module `snippet-analyzer` (1 tools). |
| `SnippetManagerFeature` | MCP feature module `snippet-manager` (7 tools). |
| `CheckpointFeature` | MCP feature module `checkpoint` (6 tools). |
| `PaceGuardFeature` | MCP feature module `pace-guard` (6 tools). |
| `WorktreeFeature` | MCP feature module `worktree` (3 tools). |

#### Relations

| Source | Destination | Relation & Description |
| --- | --- | --- |
| `Feature` | `CacheFeature` | Implemented by `cache` |
| `Feature` | `TaskDAGFeature` | Implemented by `task-dag` |
| `Feature` | `SnippetAnalyzerFeature` | Implemented by `snippet-analyzer` |
| `Feature` | `SnippetManagerFeature` | Implemented by `snippet-manager` |
| `Feature` | `CheckpointFeature` | Implemented by `checkpoint` |
| `Feature` | `PaceGuardFeature` | Implemented by `pace-guard` |
| `Feature` | `WorktreeFeature` | Implemented by `worktree` |

</details>
<!-- END GENERATED: feature-class-diagram -->

### Module Summary

| Feature Name | Tools Registered | Primary Purpose | Associated Skill |
|---|---|---|---|
| `cache` | `cache_get`, `cache_search`, `cache_set`, `cache_exist`, `cache_delete`, `cache_purge`, `cache_version` | High-efficiency local key-value caching with zstd compression, bounded RE2/line-slice search, and TTL evictions. | [`command-cache`](../skills/command-cache/SKILL.md) |
| `task-dag` | `dag_create`, `dag_next`, `dag_transition`, `dag_status`, `dag_render`, `dag_list`, `dag_delete` | Directed Acyclic Graph state tracking, topological scheduling, and Mermaid rendering. | [`task-dependency-pipeline`](../skills/task-dependency-pipeline/SKILL.md) |
| `snippet-analyzer` | `snippet_audit` | Multi-language syntax-tree inspection (Shell via `mvdan.cc/sh/v3`, Go via stdlib `go/ast`, Python via `gotreesitter` behind `internal/syntaxtree`), fail-closed syntax checking, and cognitive complexity scoring. | [`snippet-review`](../skills/snippet-review/SKILL.md) |
| `snippet-manager` | `snippet_check_inline`, `snippet_create`, `snippet_get`, `snippet_list`, `snippet_record_invocation`, `snippet_deprecate`, `snippet_cleanup` | Inline-command extraction check, opaque immutable `0400` versioned snippet storage (`.sh`, `.py`, `.go`), SHA-256 verification on `snippet_get` with fixed-prefix host staging paths (and stage-time compiled binary invocation for `.go`), zstd-compressed listing index, and lifecycle cleanup. | [`command-snippet`](../skills/command-snippet/SKILL.md), [`cli-command-splitter`](../skills/cli-command-splitter/SKILL.md) |
| `checkpoint` | `checkpoint_init`, `checkpoint_append`, `checkpoint_read`, `checkpoint_resume`, `checkpoint_set_status`, `checkpoint_list` | Opaque UUIDv7-keyed task milestone logging, full Markdown reading, state resumption, and step verification. | [`checkpoint-log`](../skills/checkpoint-log/SKILL.md) |
| `pace-guard` | `pace_start`, `pace_tick`, `pace_status`, `pace_reset`, `pace_watch`, `pace_liveness` | Pacing threshold tracker and 2-round-trip agent-delegated command liveness state machine. | [`edit-paced-execution`](../skills/edit-paced-execution/SKILL.md) |
| `worktree` | `worktree_resolve_path`, `worktree_plan_commands`, `worktree_parse_list` | Pure path resolution and shell-safe command planning for worktree staging (never executes git). | [`git-worktree`](../skills/git-worktree/SKILL.md), [`cross-repo-worktree`](../skills/cross-repo-worktree/SKILL.md) |

---

## 5. Security & Isolation Guardrails

`agent-skills-mcp` is designed with defense-in-depth principles to protect host environments and agent workflows:

1. **Strict Stdio Separation**:
   - `stdout` is strictly reserved for valid JSON-RPC protocol frames.
   - All server diagnostics, startup messages, and debug traces are directed to `stderr` or an explicit `--log-file`. Any stray writes to `stdout` are treated as protocol corruption bugs.
2. **Offline-Only Operation (Zero Network Access)**:
   - The binary executes entirely locally with zero outbound HTTP/HTTPS network dependencies.
   - Remote queries (e.g., GitHub PRs, external status) must be performed by host CLI tools (`gh`, `glab`) and passed as inputs to MCP tools.
3. **Directory Root Containment (`os.OpenRoot`)**:
   - Filesystem inspections and file extractions within workspaces or state directories use Go's `os.OpenRoot` (`*os.Root`) to prevent directory traversal attacks and symlink escapes.
4. **Credential & Secret Protection (`internal/guard`)**:
   - All path, key, and secret detection rules are maintained declaratively in `internal/guard/rules.json` (embedded via `//go:embed`). See [`security-rules.md`](security-rules.md) for rule inclusion criteria and continuous improvement procedures.
   - `guard.CheckPathAllowed`: Denies inspection or writes targeting sensitive paths (e.g., `~/.ssh`, `~/.aws/{credentials,config}`, `~/.gnupg`, `~/.config/gh/hosts.yml`, `/etc/{shadow,passwd,sudoers}`).
   - `guard.CheckNoSecrets`: Scans payloads against declarative RE2 `secret_value_patterns` (API tokens, private key blocks, credentials URIs, and HTTP bearer headers) to prevent accidental leakage into persistent state files.
   - **No Real Identifiers or Configurations in Commits**: Real personal names, host-specific paths (e.g. user home directories), and actual environment configurations must never be committed even as examples or test fixtures; synthetic mock data and generic placeholders (`<placeholder>`, `/path/to/...`, `example.com`) are mandatory.
5. **Atomic File Operations & Process Concurrency (`internal/store`)**:
   - All state modifications are performed via `store.WriteAtomicRoot` / `store.WriteJSONAtomicRoot` (and `store.WriteAtomic`), confining intermediate directory creation, temporary sibling writes, `fsync`, and atomic rename within `os.OpenRoot`.
   - Cross-process file locks (`store.FileLock` / `store.LockPool`) prevent race conditions between concurrent agent runs.
6. **Compression Bomb Defense**:
   - Cached payloads compressed via zstd enforce strict maximum decoder memory allocation limits during decompression to mitigate decompression-bomb resource exhaustion.
