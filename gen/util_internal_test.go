package gen

import (
	"math"
	"testing"
)

func TestIsNaN(t *testing.T) {
	tests := []struct {
		description string
		value       float64
		expected    bool
	}{
		{"positive: a NaN is NaN", math.NaN(), true},
		{"negative: one is not NaN", 1, false},
		{"boundary: zero is not NaN", 0, false},
		{"boundary: infinity is not NaN", math.Inf(1), false},
		{"corner: negative infinity is not NaN", math.Inf(-1), false},
		{"corner: negative zero is not NaN", math.Copysign(0, -1), false},
	}
	// One instantiation per class: floats where NaN exists, and a
	// representative integer where it cannot. The all-types matrix is
	// covered by compile-time instantiation in TestIsNaNAllTypes.
	for _, tc := range tests {
		if got := isNaN(tc.value); got != tc.expected {
			t.Errorf("isNaN(float64 %v) = %v, expected %v (%s)",
				tc.value, got, tc.expected, tc.description)
		}
	}
	if isNaN(uint32(42)) {
		t.Error("isNaN(uint32) must never be true: no NaN exists")
	}
}

func TestIsInf(t *testing.T) {
	tests := []struct {
		description string
		value       float64
		posInf      bool
		negInf      bool
	}{
		{"positive infinity", math.Inf(1), true, false},
		{"negative infinity", math.Inf(-1), false, true},
		{"finite positive", math.MaxFloat64, false, false},
		{"finite negative", -math.MaxFloat64, false, false},
		{"zero", 0, false, false},
	}
	for _, tc := range tests {
		if got := isPosInf(tc.value); got != tc.posInf {
			t.Errorf("isPosInf(%v) = %v, expected %v (%s)",
				tc.value, got, tc.posInf, tc.description)
		}
		if got := isNegInf(tc.value); got != tc.negInf {
			t.Errorf("isNegInf(%v) = %v, expected %v (%s)",
				tc.value, got, tc.negInf, tc.description)
		}
	}
}

// TestIsInfIntegerBounds covers the conversion subtlety: every
// integer extreme converts to a finite float64, so no integer can be
// mistaken for an infinity. uint64's max is the widest case.
func TestIsInfIntegerBounds(t *testing.T) {
	var maxU64 uint64 = math.MaxUint64
	var minI64 int64 = math.MinInt64
	var maxI64 int64 = math.MaxInt64
	if isPosInf(maxU64) || isNegInf(maxU64) {
		t.Error("uint64 max must not read as infinite")
	}
	if isPosInf(maxI64) || isNegInf(maxI64) {
		t.Error("int64 max must not read as infinite")
	}
	if isPosInf(minI64) || isNegInf(minI64) {
		t.Error("int64 min must not read as infinite")
	}
}

func TestToFromF64(t *testing.T) {
	tests := []struct {
		description string
		input       []uint32
		expected    []uint32 // round trip is exact below 2^53
	}{
		{"positive: typical values round trip", []uint32{0, 1, 42, 4294967295}, []uint32{0, 1, 42, 4294967295}},
		{"boundary: empty converts to empty", nil, nil},
		{"boundary: single element", []uint32{7}, []uint32{7}},
	}
	for _, tc := range tests {
		f := toF64(tc.input)
		if len(f) != len(tc.input) {
			t.Fatalf("toF64 length %d, expected %d (%s)", len(f), len(tc.input), tc.description)
		}
		got := fromF64[uint32](f)
		if len(got) != len(tc.expected) {
			t.Fatalf("fromF64 length %d, expected %d (%s)", len(got), len(tc.expected), tc.description)
		}
		for i := range got {
			if got[i] != tc.expected[i] {
				t.Errorf("round trip [%d] = %d, expected %d (%s)",
					i, got[i], tc.expected[i], tc.description)
			}
		}
	}
}

// TestFromF64Truncation pins the package's single rounding rule:
// fractional results round toward zero for integer targets.
func TestFromF64Truncation(t *testing.T) {
	tests := []struct {
		description string
		input       []float64
		expected    []int32
	}{
		{"positive fraction truncates down", []float64{1.9}, []int32{1}},
		{"negative fraction truncates up", []float64{-1.9}, []int32{-1}},
		{"boundary: exactly half truncates toward zero", []float64{1.5}, []int32{1}},
		{"corner: negative half truncates toward zero", []float64{-1.5}, []int32{-1}},
		{"corner: zero stays zero", []float64{0.5}, []int32{0}},
	}
	for _, tc := range tests {
		got := fromF64[int32](tc.input)
		for i := range got {
			if got[i] != tc.expected[i] {
				t.Errorf("fromF64[int32](%v)[%d] = %d, expected %d (%s)",
					tc.input, i, got[i], tc.expected[i], tc.description)
			}
		}
	}
}

// TestConvertFloat32SingleRounding: float32 targets round exactly
// once, so fromF64 matches a direct float32 conversion.
func TestConvertFloat32SingleRounding(t *testing.T) {
	inputs := []float64{1e-45, 3.4e38, 0.1, math.Pi, 1e300}
	got := fromF64[float32](inputs)
	for i, v := range inputs {
		if float64(got[i]) != float64(float32(v)) {
			t.Errorf("fromF64[float32](%v) = %v, expected %v", v, got[i], float32(v))
		}
	}
}

// TestConstraintInstantiations compiles the constraint set against
// named types, which is what the ~ tokens in constraints.go buy.
type celsius float64
type count uint32

func TestNamedTypeInstantiations(t *testing.T) {
	if isNaN(celsius(1)) {
		t.Error("isNaN on a named float type must work")
	}
	if isPosInf(count(1)) {
		t.Error("isPosInf on a named integer type must work and be false")
	}
	f := toF64([]count{1, 2, 3})
	if len(f) != 3 || f[1] != 2 {
		t.Errorf("toF64 on a named integer type = %v", f)
	}
}
