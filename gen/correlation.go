package gen

import "github.com/montanaflynn/stats"

// Correlation gets the Pearson product-moment correlation coefficient
// between two slices of any float type, in [-1, 1], delegating to the
// hardened float64 kernel (unit scaling keeps the moments from
// overflowing or underflowing).
func Correlation[T Float](data1, data2 []T) (T, error) {
	f, err := stats.Correlation(toF64(data1), toF64(data2))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// Pearson is an alias for Correlation, like the root package.
func Pearson[T Float](data1, data2 []T) (T, error) {
	f, err := stats.Pearson(toF64(data1), toF64(data2))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// Spearman calculates the Spearman rank correlation between two
// slices of any float type, ranking each and correlating the ranks,
// with ties sharing the average rank like the root package.
func Spearman[T Float](data1, data2 []T) (T, error) {
	f, err := stats.Spearman(toF64(data1), toF64(data2))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// KendallTau calculates Kendall's tau-b rank correlation between
// two slices of any float type, counting concordant and discordant
// pairs like the root package.
func KendallTau[T Float](data1, data2 []T) (T, error) {
	f, err := stats.KendallTau(toF64(data1), toF64(data2))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// AutoCorrelation gets the autocorrelation of a slice of any float
// type at the given lag, in [-1, 1], delegating to the hardened
// float64 kernel.
func AutoCorrelation[T Float](input []T, lags int) (T, error) {
	f, err := stats.AutoCorrelation(toF64(input), lags)
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
