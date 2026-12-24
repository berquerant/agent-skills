// Package cache implements high-performance, compressed, atomic local command result
// and execution output caching.
//
// Key Design & Partitioning:
//   - Cache entries are keyed by arbitrary identifiers or deterministic SHA-256 digests
//     of canonicalized command invocations.
//   - Files on disk are sharded into two-character subdirectories derived from baseKey[:2]
//     (e.g. ab/) to prevent filesystem performance degradation with large numbers of cached entries.
//   - Payloads are compressed using zstandard with a bounded memory decoder to guard against
//     decompression resource exhaustion, and can be queried via bounded RE2 regex search or
//     1-based line slicing without returning full payloads.
package cache
