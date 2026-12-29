package gen

import "github.com/montanaflynn/stats"

// Min finds the lowest number in a slice of any numeric type. A
// floating NaN, like the root stats.Min, is returned as-is (NaN, nil)
// — the scan stops at the first NaN. An empty slice is an error.
func Min[T Number](input []T) (T, error) {
	if len(input) == 0 {
		var zero T
		return zero, stats.ErrEmptyInput
	}
	min := input[0]
	for _, v := range input {
		if isNaN(v) {
			return v, nil
		}
		if v < min {
			min = v
		}
	}
	return min, nil
}

// Max finds the highest number in a slice of any numeric type. A
// floating NaN, like the root stats.Max, is returned as-is (NaN, nil)
// — the scan stops at the first NaN. An empty slice is an error.
func Max[T Number](input []T) (T, error) {
	if len(input) == 0 {
		var zero T
		return zero, stats.ErrEmptyInput
	}
	max := input[0]
	for _, v := range input {
		if isNaN(v) {
			return v, nil
		}
		if v > max {
			max = v
		}
	}
	return max, nil
}
