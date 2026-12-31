package gen

import (
	"math"

	"github.com/montanaflynn/stats"
)

// PercentileNearestRank returns the input value closest to the
// given percentile using the nearest-rank method, so the result is
// always an exact data value of T. The percent must be in [0, 100]
// or ErrBounds is returned; NaN percent is also an error. A slice
// containing a floating NaN yields NaN, like the root package. An
// empty slice is an error.
func PercentileNearestRank[T Number](input []T, percent float64) (T, error) {
	il := len(input)
	if il == 0 {
		var zero T
		return zero, stats.ErrEmptyInput
	}
	if math.IsNaN(percent) || percent < 0 || percent > 100 {
		var zero T
		return zero, stats.ErrBounds
	}

	// Sorting places a NaN below every number, so it has no rank
	if hasNaN(input) {
		return nanOf[T](), nil
	}

	c := sortedCopy(input)

	// Return the last item
	if percent == 100.0 {
		return c[il-1], nil
	}

	// Find the ordinal rank, ceil(n * percent / 100). The product rounds,
	// so a rank that is exactly an integer can land just above it: 64.4%
	// of 250 is 161, but the product comes out a few ulps over and gave
	// 162. Lowering it by 4 ulps absorbs that, as PercentileWeighted does.
	or := int(math.Ceil(float64(il) * percent / 100 * (1 - 4*0x1p-52)))

	// Return the item that is in the place of the ordinal rank
	if or == 0 {
		return c[0], nil
	}
	return c[or-1], nil
}
