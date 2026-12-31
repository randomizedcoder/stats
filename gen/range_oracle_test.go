package gen_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// rangeReference is the straightforward Range: Max, then Min, each a
// full pass. It is the oracle's ground truth for the one-pass path
// (design-perf §5.5) and stays here as long as that path exists.
func rangeReference[T gen.Number](input []T) (T, error) {
	max, err := gen.Max(input)
	if err != nil {
		var zero T
		return zero, err
	}
	min, _ := gen.Min(input)
	return max - min, nil
}

func TestRangeMatchesReference(t *testing.T) {
	negZero := math.Copysign(0, -1)
	nanA, nanB := nans[float64]()
	cases := []struct {
		description string
		input       []float64
	}{
		{"empty", nil},
		{"a single value", []float64{4.5}},
		{"two values", []float64{3, -7}},
		{"all equal", []float64{2, 2, 2, 2}},
		{"the positive zero first", []float64{0, negZero, 0}},
		{"the negative zero first", []float64{negZero, 0, negZero}},
		{"one NaN's own payload", []float64{1, nanA, 3}},
		{"the first of two NaN payloads", []float64{1, nanB, nanA, 3}},
		{"a NaN first", []float64{nanA, 1, 2}},
		{"a NaN last", []float64{1, 2, nanB}},
		{"both infinities", []float64{math.Inf(-1), 0, math.Inf(1)}},
		{"only positive infinity", []float64{1, math.Inf(1)}},
		{"only negative infinity", []float64{math.Inf(-1), 1}},
		{"extreme magnitudes", []float64{math.Ldexp(1, 1023), -1, math.Ldexp(1, -1074)}},
		{"decreasing", []float64{5, 4, 3, 2, 1}},
		{"increasing", []float64{-5, -4, -3, -2, -1}},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			input := slices.Clone(tc.input)
			got, err := gen.Range(input)
			want, wantErr := rangeReference(tc.input)
			if (err == nil) != (wantErr == nil) || (err != nil && !errors.Is(err, wantErr)) {
				t.Fatalf("err = %v, reference = %v", err, wantErr)
			}
			if err != nil {
				if !errors.Is(err, stats.ErrEmptyInput) {
					t.Fatalf("empty err = %v, expected ErrEmptyInput", err)
				}
				return
			}
			if !oracleEqual(got, want) {
				t.Fatalf("Range = %#x, reference = %#x", math.Float64bits(got), math.Float64bits(want))
			}
			if !slices.EqualFunc(input, tc.input, oracleEqual[float64]) {
				t.Fatal("Range modified its input")
			}
		})
	}
}

func TestRangeMatchesReferenceRandom(t *testing.T) {
	for _, pattern := range oraclePatterns {
		t.Run(pattern, func(t *testing.T) {
			checkRangeRandom[float64](t, pattern)
			checkRangeRandom[float32](t, pattern)
			checkRangeRandom[int64](t, pattern)
			checkRangeRandom[int32](t, pattern)
			checkRangeRandom[int8](t, pattern)
			checkRangeRandom[uint32](t, pattern)
			checkRangeRandom[uint8](t, pattern)
			checkRangeRandom[namedUint64](t, pattern)
		})
	}
}

func checkRangeRandom[T gen.Number](t *testing.T, pattern string) {
	t.Helper()
	r := oracleRng(0x72616e6765)
	lengths := []int{0, 1, 2, 3, 7, 64, 200}
	for seed := uint64(0); seed < 8; seed++ {
		for trial := 0; trial < 12; trial++ {
			var n int
			if trial < len(lengths) {
				n = lengths[trial]
			} else {
				n = 1 + r.IntN(300)
			}
			input := randomInput[T](seed*100+uint64(trial), n, pattern)
			before := slices.Clone(input)
			got, err := gen.Range(input)
			want, wantErr := rangeReference(input)
			if (err == nil) != (wantErr == nil) || (err != nil && !errors.Is(err, wantErr)) {
				t.Fatalf("%s n=%d: err = %v, reference = %v", typeName[T](), n, err, wantErr)
			}
			if err != nil {
				continue
			}
			if !oracleEqual(got, want) {
				t.Fatalf("%s n=%d pattern=%s: Range = %v, reference = %v", typeName[T](), n, pattern, got, want)
			}
			if !slices.EqualFunc(input, before, oracleEqual[T]) {
				t.Fatalf("%s n=%d: Range modified its input", typeName[T](), n)
			}
		}
	}
}
