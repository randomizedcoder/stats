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

// TestFastPathIdentity pins the float64 fast path in the converters
// (design-generics §3.6, pulled after phase 3's H4 gate breach):
// toF64/fromF64 pass float64 slices through with no copy, so Tier 2/3
// gen[float64] costs nothing over root. Named float types keep the
// copy path — []celsius is not []float64.
func TestFastPathIdentity(t *testing.T) {
	data := []float64{1, 2, 3}
	converted := toF64(data)
	if &converted[0] != &data[0] {
		t.Error("toF64[float64] must alias its input, not copy it")
	}
	back := fromF64[float64](converted)
	if &back[0] != &data[0] {
		t.Error("fromF64[float64] must alias its input, not copy it")
	}

	type celsius float64
	named := []celsius{1, 2, 3}
	copied := toF64(named)
	named[0] = 9
	if copied[0] != 1 {
		t.Error("toF64[celsius] must copy: mutating the input changed the conversion")
	}
	roundTripped := fromF64[celsius](copied)
	copied[0] = 9
	if roundTripped[0] != 1 {
		t.Error("fromF64[celsius] must copy back: mutating the float64 view changed the result")
	}

	ints := []int32{1, 2, 3}
	intConverted := toF64(ints)
	ints[0] = 9
	if intConverted[0] != 1 {
		t.Error("toF64[int32] must copy: mutating the input changed the conversion")
	}
}

// TestFastPathZeroAlloc pins the consequence: a scan-class Tier 2
// delegation in float64 allocates nothing beyond what root does —
// here, nothing at all, matching root's Mean.
func TestFastPathZeroAlloc(t *testing.T) {
	data := make([]float64, 1024)
	for i := range data {
		data[i] = float64(i)
	}
	allocs := testing.AllocsPerRun(100, func() {
		if _, err := Mean(data); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Errorf("Mean[float64] allocated %v times per call; the fast path should make it 0", allocs)
	}
}

// TestConvertAllPredeclaredTypes covers every monomorphic
// conversion loop for all twelve predeclared numeric types, both
// directions. CI enforces 100% statement coverage; these helpers
// exist per type precisely so each is a real, executed path.

// runConvert checks toF64's monomorphic loop for one type.
func runConvert[T Number](t *testing.T, in []T) {
	t.Helper()
	conv := toF64(in)
	if len(conv) != len(in) {
		t.Fatalf("toF64 length mismatch: %d vs %d", len(conv), len(in))
	}
	for i, v := range in {
		if conv[i] != float64(v) {
			t.Fatalf("toF64[%d] = %v, expected %v", i, conv[i], float64(v))
		}
	}
}

func TestConvertAllPredeclaredTypes(t *testing.T) {
	t.Run("float64", func(t *testing.T) { runConvert(t, []float64{1.5, -2.5}) })
	t.Run("float32", func(t *testing.T) { runConvert(t, []float32{1.5, -2.5}) })
	t.Run("int", func(t *testing.T) { runConvert(t, []int{7, -3}) })
	t.Run("int8", func(t *testing.T) { runConvert(t, []int8{7, -3}) })
	t.Run("int16", func(t *testing.T) { runConvert(t, []int16{700, -300}) })
	t.Run("int32", func(t *testing.T) { runConvert(t, []int32{70000, -30000}) })
	t.Run("int64", func(t *testing.T) { runConvert(t, []int64{1 << 40, -(1 << 40)}) })
	t.Run("uint", func(t *testing.T) { runConvert(t, []uint{7, 1 << 40}) })
	t.Run("uint8", func(t *testing.T) { runConvert(t, []uint8{7, 255}) })
	t.Run("uint16", func(t *testing.T) { runConvert(t, []uint16{7, 65535}) })
	t.Run("uint32", func(t *testing.T) { runConvert(t, []uint32{7, 1 << 31}) })
	t.Run("uint64", func(t *testing.T) { runConvert(t, []uint64{7, 1 << 63}) })

	// fromF64 direction: every target type once, checking the
	// truncation rule (round toward zero) where fractional.
	fromRows := []struct {
		description string
		expected    any
		check       func() bool
	}{
		{"float64 exact", 1.5, func() bool { g := fromF64[float64]([]float64{1.9}); return g[0] == 1.9 }},
		{"float32 exact", float32(1.9), func() bool { g := fromF64[float32]([]float64{1.9}); return g[0] == float32(1.9) }},
		{"int truncates", 1, func() bool { g := fromF64[int]([]float64{1.9}); return g[0] == 1 }},
		{"int8 truncates", int8(1), func() bool { g := fromF64[int8]([]float64{1.9}); return g[0] == 1 }},
		{"int16 truncates", int16(1), func() bool { g := fromF64[int16]([]float64{1.9}); return g[0] == 1 }},
		{"int32 truncates", int32(1), func() bool { g := fromF64[int32]([]float64{1.9}); return g[0] == 1 }},
		{"int64 truncates", int64(1), func() bool { g := fromF64[int64]([]float64{1.9}); return g[0] == 1 }},
		{"uint truncates", uint(1), func() bool { g := fromF64[uint]([]float64{1.9}); return g[0] == 1 }},
		{"uint8 truncates", uint8(1), func() bool { g := fromF64[uint8]([]float64{1.9}); return g[0] == 1 }},
		{"uint16 truncates", uint16(1), func() bool { g := fromF64[uint16]([]float64{1.9}); return g[0] == 1 }},
		{"uint32 truncates", uint32(1), func() bool { g := fromF64[uint32]([]float64{1.9}); return g[0] == 1 }},
		{"uint64 truncates", uint64(1), func() bool { g := fromF64[uint64]([]float64{1.9}); return g[0] == 1 }},
	}
	for _, row := range fromRows {
		if !row.check() {
			t.Errorf("fromF64[%s]: got something else, expected %v", row.description, row.expected)
		}
	}
}

// TestConvertNamedTypeFallback covers the generic loops that named
// types take when no monomorphic case matches.
func TestConvertNamedTypeFallback(t *testing.T) {
	type celsius float64
	conv := toF64([]celsius{1.5, 2.5})
	if conv[0] != 1.5 || conv[1] != 2.5 {
		t.Fatalf("toF64[celsius] = %v", conv)
	}
	back := fromF64[celsius]([]float64{1.5, 2.5})
	if back[0] != 1.5 || back[1] != 2.5 {
		t.Fatalf("fromF64[celsius] = %v", back)
	}
}

// TestSeriesConvertNamedTypeFallback covers the generic series
// conversion loops for named float types.
func TestSeriesConvertNamedTypeFallback(t *testing.T) {
	type temp float32
	in := Series[temp]{{X: 1, Y: 2}, {X: 3, Y: 4}}
	f64 := seriesToF64(in)
	if len(f64) != 2 || f64[0].X != 1 || f64[1].Y != 4 {
		t.Fatalf("seriesToF64[temp] = %v", f64)
	}
	back := seriesFromF64[temp](f64)
	if len(back) != 2 || back[0].X != 1 || back[1].Y != 4 {
		t.Fatalf("seriesFromF64[temp] = %v", back)
	}
}
