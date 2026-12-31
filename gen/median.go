package gen

import "github.com/montanaflynn/stats"

// Median gets the median of a slice of any numeric type. If the
// slice contains a floating NaN the result is NaN, like the root
// stats.Median. An empty slice is an error.
//
// For even lengths the two middle values are averaged in T: floats
// get the bitwise-identical result the root package's Mean produces;
// integers get the true midpoint rounded toward zero, in forms that
// cannot overflow even at the type's extremes.
func Median[T Number](input []T) (T, error) {
	l := len(input)
	if l == 0 {
		var zero T
		return zero, stats.ErrEmptyInput
	}
	if hasNaN(input) {
		return nanOf[T](), nil
	}
	c := sortedCopy(input)
	if l%2 == 0 {
		return midpoint(c[l/2-1], c[l/2]), nil
	}
	return c[l/2], nil
}
