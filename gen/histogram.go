package gen

import "github.com/montanaflynn/stats"

// Histogram calculates the histogram of a slice of any numeric type
// using the given number of equal-width bins over [min, max],
// returning the count of values in each bin along with the bins+1
// bin edges of type T. Semantics match the root package: bins are
// half-open [edges[i], edges[i+1]) except the last which also
// includes the maximum, all-equal inputs expand the range by 0.5
// like numpy, and a NaN input is ErrNaN.
func Histogram[T Number](input []T, bins int) ([]int, []T, error) {
	counts, edges, err := stats.Histogram(toF64(input), bins)
	if err != nil {
		return nil, nil, err
	}
	return counts, fromF64[T](edges), nil
}
