package gen

import "github.com/montanaflynn/stats"

// Variance gets the variance of a slice of any numeric type,
// matching the root package's semantics (§ variance.go) including
// ErrTooFew at n=1, through the hardened float64 kernel.
func Variance[T Number](input []T) (T, error) {
	f, err := stats.Variance(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// PopulationVariance gets the population variance of a slice of any
// numeric type.
func PopulationVariance[T Number](input []T) (T, error) {
	f, err := stats.PopulationVariance(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// SampleVariance gets the sample variance of a slice of any numeric
// type. ErrTooFew at n=1 is preserved, like the root package.
func SampleVariance[T Number](input []T) (T, error) {
	f, err := stats.SampleVariance(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// Covariance gets the covariance of two slices of any numeric type.
// The result magnitude can exceed T's range for integer types; it
// truncates toward zero there, like every Tier 2 result.
func Covariance[T Number](data1, data2 []T) (T, error) {
	f, err := stats.Covariance(toF64(data1), toF64(data2))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// CovariancePopulation gets the population covariance of two slices
// of any numeric type.
func CovariancePopulation[T Number](data1, data2 []T) (T, error) {
	f, err := stats.CovariancePopulation(toF64(data1), toF64(data2))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
