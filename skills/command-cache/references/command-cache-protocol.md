# Command Caching Protocol

Operational protocol for caching high-cost or external communication commands to minimize latency, API limits, and resource consumption across repetitive agent executions.

> [!IMPORTANT] Required MCP Caching (`agent-skills-mcp`)
> Command and tool result caching is managed exclusively through `agent-skills-mcp` (`cache_get`, `cache_search`, `cache_set`, `cache_exist`, `cache_delete`, `cache_purge`, and `cache_version`). Treat the MCP cache directory as opaque—never inspect, list, or read files inside it directly via file-read tools or shell commands. If `agent-skills-mcp` is unavailable when caching is needed, halt and prompt the user to install or connect it rather than creating manual cache files.

---

## 1. Idempotence & Cacheability Evaluation

Before executing a high-cost or network-facing command, evaluate its properties to determine whether caching is permissible.

### 1.1 Cacheable Conditions
A command is **cacheable** if and only if it is idempotent, deterministic, and safe under the current execution context:
- **Parameter Completeness**: The result depends solely on the command arguments and flags, without relying on uncaptured runtime or environmental parameters.
- **Finished / Stable State**: The target resource has finished changing (e.g. inspecting completed CI logs via `gh run view <RUN_ID> --log`, inspecting fixed releases/tags, fetching repository metadata at a specific ref).
- **Successful Exit**: Only commands that exit successfully (exit code 0) are saved as cache.

### 1.2 Uncacheable Conditions (Do Not Cache)
A command **must not be cached** if any of the following apply:
- **Time-Varying / Polling Operations**: The agent is monitoring progress, awaiting state transitions, or actively polling (e.g. checking whether an in-progress CI run completed). Caching would cause stale evaluations or infinite loops.
- **Transient / Unintended Failures**: If an execution fails unexpectedly (e.g. rate limit, connection drop, 5xx server error), the result must not be cached because a subsequent retry may produce a different, successful result.
- **State-Mutating Operations**: Commands that create, modify, or delete resources (e.g. `POST`, `PUT`, `DELETE` via `curl`, `gh pr merge`, `gh pr create`, `git push`).

### 1.3 Cache Boundary: Raw Upstream Source vs. Local Post-Processing
Cache the **upstream information source**, never a lossy downstream projection. Investigation rarely ends with a single filter—subsequent steps frequently query the same upstream payload with different patterns, fields, or line ranges.

| Pattern | Classification | Rationale |
|---|---|---|
| `curl -s https://example.com/spec.json` | **Cache (Good)** | Preserves the full upstream source for multiple follow-up queries. |
| `curl -s https://example.com/spec.json \| grep timeout` | **Do Not Cache Pipeline (Anti-pattern)** | Discards non-matching lines; a second query for `retry` forces a redundant remote fetch. |
| `gh api repos/org/repo/releases \| jq '.[0].tag_name'` | **Do Not Cache Pipeline (Anti-pattern)** | Discards release body/assets needed by later steps; cache `gh api repos/org/repo/releases` instead. |
| `gh run view <RUN_ID> --log \| tail -n 50` | **Do Not Cache Pipeline (Anti-pattern)** | Truncates earlier root-cause lines; cache the full completed log instead. |
| `gh pr list --state open --json number,title` | **Cache (Good)** | Server-side/CLI scope flags define the upstream resource itself and belong in the cache key. |

**Rule of thumb**: Arguments that select *what the remote server returns* (URLs, query parameters, refs, `--state`, `--json`) belong inside the cache key; local post-processing pipes (`grep`, `rg`, `jq`, `awk`, `sed`, `head`, `tail`, `cut`, `wc`, `sort`, `uniq`) belong *after* caching.

---

## 2. Cache Time-To-Live (TTL)

Cache entries must have an explicit expiration timestamp to prevent stale assumptions:

- **Default TTL**: **5 minutes (300 seconds)** from execution.
- **Dynamic TTL Adjustment**:
  - **Immutable Targets**: Completed CI jobs, tagged releases, or archived run artifacts may extend TTL up to **60 minutes (3600 seconds)** (the default `--cache-max-ttl` ceiling in `agent-skills-mcp`, which reports `effective_ttl` and `ttl_clamped` if a higher value is requested; adjust `--cache-max-ttl` when longer retention is needed).
  - **Active Contexts**: In-progress pull request comments, active discussion threads, or mutable repository branches should reduce TTL to **1–2 minutes**, or be bypassed when freshness is critical.

---

## 3. MCP Caching Workflow & Lifecycle

1. **Check & Retrieve (`cache_get` / `cache_search` / `cache_exist`)**:
   - Before running a cacheable command, check for a valid entry with `cache_get` (or `cache_search` for targeted RE2 regex / line-slice inspection over large cached outputs, or `cache_exist` for presence checks) scoped by repository, branch, and command parameters.
   - If a non-expired entry exists, reuse the returned payload (or issue additional `cache_search` queries with different patterns) without re-running the external command.
2. **Execute & Store (`cache_set`)**:
   - On a cache miss, run the command. If it exits with status `0`, persist stdout with `cache_set` using an explicit TTL matching Section 2.
3. **Invalidate & Clean Up (`cache_delete` / `cache_purge`)**:
   - **Branch / Worktree Teardown**: Delete or purge associated entries when a branch or worktree is removed.
   - **Remote State Changes**: If remote conditions change (e.g., new commits pushed or PR updated), invalidate the matching key via `cache_delete` before re-fetching.
   - **Stale Eviction**: Use `cache_purge` to clear expired entries and `cache_version` to verify cache schema compatibility.
