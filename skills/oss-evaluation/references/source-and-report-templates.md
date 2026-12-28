# Source Approval & Evaluation Report Templates

Standard templates for Step 1 (scope confirmation and external source approval) and Step 5 (structured Markdown evaluation report) in `oss-evaluation`.

---

## 1. Step 1: Scope Confirmation & External Source Approval Template

Present this prompt in Step 1 and await explicit user confirmation before querying any external online source:

```markdown
### Evaluation Scope & External Source Approval

Before querying external sources, please confirm or adjust the following scope:

1. **Target Tool / OSS**: `<canonical-name>` (`<ecosystem>`, `<official-repo-or-package-id>`)
2. **Version Axis**:
   - **Target Version**: `<vB or latest stable>`
   - **Comparison Baseline**: `<vA or prior stable patch/minor/major>`
   - **Alternate Track Check** (when unspecified): `<None / Also inspect pre-release, nightly, or LTS?>`
3. **User Environment Filter**: `<OS / arch / runtime / license constraints, or "Environment-neutral">`
4. **Planned External Sources & Channels**:
   - `<e.g., Repository releases, tags, and issues via gh CLI>`
   - `<e.g., Security advisories (CVE / GHSA / OSV)>`
   - `<e.g., Official package registry metadata and license file>`
   - `<e.g., Official documentation / changelog via web search>`

**Questions**:
1. Are the target identity, version axis (including alternate track preference), and environment filter accurate?
2. May I proceed with querying the external sources listed above? (Let me know if any source should be excluded.)
```

---

## 2. Step 5: Structured Markdown Evaluation Report Template

Format all navigable file paths and reference URLs as clean, clickable Markdown links (`[label](target)`). Never omit the **Unverified / Blind Spots** section when any source was unreachable or skipped.

```markdown
# OSS Evaluation Report: <Tool / Library Name>

## 1. Executive Summary & Verdict

- **Overall Verdict**: `<Recommended | Conditional (Caution) | Not Recommended | Insufficient Evidence>`
- **Summary**: `<2-4 sentence synthesis of capabilities, key risks, and adoption/upgrade recommendation>`
- **Key Conditions / Action Items** *(if Conditional or Not Recommended)*:
  - `<Condition or mitigation 1>`

## 2. Target Metadata & Scope

| Field | Value |
|---|---|
| **Tool / Project** | `<canonical-name>` ([Repository](<repo-url>)) |
| **Ecosystem / Distribution** | `<CLI / Go / npm / PyPI / Cargo / Container>` |
| **Target Version (Pinned)** | `<vX.Y.Z>` (`<commit-sha-if-applicable>`, released `<YYYY-MM-DD>`) |
| **Comparison Baseline** | `<vA.B.C>` (or `None — initial release`) |
| **Evaluation Date** | `<YYYY-MM-DD>` |
| **User Environment Filter** | `<OS / arch / runtime / constraints, or Environment-neutral>` |
| **Approved Sources Consulted** | `<List of sources actually queried>` |

## 3. Features, Version Deltas & Breaking Changes

### 3.1 Core Features & Additions
- `<Core capability or feature added in target version>` — *Env Relevance: High/Medium/Low*

### 3.2 Breaking Changes & Deprecations
| Change | Introduced In | Env Relevance | Migration Impact / Action | Evidence |
|---|---|---|---|---|
| `<Flag/API/default change>` | `<vX.Y.0>` | `High` | `<Required code/config update>` | [Release Notes](<link>) |

*(State "None observed between `<baseline>` and `<target>`" if none were found.)*

## 4. Issue & Defect Landscape

### 4.1 Resolved Issues (Baseline -> Target)
- `<Bug/defect fixed>` — Fixed in `<vX.Y.Z>`; `<patch-boundary or side-effect note>` ([Issue/PR](<link>))

### 4.2 Newly Introduced Issues (Regressions)
- `<Regression reported in or around target version>` — *Env Relevance: High/Medium/Low* ([Issue](<link>))

### 4.3 Unresolved Issues & Workarounds
- `<Open bug or limitation affecting target version>` — **Workaround**: `<Available workaround or None>` ([Issue](<link>))

## 5. Security & Supply Chain Assessment

- **Known Vulnerabilities (CVE / GHSA / OSV)**:
  - `<Advisory ID>`: `<Severity>`, affects `<range>`, fixed in `<vX.Y.Z>` ([Advisory](<link>)) *(or "No known unpatched advisories observed in target version")*
- **Security Posture**: `<SECURITY.md presence, disclosure channel, patch cadence>`
- **Distribution & Supply Chain Integrity**: `<Official registry/channel, checksums/signatures/provenance, dependency footprint/install scripts>`

## 6. Project Health, Governance & License

- **Maintenance Activity**: `<Latest release/commit recency, release cadence, issue/PR responsiveness>`
- **Governance & Sustainability**: `<Maintainer count / bus factor, backing org, archive/deprecation/fork status>`
- **License**: `<SPDX identifier>` ([LICENSE](<link>)) — **License Shift History**: `<None observed / Details of past change>`

## 7. Facts vs. Risk Interpretation

- **Observed Facts**: `<Bullet summary of key verified measurements and advisories>`
- **Risk Interpretation**: `<Logical bridge explaining how the facts lead to the overall verdict under the user's environment and constraints>`

## 8. Unverified Items & Limitations

- `<Dimension or source not verified, with exact reason: offline, rate-limited, private, or user-excluded>` *(or "None — all planned dimensions verified")*

## 9. Evidence Links

- [Release Notes / Changelog](<link>)
- [Issue Tracker / Specific Issues](<link>)
- [Security Advisories](<link>)
- [License File](<link>)

## 10. Recommended Next Steps

- `<e.g., Proceed with adoption/upgrade planning via explore-plan-execute (standard or scrutinize mode)>`
- `<e.g., Draft an ADR / proposal via structured-writing>`
- `<e.g., Audit local source code via code-review>`
```
