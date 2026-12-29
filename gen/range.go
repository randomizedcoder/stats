package gen

import "github.com/montanaflynn/stats"

// Range finds the difference between the highest and lowest numbers
// in a slice of any numeric type. If the slice contains a floating
// NaN the result is NaN, like the root package. For signed integers
// a span beyond the type's range wraps per Go semantics; for
// unsigned types the difference is always representable (max is
// never below min). An empty slice is an error.
func Range[T Number](input []T) (T, error) {
	// Return an error if there are no numbers
	max, err := Max(input)
	if err != nil {
		var zero T
		return zero, stats.ErrEmptyInput
	}

	// Disregard error, since Max would have already returned it
	min, _ := Min(input)

	return max - min, nil
}
