package gen_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// describeReference is the straightforward Describe: every requested
// percentile through gen.Percentile on its own, each call converting,
// scanning, copying and sorting the data again. It is the oracle's
// ground truth for the one-sort path (design-perf §5.2) and stays
// here as long as that path exists.
func describeReference[T gen.Number](input []T, allowNaN bool, percentiles []float64) *gen.Description[T] {
	var d gen.Description[T]
	d.AllowedNaN = allowNaN
	d.Count = len(input)
	if d.Count == 0 && !allowNaN {
		return &d
	}
	d.Std, _ = gen.StandardDeviation(input)
	d.Max, _ = gen.Max(input)
	d.Min, _ = gen.Min(input)
	d.Range, _ = gen.Range(input)
	d.Mean, _ = gen.Mean(input)
	for _, p := range percentiles {
		if v, err := gen.Percentile[T](input, p); err == nil || allowNaN {
			d.DescriptionPercentiles = append(d.DescriptionPercentiles, gen.DescriptionPercentile[T]{Percentile: p, Value: v})
		}
	}
	return &d
}

// describeEqual compares two descriptions the way the oracle needs:
// every field, percentiles in order, bitwise for float values, and
// the nil-ness of the percentile slice (a caller can observe it).
func describeEqual[T gen.Number](a, b *gen.Description[T]) bool {
	if a.Count != b.Count || a.AllowedNaN != b.AllowedNaN ||
		!oracleEqual(a.Std, b.Std) || !oracleEqual(a.Max, b.Max) || !oracleEqual(a.Min, b.Min) ||
		!oracleEqual(a.Range, b.Range) || !oracleEqual(a.Mean, b.Mean) {
		return false
	}
	if (a.DescriptionPercentiles == nil) != (b.DescriptionPercentiles == nil) {
		return false
	}
	return slices.EqualFunc(a.DescriptionPercentiles, b.DescriptionPercentiles,
		func(x, y gen.DescriptionPercentile[T]) bool {
			// A caller may request a NaN percent; compare the request bitwise too.
			return math.Float64bits(x.Percentile) == math.Float64bits(y.Percentile) && oracleEqual(x.Value, y.Value)
		})
}

// TestDescribeReferenceIsTheCurrentBehaviour pins the reference to
// the implementation before the one-sort path exists, so that any
// later disagreement is the new path's doing.
func TestDescribeReferenceIsTheCurrentBehaviour(t *testing.T) {
	negZero := math.Copysign(0, -1)
	nanA, nanB := nans[float64]()
	cases := []struct {
		description string
		input       []float64
		allowNaN    bool
		percentiles []float64
	}{
		{"no percentiles requested leaves the slice nil", []float64{3, 1, 2}, false, nil},
		{"an empty percentile list leaves the slice nil", []float64{3, 1, 2}, false, []float64{}},
		{"one percentile at each bound", []float64{5, 1, 9, 3}, false, []float64{0, 100}},
		{"signed zeros keep the sorted order's zero at percent 0", []float64{negZero, 0, negZero}, false, []float64{0, 50, 100}},
		{"a NaN is returned as the value when NaNs are not allowed", []float64{1, nanA, 3}, false, []float64{50}},
		{"a NaN is returned as the value when NaNs are allowed", []float64{1, nanA, 3}, true, []float64{25, 50}},
		{"two NaN payloads in one input", []float64{nanB, 2, nanA, 4}, true, []float64{10, 90}},
		{"an infinite difference weights the endpoints", []float64{1, 2, 3, math.Inf(1)}, false, []float64{50, 75, 99}},
		{"a difference overflowing to infinity weights the endpoints", []float64{-math.MaxFloat64, math.MaxFloat64, -math.MaxFloat64}, false, []float64{50}},
		{"an invalid percent is skipped when NaNs are not allowed", []float64{1, 2, 3}, false, []float64{-1, 101, math.NaN(), 50}},
		{"an invalid percent is kept as a zero value when NaNs are allowed", []float64{1, 2, 3}, true, []float64{-1, 101, math.NaN(), 50}},
		{"a single value is every percentile", []float64{7}, false, []float64{0, 12.5, 50, 100}},
		{"a single NaN is every percentile", []float64{nanA}, false, []float64{25, 75}},
		{"empty input with NaNs allowed gives zero values", nil, true, []float64{25, 50}},
		{"duplicated percentiles are all kept", []float64{4, 1, 3, 2}, false, []float64{50, 50, 50}},
		{"an exact rank needs no interpolation", []float64{10, 20, 30, 40}, false, []float64{33.333333333333336, 66.66666666666667}},
		{"all equal values interpolate to themselves", []float64{2, 2, 2, 2, 2}, false, []float64{10, 50, 90}},
		{"extreme magnitudes", []float64{math.Ldexp(1, 1000), -1, math.Ldexp(1, -1000), 0.5}, false, []float64{1, 25, 50, 75, 99}},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			input := slices.Clone(tc.input)
			pcts := slices.Clone(tc.percentiles)
			got, err := gen.Describe[float64](input, tc.allowNaN, &pcts)
			if len(tc.input) == 0 && !tc.allowNaN {
				if !errors.Is(err, stats.ErrEmptyInput) {
					t.Fatalf("empty input err = %v, expected ErrEmptyInput", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Describe: %v", err)
			}
			if want := describeReference(input, tc.allowNaN, tc.percentiles); !describeEqual(got, want) {
				t.Fatalf("Describe = %+v, reference = %+v", got, want)
			}
			if !slices.EqualFunc(input, tc.input, oracleEqual[float64]) {
				t.Fatal("Describe modified its input")
			}
		})
	}
}

type namedF64 float64

func TestDescribeMatchesReferenceRandom(t *testing.T) {
	cases := make([]struct {
		description string
		pattern     string
		expected    string
	}, 0, len(oraclePatterns))
	for _, pattern := range oraclePatterns {
		cases = append(cases, struct {
			description string
			pattern     string
			expected    string
		}{pattern, pattern, "equal to the reference on every percentile list, input unchanged"})
	}
	shapes := [][]float64{
		nil,
		{},
		{50},
		{0, 100},
		{25, 50, 75},
		{25, 50, 75, 90, 95, 99, 2.5, 97.5, 42},
		{-1, 0, 50, 100, 101, math.NaN()},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			checkDescribeRandom[float64](t, tc.pattern, shapes)
			checkDescribeRandom[float32](t, tc.pattern, shapes)
			checkDescribeRandom[namedF64](t, tc.pattern, shapes)
			checkDescribeRandom[int64](t, tc.pattern, shapes)
			checkDescribeRandom[uint32](t, tc.pattern, shapes)
			checkDescribeRandom[namedUint64](t, tc.pattern, shapes)
		})
	}
}

func checkDescribeRandom[T gen.Number](t *testing.T, pattern string, shapes [][]float64) {
	t.Helper()
	r := oracleRng(0x6465736372696265)
	lengths := []int{0, 1, 2, 3, 7, 64, 200}
	for seed := uint64(0); seed < 12; seed++ {
		for trial := 0; trial < 12; trial++ {
			var n int
			if trial < len(lengths) {
				n = lengths[trial]
			} else {
				n = 1 + r.IntN(300)
			}
			input := randomInput[T](seed*100+uint64(trial), n, pattern)
			before := slices.Clone(input)
			percentiles := shapes[r.IntN(len(shapes))]
			allowNaN := r.IntN(2) == 0
			got, err := gen.Describe(input, allowNaN, &percentiles)
			wantErr := error(nil)
			if n == 0 && !allowNaN {
				wantErr = stats.ErrEmptyInput
			}
			if !errors.Is(err, wantErr) {
				t.Fatalf("%s n=%d allowNaN=%v: err = %v, expected %v", typeName[T](), n, allowNaN, err, wantErr)
			}
			if wantErr != nil {
				continue
			}
			if want := describeReference(input, allowNaN, percentiles); !describeEqual(got, want) {
				t.Fatalf("%s n=%d pattern=%s allowNaN=%v percentiles=%v: Describe = %+v, reference = %+v",
					typeName[T](), n, pattern, allowNaN, percentiles, got, want)
			}
			if !slices.EqualFunc(input, before, oracleEqual[T]) {
				t.Fatalf("%s n=%d: Describe modified its input", typeName[T](), n)
			}
		}
	}
}

func TestDescribeRootParityRandom(t *testing.T) {
	// Only valid percents: for an invalid one root keeps a NaN under
	// allowNaN where gen keeps the zero value, the documented deviation
	// pinned by TestDescribeReferenceIsTheCurrentBehaviour.
	r := oracleRng(0x706172697479)
	pcts := []float64{0.001, 5, 25, 50, 75, 95, 100}
	for _, pattern := range oraclePatterns {
		t.Run(pattern, func(t *testing.T) {
			for trial := 0; trial < 40; trial++ {
				n := 1 + r.IntN(200)
				f := randomInput[float64](uint64(trial), n, pattern)
				for _, allowNaN := range []bool{false, true} {
					got, err := gen.Describe[float64](f, allowNaN, &pcts)
					want, wantErr := stats.Describe(f, allowNaN, &pcts)
					if (err == nil) != (wantErr == nil) {
						t.Fatalf("err = %v, root = %v", err, wantErr)
					}
					if err != nil {
						continue
					}
					if got.Count != want.Count || got.AllowedNaN != want.AllowedNaN ||
						math.Float64bits(got.Mean) != math.Float64bits(want.Mean) ||
						math.Float64bits(got.Std) != math.Float64bits(want.Std) ||
						math.Float64bits(got.Max) != math.Float64bits(want.Max) ||
						math.Float64bits(got.Min) != math.Float64bits(want.Min) ||
						math.Float64bits(got.Range) != math.Float64bits(want.Range) ||
						len(got.DescriptionPercentiles) != len(want.DescriptionPercentiles) {
						t.Fatalf("flags differ: %+v vs %+v", got, want)
					}
					for i := range got.DescriptionPercentiles {
						if got.DescriptionPercentiles[i].Percentile != want.DescriptionPercentiles[i].Percentile ||
							math.Float64bits(got.DescriptionPercentiles[i].Value) != math.Float64bits(want.DescriptionPercentiles[i].Value) {
							t.Fatalf("percentile %d: %+v vs %+v", i, got.DescriptionPercentiles[i], want.DescriptionPercentiles[i])
						}
					}
					if got.String(4) != want.String(4) {
						t.Fatalf("String differs:\n%s\nvs\n%s", got.String(4), want.String(4))
					}
				}
			}
		})
	}
}

// TestDescribeAllocationsFollowOneSort pins the structure the one-sort
// path is kept for: however many percentiles are requested, the data
// is put in order once and the entries fit the slice made for them.
// Under the per-percentile path nine percentiles made nine copies.
func TestDescribeAllocationsFollowOneSort(t *testing.T) {
	none := []float64{}
	one := []float64{50}
	nine := []float64{25, 50, 75, 90, 95, 99, 2.5, 97.5, 42}
	cases := []struct {
		description string
		allocs      func(percentiles []float64) float64
		compared    []float64
		expected    int
	}{
		{"float64: nine percentiles add one copy and one entry slice over none", describeAllocs[float64], none, 2},
		{"float32: nine percentiles add one image and one entry slice over none", describeAllocs[float32], none, 2},
		{"int64: nine percentiles add one image and one entry slice over none", describeAllocs[int64], none, 2},
		{"uint32: nine percentiles add one image and one entry slice over none", describeAllocs[uint32], none, 2},
		{"named uint64: nine percentiles add one image and one entry slice over none", describeAllocs[namedUint64], none, 2},
		{"float64: nine percentiles cost no more than one", describeAllocs[float64], one, 0},
		{"uint32: nine percentiles cost no more than one", describeAllocs[uint32], one, 0},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			got := int(tc.allocs(nine) - tc.allocs(tc.compared))
			if got > tc.expected {
				t.Fatalf("nine percentiles cost %d allocations more than the comparison list, expected at most %d", got, tc.expected)
			}
		})
	}
}

func describeAllocs[T gen.Number](percentiles []float64) float64 {
	data := randomInput[T](0x616c6c6f63, 64, "random")
	return testing.AllocsPerRun(200, func() {
		if _, err := gen.Describe(data, false, &percentiles); err != nil {
			panic(err)
		}
	})
}
