package gen

import "github.com/montanaflynn/stats"

// WeightedMean gets the mean of a slice of any numeric type weighted
// by a weights slice of the same type. Both convert through the
// float64 kernel, so int64/uint64 values above 2^53 round once.
func WeightedMean[T Number](data, weights []T) (T, error) {
	f, err := stats.WeightedMean(toF64(data), toF64(weights))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
