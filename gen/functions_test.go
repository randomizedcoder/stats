package gen_test

import (
	"errors"
	"math"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Tables are authored in float64 canonical form with inputs that are
// representable in every numeric type (integers, and fractions only
// where the truncation rule is the point of the row). floatOnly rows
// carry values no integer type can represent (NaN, infinities) and
// run on float types only.

type scalarCase struct {
	description string
	input       []float64
	expected    float64
	expectedErr error
	nan         bool // expected value is NaN; expected is ignored
	floatOnly   bool // inputs not representable in integer types
	signedOnly  bool // inputs negative: not representable in unsigned types
}

func toSlice[T gen.Number](in []float64) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}

// isFloat mirrors gen's NaN probe: only a float type can hold a value
// unequal to itself. It keeps the test tables type-aware without
// exporting the helper.
func isFloat[T gen.Number]() bool {
	var probe = T(math.NaN())
	return probe != probe
}

// isUnsigned mirrors gen's wraparound probe: for every unsigned
// width 0-1 wraps above 0.
func isUnsigned[T gen.Number]() bool {
	var z T
	return z-1 > z
}

// runScalarCases applies one table to type T, with the package's
// rounding rule for expected values: exact for float64, one rounding
// for float32, truncation toward zero for integers.
func runScalarCases[T gen.Number](t *testing.T, fnName string, cases []scalarCase, fn func([]T) (T, error)) {
	t.Helper()
	for _, tc := range cases {
		if tc.floatOnly && !isFloat[T]() {
			continue
		}
		if tc.signedOnly && isUnsigned[T]() {
			continue
		}
		got, err := fn(toSlice[T](tc.input))
		if tc.expectedErr != nil {
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("%s[%s] err = %v, expected %v", fnName, tc.description, err, tc.expectedErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s[%s] unexpected error: %v", fnName, tc.description, err)
			continue
		}
		if tc.nan {
			if got == got {
				t.Errorf("%s[%s] = %v, expected NaN", fnName, tc.description, got)
			}
			continue
		}
		if got != T(tc.expected) {
			t.Errorf("%s[%s] = %v, expected %v", fnName, tc.description, got, tc.expected)
		}
	}
}

// runIndexCases runs index-valued tables (ArgMin/ArgMax): the
// expected index is the same for every type, so no rounding rule
// applies.
func runIndexCases[T gen.Number](t *testing.T, fnName string, cases []scalarCase, fn func([]T) (int, error)) {
	t.Helper()
	for _, tc := range cases {
		if tc.floatOnly && !isFloat[T]() {
			continue
		}
		if tc.signedOnly && isUnsigned[T]() {
			continue
		}
		got, err := fn(toSlice[T](tc.input))
		if tc.expectedErr != nil {
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("%s[%s] err = %v, expected %v", fnName, tc.description, err, tc.expectedErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s[%s] unexpected error: %v", fnName, tc.description, err)
			continue
		}
		if got != int(tc.expected) {
			t.Errorf("%s[%s] = %d, expected %d", fnName, tc.description, got, int(tc.expected))
		}
	}
}

func TestMin(t *testing.T) {
	cases := []scalarCase{
		{"positive: mixed values", []float64{3, 1, 2}, 1, nil, false, false, false},
		{"positive: descending", []float64{5, 4, 3, 2, 1}, 1, nil, false, false, false},
		{"negative: all negative", []float64{-3, -1, -2}, -3, nil, false, false, true},
		{"boundary: single value", []float64{42}, 42, nil, false, false, false},
		{"boundary: all equal", []float64{7, 7, 7}, 7, nil, false, false, false},
		{"corner: empty input errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN returns NaN", []float64{1, math.NaN(), 3}, 0, nil, true, true, false},
		{"corner: NaN first", []float64{math.NaN(), 2}, 0, nil, true, true, false},
		{"corner: -Inf is lowest", []float64{1, math.Inf(-1), 3}, math.Inf(-1), nil, false, true, false},
	}
	runScalarCases[float64](t, "Min", cases, gen.Min[float64])
	runScalarCases[float32](t, "Min", cases, gen.Min[float32])
	runScalarCases[int8](t, "Min", cases, gen.Min[int8])
	runScalarCases[int32](t, "Min", cases, gen.Min[int32])
	runScalarCases[int64](t, "Min", cases, gen.Min[int64])
	runScalarCases[uint8](t, "Min", cases, gen.Min[uint8])
	runScalarCases[uint32](t, "Min", cases, gen.Min[uint32])
	runScalarCases[uint64](t, "Min", cases, gen.Min[uint64])
}

func TestMax(t *testing.T) {
	cases := []scalarCase{
		{"positive: mixed values", []float64{3, 1, 2}, 3, nil, false, false, false},
		{"positive: ascending", []float64{1, 2, 3, 4}, 4, nil, false, false, false},
		{"negative: all negative", []float64{-3, -1, -2}, -1, nil, false, false, true},
		{"boundary: single value", []float64{42}, 42, nil, false, false, false},
		{"boundary: all equal", []float64{7, 7, 7}, 7, nil, false, false, false},
		{"corner: empty input errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN returns NaN", []float64{1, math.NaN(), 3}, 0, nil, true, true, false},
		{"corner: NaN last", []float64{1, 3, math.NaN()}, 0, nil, true, true, false},
		{"corner: +Inf is highest", []float64{1, math.Inf(1), 3}, math.Inf(1), nil, false, true, false},
	}
	runScalarCases[float64](t, "Max", cases, gen.Max[float64])
	runScalarCases[float32](t, "Max", cases, gen.Max[float32])
	runScalarCases[int8](t, "Max", cases, gen.Max[int8])
	runScalarCases[int32](t, "Max", cases, gen.Max[int32])
	runScalarCases[int64](t, "Max", cases, gen.Max[int64])
	runScalarCases[uint8](t, "Max", cases, gen.Max[uint8])
	runScalarCases[uint32](t, "Max", cases, gen.Max[uint32])
	runScalarCases[uint64](t, "Max", cases, gen.Max[uint64])
}

func TestArgMin(t *testing.T) {
	cases := []scalarCase{
		{"positive: lowest first", []float64{1, 2, 3}, 0, nil, false, false, false},
		{"positive: lowest last", []float64{2, 3, 1}, 2, nil, false, false, false},
		{"boundary: first occurrence on ties", []float64{2, 1, 1}, 1, nil, false, false, false},
		{"boundary: single value", []float64{9}, 0, nil, false, false, false},
		{"corner: empty input errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN is lowest, its index returned", []float64{1, math.NaN(), 0}, 1, nil, false, true, false},
	}
	runIndexCases[float64](t, "ArgMin", cases, gen.ArgMin[float64])
	runIndexCases[int8](t, "ArgMin", cases, gen.ArgMin[int8])
	runIndexCases[int32](t, "ArgMin", cases, gen.ArgMin[int32])
	runIndexCases[uint8](t, "ArgMin", cases, gen.ArgMin[uint8])
	runIndexCases[uint32](t, "ArgMin", cases, gen.ArgMin[uint32])
}

func TestArgMax(t *testing.T) {
	cases := []scalarCase{
		{"positive: highest last", []float64{1, 2, 3}, 2, nil, false, false, false},
		{"positive: highest first", []float64{3, 2, 1}, 0, nil, false, false, false},
		{"boundary: first occurrence on ties", []float64{1, 3, 3}, 1, nil, false, false, false},
		{"boundary: single value", []float64{9}, 0, nil, false, false, false},
		{"corner: empty input errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN is highest, its index returned", []float64{0, math.NaN(), 1}, 1, nil, false, true, false},
	}
	runIndexCases[float64](t, "ArgMax", cases, gen.ArgMax[float64])
	runIndexCases[int8](t, "ArgMax", cases, gen.ArgMax[int8])
	runIndexCases[int32](t, "ArgMax", cases, gen.ArgMax[int32])
	runIndexCases[uint8](t, "ArgMax", cases, gen.ArgMax[uint8])
	runIndexCases[uint32](t, "ArgMax", cases, gen.ArgMax[uint32])
}

func TestSum(t *testing.T) {
	cases := []scalarCase{
		{"positive: mixed values", []float64{1, 2, 3}, 6, nil, false, false, false},
		{"positive: with negatives", []float64{-1, 1, 2}, 2, nil, false, false, true},
		{"boundary: single value", []float64{42}, 42, nil, false, false, false},
		{"boundary: zeros", []float64{0, 0, 0}, 0, nil, false, false, false},
		{"corner: empty input errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN propagates naturally", []float64{1, math.NaN(), 3}, 0, nil, true, true, false},
	}
	runScalarCases[float64](t, "Sum", cases, gen.Sum[float64])
	runScalarCases[float32](t, "Sum", cases, gen.Sum[float32])
	runScalarCases[int8](t, "Sum", cases, gen.Sum[int8])
	runScalarCases[int32](t, "Sum", cases, gen.Sum[int32])
	runScalarCases[int64](t, "Sum", cases, gen.Sum[int64])
	runScalarCases[uint8](t, "Sum", cases, gen.Sum[uint8])
	runScalarCases[uint32](t, "Sum", cases, gen.Sum[uint32])
	runScalarCases[uint64](t, "Sum", cases, gen.Sum[uint64])
}

func TestMedian(t *testing.T) {
	cases := []scalarCase{
		{"positive: odd length", []float64{5, 3, 1, 2, 4}, 3, nil, false, false, false},
		{"positive: even length halves to .5", []float64{1, 2, 3, 4}, 2.5, nil, false, false, false},
		{"positive: even length truncates toward zero in ints", []float64{1, 2}, 1.5, nil, false, false, false},
		{"negative: midpoint of negatives", []float64{-4, -3}, -3.5, nil, false, false, true},
		{"boundary: single value", []float64{42}, 42, nil, false, false, false},
		{"boundary: two equal", []float64{7, 7}, 7, nil, false, false, false},
		{"corner: empty input errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN means NaN", []float64{1, math.NaN(), 3}, 0, nil, true, true, false},
		{"corner: even length with NaN", []float64{1, 2, math.NaN(), 4}, 0, nil, true, true, false},
	}
	runScalarCases[float64](t, "Median", cases, gen.Median[float64])
	runScalarCases[float32](t, "Median", cases, gen.Median[float32])
	runScalarCases[int8](t, "Median", cases, gen.Median[int8])
	runScalarCases[int32](t, "Median", cases, gen.Median[int32])
	runScalarCases[int64](t, "Median", cases, gen.Median[int64])
	runScalarCases[uint8](t, "Median", cases, gen.Median[uint8])
	runScalarCases[uint32](t, "Median", cases, gen.Median[uint32])
	runScalarCases[uint64](t, "Median", cases, gen.Median[uint64])
}

type sliceCase struct {
	description string
	input       []float64
	expected    []float64
	expectedErr error
	floatOnly   bool
	signedOnly  bool
}

func TestMode(t *testing.T) {
	cases := []sliceCase{
		{"positive: single mode", []float64{5, 3, 3, 1, 2}, []float64{3}, nil, false, false},
		{"positive: bimodal tie", []float64{1, 1, 2, 2, 3}, []float64{1, 2}, nil, false, false},
		{"positive: trimodal fully tied yields empty", []float64{1, 1, 2, 2, 3, 3}, []float64{}, nil, false, false},
		{"boundary: single value", []float64{42}, []float64{42}, nil, false, false},
		{"boundary: all equal", []float64{7, 7, 7}, []float64{7}, nil, false, false},
		{"corner: all distinct yields empty", []float64{1, 2, 3, 4}, []float64{}, nil, false, false},
		{"corner: two distinct yield empty", []float64{1, 2}, []float64{}, nil, false, false},
		{"corner: empty input errors", nil, nil, stats.ErrEmptyInput, false, false},
	}
	runModeCases[float64](t, "Mode", cases, gen.Mode[float64])
	runModeCases[float32](t, "Mode", cases, gen.Mode[float32])
	runModeCases[int8](t, "Mode", cases, gen.Mode[int8])
	runModeCases[int32](t, "Mode", cases, gen.Mode[int32])
	runModeCases[int64](t, "Mode", cases, gen.Mode[int64])
	runModeCases[uint8](t, "Mode", cases, gen.Mode[uint8])
	runModeCases[uint32](t, "Mode", cases, gen.Mode[uint32])
	runModeCases[uint64](t, "Mode", cases, gen.Mode[uint64])
}

func runModeCases[T gen.Number](t *testing.T, fnName string, cases []sliceCase, fn func([]T) ([]T, error)) {
	t.Helper()
	for _, tc := range cases {
		if tc.floatOnly && !isFloat[T]() {
			continue
		}
		if tc.signedOnly && isUnsigned[T]() {
			continue
		}
		got, err := fn(toSlice[T](tc.input))
		if tc.expectedErr != nil {
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("%s[%s] err = %v, expected %v", fnName, tc.description, err, tc.expectedErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s[%s] unexpected error: %v", fnName, tc.description, err)
			continue
		}
		want := toSlice[T](tc.expected)
		if len(got) != len(want) {
			t.Errorf("%s[%s] = %v, expected %v", fnName, tc.description, got, want)
			continue
		}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("%s[%s][%d] = %v, expected %v", fnName, tc.description, i, got[i], want[i])
			}
		}
	}
}
