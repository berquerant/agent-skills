# agent-skills-mcp Architecture

This document details the architectural design, component layers, interaction protocols, and security guardrails of `agent-skills-mcp` (`github.com/berquerant/agent-skills`), the companion Model Context Protocol (MCP) server for `agent-skills`.

---

## 1. High-Level System Architecture & Skill Integration

The repository integrates agent skills, deterministic Go MCP tools, and domain reference specifications under an explicit **Required MCP (Fail-Fast) vs. Optional Standard-CLI** contract.

```mermaid
flowchart TD
    subgraph Host ["Host Environment & AI Agent"]
        Agent["AI Agent / LLM Client<br/>(Antigravity, Claude Code, Cursor, Codex)"]
    end

    subgraph Skills ["Agent Skills Layer (skills/)"]
        SK_REQ["Required MCP Skills<br/>(command-snippet, command-cache, cli-command-splitter, snippet-review,<br/>checkpoint-log, task-dependency-pipeline, edit-paced-execution)"]
        SK_WT["Optional CLI Wrapper Skills<br/>(git-worktree, cross-repo-worktree)"]
    end

    subgraph MCPServer ["Companion MCP Server (agent-skills-mcp)"]
        direction TB
        Stdio["Stdio / Streamable HTTP Transport<br/>(stdio: stdout JSON-RPC | http: /mcp, /healthz)"]
        Dispatcher["Safe Tool Dispatcher<br/>(Panic recovery, Output truncation)"]
        Features["Pluggable Feature Modules<br/>(Independently toggleable via CLI/Env)"]
        Stdio --> Dispatcher --> Features
    end

    subgraph References ["Domain References & Standard CLI"]
        REF_DOMAIN["Domain Policies, Rubrics & Templates<br/>(approvable-patterns, intelligibility-rubric,<br/>command-cache-protocol, dag-scheduling-guide,<br/>pace-monitoring-guide, path-conventions, log-format)"]
        CLI_WT["Standard git CLI Fallback<br/>(git-worktree-commands.md, staging-modes.md)"]
    end

    %% Interactions
    Agent -->|"1. Executes skill instructions"| Skills
    SK_REQ -->|"2a. Deterministic MCP call (required; fail-fast if unavailable)"| MCPServer
    SK_REQ -.->|"Consults policies, rubrics & templates"| REF_DOMAIN
    SK_WT -->|"2b. Preferred worktree_* planning"| MCPServer
    SK_WT -.->|"2c. Standard git CLI fallback"| CLI_WT
    MCPServer -->|"Tool response"| Agent
```

### Operational Principles
1. **Required MCP (Fail-Fast)**: Stateful, atomic, and deterministic skills (`cache`, `task-dag`, `snippet-analyzer`, `snippet-manager`, `checkpoint`, `pace-guard`) call `agent-skills-mcp` directly and do not maintain parallel manual fallback procedures. Static skill linting (`skill-review`) is separated into the standalone `agent-skills-lint` CLI binary so `agent-skills-mcp` requires zero workspace access and zero external binaries.
2. **Domain References as Specifications**: `references/` files for Required MCP skills document domain policies, scoring rubrics, reporting templates, and conceptual schemas rather than manual file/shell re-implementations.
3. **Optional Standard-CLI Fallback (`worktree`)**: `git-worktree` and `cross-repo-worktree` are thin planners over standard `git` commands; they prefer `worktree_*` MCP tools when available and retain concise `git` CLI fallbacks.

---

## 2. Internal Layered Architecture

`agent-skills-mcp` is structured into five distinct, decoupled layers to guarantee transport integrity, crash resilience, and strict containment.

```mermaid
flowchart TD
    subgraph L1 ["1. Transport & CLI Entrypoints (cmd/agent-skills, cmd/agent-skills-mcp, cmd/agent-skills-lint)"]
        CLI["CLI Command Parser<br/>(serve, version, help)"]
        Signals["Signal Handler<br/>(SIGINT / SIGTERM graceful shutdown)"]
        StdioTransport["Stdio / Streamable HTTP Transport<br/>(stdout = protocol only, stderr = diagnostics)"]
    end

    subgraph L2 ["2. Server Core & Lifecycle (internal/server, internal/feature)"]
        Config["Configuration Resolver<br/>(Flags > AGENT_SKILLS_MCP_* Env > Defaults)"]
        Registry["Feature Registry<br/>(Order preservation, collision detection)"]
        SafeTool["SafeTool Wrapper<br/>(Panic catch, max_output_size cap, execution logs)"]
    end

    subgraph L3 ["3. Modular Feature Domain (internal/*)"]
        F_Cache["cache<br/>(cache_*)"]
        F_TaskDAG["task-dag<br/>(dag_*)"]
        F_Snippet["snippet-analyzer<br/>(snippet_audit)"]
        F_SnippetMgr["snippet-manager<br/>(snippet_check_inline, snippet_create, ...)"]
        F_Checkpoint["checkpoint<br/>(checkpoint_*)"]
        F_Pace["pace-guard<br/>(pace_*)"]
        F_Worktree["worktree<br/>(worktree_*)"]
    end

    subgraph L4 ["4. Shared Infrastructure & Guardrails (internal/guard, internal/store, internal/pathutil, internal/set, internal/syntaxtree)"]
        Guard["Security Guard<br/>(CheckPathAllowed, CheckNoSecrets)"]
        Store["Atomic Storage<br/>(WriteAtomic, FileLock, LockPool)"]
        PathUtil["Path Utilities<br/>(SanitizeSlug, ResolveProjectBranch)"]
        SetUtil["Generic Set<br/>(Set[T], Sorted)"]
        Containment["Directory Containment<br/>(os.OpenRoot boundary enforcement)"]
    end

    subgraph L5 ["5. Operating System & Local Storage"]
        CacheStorage["$XDG_CACHE_HOME/agent-skills-mcp/cache"]
        CheckpointStorage["$XDG_CACHE_HOME/agent-skills-mcp/checkpoints"]
        SnippetStorage["$XDG_STATE_HOME/agent-skills-mcp/snippets"]
        StateStorage["$XDG_STATE_HOME/agent-skills-mcp"]
    end

    %% Data Flow
    CLI --> Config
    Signals --> StdioTransport
    Config --> Registry
    Registry --> SafeTool
    SafeTool --> L3
    L3 --> L4
    L4 --> L5
```

### Layer Responsibilities

| Layer | Go Packages | Primary Responsibilities |
|---|---|---|
| **1. Transport & CLI** | [`cmd/agent-skills`](../cmd/agent-skills/README.md), [`cmd/agent-skills-mcp`](../cmd/agent-skills-mcp/README.md), [`cmd/agent-skills-lint`](../cmd/agent-skills-lint/README.md), [`cmd/gen-docs`](../cmd/gen-docs/README.md), [`internal/mcpcli`](../internal/mcpcli/README.md), [`internal/lintcli`](../internal/lintcli/README.md), [`internal/skillinstall`](../internal/skillinstall/README.md), [`internal/buildinfo`](../internal/buildinfo/README.md) | Parses CLI flags/subcommands, shares reusable MCP/lint runners across standalone and unified binaries, extracts embedded distributable skills offline (`skills_embed.go`), resolves build version metadata without coupling CLIs to the server, isolates `stdout` for JSON-RPC, routes logs to `stderr`, coordinates graceful shutdown, provides standalone skill linting CLI, and generates synchronized repository reference graphs and doc diagrams. |
| **2. Server Core** | [`internal/server`](../internal/server/README.md), [`internal/feature`](../internal/feature/README.md) | Instantiates MCP server instance, validates storage directories, registers enabled capabilities, and wraps tool handlers in safety guards. |
| **3. Feature Domain** | [`internal/cache`](../internal/cache/README.md), [`internal/taskdag`](../internal/taskdag/README.md), [`internal/snippet`](../internal/snippet/README.md), [`internal/snippetmgr`](../internal/snippetmgr/README.md), [`internal/checkpoint`](../internal/checkpoint/README.md), [`internal/pace`](../internal/pace/README.md), [`internal/worktree`](../internal/worktree/README.md) | Implements discrete domain logic with zero network calls and zero `os/exec` subprocesses. Each module exposes tools conforming to the `feature.Feature` interface. ([`internal/skilllint`](../internal/skilllint/README.md) backs `cmd/agent-skills-lint`; [`internal/refgraph`](../internal/refgraph/README.md) backs `cmd/gen-docs`.) |
| **4. Guardrails, Syntax Trees & Store** | [`internal/guard`](../internal/guard/README.md), [`internal/syntaxtree`](../internal/syntaxtree/README.md) ([`parsers`](../internal/syntaxtree/parsers/README.md), [`shsyntax`](../internal/syntaxtree/shsyntax/README.md), [`gosyntax`](../internal/syntaxtree/gosyntax/README.md), [`pysyntax`](../internal/syntaxtree/pysyntax/README.md)), [`internal/store`](../internal/store/README.md), [`internal/pathutil`](../internal/pathutil/README.md), [`internal/set`](../internal/set/README.md) | Blocks access to forbidden system paths, prevents credential leaks, decouples snippet analysis from concrete AST/CST parser libraries (`mvdan.cc/sh/v3`, stdlib `go/ast`, `gotreesitter`), sanitizes slugs, provides deterministic generic sets, manages atomic file swaps, cross-process and in-process file locks, and directory root containment (`os.OpenRoot`). |
| **5. Storage & Test Helpers** | Standard Library (`os`, `io`), [`internal/testutil`](../internal/testutil/README.md), [`e2e`](../e2e/README.md) | Local non-volatile state and caches adhering to XDG base directory specifications, shared in-memory transport and clock test doubles, and rootless distroless Docker container E2E tests. |

---

## 3. Tool Invocation & Safe Execution Lifecycle

Every MCP tool invocation traverses a protected execution pipeline that intercepts panics, enforces memory/output limits, and guards against unauthorized system access.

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
    end
    deactivate Feature

    Safe->>Safe: Truncate response if exceeding max_output_size (default: 32 KiB)
    Safe->>Stdio: Formatted MCP CallToolResult
    deactivate Safe

    Stdio-->>Agent: JSON-RPC response
```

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
