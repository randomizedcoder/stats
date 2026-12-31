package gen

import "math"

// isNaN reports whether v is a floating NaN. `v != v` is false for
// every integer (no NaN exists) and true for every float NaN, so one
// expression serves the whole Number set with no runtime dispatch:
// for integer instantiations the branch is dead code and the compiler
// has no call or boxing to emit.
func isNaN[T Number](v T) bool { return v != v }

// isPosInf reports whether v is positive infinity. Converting to
// float64 is exact for every Number type (uint64's maximum,
// 1.8e19, is far below MaxFloat64), and no integer can compare
// beyond MaxFloat64.
func isPosInf[T Number](v T) bool { return float64(v) > math.MaxFloat64 }

// isNegInf reports whether v is negative infinity, the mirror image
// of isPosInf.
func isNegInf[T Number](v T) bool { return float64(v) < -math.MaxFloat64 }
