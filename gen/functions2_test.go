package gen_test

import (
	"errors"
	"math"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Tables for the WP4 functions, same conventions as functions_test.go:
// float64 canonical form, floatOnly/signedOnly representability flags.

// runSliceCases drives a slice-valued table through type T with the
// package rounding rule (exact for floats, truncation toward zero
// for integers).
func runSliceCases[T gen.Number](t *testing.T, fnName string, cases []sliceCase, fn func([]T) ([]T, error)) {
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
		if !sliceEqualNaN(got, want) {
			t.Errorf("%s[%s] = %v, expected %v", fnName, tc.description, got, want)
		}
	}
}

// sliceEqualNaN is slices.Equal with two NaNs counting as equal;
// NaN payloads are not contractual.
func sliceEqualNaN[T gen.Number](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] && (a[i] == a[i] || b[i] == b[i]) {
			return false
		}
	}
	return true
}

func TestCumulativeSum(t *testing.T) {
	cases := []sliceCase{
		{"positive: growing", []float64{1, 2, 3}, []float64{1, 3, 6}, nil, false, false},
		{"positive: with negatives", []float64{-1, 2, 3}, []float64{-1, 1, 4}, nil, false, true},
		{"boundary: single value", []float64{42}, []float64{42}, nil, false, false},
		{"boundary: zeros", []float64{0, 0}, []float64{0, 0}, nil, false, false},
		{"corner: empty input errors", nil, nil, stats.ErrEmptyInput, false, false},
		{"corner: NaN sticks onward", []float64{1, math.NaN(), 3}, []float64{1, math.NaN(), math.NaN()}, nil, true, false},
	}
	runSliceCases[float64](t, "CumulativeSum", cases, gen.CumulativeSum[float64])
	runSliceCases[float32](t, "CumulativeSum", cases, gen.CumulativeSum[float32])
	runSliceCases[int8](t, "CumulativeSum", cases, gen.CumulativeSum[int8])
	runSliceCases[int32](t, "CumulativeSum", cases, gen.CumulativeSum[int32])
	runSliceCases[int64](t, "CumulativeSum", cases, gen.CumulativeSum[int64])
	runSliceCases[uint8](t, "CumulativeSum", cases, gen.CumulativeSum[uint8])
	runSliceCases[uint32](t, "CumulativeSum", cases, gen.CumulativeSum[uint32])
	runSliceCases[uint64](t, "CumulativeSum", cases, gen.CumulativeSum[uint64])
}

func TestCumulativeProduct(t *testing.T) {
	cases := []sliceCase{
		{"positive: growing", []float64{1, 2, 3}, []float64{1, 2, 6}, nil, false, false},
		{"boundary: single value", []float64{7}, []float64{7}, nil, false, false},
		{"boundary: zero sticks onward", []float64{2, 0, 5}, []float64{2, 0, 0}, nil, false, false},
		{"corner: empty input errors", nil, nil, stats.ErrEmptyInput, false, false},
		{"corner: NaN sticks onward", []float64{1, math.NaN(), 3}, []float64{1, math.NaN(), math.NaN()}, nil, true, false},
	}
	runSliceCases[float64](t, "CumulativeProduct", cases, gen.CumulativeProduct[float64])
	runSliceCases[float32](t, "CumulativeProduct", cases, gen.CumulativeProduct[float32])
	runSliceCases[int8](t, "CumulativeProduct", cases, gen.CumulativeProduct[int8])
	runSliceCases[int32](t, "CumulativeProduct", cases, gen.CumulativeProduct[int32])
	runSliceCases[int64](t, "CumulativeProduct", cases, gen.CumulativeProduct[int64])
	runSliceCases[uint8](t, "CumulativeProduct", cases, gen.CumulativeProduct[uint8])
	runSliceCases[uint32](t, "CumulativeProduct", cases, gen.CumulativeProduct[uint32])
	runSliceCases[uint64](t, "CumulativeProduct", cases, gen.CumulativeProduct[uint64])
}

func TestCumulativeMin(t *testing.T) {
	cases := []sliceCase{
		{"positive: drops and holds", []float64{3, 1, 2}, []float64{3, 1, 1}, nil, false, false},
		{"boundary: single value", []float64{42}, []float64{42}, nil, false, false},
		{"boundary: ascending holds", []float64{1, 2, 3}, []float64{1, 1, 1}, nil, false, false},
		{"corner: empty input errors", nil, nil, stats.ErrEmptyInput, false, false},
		{"corner: NaN sticks onward", []float64{1, math.NaN(), 3}, []float64{1, math.NaN(), math.NaN()}, nil, true, false},
	}
	runSliceCases[float64](t, "CumulativeMin", cases, gen.CumulativeMin[float64])
	runSliceCases[float32](t, "CumulativeMin", cases, gen.CumulativeMin[float32])
	runSliceCases[int8](t, "CumulativeMin", cases, gen.CumulativeMin[int8])
	runSliceCases[int32](t, "CumulativeMin", cases, gen.CumulativeMin[int32])
	runSliceCases[int64](t, "CumulativeMin", cases, gen.CumulativeMin[int64])
	runSliceCases[uint8](t, "CumulativeMin", cases, gen.CumulativeMin[uint8])
	runSliceCases[uint32](t, "CumulativeMin", cases, gen.CumulativeMin[uint32])
	runSliceCases[uint64](t, "CumulativeMin", cases, gen.CumulativeMin[uint64])
}

func TestCumulativeMax(t *testing.T) {
	cases := []sliceCase{
		{"positive: rises and holds", []float64{1, 3, 2}, []float64{1, 3, 3}, nil, false, false},
		{"boundary: single value", []float64{42}, []float64{42}, nil, false, false},
		{"boundary: descending holds", []float64{3, 2, 1}, []float64{3, 3, 3}, nil, false, false},
		{"corner: empty input errors", nil, nil, stats.ErrEmptyInput, false, false},
		{"corner: NaN sticks onward", []float64{1, math.NaN(), 3}, []float64{1, math.NaN(), math.NaN()}, nil, true, false},
	}
	runSliceCases[float64](t, "CumulativeMax", cases, gen.CumulativeMax[float64])
	runSliceCases[float32](t, "CumulativeMax", cases, gen.CumulativeMax[float32])
	runSliceCases[int8](t, "CumulativeMax", cases, gen.CumulativeMax[int8])
	runSliceCases[int32](t, "CumulativeMax", cases, gen.CumulativeMax[int32])
	runSliceCases[int64](t, "CumulativeMax", cases, gen.CumulativeMax[int64])
	runSliceCases[uint8](t, "CumulativeMax", cases, gen.CumulativeMax[uint8])
	runSliceCases[uint32](t, "CumulativeMax", cases, gen.CumulativeMax[uint32])
	runSliceCases[uint64](t, "CumulativeMax", cases, gen.CumulativeMax[uint64])
}

func TestDiff(t *testing.T) {
	cases := []sliceCase{
		{"positive: ascending", []float64{1, 3, 6}, []float64{2, 3}, nil, false, false},
		{"negative: descending", []float64{6, 3, 1}, []float64{-3, -2}, nil, false, true},
		{"boundary: single value yields empty", []float64{42}, []float64{}, nil, false, false},
		{"boundary: two equal", []float64{7, 7}, []float64{0}, nil, false, false},
		{"corner: empty input errors", nil, nil, stats.ErrEmptyInput, false, false},
		{"corner: NaN propagates", []float64{1, math.NaN(), 3}, []float64{math.NaN(), math.NaN()}, nil, true, false},
	}
	runSliceCases[float64](t, "Diff", cases, gen.Diff[float64])
	runSliceCases[float32](t, "Diff", cases, gen.Diff[float32])
	runSliceCases[int8](t, "Diff", cases, gen.Diff[int8])
	runSliceCases[int32](t, "Diff", cases, gen.Diff[int32])
	runSliceCases[int64](t, "Diff", cases, gen.Diff[int64])
	runSliceCases[uint8](t, "Diff", cases, gen.Diff[uint8])
	runSliceCases[uint32](t, "Diff", cases, gen.Diff[uint32])
	runSliceCases[uint64](t, "Diff", cases, gen.Diff[uint64])
}

func TestRange(t *testing.T) {
	cases := []scalarCase{
		{"positive: mixed values", []float64{3, 1, 2}, 2, nil, false, false, false},
		{"positive: span with gaps", []float64{10, 0, 7}, 10, nil, false, false, false},
		{"negative: all negative", []float64{-3, -1, -7}, 6, nil, false, false, true},
		{"boundary: single value", []float64{42}, 0, nil, false, false, false},
		{"boundary: all equal", []float64{7, 7}, 0, nil, false, false, false},
		{"corner: empty input errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN means NaN", []float64{1, math.NaN(), 3}, 0, nil, true, true, false},
	}
	runScalarCases[float64](t, "Range", cases, gen.Range[float64])
	runScalarCases[float32](t, "Range", cases, gen.Range[float32])
	runScalarCases[int8](t, "Range", cases, gen.Range[int8])
	runScalarCases[int32](t, "Range", cases, gen.Range[int32])
	runScalarCases[int64](t, "Range", cases, gen.Range[int64])
	runScalarCases[uint8](t, "Range", cases, gen.Range[uint8])
	runScalarCases[uint32](t, "Range", cases, gen.Range[uint32])
	runScalarCases[uint64](t, "Range", cases, gen.Range[uint64])
}

func TestProduct(t *testing.T) {
	cases := []scalarCase{
		{"positive: small product", []float64{1, 2, 3, 4}, 24, nil, false, false, false},
		{"positive: identity alone", []float64{7}, 7, nil, false, false, false},
		{"positive: with negatives", []float64{-1, 2, 3}, -6, nil, false, false, true},
		{"boundary: zeros", []float64{0, 5, 0}, 0, nil, false, false, false},
		{"corner: empty input errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN propagates", []float64{1, math.NaN()}, 0, nil, true, true, false},
	}
	runScalarCases[float64](t, "Product", cases, gen.Product[float64])
	runScalarCases[float32](t, "Product", cases, gen.Product[float32])
	runScalarCases[int8](t, "Product", cases, gen.Product[int8])
	runScalarCases[int32](t, "Product", cases, gen.Product[int32])
	runScalarCases[int64](t, "Product", cases, gen.Product[int64])
	runScalarCases[uint8](t, "Product", cases, gen.Product[uint8])
	runScalarCases[uint32](t, "Product", cases, gen.Product[uint32])
	runScalarCases[uint64](t, "Product", cases, gen.Product[uint64])
}

type clipCase struct {
	description string
	input       []float64
	min, max    float64
	expected    []float64
	expectedErr error
	floatOnly   bool
}

func TestClip(t *testing.T) {
	cases := []clipCase{
		{"positive: clamps both ends", []float64{1, 5, 3}, 2, 4, []float64{2, 4, 3}, nil, false},
		{"boundary: inclusive bounds keep edge values", []float64{2, 4}, 2, 4, []float64{2, 4}, nil, false},
		{"boundary: single value inside", []float64{3}, 0, 10, []float64{3}, nil, false},
		{"boundary: single value outside", []float64{99}, 0, 10, []float64{10}, nil, false},
		{"boundary: equal bounds pin", []float64{1, 2, 3}, 2, 2, []float64{2, 2, 2}, nil, false},
		{"corner: empty input errors", nil, 0, 1, nil, stats.ErrEmptyInput, false},
		{"corner: min greater than max errors", []float64{1}, 4, 2, nil, stats.ErrBounds, false},
		{"corner: NaN bound errors", []float64{1}, math.NaN(), 5, nil, stats.ErrBounds, true},
	}
	runClip[float64](t, cases)
	runClip[float32](t, cases)
	runClip[int8](t, cases)
	runClip[int32](t, cases)
	runClip[int64](t, cases)
	runClip[uint8](t, cases)
	runClip[uint32](t, cases)
	runClip[uint64](t, cases)
}

func runClip[T gen.Number](t *testing.T, cases []clipCase) {
	t.Helper()
	for _, tc := range cases {
		if tc.floatOnly && !isFloat[T]() {
			continue
		}
		got, err := gen.Clip(toSlice[T](tc.input), T(tc.min), T(tc.max))
		if tc.expectedErr != nil {
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("Clip[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("Clip[%s] unexpected error: %v", tc.description, err)
			continue
		}
		want := toSlice[T](tc.expected)
		if !sliceEqualNaN(got, want) {
			t.Errorf("Clip[%s] = %v, expected %v", tc.description, got, want)
		}
	}
}

type winsorCase struct {
	description string
	input       []float64
	percent     float64
	expected    []float64
	expectedErr error
}

func TestWinsorize(t *testing.T) {
	cases := []winsorCase{
		{"positive: clamps both tails", []float64{1, 2, 3, 4, 5}, 0.2, []float64{2, 2, 3, 4, 4}, nil},
		{"boundary: zero percent copies", []float64{9, 1, 5}, 0, []float64{9, 1, 5}, nil},
		{"boundary: single value", []float64{42}, 0.4, []float64{42}, nil},
		{"corner: order preserved", []float64{5, 1, 4, 2, 3}, 0.2, []float64{4, 2, 4, 2, 3}, nil},
		{"corner: empty input errors", nil, 0.1, nil, stats.ErrEmptyInput},
		{"corner: percent at half errors", []float64{1, 2, 3}, 0.5, nil, stats.ErrBounds},
		{"corner: negative percent errors", []float64{1, 2, 3}, -0.1, nil, stats.ErrBounds},
		{"corner: NaN percent errors", []float64{1, 2, 3}, math.NaN(), nil, stats.ErrBounds},
	}
	for _, tc := range cases {
		for _, run := range []func(t *testing.T, tc winsorCase){
			runWinsorize[float64], runWinsorize[float32],
			runWinsorize[int32], runWinsorize[uint32],
			runWinsorize[int64], runWinsorize[uint64],
		} {
			run(t, tc)
		}
	}
}

func runWinsorize[T gen.Number](t *testing.T, tc winsorCase) {
	t.Helper()
	got, err := gen.Winsorize(toSlice[T](tc.input), tc.percent)
	if tc.expectedErr != nil {
		if !errors.Is(err, tc.expectedErr) {
			t.Errorf("Winsorize[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
		}
		return
	}
	if err != nil {
		t.Errorf("Winsorize[%s] unexpected error: %v", tc.description, err)
		return
	}
	want := toSlice[T](tc.expected)
	if !sliceEqualNaN(got, want) {
		t.Errorf("Winsorize[%s] = %v, expected %v", tc.description, got, want)
	}
}

type percentileCase struct {
	description string
	input       []float64
	percent     float64
	expected    float64
	expectedErr error
	nan         bool
	floatOnly   bool
}

func TestPercentileNearestRank(t *testing.T) {
	cases := []percentileCase{
		{"positive: middle rank of five", []float64{15, 20, 35, 40, 50}, 50, 35, nil, false, false},
		{"positive: lower quarter", []float64{15, 20, 35, 40, 50}, 25, 20, nil, false, false},
		{"boundary: percent zero is minimum", []float64{3, 1, 2}, 0, 1, nil, false, false},
		{"boundary: percent 100 is maximum", []float64{3, 1, 2}, 100, 3, nil, false, false},
		{"boundary: single value", []float64{42}, 50, 42, nil, false, false},
		{"corner: empty input errors", nil, 50, 0, stats.ErrEmptyInput, false, false},
		{"corner: percent above 100 errors", []float64{1, 2}, 101, 0, stats.ErrBounds, false, false},
		{"corner: negative percent errors", []float64{1, 2}, -1, 0, stats.ErrBounds, false, false},
		{"corner: NaN percent errors", []float64{1, 2}, math.NaN(), 0, stats.ErrBounds, false, false},
		{"corner: NaN data yields NaN", []float64{1, math.NaN(), 3}, 50, 0, nil, true, true},
	}
	for _, tc := range cases {
		runPercentile[float64](t, tc)
		runPercentile[float32](t, tc)
		if tc.floatOnly {
			continue
		}
		runPercentile[int32](t, tc)
		runPercentile[uint32](t, tc)
		runPercentile[int64](t, tc)
		runPercentile[uint64](t, tc)
	}
}

func runPercentile[T gen.Number](t *testing.T, tc percentileCase) {
	t.Helper()
	if tc.floatOnly && !isFloat[T]() {
		return
	}
	got, err := gen.PercentileNearestRank(toSlice[T](tc.input), tc.percent)
	if tc.expectedErr != nil {
		if !errors.Is(err, tc.expectedErr) {
			t.Errorf("PercentileNearestRank[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
		}
		return
	}
	if err != nil {
		t.Errorf("PercentileNearestRank[%s] unexpected error: %v", tc.description, err)
		return
	}
	if tc.nan {
		if got == got {
			t.Errorf("PercentileNearestRank[%s] = %v, expected NaN", tc.description, got)
		}
		return
	}
	if got != T(tc.expected) {
		t.Errorf("PercentileNearestRank[%s] = %v, expected %v", tc.description, got, tc.expected)
	}
}

type chebCase struct {
	description string
	x, y        []float64
	expected    float64
	expectedErr error
	nan         bool
	floatOnly   bool
}

func TestChebyshevDistance(t *testing.T) {
	cases := []chebCase{
		{"positive: distinct gaps", []float64{1, 2, 3}, []float64{4, 5, 6}, 3, nil, false, false},
		{"positive: max gap wins", []float64{5, 2, 9}, []float64{1, 6, 3}, 6, nil, false, false},
		{"boundary: equal vectors", []float64{1, 2, 3}, []float64{1, 2, 3}, 0, nil, false, false},
		{"boundary: single element", []float64{8}, []float64{3}, 5, nil, false, false},
		{"boundary: unsigned descending gaps stay positive", []float64{1, 5}, []float64{4, 2}, 3, nil, false, false},
		{"corner: empty x errors", nil, []float64{1}, 0, stats.ErrEmptyInput, false, false},
		{"corner: length mismatch errors", []float64{1, 2}, []float64{1}, 0, stats.ErrSize, false, false},
		{"corner: NaN coordinate yields NaN", []float64{1, math.NaN()}, []float64{2, 3}, 0, nil, true, true},
	}
	for _, tc := range cases {
		runCheb[float64](t, tc)
		runCheb[float32](t, tc)
		if tc.floatOnly {
			continue
		}
		runCheb[int32](t, tc)
		runCheb[uint32](t, tc)
		runCheb[int64](t, tc)
		runCheb[uint64](t, tc)
	}
}

func runCheb[T gen.Number](t *testing.T, tc chebCase) {
	t.Helper()
	if tc.floatOnly && !isFloat[T]() {
		return
	}
	got, err := gen.ChebyshevDistance(toSlice[T](tc.x), toSlice[T](tc.y))
	if tc.expectedErr != nil {
		if !errors.Is(err, tc.expectedErr) {
			t.Errorf("ChebyshevDistance[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
		}
		return
	}
	if err != nil {
		t.Errorf("ChebyshevDistance[%s] unexpected error: %v", tc.description, err)
		return
	}
	if tc.nan {
		if got == got {
			t.Errorf("ChebyshevDistance[%s] = %v, expected NaN", tc.description, got)
		}
		return
	}
	if got != T(tc.expected) {
		t.Errorf("ChebyshevDistance[%s] = %v, expected %v", tc.description, got, tc.expected)
	}
}

type movingCase struct {
	description string
	input       []float64
	window      int
	expected    []float64
	expectedErr error
	floatOnly   bool   // run only for float types
	intOnly     bool   // run only for integer types
	family      string // "" = every family, else a single family name
}

// TestMovingWindowBoundaries covers the family-neutral window edge
// cases the plan calls out (1, n+1, 0, negative, empty); the values
// of full windows are family-specific and live in
// TestMovingFamilies.
func TestMovingWindowBoundaries(t *testing.T) {
	cases := []movingCase{
		{"window 1 returns the input", []float64{3, 1, 2}, 1, []float64{3, 1, 2}, nil, false, false, ""},
		{"window n+1 errors", []float64{3, 1, 2}, 4, nil, stats.ErrBounds, false, false, ""},
		{"window 0 errors", []float64{3, 1, 2}, 0, nil, stats.ErrBounds, false, false, ""},
		{"negative window errors", []float64{3, 1, 2}, -1, nil, stats.ErrBounds, false, false, ""},
		{"empty input errors", nil, 1, nil, stats.ErrEmptyInput, false, false, ""},
	}
	for _, tc := range cases {
		runMoving[float64](t, "MovingSum", tc, gen.MovingSum[float64])
		runMoving[float32](t, "MovingSum", tc, gen.MovingSum[float32])
		runMoving[uint32](t, "MovingSum", tc, gen.MovingSum[uint32])
	}
}

func TestMovingFamilies(t *testing.T) {
	cases := []movingCase{
		{"min rolls over window", []float64{3, 1, 2, 5}, 2, []float64{1, 1, 2}, nil, false, false, "MovingMin"},
		{"max rolls over window", []float64{3, 1, 2, 5}, 2, []float64{3, 2, 5}, nil, false, false, "MovingMax"},
		{"sum rolls over window", []float64{3, 1, 2, 5}, 2, []float64{4, 3, 7}, nil, false, false, "MovingSum"},
		{"empty input errors (every family)", nil, 1, nil, stats.ErrEmptyInput, false, false, ""},
		{"window n min", []float64{3, 1, 2}, 3, []float64{1}, nil, false, false, "MovingMin"},
		{"window n max", []float64{3, 1, 2}, 3, []float64{3}, nil, false, false, "MovingMax"},
		{"window n sum", []float64{3, 1, 2}, 3, []float64{6}, nil, false, false, "MovingSum"},
		{"window n median", []float64{3, 1, 2}, 3, []float64{2}, nil, false, false, "MovingMedian"},
		{"median odd window rolls", []float64{3, 1, 2, 5}, 3, []float64{2, 2}, nil, false, false, "MovingMedian"},
		{"median even window: floats get the exact midpoint", []float64{1, 2}, 2, []float64{1.5}, nil, true, false, "MovingMedian"},
		{"median even window: integers truncate toward zero", []float64{1, 2}, 2, []float64{1}, nil, false, true, "MovingMedian"},
	}
	for _, tc := range cases {
		runMoving[float64](t, "MovingMin", tc, gen.MovingMin[float64])
		runMoving[float32](t, "MovingMin", tc, gen.MovingMin[float32])
		runMoving[uint32](t, "MovingMin", tc, gen.MovingMin[uint32])
		runMoving[float64](t, "MovingMax", tc, gen.MovingMax[float64])
		runMoving[float32](t, "MovingMax", tc, gen.MovingMax[float32])
		runMoving[uint32](t, "MovingMax", tc, gen.MovingMax[uint32])
		runMoving[float64](t, "MovingSum", tc, gen.MovingSum[float64])
		runMoving[float32](t, "MovingSum", tc, gen.MovingSum[float32])
		runMoving[uint32](t, "MovingSum", tc, gen.MovingSum[uint32])
		runMoving[float64](t, "MovingMedian", tc, gen.MovingMedian[float64])
		runMoving[float32](t, "MovingMedian", tc, gen.MovingMedian[float32])
		runMoving[uint32](t, "MovingMedian", tc, gen.MovingMedian[uint32])
	}
}

func runMoving[T gen.Number](t *testing.T, fnName string, tc movingCase, fn func([]T, int) ([]T, error)) {
	t.Helper()
	if tc.family != "" && tc.family != fnName {
		return
	}
	if tc.floatOnly && !isFloat[T]() {
		return
	}
	if tc.intOnly && isFloat[T]() {
		return
	}
	got, err := fn(toSlice[T](tc.input), tc.window)
	if tc.expectedErr != nil {
		if !errors.Is(err, tc.expectedErr) {
			t.Errorf("%s[%s] err = %v, expected %v", fnName, tc.description, err, tc.expectedErr)
		}
		return
	}
	if err != nil {
		t.Errorf("%s[%s] unexpected error: %v", fnName, tc.description, err)
		return
	}
	want := toSlice[T](tc.expected)
	if len(got) != len(want) {
		t.Errorf("%s[%s] = %v, expected %v", fnName, tc.description, got, want)
		return
	}
	if !sliceEqualNaN(got, want) {
		t.Errorf("%s[%s] = %v, expected %v", fnName, tc.description, got, want)
	}
}
