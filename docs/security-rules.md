# Security Guard Rules & Continuous Improvement Guide

This document defines the scope, rule inclusion criteria, and maintenance workflow for the declarative security rules in [`internal/guard/rules.json`](../internal/guard/rules.json).

---

## 1. Threat Model & Scope Boundary

`internal/guard` provides **defense-in-depth** inside `agent-skills-mcp` to prevent sensitive paths or credentials from being read, cached, written to persistent state, or logged.

- **In Scope**:
  - Blocking filesystem reads/writes targeting well-known credential files, private key extensions, and sensitive system/config directories (`CheckPathAllowed` / `IsSensitivePath`).
  - Blocking or redacting high-confidence secret value formats before writing to cache, checkpoints, snippets, or logs (`CheckNoSecrets` / `ScanTextForSecrets` / `RedactSecretsInString`).
  - Scrubbing sensitive JSON keys during diagnostic logging (`SanitizeForLog` / `IsSensitiveKey`).
- **Out of Scope**:
  - Replacing the host OS or agent execution sandbox (network egress control, OS user isolation, command approval engines).
  - Enforcing subjective semantic naming or arbitrary CLI subcommand allowlists (handled by skill guidance and host approval policies).
- **Normalization, Symlink & Staging Assumptions**:
  - `IsSensitivePath` replaces `\` with `/` **before** `path.Clean` so POSIX backslash+dot segments cannot bypass regex rules.
  - `CheckPathAllowed` fails closed on symlink loops (`ELOOP`) or resolution depth exceeding `maxSymlinkHops` (16).
  - Because `agent-skills-mcp` runs isolated from the host filesystem, snippet staging under `/tmp/agent-skills-snippets` relies on the host agent verifying it is a non-symlink `0700` directory owned by the current user before writing or executing staged files.

---

## 2. Single Source of Truth (`rules.json`)

All guard rules live in [`internal/guard/rules.json`](../internal/guard/rules.json) and are embedded into the binary via `//go:embed` (`rules.go`). Updating rules does **not** require editing Go matching logic.

| JSON Section | Purpose | Example |
|---|---|---|
| `sensitive_filenames` | `{reason, items}` object listing exact lowercase basenames denied from reading, caching, or writing, with a shared violation rationale | `.env`, `id_ed25519`, `kubeconfig` |
| `sensitive_extensions` | `{reason, items}` object listing lowercase file extensions for keys, certs, and keystores, with a shared violation rationale | `.pem`, `.key`, `.p12`, `.kdbx` |
| `sensitive_path_patterns` | Named Go RE2 regexes (`name`, `pattern`, `reason`) matched against cleaned slash-normalized paths | `(?i)(^\|/)(\.config/gh/hosts\.yml)$` |
| `sensitive_key_substrings` | Case-insensitive substrings matched against JSON field/key names during log scrubbing | `api_key`, `client_secret`, `database_url` |
| `secret_value_patterns` | Named Go RE2 regexes (`name`, `pattern`, `reason`) for high-confidence credential/token formats | AWS Access Key, GitHub Token, Private Key Block |
| `dynamic_command_rules` | Declarative wrapper flags, multi-subcommand CLI specs, and inline interpreter lists used for dynamic command detection | `env`, `gh`, `python -c` |

---

## 3. Rule Inclusion & Quality Criteria

Before adding or modifying an entry in `rules.json`, verify all four criteria:

1. **High Confidence, Low False-Positive Rate**:
   - Prefer distinctive prefixes, structural formats, or canonical credential paths (derived from Gitleaks, TruffleHog, git-secrets, or official vendor documentation).
   - Avoid broad generic regexes (e.g. arbitrary 32-char hex strings) that trigger false positives on git commit SHAs, SHA-256 digests, or UUIDs.
2. **Go RE2 Compatibility**:
   - Patterns are compiled with Go's standard `regexp` package (RE2), guaranteeing linear-time matching without catastrophic backtracking (ReDoS).
   - Do not use PCRE-only features (lookahead/lookbehind, backreferences).
3. **Synthetic Test Coverage Required**:
   - Every new rule MUST have both a **positive test** (using synthetic dummy values or RFC `example.com` domains—never real credentials or host paths) and a **negative/safe test** in [`internal/guard/guard_test.go`](../internal/guard/guard_test.go).
4. **Minimal Overlap, Clear Naming & Explicit Rationale**:
   - Every violation-defining rule (`sensitive_filenames`, `sensitive_extensions`, `sensitive_path_patterns`, `secret_value_patterns`) MUST carry a non-empty `reason` explaining *why* access or persistence is denied. Each `namedPatternConfig` must also have a concise, descriptive `name`; both `name` and `reason` are surfaced in `CheckPathAllowed` and `CheckNoSecrets` errors, and empty reasons fail fast at initialization.

---

## 4. Maintenance & Continuous Improvement Workflow

Use the following loop whenever new credential formats, tool configs, or false positives are discovered (for example via `agent-retrospective`, `sandbox-review`, or upstream Gitleaks rule updates):

1. **Edit Rules**: Update [`internal/guard/rules.json`](../internal/guard/rules.json) directly.
2. **Add Tests**: Add synthetic positive and negative cases to [`internal/guard/guard_test.go`](../internal/guard/guard_test.go).
3. **Verify**:
   ```bash
   mise run mcp:test
   mise run mcp:lint
   ```
   Package initialization validates JSON structure and compiles every regex; any invalid pattern fails tests immediately.
4. **Review & Commit**: Confirm no real secrets or personal paths appear in the diff and commit with Conventional Commits (e.g., `fix(mcp): add <provider> credential rule to guard rules.json`).

---

## 5. Static-Analysis Hazard Catalog (`internal/snippet/hazard_rules.json`)

Language-specific hazard dictionaries used by `snippet_audit` (shell targets, dense text engines, inline script heuristics, Go unsafe imports/exec calls, and Python eval/exec/async APIs) are maintained separately in embedded [`internal/snippet/hazard_rules.json`](../internal/snippet/hazard_rules.json) and validated fail-fast at package initialization by [`hazard_rules.go`](../internal/snippet/hazard_rules.go) / [`hazard_rules_test.go`](../internal/snippet/hazard_rules_test.go). Violation-defining sections (`dense_text_engines`, `unsafe_imports`, `low_level_exec_calls`, `eval_builtins`, `os_exec_exact`, `os_exec_prefixes`) require a non-empty `reason` field that is populated on `Hazard.Reason`. Update that catalog and its tests using the same synthetic-coverage workflow above whenever adding new language hazards.
