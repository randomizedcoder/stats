package gen

import "github.com/montanaflynn/stats"

// Rescale scales a slice of any numeric type to the interval [0, 1]
// (min maps to 0, max to 1), like the root package. For integer T
// the interior fractional values truncate toward zero, so the result
// contains only the endpoints' 0s and 1s — kept for the Clip-like
// composability, as documented in the design.
func Rescale[T Number](input []T) ([]T, error) {
	f, err := stats.Rescale(toF64(input))
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}
