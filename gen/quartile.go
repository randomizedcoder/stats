package gen

import "github.com/montanaflynn/stats"

// Quartiles holds the three quartile points of type T.
type Quartiles[T Number] struct {
	Q1 T
	Q2 T
	Q3 T
}

// Quartile returns the three quartile points from a slice of any
// numeric type. The input must contain at least two elements, like
// the root package; if the input contains a floating NaN every
// quartile is NaN.
func Quartile[T Number](input []T) (Quartiles[T], error) {
	q, err := stats.Quartile(toF64(input))
	if err != nil {
		return Quartiles[T]{}, err
	}
	return Quartiles[T]{Q1: T(q.Q1), Q2: T(q.Q2), Q3: T(q.Q3)}, nil
}

// InterQuartileRange gets the interquartile range of a slice of any
// numeric type.
func InterQuartileRange[T Number](input []T) (T, error) {
	f, err := stats.InterQuartileRange(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// Midhinge gets the average of the first and third quartiles of a
// slice of any numeric type.
func Midhinge[T Number](input []T) (T, error) {
	f, err := stats.Midhinge(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// Trimean gets the average of the median and the midhinge of a
// slice of any numeric type.
func Trimean[T Number](input []T) (T, error) {
	f, err := stats.Trimean(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
