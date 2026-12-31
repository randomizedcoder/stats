package gen

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"sort"
	"testing"

	"github.com/montanaflynn/stats"
)

// The micro suite measures the primitives underneath the generic
// implementations (design-benchmarks §7.5) so a regression in
// conversion, sorting, comparison or loop shape is visible without
// running the full matrix. It lives in the internal test package
// because it times unexported helpers.

var benchmarkSink float64

func microData[T Number](size int, pattern string) []T {
	r := rand.New(rand.NewSource(1))
	d := make([]T, size)
	for i := range d {
		var z T
		switch any(z).(type) {
		case float64, float32:
			d[i] = T(r.Float64())
		default:
			d[i] = T(r.Uint64())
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
	}
	return d
}

func BenchmarkMicroConvertTo(b *testing.B) {
	for _, size := range []int{1024, 131072} {
		for _, tn := range []string{"uint32", "int64", "float32"} {
			b.Run(tn+"/"+benchSizeName(size), func(b *testing.B) {
				switch tn {
				case "uint32":
					benchConvertTo(b, size, microData[uint32](size, "random"))
				case "int64":
					benchConvertTo(b, size, microData[int64](size, "random"))
				default:
					benchConvertTo(b, size, microData[float32](size, "random"))
				}
			})
		}
	}
}

func benchConvertTo[T Number](b *testing.B, size int, data []T) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkSink = float64(len(toF64(data)))
	}
}

func BenchmarkMicroConvertFrom(b *testing.B) {
	for _, size := range []int{1024, 131072} {
		for _, tn := range []string{"uint32", "int64", "float32"} {
			b.Run(tn+"/"+benchSizeName(size), func(b *testing.B) {
				data := toF64(microData[float64](size, "random"))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					switch tn {
					case "uint32":
						benchmarkSink = float64(len(fromF64[uint32](data)))
					case "int64":
						benchmarkSink = float64(len(fromF64[int64](data)))
					default:
						benchmarkSink = float64(len(fromF64[float32](data)))
					}
				}
			})
		}
	}
}

func BenchmarkMicroSort(b *testing.B) {
	for _, size := range []int{1024, 131072} {
		b.Run("slices-float64/"+benchSizeName(size), func(b *testing.B) {
			data := microData[float64](size, "random")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				c := append([]float64(nil), data...)
				slices.Sort(c)
				benchmarkSink = c[0]
			}
		})
		b.Run("slices-uint32/"+benchSizeName(size), func(b *testing.B) {
			data := microData[uint32](size, "random")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				c := append([]uint32(nil), data...)
				slices.Sort(c)
				benchmarkSink = float64(c[0])
			}
		})
		b.Run("sortpkg-float64/"+benchSizeName(size), func(b *testing.B) {
			data := microData[float64](size, "random")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				c := append([]float64(nil), data...)
				sort.Float64s(c)
				benchmarkSink = c[0]
			}
		})
	}
}

// BenchmarkMicroDiff times the conditional subtraction that guards
// unsigned wraparound against the naive form, paired inputs of both
// orderings.
func BenchmarkMicroDiff(b *testing.B) {
	type pair struct {
		a, b uint32
	}
	r := rand.New(rand.NewSource(1))
	ascending := make([]pair, 1024)
	descending := make([]pair, 1024)
	for i := range ascending {
		x, y := r.Uint32(), r.Uint32()
		if x < y {
			x, y = y, x
		}
		ascending[i] = pair{x, y}
		descending[i] = pair{y, x}
	}
	for _, tc := range []struct {
		name  string
		ps    []pair
		naive bool
	}{
		{"conditional/ascending", ascending, false},
		{"conditional/wrapping", descending, false},
		{"naive/ascending", ascending, true},
		{"naive/wrapping", descending, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			ps := tc.ps
			b.ReportAllocs()
			b.ResetTimer()
			var acc uint32
			for i := 0; i < b.N; i++ {
				for _, p := range ps {
					if tc.naive {
						// naive form: wraps on descending data
						acc += p.a - p.b
					} else if p.a > p.b {
						acc += p.a - p.b
					} else {
						acc += p.b - p.a
					}
				}
				benchmarkSink = float64(acc)
				acc = 0
			}
		})
	}
}

func BenchmarkMicroIsNaN(b *testing.B) {
	data := microData[float64](1024, "random")
	data[13] = math.NaN()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n := 0
		for _, v := range data {
			if isNaN(v) {
				n++
			}
		}
		benchmarkSink = float64(n)
	}
}

func BenchmarkMicroLoop(b *testing.B) {
	for _, size := range []int{1024, 1048576} {
		u := microData[uint32](size, "random")
		f := microData[float64](size, "random")
		b.Run("generic-uint32/"+benchSizeName(size), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkSink = float64(loopSum(u))
			}
		})
		b.Run("typed-uint32/"+benchSizeName(size), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var sum uint32
				for _, v := range u {
					sum += v
				}
				benchmarkSink = float64(sum)
			}
		})
		b.Run("generic-float64/"+benchSizeName(size), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkSink = loopSum(f)
			}
		})
	}
}

func loopSum[T Number](d []T) (sum T) {
	for _, v := range d {
		sum += v
	}
	return
}

func benchSizeName(size int) string {
	switch size {
	case 8:
		return "8"
	case 1024:
		return "1024"
	case 131072:
		return "131072"
	case 1048576:
		return "1048576"
	}
	return "other"
}

// kendallPair builds the two variables of a KendallTau call in the
// relation that matters to its cost: the same values (every pair
// concordant, the loop's best case), one a shuffle of the other
// (about half the pairs discordant, the loop's worst case for its
// branches), one the reverse of the other (every pair discordant),
// and values from a small alphabet (long runs of equal x).
func kendallPair(size int, pattern string) (x, y []float64) {
	r := rand.New(rand.NewSource(1))
	x = make([]float64, size)
	for i := range x {
		x[i] = r.Float64()
	}
	switch pattern {
	case "same":
		y = slices.Clone(x)
	case "shuffled":
		y = slices.Clone(x)
		r.Shuffle(len(y), func(i, j int) { y[i], y[j] = y[j], y[i] })
	case "reversed":
		slices.Sort(x)
		y = make([]float64, size)
		for i, v := range x {
			y[i] = -v
		}
	case "ties":
		for i := range x {
			x[i] = float64(i % 8)
		}
		y = slices.Clone(x)
		r.Shuffle(len(y), func(i, j int) { y[i], y[j] = y[j], y[i] })
	}
	return x, y
}

// BenchmarkKendallCrossover times the root package's quadratic pair
// loop against the sorted count that replaces it above a crossover,
// on the same data, at the sizes around which that crossover falls.
// kendallCrossoverN is set from its results
// (docs/bench/results-perf.md, P2).
func BenchmarkKendallCrossover(b *testing.B) {
	for _, size := range []int{16, 32, 64, 128, 256, 512, 1024, 4096} {
		for _, pattern := range []string{"same", "shuffled", "reversed", "ties"} {
			x, y := kendallPair(size, pattern)
			b.Run(fmt.Sprintf("quadratic/%d/%s", size, pattern), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					benchmarkSink, _ = stats.KendallTau(x, y)
				}
			})
			b.Run(fmt.Sprintf("sorted/%d/%s", size, pattern), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					benchmarkSink, _ = kendallTau(x, y)
				}
			})
		}
	}
}
