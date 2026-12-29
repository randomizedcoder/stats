package gen

import "github.com/montanaflynn/stats"

// PercentChange calculates the fractional change between successive
// elements of a slice of any numeric type, returning
// (input[i] - input[i-1]) / input[i-1] for each i in
// 1..len(input)-1, like the root package. The output has length
// len(input) - 1; a single-element input returns an empty slice. A
// zero denominator follows IEEE 754 semantics; the fractional
// results truncate toward zero for integer T.
func PercentChange[T Number](input []T) ([]T, error) {
	f, err := stats.PercentChange(toF64(input))
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}
