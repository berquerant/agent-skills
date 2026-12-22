---
name: command-cache
description: >-
  Use this skill when running high-cost, rate-limited, or remote read-only fetches
  (platform APIs, gh/glab queries, registry metadata, or completed CI logs) to cache
  idempotent outputs with explicit TTLs via agent-skills-mcp. Do not use for polling,
  transient errors, or state-mutating commands.
license: MIT
---

# Command Cache

Use this skill to eliminate redundant high-cost or remote read-only fetches by caching verified, idempotent outputs with explicit Time-To-Live (TTL) windows through `agent-skills-mcp`.
Detailed cacheability rules, TTL tiers, and lifecycle invariants are maintained in [command-cache-protocol.md](references/command-cache-protocol.md).

---

## Prerequisites

- An intended high-cost, rate-limited, or remote read-only fetch (e.g. platform API calls, `gh`/`glab` queries, release/advisory lookups, or completed CI log inspection).
- **Required**: Access to the companion MCP server (`agent-skills-mcp`) providing the `cache` tools (`cache_get`, `cache_set`, `cache_exist`, `cache_delete`, `cache_purge`, `cache_version`). If `agent-skills-mcp` is unavailable when caching is required, halt and prompt the user to install or connect it rather than creating ad-hoc local cache files.

---

## Step 1: Evaluate Idempotency & Cacheability

Before issuing a high-cost or remote command, evaluate whether the operation is safe to cache per [command-cache-protocol.md](references/command-cache-protocol.md):

1. **Confirm Cacheable Conditions**:
   - **Parameter Completeness**: Output depends solely on explicit arguments and flags, not ambient mutable state.
   - **Finished / Stable State**: Target resource is stable (e.g. completed CI run logs, tagged releases, repository metadata at a fixed ref).
2. **Reject Uncacheable Operations (Do Not Cache)**:
   - **Time-Varying / Polling**: In-progress CI status checks, live job monitoring, or state-transition waits.
   - **Transient Failures**: Rate limits, connection drops, or 5xx responses awaiting retry.
   - **State-Mutating Commands**: Any command that creates, modifies, or deletes resources (e.g. `POST`/`PUT`/`DELETE`, `gh pr merge`, `git push`).

If the operation is uncacheable, skip caching and execute directly with freshness awareness.

Verify: The intended fetch is confirmed idempotent and read-only, or explicitly bypassed as uncacheable.

---

## Step 2: Construct Scoped Cache Key & Select TTL

Determine a deterministic cache key and an explicit expiration window:

1. **Key Scoping**: Scope the key by repository (or target host/package), branch or ref, and normalized command/query parameters so unrelated contexts never collide.
2. **TTL Selection** (per [command-cache-protocol.md](references/command-cache-protocol.md)):
   - **Default**: **5 minutes (`300` seconds)** for standard repository or metadata queries.
   - **Immutable Targets**: Up to **60 minutes (`3600` seconds)** for completed CI jobs, tagged releases, or archived artifacts (default `--cache-max-ttl` ceiling in `agent-skills-mcp`).
   - **Active / Mutable Contexts**: **1–2 minutes (`60–120` seconds)** for active PR comments, open review threads, or mutable branch state (or bypass when immediate freshness is required).

Verify: A collision-free scoped key and explicit TTL tier are selected.

---

## Step 3: Check Cache Before Fetching

Query `agent-skills-mcp` before running the external or high-cost command:

1. Call `cache_get` (or `cache_exist` for presence checks) with the scoped key.
2. If a non-expired entry is returned, reuse the cached payload directly and skip the external command.
3. On a cache miss, proceed to Step 4.

Verify: `cache_get` was checked prior to issuing any remote or high-cost command.

---

## Step 4: Execute on Miss & Store Verified Output

On a cache miss, execute the fetch once and persist only clean, successful output:

1. Run the read-only fetch command (combining with `command-snippet` when shell extraction applies).
2. **Store Only on Exit `0`**: If the command exits with status `0` and contains no secrets or credentials, call `cache_set` with the scoped key, payload, and explicit TTL from Step 2.
3. **Never Cache Errors**: If the command fails or returns partial/rate-limited output, do not call `cache_set`.

Verify: Successful exit-`0` output is stored via `cache_set` with an explicit TTL, and failed fetches remain uncached.

---

## Step 5: Invalidate & Maintain Cache Hygiene

Keep cached state accurate across lifecycle transitions:

1. **Remote State Changes**: After pushing commits, merging PRs, or updating remote resources, invalidate affected keys via `cache_delete` before re-fetching.
2. **Branch / Worktree Teardown**: Delete or purge associated entries when removing a branch or worktree.
3. **Maintenance**: Run `cache_purge` to evict expired entries and `cache_version` to check cache schema compatibility when troubleshooting.

Verify: Stale keys are invalidated after state transitions and expired entries are purged cleanly.

---

## Guidelines

- **Use `agent-skills-mcp` exclusively (fail-fast)**: Manage all command caches through `cache_*` MCP tools; never create ad-hoc local cache files or inspect `$XDG_CACHE_HOME/agent-skills-mcp` directly.
- **Check before fetching**: Call `cache_get` before every cacheable high-cost or remote read-only query to avoid redundant API calls and rate-limit pressure.
- **Never cache polling, errors, or mutations**: Restrict `cache_set` strictly to idempotent, exit-`0` read-only outputs so stale assumptions never loop or mask failures.
- **Match TTL to volatility**: Default to 300 seconds, extend up to 3600 seconds only for immutable targets, and shorten to 60–120 seconds for active PRs or mutable branches.
- **Invalidate on mutation**: Call `cache_delete` immediately when local or remote mutations invalidate previously cached state.
- **Read-only audit compatibility**: Writing to opaque `agent-skills-mcp` cache storage does not mutate the workspace repository and is permitted during read-only audit and investigation skills.
