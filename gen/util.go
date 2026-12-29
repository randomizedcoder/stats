package gen

import (
	"math"
	"slices"
)

// hasNaN reports whether any element is a floating NaN. It is always
// false for integer data, where the isNaN comparison is dead code the
// compiler removes in the integer stencils.
func hasNaN[T Number](d []T) bool {
	for _, v := range d {
		if isNaN(v) {
			return true
		}
	}
	return false
}

// nanOf returns a NaN of type T. For integer T the conversion yields
// an implementation-defined value, but every caller guards on hasNaN
// first, so it is unreachable there; the sentinel error is the part
// callers must consume.
func nanOf[T Number]() T { return T(math.NaN()) }

// sortedCopy returns a sorted copy, leaving the input untouched
// (the purity invariant: results never alias, inputs never mutate).
func sortedCopy[T Number](d []T) []T {
	c := make([]T, len(d))
	copy(c, d)
	slices.Sort(c)
	return c
}

// sortedCopyDif returns a sorted slice, avoiding the copy when the
// input is already sorted. The result may alias the input, so it is
// only for read-only use (Mode), mirroring the root package's
// sortedCopyDif.
func sortedCopyDif[T Number](d []T) []T {
	if slices.IsSorted(d) {
		return d
	}
	return sortedCopy(d)
}

// isFloatType reports whether T's type set holds only floats. The
// probe works because only a float type can hold a value that is
// unequal to itself, and it covers named types, unlike a type
// switch. The compiler folds it to a constant in each stencil.
func isFloatType[T Number]() bool {
	var probe = T(math.NaN())
	return isNaN(probe)
}

// midpoint returns the arithmetic midpoint of lo and hi, which every
// caller guarantees satisfy lo <= hi.
//
// Floats are bitwise identical to the root package's even-length
// Median, which calls its Mean on the two middle values: (lo+hi)/2
// while the sum stays finite, and on same-sign overflow exactly the
// rescaled half-sum the root Mean's Frexp/Ldexp path reduces to.
// Computing in float64 is exact for float32 inputs too (their sum
// fits the 53-bit mantissa), so float32 rounds exactly once.
//
// Integers round the true midpoint toward zero — the package's
// single rounding rule — computed in the widest signed/unsigned
// type so no intermediate can overflow: every narrower type widens
// exactly, and the result lies within [lo, hi].
func midpoint[T Number](lo, hi T) T {
	if isFloatType[T]() {
		return T(midpointF64(float64(lo), float64(hi)))
	}
	var z T
	if z-1 > z {
		// Unsigned: 0-1 wraps above 0 for every width.
		return T(midpointU64(uint64(lo), uint64(hi)))
	}
	return T(midpointI64(int64(lo), int64(hi)))
}

func midpointF64(lo, hi float64) float64 {
	s := lo + hi
	if isPosInf(s) || isNegInf(s) {
		// Same-sign overflow: halve first. Each halving is exact
		// and the single rounding matches the root's rescale.
		return lo/2 + hi/2
	}
	return s / 2
}

func midpointI64(lo, hi int64) int64 {
	if (lo < 0) != (hi < 0) {
		// Mixed signs: the sum lies between lo and hi, so it
		// cannot overflow, and Go division truncates toward zero.
		return (lo + hi) / 2
	}
	if hi < 0 {
		// Both negative: hi-(hi-lo)/2 is ceil of the midpoint, its
		// toward-zero rounding, and hi-lo is in [0, MaxInt64].
		return hi - (hi-lo)/2
	}
	// Both non-negative: lo+(hi-lo)/2 is floor of the midpoint —
	// toward zero — and cannot exceed hi.
	return lo + (hi-lo)/2
}

func midpointU64(lo, hi uint64) uint64 {
	// Non-negative: the difference form cannot overflow.
	return lo + (hi-lo)/2
}
