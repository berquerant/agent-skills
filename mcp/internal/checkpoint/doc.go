// Package checkpoint implements structured, append-only milestone logging, task lifecycle
// tracking, and context recovery for the checkpoint-log skill.
//
// File & Path Conventions:
//   - Logs follow the hierarchical structure: `<root>/<project>/<branch>/<context>/<doc_type>-<timestamp>.md`
//   - Each file contains a Markdown header block (`# Task Checkpoint Log: ...` with metadata bullets)
//     followed by zero or more chronological, append-only milestone entries.
//   - Writes are guarded by cross-process file locks to prevent race conditions during parallel execution.
package checkpoint
