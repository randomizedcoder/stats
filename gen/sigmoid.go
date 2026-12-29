package gen

import "github.com/montanaflynn/stats"

// Sigmoid returns the input values of any float type in the range 0
// to 1 along the sigmoid curve, delegating to the hardened float64
// kernel.
func Sigmoid[T Float](input []T) ([]T, error) {
	f, err := stats.Sigmoid(toF64(input))
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}
