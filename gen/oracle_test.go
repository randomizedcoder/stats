package gen_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
	"unsafe"

	"github.com/montanaflynn/stats/gen"
)

// oraclePatterns are the input classes every differential oracle
// draws from (design-perf §6). A function that agrees with its
// reference on random data from each of these, over random shapes,
// has met the "exact on every input" bar short of a proof; the
// fixed rows in each function's own test file cover the specific
// corner cases its crossover constants create.
var oraclePatterns = []string{
	"random",
	"sorted",
	"reversed",
	"all-equal",
	"sawtooth",
	"heavy-ties",
	"nan-payload",
	"signed-zero",
	"inf",
	"extreme",
	"all-nan",
}

// oracleRng is the PCG source for a seed. PCG is specified by the
// math/rand/v2 documentation, so a seed draws the same values on
// every machine and every Go release.
func oracleRng(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

// floatBits reports the width of T's floating-point representation
// (32 or 64). Callers only ask about float types.
func floatBits[T gen.Number]() int {
	return int(unsafe.Sizeof(*new(T)) * 8)
}

// nans returns two NaNs of T with different payloads, so an oracle
// can tell "the first NaN's own bits" from "some NaN". float32 NaN
// payloads keep only the top of float64's, so the bits are built per
// width rather than converted.
func nans[T gen.Number]() (first, second T) {
	if floatBits[T]() == 32 {
		return T(math.Float32frombits(0x7fc00001)), T(math.Float32frombits(0x7fc00002))
	}
	return T(math.Float64frombits(0x7ff8000000000001)), T(math.Float64frombits(0x7ff8000000000002))
}

// extremes returns two magnitudes for T, the largest finite power
// of two and the smallest positive one: 2^1023 and 2^-1074 for
// float64, 2^127 and 2^-149 for float32. Sums and products of the
// first overflow; differences of the second vanish to zero.
func extremes[T gen.Number]() (big, small float64) {
	if floatBits[T]() == 32 {
		return math.Ldexp(1, 127), math.Ldexp(1, -149)
	}
	return math.Ldexp(1, 1023), math.Ldexp(1, -1074)
}

// intBounds returns the minimum and maximum of T's integer type from
// its width and signedness alone, so a named integer type answers
// like its underlying one. Only called for integer types.
func intBounds[T gen.Number]() (lo, hi T) {
	var z T
	bits := unsafe.Sizeof(z) * 8
	mask := ^uint64(0) >> (64 - bits)
	max := mask
	if z-1 < z {
		return -T(max>>1) - 1, T(max >> 1)
	}
	return 0, T(max)
}

// randomInput builds n values of T for one oracle pattern from a
// seed; the result is a function of (seed, n, pattern) alone.
//
// Integer types have no NaN, signed zero, infinity or exponent
// range, so the five special-value patterns have integer stand-ins
// that stress the analogous boundary: the type's own minimum and
// maximum, where arithmetic wraps. Every pattern still produces its
// shape (sorted stays sorted, all-equal stays equal) for every type.
func randomInput[T gen.Number](seed uint64, n int, pattern string) []T {
	r := oracleRng(seed)
	d := make([]T, n)
	if isFloat[T]() {
		for i := range d {
			d[i] = T((r.Float64() - 0.5) * 1000)
		}
	} else {
		// A uint64 truncated to any integer width is a full-range
		// value of that type, mixed sign for signed types.
		for i := range d {
			d[i] = T(r.Uint64())
		}
	}

	if isFloat[T]() {
		firstNaN, secondNaN := nans[T]()
		big, small := extremes[T]()
		for i := range d {
			switch pattern {
			case "heavy-ties":
				d[i] = T(r.IntN(3)) - 1
			case "nan-payload":
				if i%7 == 0 {
					if i%14 == 0 {
						d[i] = firstNaN
					} else {
						d[i] = secondNaN
					}
				}
			case "signed-zero":
				if i%2 == 0 {
					d[i] = 0
					if i%4 == 2 {
						d[i] = T(math.Copysign(0, -1))
					}
				} else {
					d[i] = T(r.Float64()*2 - 1)
				}
			case "inf":
				if i%11 == 0 {
					d[i] = T(math.Inf(i%22 - 11))
				}
			case "extreme":
				d[i] = T([4]float64{big, -big, small, -small}[i%4])
			case "all-nan":
				if i%2 == 0 {
					d[i] = firstNaN
				} else {
					d[i] = secondNaN
				}
			}
		}
	} else {
		lo, hi := intBounds[T]()
		for i := range d {
			switch pattern {
			case "heavy-ties":
				d[i] = T(r.IntN(3))
			case "nan-payload":
				if i%7 == 0 {
					d[i] = hi
				}
			case "signed-zero":
				if i%2 == 0 {
					d[i] = 0
				} else {
					d[i] = T(1 - 2*r.IntN(2))
				}
			case "inf":
				if i%11 == 0 {
					d[i] = [2]T{lo, hi}[i%2]
				}
			case "extreme":
				d[i] = [2]T{hi, lo}[i%2]
			case "all-nan":
				d[i] = 0
			}
		}
	}

	switch pattern {
	case "sorted":
		slices.Sort(d)
	case "reversed":
		slices.Sort(d)
		for i, j := 0, len(d)-1; i < j; i, j = i+1, j-1 {
			d[i], d[j] = d[j], d[i]
		}
	case "all-equal":
		if n > 0 {
			v := d[0]
			for i := range d {
				d[i] = v
			}
		}
	case "sawtooth":
		for i := range d {
			d[i] = T(i % 16)
		}
	}
	return d
}
func bounds[T gen.Number]() (string, string) {
	lo, hi := intBounds[T]()
	return fmt.Sprint(lo), fmt.Sprint(hi)
}

func TestIntBounds(t *testing.T) {
	type counter uint64
	type tiny int8
	cases := []struct {
		description string
		expectedLo  string
		expectedHi  string
		bounds      func() (string, string)
	}{
		{"int8 spans -128 to 127", "-128", "127", bounds[int8]},
		{"uint8 spans 0 to 255", "0", "255", bounds[uint8]},
		{"int16 spans -32768 to 32767", "-32768", "32767", bounds[int16]},
		{"uint16 spans 0 to 65535", "0", "65535", bounds[uint16]},
		{"int32 spans MinInt32 to MaxInt32", "-2147483648", "2147483647", bounds[int32]},
		{"uint32 spans 0 to MaxUint32", "0", "4294967295", bounds[uint32]},
		{"int64 spans MinInt64 to MaxInt64", "-9223372036854775808", "9223372036854775807", bounds[int64]},
		{"uint64 spans 0 to MaxUint64", "0", "18446744073709551615", bounds[uint64]},
		{"int spans the platform width", strconv.Itoa(math.MinInt), strconv.Itoa(math.MaxInt), bounds[int]},
		{"uint spans the platform width", "0", strconv.FormatUint(math.MaxUint, 10), bounds[uint]},
		{"a named uint64 answers like uint64", "0", "18446744073709551615", bounds[counter]},
		{"a named int8 answers like int8", "-128", "127", bounds[tiny]},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			lo, hi := tc.bounds()
			if lo != tc.expectedLo || hi != tc.expectedHi {
				t.Fatalf("intBounds = [%s, %s], expected [%s, %s]", lo, hi, tc.expectedLo, tc.expectedHi)
			}
		})
	}
}

func TestFloatHelpersFollowTheWidth(t *testing.T) {
	type single float32
	big64, small64 := extremes[float64]()
	big32, small32 := extremes[float32]()
	first64, second64 := nans[float64]()
	first32, second32 := nans[float32]()
	cases := []struct {
		description string
		expected    bool
		check       func() bool
	}{
		{"float64 is a float", true, isFloat[float64]},
		{"a named float32 is a float", true, isFloat[single]},
		{"int64 is not a float", false, isFloat[int64]},
		{"a NaN probe on integers is not a float", false, isFloat[uint8]},
		{"float64's big extreme is the largest finite power of two", true, func() bool { return big64 == math.Ldexp(1, 1023) }},
		{"float64's small extreme is the smallest subnormal", true, func() bool { return small64 == math.Ldexp(1, -1074) }},
		{"float32's big extreme is the largest finite power of two", true, func() bool { return big32 == math.Ldexp(1, 127) }},
		{"float32's small extreme is the smallest subnormal", true, func() bool { return small32 == math.Ldexp(1, -149) }},
		{"the two float64 NaNs carry different payloads", true, func() bool {
			return math.Float64bits(first64) != math.Float64bits(second64)
		}},
		{"the two float32 NaNs carry different payloads", true, func() bool {
			return math.Float32bits(first32) != math.Float32bits(second32)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			if got := tc.check(); got != tc.expected {
				t.Fatalf("got %v, expected %v", got, tc.expected)
			}
		})
	}
}

func TestRandomInput(t *testing.T) {
	cases := []struct {
		description string
		pattern     string
		expected    string
	}{
		{"sorted floats are non-decreasing", "sorted", "float-sorted"},
		{"sorted integers are non-decreasing", "sorted", "int-sorted"},
		{"reversed floats are non-increasing", "reversed", "float-reversed"},
		{"reversed integers are non-increasing", "reversed", "int-reversed"},
		{"all-equal floats have one value", "all-equal", "float-one-value"},
		{"all-equal integers have one value", "all-equal", "int-one-value"},
		{"sawtooth cycles 0 to 15", "sawtooth", "sawtooth"},
		{"heavy-ties floats draw from -1, 0, 1", "heavy-ties", "float-three-values"},
		{"heavy-ties integers draw from 0, 1, 2", "heavy-ties", "int-three-values"},
		{"nan-payload floats carry NaN exactly every seventh element", "nan-payload", "float-nan-seventh"},
		{"nan-payload integers carry the maximum exactly every seventh element", "nan-payload", "int-max-seventh"},
		{"signed-zero floats carry both zero signs", "signed-zero", "float-both-zero-signs"},
		{"signed-zero integers are zero or small", "signed-zero", "int-signed-zero"},
		{"inf floats carry both infinities", "inf", "float-both-inf"},
		{"inf integers carry both bounds", "inf", "int-both-bounds"},
		{"extreme floats overflow and vanish", "extreme", "float-extreme"},
		{"extreme integers hit both bounds", "extreme", "int-both-bounds"},
		{"all-nan floats are all NaN", "all-nan", "float-all-nan"},
		{"all-nan integers are all zero", "all-nan", "int-all-zero"},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			f := randomInput[float64](1, 200, tc.pattern)
			i := randomInput[int64](1, 200, tc.pattern)
			f32 := randomInput[float32](1, 200, tc.pattern)
			u8 := randomInput[uint8](1, 200, tc.pattern)
			if err := checkShape(tc.expected, f, i, f32, u8); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func checkShape(expected string, f []float64, i []int64, f32 []float32, u8 []uint8) error {
	bad := func(what string) error { return fmt.Errorf("%s", what) }
	switch expected {
	case "float-sorted":
		if !slices.IsSorted(f) || !slices.IsSorted(f32) {
			return bad("floats are not sorted")
		}
	case "int-sorted":
		if !slices.IsSorted(i) || !slices.IsSorted(u8) {
			return bad("integers are not sorted")
		}
	case "float-reversed":
		if !nonIncreasing(f) || !nonIncreasing(f32) {
			return bad("floats are not reversed")
		}
	case "int-reversed":
		if !nonIncreasing(i) || !nonIncreasing(u8) {
			return bad("integers are not reversed")
		}
	case "float-one-value":
		if !allsame(f) || !allsame(f32) {
			return bad("floats differ")
		}
	case "int-one-value":
		if !allsame(i) || !allsame(u8) {
			return bad("integers differ")
		}
	case "sawtooth":
		for k, v := range i {
			if int64(k%16) != v {
				return bad(fmt.Sprintf("sawtooth[%d] = %d", k, v))
			}
		}
	case "float-three-values":
		for k, v := range f {
			if v < -1 || v > 1 || v != math.Trunc(v) {
				return bad(fmt.Sprintf("heavy-ties[%d] = %v", k, v))
			}
		}
	case "int-three-values":
		for k, v := range i {
			if v < 0 || v > 2 {
				return bad(fmt.Sprintf("heavy-ties[%d] = %d", k, v))
			}
		}
	case "float-nan-seventh":
		for k, v := range f {
			if math.IsNaN(v) != (k%7 == 0) {
				return bad(fmt.Sprintf("NaN at %d: %v", k, math.IsNaN(v)))
			}
		}
	case "int-max-seventh":
		for k, v := range i {
			if (v == math.MaxInt64) != (k%7 == 0) {
				return bad(fmt.Sprintf("int64[%d] = %d", k, v))
			}
		}
		for k, v := range u8 {
			if (v == 255) != (k%7 == 0) {
				return bad(fmt.Sprintf("uint8[%d] = %d", k, v))
			}
		}
	case "float-both-zero-signs":
		if !bothZeroSigns(f) {
			return bad("expected +0 and -0")
		}
	case "int-signed-zero":
		for _, v := range i {
			if v < -1 || v > 1 {
				return bad(fmt.Sprintf("signed-zero integer %d outside -1..1", v))
			}
		}
	case "float-both-inf":
		if !bothInf(f) {
			return bad("expected +Inf and -Inf")
		}
	case "int-both-bounds":
		if !bothBounds(i) {
			return bad("expected MinInt64 and MaxInt64")
		}
		if !bothBounds8(u8) {
			return bad("expected 0 and 255")
		}
	case "float-extreme":
		var big, small bool
		for _, v := range f {
			if math.Abs(v) > 1e300 {
				big = true
			}
			if v != 0 && math.Abs(v) < 1e-300 {
				small = true
			}
		}
		if !big || !small {
			return bad("expected overflowing and vanishing magnitudes")
		}
	case "float-all-nan":
		for k, v := range f {
			if !math.IsNaN(v) {
				return bad(fmt.Sprintf("float[%d] = %v, expected NaN", k, v))
			}
		}
	case "int-all-zero":
		for k, v := range i {
			if v != 0 {
				return bad(fmt.Sprintf("int64[%d] = %d, expected 0", k, v))
			}
		}
	}
	return nil
}

func TestRandomInputIsDeterministic(t *testing.T) {
	if !slices.Equal(randomInput[float64](7, 50, "random"), randomInput[float64](7, 50, "random")) {
		t.Fatal("the same seed drew different floats")
	}
	if !slices.Equal(randomInput[int64](7, 50, "inf"), randomInput[int64](7, 50, "inf")) {
		t.Fatal("the same seed drew different integers")
	}
	if slices.Equal(randomInput[float64](7, 50, "random"), randomInput[float64](8, 50, "random")) {
		t.Fatal("different seeds drew the same floats")
	}
	for _, pattern := range oraclePatterns {
		for _, n := range []int{0, 1} {
			if got := randomInput[float32](3, n, pattern); len(got) != n {
				t.Fatalf("%s: n=%d gave %d values", pattern, n, len(got))
			}
		}
	}
}

func nonIncreasing[T gen.Number](d []T) bool {
	for i := 1; i < len(d); i++ {
		if d[i-1] < d[i] {
			return false
		}
	}
	return true
}

func allsame[T comparable](d []T) bool {
	for _, v := range d[1:] {
		if v != d[0] {
			return false
		}
	}
	return true
}

func bothZeroSigns(d []float64) bool {
	var pos, neg bool
	for _, v := range d {
		if v == 0 {
			if math.Signbit(v) {
				neg = true
			} else {
				pos = true
			}
		}
	}
	return pos && neg
}

func bothInf(d []float64) bool {
	var pos, neg bool
	for _, v := range d {
		if math.IsInf(v, 1) {
			pos = true
		}
		if math.IsInf(v, -1) {
			neg = true
		}
	}
	return pos && neg
}

func bothBounds(d []int64) bool {
	var lo, hi bool
	for _, v := range d {
		if v == math.MaxInt64 {
			hi = true
		}
		if v == math.MinInt64 {
			lo = true
		}
	}
	return lo && hi
}

func bothBounds8(d []uint8) bool {
	var lo, hi bool
	for _, v := range d {
		if v == 255 {
			hi = true
		}
		if v == 0 {
			lo = true
		}
	}
	return lo && hi
}

// oracleEqual compares two values of T bitwise: through the float's
// own representation for floats, so NaN payloads and zero signs
// distinguish; by value for integers.
func oracleEqual[T gen.Number](a, b T) bool {
	if isFloat[T]() {
		if floatBits[T]() == 32 {
			return math.Float32bits(float32(a)) == math.Float32bits(float32(b))
		}
		return math.Float64bits(float64(a)) == math.Float64bits(float64(b))
	}
	return a == b
}
