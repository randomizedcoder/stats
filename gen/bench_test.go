package gen_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// The benchmark matrix (design-benchmarks §7): per function family,
// sub-benchmarks are named arm/type/size/pattern where the arms are
//
//	root          the root float64 function on float64 data (arm N)
//	<type>        the gen function on that type's data (arm G)
//	manual-<type> convert→root→convert, what a root-only user writes
//	              today for typed data (arm M)
//	preconv-<type> root on data converted once outside the timed
//	              region (arm P: isolates the root call cost)
//
// Sizes 8 / 1024 / 1048576 cover allocation-bound, cache-resident
// and memory-bandwidth regimes. Patterns are picked per family: the
// ones that change the code path (sorting, equal values, ties).

type benchDim struct {
	size    int
	pattern string
}

func dims(patterns ...string) []benchDim {
	var out []benchDim
	for _, size := range benchSizes {
		for _, pattern := range patterns {
			out = append(out, benchDim{size, pattern})
		}
	}
	return out
}

func (d benchDim) String() string { return fmt.Sprintf("%d/%s", d.size, d.pattern) }

// capDims returns the cells whose size is not above max, in their
// original order.
func capDims(ds []benchDim, max int) []benchDim {
	return slices.DeleteFunc(slices.Clone(ds), func(d benchDim) bool { return d.size > max })
}

// typeName reports T's predeclared type name for sub-benchmark
// labels.
func typeName[T gen.Number]() string { return fmt.Sprintf("%T", *new(T)) }

// manualScalar is arm M: the conversion dance every root-only user
// writes for typed data today.
func manualScalar[T gen.Number](f func(stats.Float64Data) (float64, error), d []T) (T, error) {
	f64 := make([]float64, len(d))
	for i, v := range d {
		f64[i] = float64(v)
	}
	m, err := f(f64)
	return T(m), err
}

func runRoot(b *testing.B, d benchDim, f func(stats.Float64Data) (float64, error)) {
	b.Helper()
	b.Run("root/"+d.String(), func(b *testing.B) {
		benchScalar(b, benchData[float64](d.size, d.pattern), benchmarkRoot(f))
	})
}

func runType[T gen.Number](b *testing.B, d benchDim, op func([]T) (T, error)) {
	b.Helper()
	b.Run(typeName[T]()+"/"+d.String(), func(b *testing.B) {
		benchScalar(b, benchData[T](d.size, d.pattern), op)
	})
}

func runManual[T gen.Number](b *testing.B, d benchDim, f func(stats.Float64Data) (float64, error)) {
	b.Helper()
	b.Run(fmt.Sprintf("manual-%T/", *new(T))+d.String(), func(b *testing.B) {
		benchScalar(b, benchData[T](d.size, d.pattern), func(d []T) (T, error) {
			return manualScalar(f, d)
		})
	})
}

func runPreconv[T gen.Number](b *testing.B, d benchDim, f func(stats.Float64Data) (float64, error)) {
	b.Helper()
	b.Run(fmt.Sprintf("preconv-%T/", *new(T))+d.String(), func(b *testing.B) {
		data := benchData[T](d.size, d.pattern)
		pre := make([]float64, len(data))
		for i, v := range data {
			pre[i] = float64(v)
		}
		benchScalar(b, pre, benchmarkRoot(f))
	})
}

// runGenericAllTypes is the G arm across the standard type matrix.
func runGenericAllTypes[T gen.Number](b *testing.B, d benchDim, op func([]T) (T, error)) {
	b.Helper()
	runType[T](b, d, op)
}

func BenchmarkGenMin(b *testing.B) {
	for _, d := range dims("random") {
		runRoot(b, d, stats.Min)
		runGenericAllTypes[float64](b, d, gen.Min[float64])
		runGenericAllTypes[float32](b, d, gen.Min[float32])
		runGenericAllTypes[int32](b, d, gen.Min[int32])
		runGenericAllTypes[uint32](b, d, gen.Min[uint32])
		runGenericAllTypes[int64](b, d, gen.Min[int64])
		runGenericAllTypes[uint64](b, d, gen.Min[uint64])
		runManual[uint32](b, d, stats.Min)
		runManual[int64](b, d, stats.Min)
	}
}

func BenchmarkGenMax(b *testing.B) {
	for _, d := range dims("random") {
		runRoot(b, d, stats.Max)
		runGenericAllTypes[float64](b, d, gen.Max[float64])
		runGenericAllTypes[float32](b, d, gen.Max[float32])
		runGenericAllTypes[int32](b, d, gen.Max[int32])
		runGenericAllTypes[uint32](b, d, gen.Max[uint32])
		runGenericAllTypes[int64](b, d, gen.Max[int64])
		runGenericAllTypes[uint64](b, d, gen.Max[uint64])
		runManual[uint32](b, d, stats.Max)
		runManual[int64](b, d, stats.Max)
	}
}

func BenchmarkGenSum(b *testing.B) {
	for _, d := range dims("random") {
		runRoot(b, d, stats.Sum)
		runGenericAllTypes[float64](b, d, gen.Sum[float64])
		runGenericAllTypes[float32](b, d, gen.Sum[float32])
		runGenericAllTypes[int32](b, d, gen.Sum[int32])
		runGenericAllTypes[uint32](b, d, gen.Sum[uint32])
		runGenericAllTypes[int64](b, d, gen.Sum[int64])
		runGenericAllTypes[uint64](b, d, gen.Sum[uint64])
		runManual[uint32](b, d, stats.Sum)
		runManual[int64](b, d, stats.Sum)
	}
}

func BenchmarkGenArgMin(b *testing.B) {
	for _, d := range dims("random") {
		runRootIndex(b, d, stats.ArgMin)
		runGenIndex[float64](b, d, gen.ArgMin[float64])
		runGenIndex[float32](b, d, gen.ArgMin[float32])
		runGenIndex[int32](b, d, gen.ArgMin[int32])
		runGenIndex[uint32](b, d, gen.ArgMin[uint32])
		runGenIndex[int64](b, d, gen.ArgMin[int64])
		runGenIndex[uint64](b, d, gen.ArgMin[uint64])
		runManualIndex[uint32](b, d, stats.ArgMin)
	}
}

func BenchmarkGenArgMax(b *testing.B) {
	for _, d := range dims("random") {
		runRootIndex(b, d, stats.ArgMax)
		runGenIndex[float64](b, d, gen.ArgMax[float64])
		runGenIndex[float32](b, d, gen.ArgMax[float32])
		runGenIndex[int32](b, d, gen.ArgMax[int32])
		runGenIndex[uint32](b, d, gen.ArgMax[uint32])
		runGenIndex[int64](b, d, gen.ArgMax[int64])
		runGenIndex[uint64](b, d, gen.ArgMax[uint64])
		runManualIndex[uint32](b, d, stats.ArgMax)
	}
}

// Index-producing arms mirror the scalar ones; the result lands in
// the sink like any scalar.
func runRootIndex(b *testing.B, d benchDim, f func(stats.Float64Data) (int, error)) {
	b.Helper()
	b.Run("root/"+d.String(), func(b *testing.B) {
		data := benchData[float64](d.size, d.pattern)
		benchIndex(b, data, func(d []float64) (int, error) { return f(d) })
	})
}

func runGenIndex[T gen.Number](b *testing.B, d benchDim, op func([]T) (int, error)) {
	b.Helper()
	b.Run(fmt.Sprintf("%T/", *new(T))+d.String(), func(b *testing.B) {
		benchIndex(b, benchData[T](d.size, d.pattern), op)
	})
}

func runManualIndex[T gen.Number](b *testing.B, d benchDim, f func(stats.Float64Data) (int, error)) {
	b.Helper()
	b.Run(fmt.Sprintf("manual-%T/", *new(T))+d.String(), func(b *testing.B) {
		benchIndex(b, benchData[T](d.size, d.pattern), func(d []T) (int, error) {
			f64 := make([]float64, len(d))
			for i, v := range d {
				f64[i] = float64(v)
			}
			return f(f64)
		})
	})
}

func BenchmarkGenMedian(b *testing.B) {
	for _, d := range dims("random", "sorted") {
		runRoot(b, d, stats.Median)
		runGenericAllTypes[float64](b, d, gen.Median[float64])
		runGenericAllTypes[float32](b, d, gen.Median[float32])
		runGenericAllTypes[int32](b, d, gen.Median[int32])
		runGenericAllTypes[uint32](b, d, gen.Median[uint32])
		runGenericAllTypes[int64](b, d, gen.Median[int64])
		runGenericAllTypes[uint64](b, d, gen.Median[uint64])
		runManual[uint32](b, d, stats.Median)
		runManual[int64](b, d, stats.Median)
		runPreconv[uint32](b, d, stats.Median)
	}
}

func BenchmarkGenMode(b *testing.B) {
	for _, d := range dims("random", "all-equal") {
		runRootMode(b, d)
		runGenMode[float64](b, d, gen.Mode[float64])
		runGenMode[float32](b, d, gen.Mode[float32])
		runGenMode[int32](b, d, gen.Mode[int32])
		runGenMode[uint32](b, d, gen.Mode[uint32])
		runGenMode[int64](b, d, gen.Mode[int64])
		runGenMode[uint64](b, d, gen.Mode[uint64])
		runManualMode[uint32](b, d)
	}
}

func runRootMode(b *testing.B, d benchDim) {
	b.Helper()
	b.Run("root/"+d.String(), func(b *testing.B) {
		data := benchData[float64](d.size, d.pattern)
		benchSlice(b, data, func(d []float64) ([]float64, error) { return stats.Mode(d) })
	})
}

func runGenMode[T gen.Number](b *testing.B, d benchDim, op func([]T) ([]T, error)) {
	b.Helper()
	b.Run(fmt.Sprintf("%T/", *new(T))+d.String(), func(b *testing.B) {
		benchSlice(b, benchData[T](d.size, d.pattern), op)
	})
}

func runManualMode[T gen.Number](b *testing.B, d benchDim) {
	b.Helper()
	b.Run(fmt.Sprintf("manual-%T/", *new(T))+d.String(), func(b *testing.B) {
		benchSlice(b, benchData[T](d.size, d.pattern), func(d []T) ([]T, error) {
			f64 := make([]float64, len(d))
			for i, v := range d {
				f64[i] = float64(v)
			}
			m, err := stats.Mode(f64)
			out := make([]T, len(m))
			for i, v := range m {
				out[i] = T(v)
			}
			return out, err
		})
	})
}
