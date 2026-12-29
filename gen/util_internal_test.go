package gen

import (
	"math"
	"testing"

	"github.com/montanaflynn/stats"
)

func TestMidpointFloat(t *testing.T) {
	inf, ninf := math.Inf(1), math.Inf(-1)
	tests := []struct {
		description string
		lo, hi      float64
		expected    float64
	}{
		{"positive: simple pair", 1, 2, 1.5},
		{"boundary: equal values", 5, 5, 5},
		{"boundary: zeros of both signs", math.Copysign(0, -1), 0, 0},
		{"corner: same-sign overflow halves first", math.MaxFloat64, math.MaxFloat64, math.MaxFloat64},
		{"corner: negative overflow halves first", -math.MaxFloat64, -math.MaxFloat64, -math.MaxFloat64},
		{"corner: opposite extremes cancel", -math.MaxFloat64, math.MaxFloat64, 0},
		{"corner: subnormals", 0, math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat64 / 2},
		{"corner: positive infinities", inf, inf, inf},
		{"corner: negative infinities", ninf, ninf, ninf},
		{"corner: mixed infinities make NaN", ninf, inf, math.NaN()},
		{"corner: -Inf below finite", ninf, 1, ninf},
		{"corner: finite below Inf", 1, inf, inf},
	}
	for _, tc := range tests {
		got := midpoint(tc.lo, tc.hi)
		if isNaN(got) != isNaN(tc.expected) || (!isNaN(got) && got != tc.expected) {
			t.Errorf("midpoint(%v, %v) = %v, expected %v (%s)",
				tc.lo, tc.hi, got, tc.expected, tc.description)
		}
	}
}

// TestMidpointFloatRootParity pins the bitwise claim on the package:
// the midpoint equals the root package's Mean of the same two
// values, including its overflow rescale path.
func TestMidpointFloatRootParity(t *testing.T) {
	pairs := [][2]float64{
		{1, 2}, {3, 4}, {1e308, 1e308}, {-1e308, -1e308},
		{-math.MaxFloat64, math.MaxFloat64},
		{math.MaxFloat64, math.MaxFloat64},
		{-math.MaxFloat64, -math.MaxFloat64},
		{math.Inf(1), math.Inf(1)}, {math.Inf(-1), math.Inf(-1)},
		{math.Inf(-1), math.Inf(1)}, {math.Inf(-1), 0}, {0, math.Inf(1)},
		{math.SmallestNonzeroFloat64, math.MaxFloat64},
		{0.1, 0.3}, {1e-300, 1e300},
	}
	for _, p := range pairs {
		want, err := stats.Mean(stats.Float64Data{p[0], p[1]})
		if err != nil {
			t.Fatalf("root Mean on %v: %v", p, err)
		}
		got := midpoint(p[0], p[1])
		if math.Float64bits(got) != math.Float64bits(want) {
			t.Errorf("midpoint(%v, %v) = %v (%x), root Mean = %v (%x)",
				p[0], p[1], got, math.Float64bits(got), want, math.Float64bits(want))
		}
	}
}

func TestMidpointInt(t *testing.T) {
	tests := []struct {
		description string
		lo, hi      int64
		expected    int64 // true midpoint rounded toward zero
	}{
		{"positive: odd span rounds down", 3, 4, 3},
		{"positive: even span exact", 2, 4, 3},
		{"positive: equal values", 7, 7, 7},
		{"negative: odd span rounds toward zero", -4, -3, -3},
		{"negative: even span exact", -4, -2, -3},
		{"negative: equal values", -5, -5, -5},
		{"mixed: positive result", -1, 2, 0},
		{"mixed: rounds toward zero at -0.5", -2, 1, 0},
		{"mixed: rounds toward zero at 0.5", -1, 2, 0},
		{"mixed: exact", -2, 3, 0},
		{"mixed: wide span", -100, 99, 0},
		{"boundary: int64 extremes mixed", math.MinInt64, math.MaxInt64, 0},
		{"corner: near max same sign", math.MaxInt64 - 2, math.MaxInt64, math.MaxInt64 - 1},
		{"corner: near min same sign", math.MinInt64, math.MinInt64 + 2, math.MinInt64 + 1},
		{"corner: full negative span", math.MinInt64, -1, math.MinInt64 / 2},
	}
	for _, tc := range tests {
		if got := midpoint(tc.lo, tc.hi); got != tc.expected {
			t.Errorf("midpoint(%d, %d) = %d, expected %d (%s)",
				tc.lo, tc.hi, got, tc.expected, tc.description)
		}
	}
}

// TestMidpointIntExtremeSpan verifies overflow-free computation at
// every sign combination of int64's extremes, where the naive
// (lo+hi)/2 wraps.
func TestMidpointIntExtremeSpan(t *testing.T) {
	minV, maxV := math.MinInt64, math.MaxInt64
	if got := midpoint(minV, minV); got != minV {
		t.Errorf("midpoint(min, min) = %d, expected %d", got, minV)
	}
	if got := midpoint(maxV, maxV); got != maxV {
		t.Errorf("midpoint(max, max) = %d, expected %d", got, maxV)
	}
	// min+max = -1 exactly, /2 toward zero = 0... -1/2 = 0 in Go
	if got := midpoint(minV, maxV); got != (minV+maxV)/2 {
		t.Errorf("midpoint(min, max) = %d, expected %d", got, (minV+maxV)/2)
	}
	// Same-sign near-extreme: max-1 and max; (2*max-1)/2 wraps in
	// the naive form, the difference form does not.
	if got := midpoint(maxV-1, maxV); got != maxV-1 {
		t.Errorf("midpoint(max-1, max) = %d, expected %d", got, maxV-1)
	}
}

// TestMidpointUnsigned verifies the non-negative path, including the
// full-span case where a naive subtraction would be fine but the
// sum form would wrap.
func TestMidpointUnsigned(t *testing.T) {
	var max uint64 = math.MaxUint64
	if got := midpoint(max, max); got != max {
		t.Errorf("midpoint(max, max) = %d, expected %d", got, max)
	}
	if got := midpoint(max-2, max); got != max-1 {
		t.Errorf("midpoint(max-2, max) = %d, expected %d", got, max-1)
	}
	if got := midpoint(uint64(0), uint64(5)); got != 2 {
		t.Errorf("midpoint(0, 5) = %d, expected 2", got)
	}
}

func TestIsFloatType(t *testing.T) {
	if !isFloatType[float64]() || !isFloatType[float32]() {
		t.Error("float types must be detected")
	}
	if isFloatType[int32]() || isFloatType[uint64]() {
		t.Error("integer types must not be detected as float")
	}
	type celsius float64
	type count uint32
	if !isFloatType[celsius]() {
		t.Error("named float types must be detected as float")
	}
	if isFloatType[count]() {
		t.Error("named integer types must not be detected as float")
	}
}
