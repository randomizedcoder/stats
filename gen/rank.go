package gen

import "github.com/montanaflynn/stats"

// Rank gets the rank of each element of a slice of any numeric type,
// with tied elements sharing the average of their ranks like the
// root package. Those averages truncate toward zero for integer T.
func Rank[T Number](input []T) ([]T, error) {
	f, err := stats.Rank(toF64(input))
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}

// PercentileOfScore gets the percentile rank of a score within a
// slice of any numeric type. The score is data-domain, so it is of
// type T, unlike the root package's float64 parameter.
func PercentileOfScore[T Number](input []T, score T) (T, error) {
	f, err := stats.PercentileOfScore(toF64(input), float64(score))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
