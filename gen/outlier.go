package gen

import "github.com/montanaflynn/stats"

// Outliers holds the mild and extreme outliers found in data of
// type T.
type Outliers[T Number] struct {
	Mild    []T
	Extreme []T
}

// QuartileOutliers finds the mild and extreme outliers of a slice
// of any numeric type, with the same fence definitions (1.5 and 3
// times the interquartile range) and error semantics as the root
// package.
func QuartileOutliers[T Number](input []T) (Outliers[T], error) {
	o, err := stats.QuartileOutliers(toF64(input))
	if err != nil {
		return Outliers[T]{}, err
	}
	return Outliers[T]{
		Mild:    fromF64[T](o.Mild),
		Extreme: fromF64[T](o.Extreme),
	}, nil
}
