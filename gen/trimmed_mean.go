package gen

import "github.com/montanaflynn/stats"

// TrimmedMean gets the mean of a slice of any numeric type with a
// fraction of the smallest and largest values trimmed from each
// tail before averaging.
func TrimmedMean[T Number](input []T, percent float64) (T, error) {
	f, err := stats.TrimmedMean(toF64(input), percent)
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
