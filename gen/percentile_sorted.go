package gen

import (
	"math"
	"slices"
	"sort"

	"github.com/montanaflynn/stats"
)

// sortedPercentileImage returns the sorted float64 image of input:
// the array the root package's Percentile copies and sorts on every
// call, built once so that each of several percentiles can be read
// from it. It also reports whether the data holds a NaN. The result
// belongs to the caller and never aliases the input.
func sortedPercentileImage[T Number](input []T) ([]float64, bool) {
	image := toF64(input)
	// toF64 returns the input itself for []float64, and the sort
	// must not reach the caller's slice. Every other type gets a
	// fresh image that can be sorted where it is.
	if _, aliases := any(input).([]float64); aliases {
		image = slices.Clone(image)
	}
	// The root package's own sort (sortedCopy), so that equal values
	// such as the two signed zeros come out in the same order and
	// every percentile read here has the same bits as the delegated
	// call would produce.
	sort.Float64s(image)
	for _, v := range image {
		if math.IsNaN(v) {
			return image, true
		}
	}
	return image, false
}

// percentileOfSorted is the root package's Percentile on data that
// is already sorted: the same bounds checks, rank and interpolation,
// expression for expression, so a percentile read from one shared
// sort equals the one a call that sorts per percentile returns.
// c is the sorted float64 image of the input.
func percentileOfSorted(c []float64, hasNaN bool, percent float64) (percentile float64, err error) {
	length := len(c)
	if length == 0 {
		return math.NaN(), stats.EmptyInputErr
	}

	if math.IsNaN(percent) || percent <= 0 || percent > 100 {
		return math.NaN(), stats.BoundsErr
	}

	// A single value is its own percentile for every valid percent,
	// and must stay after the bounds check so invalid percents are
	// rejected at every length.
	if length == 1 {
		return c[0], nil
	}

	// A percentile of data holding a NaN is NaN.
	if hasNaN {
		return math.NaN(), nil
	}

	// Use the standard linear interpolation method:
	// rank = (percent / 100) * (n - 1)
	// result = c[k] + f * (c[k+1] - c[k]), or c[k] for an exact rank or
	// when c[k] and c[k+1] are equal
	rank := (percent / 100) * float64(length-1)
	k := int(rank)
	f := rank - float64(k)

	if k+1 < length && f != 0 && c[k+1] != c[k] {
		delta := c[k+1] - c[k]
		if math.IsInf(delta, 1) {
			// Weight the endpoints separately when their difference is
			// infinite, from overflow or from an infinite endpoint.
			percentile = (1-f)*c[k] + f*c[k+1]
		} else {
			percentile = c[k] + f*delta
		}
	} else {
		percentile = c[k]
	}

	return percentile, nil
}
