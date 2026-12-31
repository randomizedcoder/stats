// Package gen provides generic versions of the statistics in
// github.com/montanaflynn/stats for any Go numeric type: signed and
// unsigned integers of every width, float32 and float64, and named
// types with those underlying types.
//
// # Tiers
//
// Functions come in three kinds:
//
//   - Tier 1 (order statistics and per-element transforms): computed
//     entirely in T. Results are exact data values or T arithmetic on
//     them; where Go arithmetic can wrap (unsigned subtraction, sums
//     past the type's maximum), it wraps per Go semantics, documented
//     per function.
//   - Tier 2 (real-valued statistics, e.g. Mean): computed in the
//     root package's hardened float64 kernel by delegation. When T is
//     an integer type, a result that is not representable in T rounds
//     toward zero — the same value (a+b)/2 would give if you wrote it
//     by hand. When T is float32, the kernel runs in float64 and
//     rounds once on the way out.
//   - Tier 3 (inherently fractional results, e.g. Correlation):
//     constrained to [Float], so a truncating integer instantiation
//     cannot compile.
//
// # Limits
//
// Tier 2 converts each element to float64. For int64 and uint64
// values above 2^53 that conversion rounds; Tier 1 functions remain
// exact at every magnitude, so use them (Min, Max, Median, Mode,
// PercentileNearestRank, ...) when exactness matters for huge
// integers.
//
// Errors are the root package's sentinel values, so errors.Is checks
// behave identically. On error the returned value is T's zero value
// (the root package returns NaN there; callers must check the error
// either way).
//
// The design, the full function classification and the test plan are
// documented in docs/design-generics.md; performance claims and their
// measurement in docs/design-benchmarks.md.
package gen
