package gen

import "github.com/montanaflynn/stats"

// Product calculates the product of a slice of any numeric type by
// multiplying the values from left to right, the scalar counterpart
// of CumulativeProduct. Integer products past the type's maximum
// wrap per Go semantics; float products overflow to Inf exactly as
// in the root package. An empty slice is an error.
func Product[T Number](input []T) (T, error) {
	if len(input) == 0 {
		var zero T
		return zero, stats.ErrEmptyInput
	}
	var product T = 1
	for _, v := range input {
		product *= v
	}
	return product, nil
}
