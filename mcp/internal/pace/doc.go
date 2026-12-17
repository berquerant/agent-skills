// Package pace implements edit-paced execution tracking, non-edit tool call budget enforcement,
// cyclic failure detection, and agent-delegated liveness state classification for the
// edit-paced-execution skill.
//
// Invariants & Guardrails:
//   - Non-edit thresholds and elapsed time limits prevent unbounded investigative loops without progress.
//   - Cyclic failure detection halts execution if consecutive identical failures occur (cyclic failure limit: 3).
//   - Process and log liveness uses a pure 2-round-trip state machine: pace_watch returns host probe
//     instructions and pace_liveness evaluates agent-submitted observations without calling ps or stat.
package pace
