# MCP Server Guidelines (`docs/mcp-guidelines.md`)

Operational guidelines and architectural conventions for AI agents developing and maintaining the `agent-skills-mcp` Go module (`github.com/berquerant/agent-skills`).

---

## 1. Module Scope & Architecture

- **Standalone Go Module (`agent-skills`, `agent-skills-mcp` & `agent-skills-lint`)**:
  The unified host CLI, MCP server, and standalone skill linter live in the root Go module (`go 1.27.5`). `cmd/agent-skills` bundles `mcp` (via `internal/mcpcli`), `lint` (via `internal/lintcli`), and offline embedded skill installation (`install` via `internal/skillinstall` + root `skills_embed.go`) with no container image. `cmd/agent-skills-mcp` exposes a distroless-compatible, zero-`os/exec` MCP server (`serve` default, `version`, `help`) supporting both stdio (default) and stateless Streamable HTTP (`--transport=http`, default `127.0.0.1:7999/mcp` with `GET /healthz`; `GET`/`DELETE` on the MCP endpoint return `405`), while `cmd/agent-skills-lint` provides the standalone CLI for workspace skill conformance checks.
- **External-Skill Portability for `agent-skills-lint`**:
  `agent-skills-lint` is designed to lint skills in external repositories that are not coupled to `agent-skills-mcp`. Default checks (A through K) must remain strictly specification-generic without hardcoding `agent-skills-mcp` tools, skill names, or repository-specific conventions; expose repository-specific rules strictly as opt-in flags backed by external declarative files (e.g., `--registration-doc`, `--protocol-rules=<path>`).
- **Architecture Reference**:
  For detailed multi-tier diagrams, component interactions, and lifecycle flows, see [architecture.md](architecture.md). For diagram size budgets, JSON sources, and collapsible legend rules, see [diagram-guidelines.md](diagram-guidelines.md).
- **Stdio Transport Integrity**:
  `stdout` is strictly reserved for JSON-RPC MCP messages. All server logging, operational traces, and diagnostic messages must go to `stderr` (e.g. via `env.Logger` in `internal/feature`). Never write arbitrary text to `stdout`.
- **Offline-Only Operation (Zero Network Dependencies)**:
  The MCP server is purely local and offline. It must never make autonomous HTTP/HTTPS or network calls. Remote fetching, repository querying, and platform mutations are delegated to host CLI tools (`gh`, `glab`) and cached via `cache_*` tools.
- **Panic Recovery & Safe Tool Dispatch**:
  All MCP tool handlers must be registered using `feature.AddSafeTool` or `feature.AddSafeToolWithMax` (`internal/feature/safetool.go`), which automatically catches panics, enforces output size limits, and logs tool invocations.
- **Strictly Typed Input Schemas & Compact Wire Payload (Invariant I10)**:
  Tool input (`In`) structs must define concrete, explicit Go types (never `any`, which breaks strict MCP clients such as Cursor). `feature.AddSafeToolWithMax` keeps concrete Go `Out` types for compile-time safety while registering `Out` as `any` with `mcp.AddTool` to omit bloated wire `outputSchema` (~50% `tools/list` savings) and emit JSON once via `TextContent`. List/get/resume tools default to compact payloads with opt-in flags for full history or verbose metadata.

<!-- BEGIN GENERATED: diagram:mcp-module-scope -->
```mermaid
flowchart TD
    subgraph Host ["Host AI Agent"]
        Agent["AI Agent / LLM Client"]
    end
    subgraph Server ["agent-skills-mcp (cmd/agent-skills-mcp)"]
        direction TB
        Stdio["Stdio Transport"]
        Core["Server Core & Registry"]
        Safe["SafeTool Wrapper"]
        Modules["Feature Modules"]
        Guard["Guardrails & Store"]
    end
    subgraph Storage ["Local Storage (XDG / Container /data)"]
        FS["Local Storage"]
    end
    Agent -->|"JSON-RPC Request"| Stdio
    Stdio --> Core
    Core --> Safe
    Safe --> Modules
    Modules --> Guard
    Guard --> FS
    Stdio -->|"JSON-RPC Response"| Agent
```

<details>
<summary>Diagram Legend (Nodes & Edges)</summary>

#### Nodes

| Node | Description |
| --- | --- |
| `AI Agent / LLM Client` | Host client sending JSON-RPC requests over stdio or Streamable HTTP. |
| `Stdio Transport` | Reserves stdout for JSON-RPC frames and writes diagnostics to stderr. |
| `Server Core & Registry` | internal/server and internal/feature managing server setup and tool registration. |
| `SafeTool Wrapper` | Panic recovery, logging, and max output size enforcement. |
| `Feature Modules` | cache, task-dag, snippet-analyzer, snippet-manager, checkpoint, pace-guard, and worktree. |
| `Guardrails & Store` | internal/guard, internal/store, internal/pathutil, internal/set, and os.OpenRoot. |
| `Local Storage` | Caches, checkpoints, and state under XDG directories or container /data. |

#### Edges

| Source | Destination | Description |
| --- | --- | --- |
| `AI Agent / LLM Client` | `Stdio Transport` | Host agent sends MCP tool call request over stdio. |
| `Stdio Transport` | `Server Core & Registry` | Forwards decoded request to the server core and registry. |
| `Server Core & Registry` | `SafeTool Wrapper` | Invokes the registered handler via SafeTool. |
| `SafeTool Wrapper` | `Feature Modules` | Executes the target feature module logic. |
| `Feature Modules` | `Guardrails & Store` | Validates boundaries and invokes atomic storage helpers. |
| `Guardrails & Store` | `Local Storage` | Reads and writes state strictly inside os.OpenRoot. |
| `Stdio Transport` | `AI Agent / LLM Client` | Returns the formatted MCP JSON-RPC response. |

</details>
<!-- END GENERATED: diagram:mcp-module-scope -->

---

## 2. Table-Driven Design & Catalog Separation

- **Table-Driven Everything (Default Principle)**:
  Unit tests, integration tests, and classification rules must follow declarative, table-driven patterns (`tests := []struct{ ... }`) by default, systematically covering boundary conditions, edge cases, error cases, and happy paths. Use a non-table test only when a table would obscure a single-scenario stateful lifecycle or concurrency invariant.
- **Catalog & Rule Decoupling (JSON Externalization Criteria)**:
  Never embed ad-hoc procedural `if-else` chains, hardcoded string lists, or inline regexes for security boundaries, hazard dictionaries, or evolving policy rules into execution logic. Apply this classification consistently:
  - **Must externalize to embedded JSON (`//go:embed`)**:
    - Security guardrails: sensitive paths/filenames/extensions, secret value regexes, sensitive key substrings, and dynamic-command CLI catalogs (`internal/guard/rules.json`).
    - Static-analysis hazard catalogs: dangerous imports/APIs, shell targets, dense text engines, and inline script heuristics (`internal/snippet/hazard_rules.json`).
    - Embedded loaders must validate non-emptiness and compile regexes fail-fast in `init()`, backed by unit tests.
  - **Must externalize to opt-in external JSON (CLI flag)**:
    - Repository-specific or MCP-coupled policy/lint rules (e.g., `.agent/protocol-rules.json` via `agent-skills-lint --protocol-rules=<path>`) so standalone binaries remain portable across external repositories.
    - External loaders must validate paths via `guard.CheckPathAllowed`, read via `os.OpenRoot`, enforce size caps, and return structured errors on malformed JSON or invalid regexes.
  - **May remain in Go as declarative tables or constants**:
    - Invariant format/schema validators (e.g., UUIDv7, cache key syntax, slug/identifier format, Git remote URL parsing).
    - Specification-fixed generic lint rules (Agent Skills Specification Checks A–K) and rubric scoring tables (`internal/snippet/scorer.go`).
- **Deterministic Evaluation**:
  All directory inspections, script extractions, and rule matching must produce deterministic, sorted outputs (e.g. using `slices.Sort`) to prevent non-deterministic diffs or tool responses.

---

## 3. Robust Security Boundaries over Half-Baked Measures

- **No Superficial or Illusionary Defenses**:
  Do not introduce half-baked, superficial security measures—such as naive string replacements, brittle ad-hoc substring blacklists, or simulated sandbox checks that create a false sense of security while breaking legitimate user inputs. Either enforce a strict, verifiable boundary or leave execution to explicit user confirmation.
- **OS-Enforced Containment (`os.OpenRoot`)**:
  When reading, writing, or inspecting files within a target directory (e.g. `CacheDir`, `StateDir`, or target workspaces), always use Go's `os.OpenRoot` (`*os.Root`) to guarantee directory containment and prevent directory traversal or symlink escapes.
- **Shared Strict Guarding (`internal/guard`)**:
  All MCP tools must consistently validate file paths and text inputs using the shared guard package:
  - `guard.CheckPathAllowed`: Rejects access to sensitive system and user directories (e.g. SSH keys, cloud credentials, shell startup configs, git configs/hooks, system roots, certificates). Normalize slashes (`\` → `/`) before `path.Clean`, and fail closed on symlink loops or depth-limit exhaustion.
  - `guard.CheckNoSecrets`: Rejects tokens, private keys, credential URIs, and bearer headers matching declarative RE2 `secret_value_patterns` before writing state or logs.
- **Transport & Resource-Bound Invariants**:
  - HTTP transport endpoints must cap request body sizes (`http.MaxBytesReader`), set header/body read timeouts without breaking SSE responses, and emit a warning when binding to a non-loopback address without authentication.
  - Parsers, expression evaluators, and append-only journals must enforce explicit bounds (nesting depth, frontmatter/task/title/journal size limits, and rejection of YAML anchors/aliases on untrusted inputs).
  - External reusable workflows called via `jobs.<id>.uses` in `.github/workflows/*.yml` must be pinned to a full 40-character commit SHA (with a version comment), and multi-arch manifest merges must verify per-arch Cosign-signed digests before signing the merged manifest.
- **Safe Persistence & Memory Caps**:
  All file persistence operations must use atomic file writes (`store.WriteAtomicRoot` / `store.WriteJSONAtomicRoot`, and `store.WriteAtomic`), temporary file cleanups, and cross-process file locks (`store.FileLock` / `store.LockPool`). Decompression streams (such as zstd) must enforce maximum decoder memory limits to prevent compression bomb exploits.
- **No Real Names, Paths, or Configurations in Commits**:
  Never commit real personal or user names, host-specific absolute paths (e.g. user home directories), internal network hostnames/IPs, or actual environment configurations/credentials—even within test fixtures, code comments, usage examples, documentation, or mock data. Always use sanitized placeholders (`/path/to/...`, `<placeholder>`, `example.com`, `user`) and synthetic test fixtures.

---

## 4. Tool-Skill Consistency (MCP Tools, Skills, & References)

- **Strict Alignment Across Tools, Skills, and Domain References**:
  Every MCP tool, its corresponding agent skill under `skills/`, and any domain rubric/policy reference under `skills/*/references/` must remain 100% consistent in behavior, naming, parameters, and terminology:
  | Feature | MCP Tools | Primary Skill | MCP Requirement | Domain Reference(s) |
  |---|---|---|---|---|
  | `cache` | `cache_get`, `cache_search`, `cache_set`, `cache_exist`, `cache_delete`, `cache_purge`, `cache_version` | [`command-cache`](../skills/command-cache/SKILL.md) | Required (fail-fast) | [`command-cache-protocol.md`](../skills/command-cache/references/command-cache-protocol.md) |
  | `snippet-analyzer` | `snippet_audit` | [`snippet-review`](../skills/snippet-review/SKILL.md) | Required (fail-fast) | [`intelligibility-rubric.md`](../skills/snippet-review/references/intelligibility-rubric.md) |
  | `snippet-manager` | `snippet_check_inline`, `snippet_create`, `snippet_get`, `snippet_list`, `snippet_record_invocation`, `snippet_deprecate`, `snippet_cleanup` | [`command-snippet`](../skills/command-snippet/SKILL.md), [`cli-command-splitter`](../skills/cli-command-splitter/SKILL.md) | Required (fail-fast) | [`approvable-patterns.md`](../skills/command-snippet/references/approvable-patterns.md) |
  | `task-dag` | `dag_create`, `dag_next`, `dag_transition`, `dag_status`, `dag_render`, `dag_list`, `dag_delete` | [`task-dependency-pipeline`](../skills/task-dependency-pipeline/SKILL.md) | Required (fail-fast) | [`dag-scheduling-guide.md`](../skills/task-dependency-pipeline/references/dag-scheduling-guide.md) |
  | `checkpoint` | `checkpoint_init`, `checkpoint_append`, `checkpoint_read`, `checkpoint_resume`, `checkpoint_set_status`, `checkpoint_list` | [`checkpoint-log`](../skills/checkpoint-log/SKILL.md) | Required (fail-fast) | [`path-conventions.md`](../skills/checkpoint-log/references/path-conventions.md), [`log-format.md`](../skills/checkpoint-log/references/log-format.md) |
  | `pace-guard` | `pace_start`, `pace_tick`, `pace_status`, `pace_reset`, `pace_watch`, `pace_liveness` | [`edit-paced-execution`](../skills/edit-paced-execution/SKILL.md) | Required (fail-fast) | [`pace-monitoring-guide.md`](../skills/edit-paced-execution/references/pace-monitoring-guide.md) |
  | `worktree` | `worktree_resolve_path`, `worktree_plan_commands`, `worktree_parse_list` | [`git-worktree`](../skills/git-worktree/SKILL.md), [`cross-repo-worktree`](../skills/cross-repo-worktree/SKILL.md) | Optional (`git` CLI fallback) | [`git-worktree-commands.md`](../skills/git-worktree/references/git-worktree-commands.md), [`staging-modes.md`](../skills/cross-repo-worktree/references/staging-modes.md) |
  *(Repo-local skills `.agent/skills/repo-health-audit` and `.agent/skills/skill-modernize` also require `agent-skills-mcp` `checkpoint_*` fail-fast; `skills/skill-review` requires standalone `agent-skills-lint`.)*
- **Fail-Fast vs. Standard-CLI Contract**:
  Required MCP skills do not maintain parallel manual fallback procedures; if `agent-skills-mcp` is unavailable, they halt and guide the user to install or connect the server. Only thin standard-CLI wrappers (`worktree`) retain concise inline `git` CLI fallbacks.
- **Synchronized Evolutions**:
  Whenever a tool's API or behavior changes (e.g. adding parameters, modifying outputs, or expanding rules), update the corresponding `SKILL.md` and reference documents in the same change set. Never allow documentation and tool implementations to drift.
- **Naming Conventions & Documented Legacy Exceptions** (enforced by `internal/server/naming_test.go`):
  - **Feature names**: lowercase `kebab-case` (`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`), mapped to `--<name>` CLI flags and `AGENT_SKILLS_MCP_<NAME>` env vars.
  - **Tool names**: lowercase `snake_case` `<prefix>_<action>` (`^[a-z][a-z0-9]*(_[a-z0-9]+)+$`), prefixed per feature.
  - **Storage directory flags**: Prefer `-dir` suffix for new storage directory flags.
  - **Legacy exceptions (preserved for compatibility and conciseness)**: `task-dag` → `dag_*`; `snippet-analyzer` (`snippet_audit`) and `snippet-manager` share `snippet_*`; `cache_exist` (singular); `--checkpoint-root` and `--snippet-root` (`-root` suffix).

---

## 5. Code Quality & Complexity Constraints

- **File Length Limit**: Every `.go` file MUST NOT exceed **400 lines**. When a file grows near this limit, split it into cohesive, single-responsibility files (e.g. `models.go`, `catalog.go`, `classifier.go`).
- **Function Complexity Limits**:
  - Cyclomatic Complexity (CCN) must be **<= 15** per function.
  - Function length must be **<= 100 lines** (including test functions).
- **Function & Method Signature Clarity**:
  - **Refactor High-Arity Signatures with Structs**: Functions or methods with many parameters (as a guideline, **>= 5 parameters**) or many return values (as a guideline, **>= 4 return values**) must be refactored using dedicated parameter/options `struct` or result `struct` types.
  - **Clarify Ambiguous Signatures with Structs or Comments**: Regardless of parameter or return count, when arguments or return values are hard to understand at call sites (e.g., consecutive same-typed primitives such as `(string, string)` or `(int, int64, int64)`), refactor them using descriptive `struct` types or document their semantics explicitly with Go doc comments.
- **Unit-Explicit & Documented Constants**:
  - Any constant representing a physical or logical quantity (e.g., byte sizes, character/line limits, counts, or numeric durations) MUST encode its unit in the identifier name (e.g., `...Bytes`, `...Chars`, `...Lines`, `...Entries`, `...Sec`) or use `time.Duration`; if an exported name cannot include the unit, document the unit explicitly in its doc comment.
  - Every constant MUST carry a concise comment explaining both **what the value represents (meaning)** and **why that specific value was chosen (rationale)**—e.g., protocol limits, safety margins, or performance trade-offs—either on the constant itself or on a cohesive `const (...)` group when entries share a single rationale.
- **Avoid Arbitrary Hardcoding**:
  - Avoid hardcoding magic numbers, literal limits, paths, strings, or policy lists directly in logic unless there is a concrete reason (e.g., externalize catalogs/rules per Section 2, extract named constants, or derive from configuration/schema).
  - When a literal value MUST remain hardcoded for a specific reason (such as a protocol invariant, fixed wire format, or OS constraint), attach an inline comment explaining **why** it is intentionally hardcoded.
- **Comments for Non-Obvious Identifiers & Logic**:
  - **Non-Small-Scope Identifiers**: Whenever the role or meaning of an identifier is not self-evident from its name and local context—and its scope is not tiny (e.g., `struct` fields, `interface` definitions, methods, functions, package-level variables, or broader-scope local variables)—add a comment explaining its role, invariants, or contract. Skip trivial comments that merely restate obvious names.
  - **Non-Obvious Logic**: Whenever the reason or semantics of a code block, branch, ordering constraint, workaround, or guard condition is not obvious from reading the code alone, add a concise **Why-first** comment explaining the intent and invariant.
- **Prohibited Tool Mentions**:
  Never mention the names of external complexity or line-counting analysis commands (or their flags) in commit messages or code comments.
- **Verification Gate**:
  All changes must pass `mise run check` cleanly (or `mise run check:offline` when offline, skipping network-dependent publish/license report checks; `mise run go:lint` aggregates Go lint/doc/license and MCP schema checks):
  - `mise run lint` (`shellcheck` and `shfmt`)
  - `mise run check-skills` (`bin/check-skills.sh`)
  - `mise run check-skill-publish` (`gh skill publish --dry-run`; requires network & GitHub auth)
  - `mise run check-guidelines` (`bin/check-guidelines.sh`, enforcing `.mise.toml` ↔ `docs/mcp-guidelines.md` I4 parity, I5/I11 invariants, `AGENTS.md` ≤ 120 lines & ≤ 8 KiB, and SHA-pinned reusable workflows)
  - `mise run diagrams:gen` / `mise run diagrams:diff` (generates Mermaid diagrams and collapsible legends from `docs/diagrams/*.json` via `go run ./cmd/gen-diagrams` and verifies zero drift and zero raw Mermaid blocks)
  - `mise run docs:gen` / `mise run docs:diff` (regenerates `docs/reference-graph/` and synced Mermaid blocks in `docs/architecture.md` and `docs/skill-interoperability.md` via `go run ./cmd/gen-docs` and verifies zero drift)
  - `mise run go:build` (`go build` for `bin/agent-skills`, `bin/agent-skills-mcp`, and `bin/agent-skills-lint`)
  - `mise run go:test` (`go test -cover -race ./...`)
  - `mise run go:fmt-check` (`./bin/check-gofmt.sh doc.go skills_embed.go skills_embed_test.go cmd internal e2e`)
  - `mise run go:vet` (`go vet ./...` and `go vet -tags=e2e ./e2e/...`)
  - `mise run go:fix` (`go fix -diff ./...`)
  - `mise run go:golangci-lint` (`golangci-lint run --no-config --build-tags=e2e`)
  - `mise run go:file-lines` (`./bin/check-file-lines.sh 400 doc.go skills_embed.go skills_embed_test.go cmd internal e2e`)
  - `mise run go:package-docs` (`./bin/check-mcp-package-docs.sh cmd internal e2e`)
  - `mise run mcp:inspector-lint` (`./bin/check-mcp-inspector.sh` on both `bin/agent-skills-mcp serve` and `bin/agent-skills mcp serve`, via `@modelcontextprotocol/inspector`)
  - `mise run go:check-licenses` (`./bin/license.sh check` and `NOTICE` diff verification; `report` requires network for HTTP license URL discovery)
  - `mise run mcp:readme-gen` / `mise run mcp:readme-diff` (regenerates and checks `docs/mcp.md`)
  - `mise run lizard` (complexity check)

---

## 6. Package Documentation Convention

Every Go package (`cmd/*`, `internal/*`, and `e2e`) must maintain paired package-level documentation:

- **`doc.go` (Package Doc Comment Only)**:
  - Each package directory must contain a `doc.go` file holding **only** the Go package doc comment (`// Package <name> ...`) and the `package <name>` declaration—no `import` statements, types, constants, variables, or functions.
  - Other production `.go` files in the same package must **not** declare a duplicate `// Package <name>` comment (external test packages such as `package <name>_test` are exempt).
  - Keep `doc.go` concise and focused on the package's purpose, key invariants, and high-level role for `go doc` consumers. Use standard Go doc comment syntax (plain text or `[Symbol]` doc links; avoid raw Markdown backticks that `go doc` renders literally).
- **`README.md` (Detailed Package Guide)**:
  - Each package directory must contain an English `README.md` that expands on `doc.go` with deeper technical detail. Follow this canonical section order so readers see the external contract before internal file layout:
    1. `# <package>` + 1–2 sentence summary
    2. `## Responsibilities`
    3. `## Registered MCP Tools` / `## Subcommands` / `## Key Exported API`
    4. `## Architecture & Storage` *(optional; recommended with a generated Mermaid `stateDiagram-v2` per [diagram-guidelines.md](diagram-guidelines.md) or directory tree for stateful packages)*
    5. `## Invariants & Security Boundaries`
    6. `## File Layout` *(table with relative Markdown links to files in the package)*
    7. `## Testing`
  - Link local source files (``[`feature.go`](feature.go)``), dependent packages (``[`internal/guard`](../guard/README.md)``), and referenced documents (``[`security-rules.md`](../../docs/security-rules.md)``) using relative Markdown links.
  - Follow the sanitization invariant in Section 3 (no real user names, host-specific paths, or credentials).
- **Synchronized Maintenance & Enforcement**:
  - Update both `doc.go` and `README.md` whenever a package's responsibilities, exported APIs, tools, or invariants change.
  - Keep the package table in [`architecture.md`](architecture.md) linked to each package's `README.md`.
  - Compliance is enforced automatically by `mise run go:package-docs` (`./bin/check-mcp-package-docs.sh cmd internal e2e`) as part of `mise run check`.
