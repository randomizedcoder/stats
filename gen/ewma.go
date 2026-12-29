package gen

import "github.com/montanaflynn/stats"

// EWMA gets the exponentially weighted moving average of a slice of
// any numeric type. The alpha tuning parameter is a float64, like
// the root package; the returned values truncate toward zero for
// integer T.
func EWMA[T Number](input []T, alpha float64) ([]T, error) {
	f, err := stats.EWMA(toF64(input), alpha)
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}

// MovingAverage gets the rolling mean of a slice of any numeric type
// over a trailing window.
func MovingAverage[T Number](input []T, window int) ([]T, error) {
	f, err := stats.MovingAverage(toF64(input), window)
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}

// MovingStdDev gets the rolling standard deviation of a slice of
// any numeric type over a trailing window.
func MovingStdDev[T Number](input []T, window int) ([]T, error) {
	f, err := stats.MovingStdDev(toF64(input), window)
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}
