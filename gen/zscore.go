package gen

import "github.com/montanaflynn/stats"

// ZScore gets the z-score (standard score) of each element of a
// slice of any numeric type. For data at huge integer magnitudes the
// conversion through the float64 kernel is exact; for small-range
// integer data the fractional z truncates toward zero — documented,
// like every Tier 2 result.
func ZScore[T Number](input []T) ([]T, error) {
	f, err := stats.ZScore(toF64(input))
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}
