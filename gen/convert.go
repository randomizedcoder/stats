package gen

import "github.com/montanaflynn/stats"

// toF64 converts a slice of any numeric type to the root package's
// data type for delegation to its hardened float64 implementations.
//
// This conversion is the Tier 2/3 cost the benchmark design
// quantifies (docs/design-benchmarks.md, H4): one allocation and one
// O(n) pass per call. int64 and uint64 values above 2^53 round here;
// that limit is documented on the package.
//
// Two properties are load-bearing, both measured (results-phase3.md):
//
//   - The float64 fast path (design-generics §3.6): when T is
//     float64 exactly, the slice passes through with no copy, so
//     gen[float64] delegation costs nothing over root.
//   - Monomorphic element loops for every predeclared type: generic
//     code is compiled per GC shape, so `float64(v)` inside a [T]
//     loop becomes a per-element branch sequence (sign test, and a
//     halve-convert-double dance for negative 64-bit values) shared
//     across the whole shape — +0.2–0.3 ns per element over a
//     monomorphic loop, which the H3 scan cells measured as
//     +4%…+19% against the manual arm. Dispatching once per call to
//     a per-type loop removes that tax; named types fall back to the
//     generic loop and keep the shape cost, which is documented and
//     rare.
func toF64[T Number](in []T) stats.Float64Data {
	switch s := any(in).(type) {
	case []float64:
		return s
	case []uint8:
		return u8ToF64(s)
	case []uint16:
		return u16ToF64(s)
	case []uint32:
		return u32ToF64(s)
	case []uint64:
		return u64ToF64(s)
	case []uint:
		return uintToF64(s)
	case []int8:
		return i8ToF64(s)
	case []int16:
		return i16ToF64(s)
	case []int32:
		return i32ToF64(s)
	case []int64:
		return i64ToF64(s)
	case []int:
		return intToF64(s)
	case []float32:
		return f32ToF64(s)
	}
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func u8ToF64(in []uint8) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func u16ToF64(in []uint16) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func u32ToF64(in []uint32) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func u64ToF64(in []uint64) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func uintToF64(in []uint) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func i8ToF64(in []int8) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func i16ToF64(in []int16) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func i32ToF64(in []int32) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func i64ToF64(in []int64) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func intToF64(in []int) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func f32ToF64(in []float32) stats.Float64Data {
	out := make(stats.Float64Data, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

// fromF64 is the mirror image of toF64: it converts a float64 result
// slice back to T, rounding once. Integer targets round toward zero,
// per the package's single truncation rule. It takes the same two
// fast paths: float64 passes through with no copy (the root function
// built the slice fresh, so there is no aliasing of caller data),
// and predeclared types get monomorphic element loops.
func fromF64[T Number](in []float64) []T {
	var zero T
	switch any(zero).(type) {
	case float64:
		return any(in).([]T)
	case uint8:
		return any(f64ToU8(in)).([]T)
	case uint16:
		return any(f64ToU16(in)).([]T)
	case uint32:
		return any(f64ToU32(in)).([]T)
	case uint64:
		return any(f64ToU64(in)).([]T)
	case uint:
		return any(f64ToUint(in)).([]T)
	case int8:
		return any(f64ToI8(in)).([]T)
	case int16:
		return any(f64ToI16(in)).([]T)
	case int32:
		return any(f64ToI32(in)).([]T)
	case int64:
		return any(f64ToI64(in)).([]T)
	case int:
		return any(f64ToInt(in)).([]T)
	case float32:
		return any(f64ToF32(in)).([]T)
	}
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}

func f64ToU8(in []float64) []uint8 {
	out := make([]uint8, len(in))
	for i, v := range in {
		out[i] = uint8(v)
	}
	return out
}

func f64ToU16(in []float64) []uint16 {
	out := make([]uint16, len(in))
	for i, v := range in {
		out[i] = uint16(v)
	}
	return out
}

func f64ToU32(in []float64) []uint32 {
	out := make([]uint32, len(in))
	for i, v := range in {
		out[i] = uint32(v)
	}
	return out
}

func f64ToU64(in []float64) []uint64 {
	out := make([]uint64, len(in))
	for i, v := range in {
		out[i] = uint64(v)
	}
	return out
}

func f64ToUint(in []float64) []uint {
	out := make([]uint, len(in))
	for i, v := range in {
		out[i] = uint(v)
	}
	return out
}

func f64ToI8(in []float64) []int8 {
	out := make([]int8, len(in))
	for i, v := range in {
		out[i] = int8(v)
	}
	return out
}

func f64ToI16(in []float64) []int16 {
	out := make([]int16, len(in))
	for i, v := range in {
		out[i] = int16(v)
	}
	return out
}

func f64ToI32(in []float64) []int32 {
	out := make([]int32, len(in))
	for i, v := range in {
		out[i] = int32(v)
	}
	return out
}

func f64ToI64(in []float64) []int64 {
	out := make([]int64, len(in))
	for i, v := range in {
		out[i] = int64(v)
	}
	return out
}

func f64ToInt(in []float64) []int {
	out := make([]int, len(in))
	for i, v := range in {
		out[i] = int(v)
	}
	return out
}

func f64ToF32(in []float64) []float32 {
	out := make([]float32, len(in))
	for i, v := range in {
		out[i] = float32(v)
	}
	return out
}
