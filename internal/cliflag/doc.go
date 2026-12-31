// Package cliflag provides shared Cobra and structconfig integration helpers for
// repository command-line entry points.
//
// It decouples flag registration (performed during command construction) from
// value population and environment-variable merging (performed inside RunE on
// Cobra's pre-parsed FlagSet), avoiding duplicate flag registration and preserving
// explicit CLI overrides that match struct tag defaults.
package cliflag
