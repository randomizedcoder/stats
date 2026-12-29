package gen

import "github.com/montanaflynn/stats"

// StandardDeviation gets the standard deviation of a slice of any
// numeric type through the float64 kernel (the scaled-variance
// overflow hardening included).
func StandardDeviation[T Number](input []T) (T, error) {
	f, err := stats.StandardDeviation(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// StandardDeviationPopulation gets the population standard deviation
// of a slice of any numeric type.
func StandardDeviationPopulation[T Number](input []T) (T, error) {
	f, err := stats.StandardDeviationPopulation(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// StandardDeviationSample gets the sample standard deviation of a
// slice of any numeric type. ErrTooFew at n=1 is preserved.
func StandardDeviationSample[T Number](input []T) (T, error) {
	f, err := stats.StandardDeviationSample(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// SEM gets the standard error of the mean of a slice of any numeric
// type.
func SEM[T Number](input []T) (T, error) {
	f, err := stats.SEM(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// CoefficientOfVariation gets the ratio of the standard deviation to
// the mean of a slice of any numeric type. For integer T the ratio
// is almost always fractional and truncates toward zero.
func CoefficientOfVariation[T Number](input []T) (T, error) {
	f, err := stats.CoefficientOfVariation(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// RMS gets the root mean square of a slice of any numeric type.
func RMS[T Number](input []T) (T, error) {
	f, err := stats.RMS(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// MedianAbsoluteDeviation gets the median absolute deviation of a
// slice of any numeric type, composed over the median kernel.
func MedianAbsoluteDeviation[T Number](input []T) (T, error) {
	f, err := stats.MedianAbsoluteDeviation(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// MedianAbsoluteDeviationPopulation gets the population median
// absolute deviation of a slice of any numeric type.
func MedianAbsoluteDeviationPopulation[T Number](input []T) (T, error) {
	f, err := stats.MedianAbsoluteDeviationPopulation(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
