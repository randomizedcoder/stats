package gen

import "github.com/montanaflynn/stats"

// SoftMax returns the input values of any float type as
// probabilities that sum to 1, delegating to the hardened float64
// kernel (which shifts by the max first, so large values do not
// overflow).
func SoftMax[T Float](input []T) ([]T, error) {
	f, err := stats.SoftMax(toF64(input))
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}
