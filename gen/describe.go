package gen

import (
	"fmt"

	"github.com/montanaflynn/stats"
)

// DescriptionPercentile specifies one percentile computed by
// Describe, mirroring the root package's unexported struct (exported
// here because Description[T] exposes it).
type DescriptionPercentile[T Number] struct {
	Percentile float64
	Value      T
}

// Description holds the descriptive statistics of a dataset of
// type T, mirroring the root package's Description.
type Description[T Number] struct {
	Count                  int
	Mean                   T
	Std                    T
	Max                    T
	Min                    T
	Range                  T
	DescriptionPercentiles []DescriptionPercentile[T]
	AllowedNaN             bool
}

// Describe generates descriptive statistics about a dataset of any
// numeric type, like pandas.describe(). On error paths (empty input
// with allowNaN false aside) the T fields hold zero values where the
// root package holds NaN — the package-wide, documented deviation;
// with allowNaN the percentile entries keep the same
// err == nil || allowNaN admission as root.
//
// The percentiles are read from one sorted copy of the data; each
// has exactly the value the delegated Percentile call returns.
func Describe[T Number](input []T, allowNaN bool, percentiles *[]float64) (*Description[T], error) {
	description, err := describeScalars(input, allowNaN)
	if err != nil || percentiles == nil || len(*percentiles) == 0 {
		return description, err
	}

	// One conversion, one copy and one sort serve every requested
	// percentile, where a percentile function called per percentile
	// repeats all three.
	c, hasNaN := sortedPercentileImage(input)
	description.DescriptionPercentiles = make([]DescriptionPercentile[T], 0, len(*percentiles))
	for _, percentile := range *percentiles {
		value, err := percentileOfSorted(c, hasNaN, percentile)
		if err != nil {
			if !allowNaN {
				continue
			}
			// An invalid percent keeps its entry with the zero value
			// under allowNaN, as the delegated call's zero T does.
			var zero T
			description.DescriptionPercentiles = append(
				description.DescriptionPercentiles,
				DescriptionPercentile[T]{Percentile: percentile, Value: zero},
			)
			continue
		}
		description.DescriptionPercentiles = append(
			description.DescriptionPercentiles,
			DescriptionPercentile[T]{Percentile: percentile, Value: T(value)},
		)
	}

	return description, nil
}

// DescribePercentileFunc is Describe with a caller-supplied
// percentile function, which operates on the original T data (not
// the converted float64 kernel input) and is called once for every
// requested percentile.
func DescribePercentileFunc[T Number](input []T, allowNaN bool, percentiles *[]float64, percentileFunc func([]T, float64) (T, error)) (*Description[T], error) {
	description, err := describeScalars(input, allowNaN)
	if err != nil {
		return description, err
	}

	if percentiles != nil {
		for _, percentile := range *percentiles {
			if value, err := percentileFunc(input, percentile); err == nil || allowNaN {
				description.DescriptionPercentiles = append(
					description.DescriptionPercentiles,
					DescriptionPercentile[T]{Percentile: percentile, Value: value},
				)
			}
		}
	}

	return description, nil
}

// describeScalars fills the count, the NaN permission and the five
// summary statistics every description carries, leaving the
// percentiles to the caller.
func describeScalars[T Number](input []T, allowNaN bool) (*Description[T], error) {
	var description Description[T]
	description.AllowedNaN = allowNaN
	description.Count = len(input)

	if description.Count == 0 && !allowNaN {
		return &description, stats.ErrEmptyInput
	}

	// Mirror root's disregard of these errors: they cannot occur
	// with a non-empty input that has no NaN (and with allowNaN the
	// values are whatever the kernel produced).
	description.Std, _ = StandardDeviation(input)
	description.Max, _ = Max(input)
	description.Min, _ = Min(input)
	description.Range, _ = Range(input)
	description.Mean, _ = Mean(input)

	return &description, nil
}

// String represents the Description in a string format with the
// specified number of decimals, byte-identical to the root
// package's layout. Fields widen to float64 for formatting, since
// the %f verb is undefined for integers.
func (d *Description[T]) String(decimals int) string {
	var str string

	str += fmt.Sprintf("count\t%d\n", d.Count)
	str += fmt.Sprintf("mean\t%.*f\n", decimals, float64(d.Mean))
	str += fmt.Sprintf("std\t%.*f\n", decimals, float64(d.Std))
	str += fmt.Sprintf("max\t%.*f\n", decimals, float64(d.Max))
	str += fmt.Sprintf("min\t%.*f\n", decimals, float64(d.Min))
	str += fmt.Sprintf("range\t%.*f\n", decimals, float64(d.Range))
	for _, percentile := range d.DescriptionPercentiles {
		str += fmt.Sprintf("%.2f%%\t%.*f\n", percentile.Percentile, decimals, float64(percentile.Value))
	}
	str += fmt.Sprintf("NaN OK\t%t", d.AllowedNaN)
	return str
}
