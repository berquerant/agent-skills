# Partitioning Heuristics & Domain Review Profiles

Use this reference during Step 1 (cluster design and shared pre-flight) and Step 2 (per-cluster review criteria).

---

## 1. Applicability Thresholds (When to Redirect)

`partitioned-review` pays a fixed planning, synthesis, and verification overhead. Use it when the target benefits from divide-and-conquer parallelism; redirect smaller targets to lighter skills:

| Target Shape | Recommended Skill | Rationale |
|---|---|---|
| Single file, small PR, or single-language module diff | `code-review` | Direct single-context review avoids fan-out overhead |
| Standalone docs, README, or specification set | `doc-review` | Focused doc-to-code alignment without cluster orchestration |
| One or a few agent skills (`SKILL.md`) | `skill-review` | Purpose-built automated lint and six-dimension skill rubric |
| Quick or bounded multi-axis checkup (`recent` / `scoped` / `surface`) | `doctor` | Fast single-pass diagnosis with `Target × Reach × Depth` axes |
| Public release readiness, hygiene, and debt baseline | `project-audit` | Focused release gate and commit-history exposure scan |
| Large multi-domain repository, large subtree, or cross-cutting branch diff spanning ≥ 3 distinct domains or dozens of files | `partitioned-review` | Prevents context dilution while preserving cross-cluster synthesis and independent fact-checking |

---

## 2. Tightly-Coupled Partitioning Heuristics

Split in-scope files into **3–8 clusters** so internal cohesion is high and inter-cluster coupling is relatively low.

### Cohesion Signals (Apply in Priority Order)
1. **Artifact Role & Consumer Boundary**: Separate user-facing docs, developer/agent guidelines, runtime source code, test suites/fixtures, CI/build/packaging, and prompts/skills/schemas.
2. **Module / Package Ownership**: Group files that share internal types, packages, or build targets (e.g. `cmd/<app>` + `internal/<pkg>`).
3. **Runtime / Toolchain Stack**: Keep distinct runtimes or deployment units separate (e.g. backend API, web frontend, CLI, infrastructure manifests).
4. **Co-Change Affinity**: When directory boundaries are unclear, keep files frequently modified together in the same cluster.

### Balance, Coverage & Ownership Rules
- **100% Coverage Invariant**:
  `All in-scope tracked files = (⋃ Cluster_i) ∪ Explicit Exclusions`.
  Never leave root files (e.g. `Makefile`, `Dockerfile`, `.mise.toml`, top-level configs) unowned—group stray root configs into a dedicated `Repo Config & Toolchain` cluster.
- **Single Primary Owner**: Assign each file to exactly one primary owner cluster to eliminate duplicate findings. Other clusters may read boundary files (like manifests or public interfaces) for context, but only the owner reports internal issues on that file.
- **Subdivide Oversized Clusters**: If a single cluster dominates the repository (for example, > 30–40 substantial files or clearly distinct subsystems/categories), split it into balanced sub-clusters (e.g. `Skills: Audit & Inquiry` vs. `Skills: Execution & Remediation`, or `Backend: Auth` vs. `Backend: Storage`).
- **Explicit Exclusions**: Declare skipped generated, vendored, or binary paths (`vendor/`, `node_modules/`, lockfiles, compiled assets, minified bundles) upfront so coverage limits remain transparent.

### Candidate Cross-Cluster Contracts
Before Step 2 begins, list the expected seams between clusters so Step 2 workers know which `Boundary Facts` to surface:
- **Code ↔ Docs**: CLI flags, config keys, API endpoints, environment variables, default behaviors.
- **Guidelines ↔ CI / Linters**: Documented quality gates, toolchain versions, naming/line-limit rules, prohibited patterns.
- **Schemas / Specs ↔ Consumers**: JSON/YAML/MCP schemas, protocol versions, error codes, exported types.
- **Packaging / Docker ↔ Runtime**: Entrypoints, embedded assets, required runtime files, non-root/permission constraints.

---

## 3. Shared Read-Only Pre-Flight Guardrails

Run available mechanical checks **once** in Step 1 before fanning out:
- **Safe read-only commands**: `git status --short`, `git rev-parse --short HEAD`, non-mutating linters, type-checkers, unit tests (when they do not write tracked files), `--check` / `--diff` verification commands.
- **Prohibited during pre-flight**: Auto-formatters (`fmt`, `--fix`, `--write`), doc/code generators that overwrite tracked files, dependency installers that mutate lockfiles, or destructive cleanups.
- **Distribution**: Pass only the compact failure/warning summary (command, exit status, and relevant file/line excerpts) to the cluster(s) owning those files. Record unavailable or skipped checks in `Limits`.

---

## 4. Self-Contained Domain Review Profiles

Assign one primary profile (and optional secondary profile) to each cluster in Step 1. Each profile defines concrete inspection foci without requiring nested invocation of sibling skills.

### Profile A: `code-runtime` (Application, Library & CLI Code)
- **Correctness & Edge Cases**: Error handling, nil/null safety, boundary conditions, concurrency/race hazards, resource cleanup, timeout and cancellation paths.
- **Security & Public Exposure**: Injection (command, SQL, path traversal), unsafe deserialization, auth/authz flaws, hardcoded secrets, private IPs/internal hostnames, SSRF, unsafe file/symlink traversal.
- **Maintainability & Contracts**: Overly complex/long functions, duplicated core logic, leaky abstractions, breaking changes on public interfaces, missing tests on critical paths.

### Profile B: `user-docs` (READMEs, Guides & API References)
- **Code-Truth Alignment**: Commands, flags, paths, config keys, code snippets, and version numbers match current implementation reality.
- **Clarity & Completeness**: Prerequisites, rationale ("Why"), failure modes, and quick-start examples are accurate and unambiguous.
- **Hygiene & Safety**: Relative links and anchors resolve, diagram syntax is valid, and zero internal endpoints, real user paths, or credentials appear even in examples.

### Profile C: `guidelines-specs` (Developer Guides, Policies & Architecture Specs)
- **Enforceability & Drift**: Stated invariants, toolchain versions, and review gates align with actual scripts, linters, and workflows.
- **Internal Consistency**: No contradictory rules across specs, contributing docs, and agent/team instructions.
- **Scope & Token Hygiene**: Concise, actionable rules without stale references to deleted files or deprecated workflows.

### Profile D: `ci-build-packaging` (Workflows, Dockerfiles, Build Scripts & Task Runners)
- **Supply-Chain & Execution Safety**: Pinned third-party actions/base images, least-privilege workflow permissions, safe script quoting (`set -euo pipefail` where applicable), no secret leakage in logs or build args.
- **Reproducibility & Parity**: Local task runner commands match CI checks; non-mutating check tasks do not silently edit tracked files; toolchain versions stay consistent across manifests.
- **Build & Runtime Hygiene**: Multi-stage/minimal images, non-root execution where feasible, accurate `.dockerignore`/`.gitignore`, clean exit-code propagation.

### Profile E: `config-security-exposure` (Configs, Policies, Secrets Hygiene & Sandbox Rules)
- **Least Privilege**: Default-deny posture for network, filesystem, and secret access; no overly broad wildcards or implicit host mounts.
- **Public Release Safety**: Zero committed `.env` files, API keys, private keys, internal domains (`*.internal`, `*.corp`), RFC 1918 infrastructure addresses, or proprietary identifiers.
- **Schema & Default Safety**: Config defaults fail closed rather than open; validation rejects malformed or untrusted inputs.

### Profile F: `prompts-skills-schemas` (Agent Skills, Prompt Templates & Machine Schemas)
- **Trigger & Scope Clarity**: Unambiguous activation criteria, single responsibility, clear read-only vs. mutation boundaries, and proportional guardrails.
- **Self-Containment & Hygiene**: Valid local links, zero orphan files, sanitized placeholders (`/path/to/...`, `example.com`), and explicit untrusted-data boundaries when ingesting external text.
- **Contract Parity**: Declared tool names, schema fields, required flags, and output formats match actual runtime handlers and sibling consumers.

### Profile G: `tests-verification` (Unit, Integration & E2E Suites)
- **Assertion Quality**: Tests assert real behavior and error paths rather than tautologies or implementation trivia.
- **Coverage Gaps & Flakiness**: Critical branches and failure modes are covered; tests avoid timing races, shared mutable global state, or accidental network/host dependencies.
- **Fixture Safety**: Test fixtures use synthetic dummy data with zero real credentials, PII, or internal endpoints.
