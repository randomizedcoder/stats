package gen

import "github.com/montanaflynn/stats"

// Percentile gets the k-th percentile of a slice of any numeric
// type by linear interpolation between closest ranks, like the root
// package (including its 4-ulp interpolation correction). The
// interpolated result truncates toward zero for integer T.
func Percentile[T Number](input []T, percent float64) (T, error) {
	f, err := stats.Percentile(toF64(input), percent)
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// PercentileWeighted gets the weighted k-th percentile of a slice of
// any numeric type, with data and weights both of T.
func PercentileWeighted[T Number](data, weights []T, percent float64) (T, error) {
	f, err := stats.PercentileWeighted(toF64(data), toF64(weights), percent)
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
