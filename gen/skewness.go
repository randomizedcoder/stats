package gen

import "github.com/montanaflynn/stats"

// Skewness gets the skewness of a slice of any numeric type through
// the float64 kernel.
func Skewness[T Number](input []T) (T, error) {
	f, err := stats.Skewness(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// PopulationSkewness gets the population skewness of a slice of any
// numeric type.
func PopulationSkewness[T Number](input []T) (T, error) {
	f, err := stats.PopulationSkewness(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// SampleSkewness gets the sample skewness of a slice of any numeric
// type.
func SampleSkewness[T Number](input []T) (T, error) {
	f, err := stats.SampleSkewness(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// Kurtosis gets the kurtosis of a slice of any numeric type through
// the float64 kernel.
func Kurtosis[T Number](input []T) (T, error) {
	f, err := stats.Kurtosis(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// PopulationKurtosis gets the population kurtosis of a slice of any
// numeric type.
func PopulationKurtosis[T Number](input []T) (T, error) {
	f, err := stats.PopulationKurtosis(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// SampleKurtosis gets the sample kurtosis of a slice of any numeric
// type.
func SampleKurtosis[T Number](input []T) (T, error) {
	f, err := stats.SampleKurtosis(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
