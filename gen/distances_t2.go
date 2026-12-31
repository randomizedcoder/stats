package gen

import "github.com/montanaflynn/stats"

// EuclideanDistance computes the Euclidean (L2) distance between two
// slices of any numeric type through the float64 kernel.
func EuclideanDistance[T Number](dataPointX, dataPointY []T) (T, error) {
	f, err := stats.EuclideanDistance(toF64(dataPointX), toF64(dataPointY))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// ManhattanDistance computes the Manhattan (L1) distance between two
// slices of any numeric type.
func ManhattanDistance[T Number](dataPointX, dataPointY []T) (T, error) {
	f, err := stats.ManhattanDistance(toF64(dataPointX), toF64(dataPointY))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// MinkowskiDistance computes the Minkowski distance between two
// slices of any numeric type. The lambda order parameter is a
// float64 tuning parameter, like the root package.
func MinkowskiDistance[T Number](dataPointX, dataPointY []T, lambda float64) (T, error) {
	f, err := stats.MinkowskiDistance(toF64(dataPointX), toF64(dataPointY), lambda)
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
