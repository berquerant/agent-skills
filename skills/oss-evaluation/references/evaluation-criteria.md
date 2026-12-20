# OSS & External Tool Evaluation Criteria

Detailed rubrics, version-axis resolution rules, environment filtering guidelines, and verdict definitions for `oss-evaluation`.

---

## 1. Version-Axis Resolution Rules

### Mode A: Two Versions Specified (`vA` -> `vB`)
- **Primary focus**: Delta between baseline `vA` and target `vB`.
- Inspect all intermediate releases between `vA` and `vB` (inclusive) so breaking changes or fixes introduced in intermediate versions are not missed.
- Highlight cumulative migration steps when spanning multiple minor or major versions.

### Mode B: Single Version Specified or Unspecified
- **Default target**: Latest stable release (excluding `alpha`, `beta`, `rc`, `nightly`, or `dev` tags unless explicitly requested).
- **Pre-investigation confirmation**:
  1. Ask whether the user also wants to inspect an alternate track (pre-release, `main` branch, or LTS line).
  2. Confirm the comparison baseline when one exists:
     - **Latest patch release** (e.g., `v3.2.4`): Confirm whether to compare against the previous patch (`v3.2.3`) or the prior minor/major series (`v3.1.x` / `v2.x`).
     - **New minor or major release** (e.g., `v3.0.0`): Default baseline to the latest release of the immediately preceding stable series (`v2.x`).

### Special Versioning Schemes
- **`0.x` SemVer**: Treat minor increments (`0.4.x` -> `0.5.0`) as potentially breaking; inspect changelogs with major-upgrade rigor.
- **CalVer** (e.g., `2026.03`): Compare against the immediately preceding stable release or prior LTS cut, noting deprecation windows explicitly.
- **Rolling / Unversioned Repositories**: Pin the evaluation to an exact commit hash and commit date, comparing against the previous tagged release or a user-confirmed commit window.

---

## 2. User Environment Relevance Filtering

When a user provides environment details (OS, CPU architecture, language/runtime version, container/sandbox topology, deployment model, or license policy), classify every finding before deciding depth:

| Relevance Tier | Criteria | Investigation Depth |
|---|---|---|
| **High (In-Scope)** | Directly impacts user's OS/arch, runtime version, target API/CLI surface, security boundary, or license constraints. | Deep dive: inspect exact issues, PRs, migration steps, and workarounds. |
| **Medium (Adjacent)** | Core architecture changes, transitive dependencies, or general stability/performance shifts that may indirectly affect the user. | Standard summary with version-pinned references. |
| **Low (Out-of-Environment)** | Specific to unrelated OSes, unused plugins/integrations, or deprecated backends absent from the user's setup. | Brief one-line mention or grouped summary; do not deep-dive. |

When no environment is provided and a workspace exists, inspect local manifests (`go.mod`, `package.json`, `Cargo.toml`, `pyproject.toml`, `.mise.toml`, `Dockerfile`) as a read-only fast-path to propose a default environment hypothesis in Step 1.

---

## 3. Five-Pillar Evaluation Checklist

### Pillar 1: Features & Capabilities
- Core purpose and primary problem solved by the tool/library.
- Key capabilities added, enhanced, or changed between baseline and target versions.
- Fit against the user's stated functional needs and environment constraints.

### Pillar 2: Breaking Changes & Compatibility
- Removed or renamed CLI flags, environment variables, APIs, or configuration keys.
- Behavioral or default-value changes (e.g., stricter validation, changed exit codes, wire/file format changes).
- Minimum runtime/OS/compiler version bumps.
- Deprecation warnings signaling upcoming removals and documented migration guides.

### Pillar 3: Issue & Defect Landscape
- **Resolved Issues**: Bugs, crashes, or correctness defects fixed between baseline and target. Note patch-boundary gaps (e.g., fixed in `v2.1.2` while targeting `v2.1.0`) and any documented side effects of the fix.
- **Newly Introduced Issues (Regressions)**: Regressions, performance degradations, or breakage reports opened against the target version or its immediate release window.
- **Unresolved Issues**: Active bugs, architectural limitations, or platform-specific defects still open in the target version, plus whether a practical workaround exists.

### Pillar 4: Security & Supply Chain Safety
- **Known Vulnerabilities**: CVEs, GHSAs, or OSV records affecting the baseline or target version; confirm patched version boundaries and whether unpatched high/critical advisories remain.
- **Security Posture**: Presence of `SECURITY.md` or private disclosure channel, and observed responsiveness to past security reports.
- **Distribution & Supply Chain Integrity**:
  - Canonical package name and official registry or release host (guarding against typosquatting or unofficial mirrors).
  - Availability of cryptographic checksums, release signatures (e.g., Cosign, GPG, Sigstore), or build provenance (SLSA).
  - Notable transitive dependency bloat or privileged install/post-install scripts.

### Pillar 5: Project Health, Governance & Legal
- **Maintenance Activity**: Recency of latest release and commits, release cadence, and responsiveness on critical issues/PRs.
- **Sustainability & Governance**: Maintainer count (bus factor), backing organization or foundation, and signs of stagnation, archival, deprecation, or contentious forks.
- **License & Legal Compatibility**:
  - Current SPDX license identifier (and dual-licensing or commercial exceptions).
  - Compatibility with the user's stated license policy.
  - **Historical License Shifts**: Check whether the project recently changed from a permissive license to copyleft or source-available terms.

---

## 4. Overall Verdict Rubric

Assign one overall verdict grounded strictly in observed facts:

| Verdict | Criteria |
|---|---|
| **Recommended** | Meets functional needs; no unpatched Critical/High vulnerabilities affecting the target version; manageable or zero breaking changes; healthy maintenance and compatible license. |
| **Conditional (Caution)** | Viable with mitigations: minor/moderate breaking changes, known unresolved issues with workarounds, medium-risk maintenance signals (e.g., low bus factor), or specific configuration hardening required. State explicit conditions. |
| **Not Recommended** | Unpatched Critical/High security vulnerabilities in target version, severe regressions affecting the user's environment, archived/unmaintained status without successor, supply-chain red flags, or incompatible/problematic license. |
| **Insufficient Evidence** | Key dimensions (such as security advisories, release notes, or license) could not be verified due to offline constraints, denied sources, or missing upstream metadata. List exact blockers before a decision can be made. |
