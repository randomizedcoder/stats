package gen

import (
	"math"

	"github.com/montanaflynn/stats"
)

// Winsorize limits the effect of outliers in a slice of any numeric
// type by clamping a fraction of the smallest and largest values,
// matching the root package and scipy.stats.mstats.winsorize with
// symmetric limits.
//
// The percent parameter is the fraction clamped in each tail and
// must be in the range [0, 0.5). With k = floor(len(input) *
// percent), values below the k-th smallest value are set to it and
// values above the k-th largest value are set to it. The returned
// slice preserves the original element order and a percent of zero
// returns a copy of the input.
func Winsorize[T Number](input []T, percent float64) ([]T, error) {
	l := len(input)
	if l == 0 {
		return nil, stats.ErrEmptyInput
	}

	// Reject percents outside [0, 0.5) including NaN
	if !(percent >= 0 && percent < 0.5) {
		return nil, stats.ErrBounds
	}

	sorted := sortedCopy(input)

	// Number of elements clamped in each tail
	k := int(math.Floor(float64(l) * percent))
	lower := sorted[k]
	upper := sorted[l-1-k]

	output := make([]T, l)
	copy(output, input)
	for i, v := range output {
		if v < lower {
			output[i] = lower
		} else if v > upper {
			output[i] = upper
		}
	}

	return output, nil
}
