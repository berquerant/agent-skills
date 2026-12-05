# Command Snippet Manual Fallback

Use this reference only when the companion `agent-skills-mcp` server (`snippet-manager` toolset) is unavailable in the host environment.

---

## 1. Manual Inline Avoidance Thresholds (Step 1)

Inspect the intended command manually against all avoidance thresholds before running inline:

- **Chained commands**: 4 or more commands chained with operators such as `;`, `&&`, `||`, or `|`.
- **Character length**: 120 characters or longer, counting the entire command line including flags, options, and quoted payload strings.
- **Line count**: 3 or more lines (multi-line commands).
- **Inline interpreter scripts (`-c`, `-e`, inline code payloads)**: Any command invoking a language interpreter or shell (`python`, `python3`, `node`, `ruby`, `perl`, `bash -c`, `sh -c`, `awk`, `sed`, etc.) whose inline script string matches ANY of:
  - **Payload length**: 50 characters or longer.
  - **Multiple statements**: Contains multiple statements (separated by `;` or newlines).
  - **Module imports**: Contains `import ...`, `from ... import`, or `require(...)`.
  - **Control flow**: Uses loops (`for`, `while`), comprehensions, or conditionals (`if`, `elif`, `else`).
  - **Escaped quotes / string nesting**: Requires escaped quotes (`\"`, `\'`) or complex string nesting.
- **Infix variable arguments & approval friction**: Commands that embed dynamic context variables in the middle of command lines (e.g., `git -C <dir> status`), disrupting prefix-based approval rules or obscuring the action verb.
- **Trailing target arguments & persistent read approval friction**: Commands where the target resource sits at the end preceded by variable flags and patterns (e.g., `grep [options...] <pattern> <file>`). Currying the target file into a dedicated snippet establishes a stable prefix for persistent read approval confined to that file.
- **Overly broad command scope & persistent approval friction**: Commands invoking omnipotent CLI tools (`gh`, `aws`, `gcloud`, `kubectl`) where raw approval imposes high review friction and continuous approval requires restricting the tool to narrow subcommands or exact targets.

---

## 2. Manual Storage, Immutability & Lifecycle (Steps 2, 5, 6, 7)

- **Target File Location (Step 2)**: Place `one-off` snippets in an appropriate scratch or temporary directory, and `reusable` snippets in a designated project script location or shared cross-repository utility directory. Search both directories before creating a new snippet to avoid duplicates.
- **Immutable Save (Step 5)**: Write the script to the determined path with execute permissions (`chmod +x`) set upon saving. Once saved, treat the file as **strictly immutable**—never apply in-place edits. If a fix is needed during verification, create a new versioned file (e.g., `<name>_v2.sh`) and re-run Step 5.
- **Notice + Execute (Step 6)**: Output the compact 5-line Pre-Execution Notice and invoke the script directly without yielding a plain-text turn.
- **Post-Execution Lifecycle (Step 7)**:
  - **One-off Snippets**: Clean up temporary files if no longer needed, or leave them in the scratch directory for inspection. Remove or rename superseded versions (`_v1`, `.deprecated`) to prevent accidental execution.
  - **Reusable Snippets**: Confirm that the final version is cleanly formatted, documented, and ready for future invocations.
