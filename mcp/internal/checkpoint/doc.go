// Package checkpoint implements structured, append-only milestone logging, task lifecycle
// tracking, full log reading, and context recovery for the checkpoint-log skill.
//
// Opaque Storage Invariant:
//   - Logs are stored internally as <root>/<checkpoint_id>.md keyed by RFC 9562 UUIDv7.
//   - Server storage paths and file:// links are never returned to callers; all access
//     occurs through checkpoint MCP tools using checkpoint_id.
//   - Writes are guarded by cross-process file locks to prevent race conditions.
package checkpoint
