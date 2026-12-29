package gen_test

import (
	"math/rand"
	"slices"

	"github.com/montanaflynn/stats/gen"
)

// Benchmarks use four sizes — allocation-dominated, cache-resident,
// L2-ish and memory-bandwidth — and five patterns. Individual
// benchmark families run the subset that exercises them (design-
// benchmarks §5, §7); the builder supports the full grid.
var benchSizes = []int{8, 1024, 131072, 1048576}

// benchData builds the deterministic dataset for one (type, size,
// pattern) cell. The seed is fixed per construction, so every arm
// (root, gen, manual, pre-converted) measures the same values, and
// reruns on different machines see the same data.
func benchData[T gen.Number](size int, pattern string) []T {
	r := rand.New(rand.NewSource(1))
	d := make([]T, size)
	for i := range d {
		d[i] = randValue[T](r)
	}
	switch pattern {
	case "random":
	case "sorted":
		slices.Sort(d)
	case "reversed":
		slices.Sort(d)
		for i, j := 0, len(d)-1; i < j; i, j = i+1, j-1 {
			d[i], d[j] = d[j], d[i]
		}
	case "all-equal":
		v := d[0]
		for i := range d {
			d[i] = v
		}
	case "sawtooth":
		for i := range d {
			d[i] = T(i % 16)
		}
	}
	return d
}

// randValue draws one type-appropriate random value: full-range
// integers (mixed sign for signed types), [0,1) floats. The predeclared
// types are cased explicitly so each gets its full natural range; a
// named type falls through to the float path, which is deterministic
// and documented even though the benchmark matrix only instantiates
// predeclared types.
func randValue[T gen.Number](r *rand.Rand) T {
	var z T
	switch any(z).(type) {
	case float64:
		return T(r.Float64())
	case float32:
		return T(float32(r.Float64()))
	case uint8:
		return T(uint8(r.Uint32()))
	case uint16:
		return T(uint16(r.Uint32()))
	case uint32:
		return T(r.Uint32())
	case uint64:
		return T(r.Uint64())
	case uint:
		return T(r.Uint64())
	case int8:
		return T(int8(r.Uint32()))
	case int16:
		return T(int16(r.Uint32()))
	case int32:
		return T(int32(r.Uint32()))
	case int64:
		return T(int64(r.Uint64()))
	case int:
		return T(int(r.Uint64()))
	default:
		return T(r.Float64())
	}
}
