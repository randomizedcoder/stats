package gen

import "github.com/montanaflynn/stats"

// Mean gets the average of a slice of any numeric type. When T is an
// integer type the exact mean rounds toward zero if fractional;
// int64/uint64 values above 2^53 round once through the float64
// kernel, the package's documented limit. An empty slice is an error.
func Mean[T Number](input []T) (T, error) {
	f, err := stats.Mean(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// GeometricMean gets the geometric mean of a slice of any numeric
// type. Root's value checks — negative and zero inputs are errors —
// apply to the converted values, so the semantics match the root
// package exactly.
func GeometricMean[T Number](input []T) (T, error) {
	f, err := stats.GeometricMean(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// HarmonicMean gets the harmonic mean of a slice of any numeric
// type, matching the root package's semantics on the converted
// values.
func HarmonicMean[T Number](input []T) (T, error) {
	f, err := stats.HarmonicMean(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
