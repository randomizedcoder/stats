package gen

import "github.com/montanaflynn/stats"

// Range finds the difference between the highest and lowest numbers
// in a slice of any numeric type, in one pass. If the slice
// contains a floating NaN the result is NaN, like the root package.
// For signed integers a span beyond the type's range wraps per Go
// semantics; for unsigned types the difference is always
// representable (max is never below min). An empty slice is an
// error.
func Range[T Number](input []T) (T, error) {
	if len(input) == 0 {
		var zero T
		return zero, stats.ErrEmptyInput
	}

	// Max and Min each return the first NaN they meet, as it is, so
	// their difference was that NaN less itself.
	max, min := input[0], input[0]
	for _, v := range input {
		if isNaN(v) {
			return v - v, nil
		}
		// The same comparisons, in the same order, as Max and Min
		// make on the same elements, so each keeps the first of its
		// extremes exactly as those two do.
		if v > max {
			max = v
		}
		if v < min {
			min = v
		}
	}

	return max - min, nil
}
