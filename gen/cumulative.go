package gen

import "github.com/montanaflynn/stats"

// CumulativeSum calculates the cumulative sum of a slice of any
// numeric type. Integer sums past the type's maximum wrap per Go
// semantics, as in Sum. An empty slice is an error; a non-empty
// input returns a slice of the same length.
func CumulativeSum[T Number](input []T) ([]T, error) {
	if len(input) == 0 {
		return []T{}, stats.ErrEmptyInput
	}
	cumSum := make([]T, len(input))
	for i, val := range input {
		if i == 0 {
			cumSum[i] = val
		} else {
			cumSum[i] = cumSum[i-1] + val
		}
	}
	return cumSum, nil
}

// CumulativeProduct calculates the cumulative product of a slice of
// any numeric type. Integer products past the type's maximum wrap
// per Go semantics; float products overflow to Inf, as in the root
// package. An empty slice is an error.
func CumulativeProduct[T Number](input []T) ([]T, error) {
	if len(input) == 0 {
		return []T{}, stats.ErrEmptyInput
	}
	cumProduct := make([]T, len(input))
	for i, val := range input {
		if i == 0 {
			cumProduct[i] = val
		} else {
			cumProduct[i] = cumProduct[i-1] * val
		}
	}
	return cumProduct, nil
}

// CumulativeMin calculates the cumulative minimum of a slice of any
// numeric type. Like NumPy's minimum.accumulate and the root
// package, every value from the first NaN onward is NaN. An empty
// slice is an error.
func CumulativeMin[T Number](input []T) ([]T, error) {
	if len(input) == 0 {
		return []T{}, stats.ErrEmptyInput
	}
	cumMin := make([]T, len(input))
	for i, val := range input {
		if i == 0 || val < cumMin[i-1] || isNaN(val) {
			cumMin[i] = val
		} else {
			cumMin[i] = cumMin[i-1]
		}
	}
	return cumMin, nil
}

// CumulativeMax calculates the cumulative maximum of a slice of any
// numeric type. Like NumPy's maximum.accumulate and the root
// package, every value from the first NaN onward is NaN. An empty
// slice is an error.
func CumulativeMax[T Number](input []T) ([]T, error) {
	if len(input) == 0 {
		return []T{}, stats.ErrEmptyInput
	}
	cumMax := make([]T, len(input))
	for i, val := range input {
		if i == 0 || val > cumMax[i-1] || isNaN(val) {
			cumMax[i] = val
		} else {
			cumMax[i] = cumMax[i-1]
		}
	}
	return cumMax, nil
}
