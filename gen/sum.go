package gen

import "github.com/montanaflynn/stats"

// Sum adds up all the numbers in a slice of any numeric type.
// Floating NaNs propagate into the sum naturally, exactly as in the
// root stats.Sum. For integer types, sums past the type's maximum
// wrap per Go semantics: the overflow is visible in the result rather
// than reported. An empty slice is an error.
func Sum[T Number](input []T) (T, error) {
	if len(input) == 0 {
		var zero T
		return zero, stats.ErrEmptyInput
	}
	var sum T
	for _, v := range input {
		sum += v
	}
	return sum, nil
}
