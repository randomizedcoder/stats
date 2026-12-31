package gen

import "github.com/montanaflynn/stats"

// ArgMax finds the index of the highest number in a slice of any
// numeric type, returning the first occurrence on ties. A floating
// NaN is treated as the highest value, matching the root stats.ArgMax
// and numpy.argmax, so the index of the first NaN is returned.
func ArgMax[T Number](input []T) (int, error) {
	if len(input) == 0 {
		return -1, stats.ErrEmptyInput
	}
	index := 0
	for i := 0; i < len(input); i++ {
		if isNaN(input[i]) {
			return i, nil
		}
		if input[i] > input[index] {
			index = i
		}
	}
	return index, nil
}

// ArgMin finds the index of the lowest number in a slice of any
// numeric type, returning the first occurrence on ties. A floating
// NaN is treated as the lowest value, matching the root stats.ArgMin
// and numpy.argmin, so the index of the first NaN is returned.
func ArgMin[T Number](input []T) (int, error) {
	if len(input) == 0 {
		return -1, stats.ErrEmptyInput
	}
	index := 0
	for i := 0; i < len(input); i++ {
		if isNaN(input[i]) {
			return i, nil
		}
		if input[i] < input[index] {
			index = i
		}
	}
	return index, nil
}
