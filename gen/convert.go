package gen

import "github.com/montanaflynn/stats"

// toF64 converts a slice of any numeric type to the root package's
// data type for delegation to its hardened float64 implementations.
//
// This conversion is the Tier 2/3 cost the benchmark design
// quantifies (docs/design-benchmarks.md, H4): one allocation and one
// O(n) pass per call. int64 and uint64 values above 2^53 round here;
// that limit is documented on the package.
func toF64[T Number](in []T) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

// fromF64 is the mirror image of toF64: it converts a float64 result
// slice back to T, rounding once. Integer targets round toward zero,
// per the package's single truncation rule.
func fromF64[T Number](in []float64) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}
