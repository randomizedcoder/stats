package gen_test

import (
	"testing"

	"github.com/montanaflynn/stats/gen"
)

// The one-time full 12-type matrix (design-benchmarks §5, §7.6):
// every predeclared numeric type through suite 1's families, one
// representative cell (1024/random) each, for the record. This is
// NOT part of the recurring acceptance matrix — the default six
// types carry the ongoing claims; this family exists so the record
// shows all twelve instantiations compiling and performing sanely.
// Run it once, record it in docs/bench/results-matrix.md.

// allTwelve runs op for each of the twelve predeclared numeric
// types. int and uint are included alongside their sized variants:
// they are distinct predeclared types and the constraint accepts
// them exactly like the rest.
func matrixDim() benchDim { return benchDim{1024, "random"} }

func BenchmarkMatrixMin(b *testing.B) {
	d := matrixDim()
	runType[int](b, d, gen.Min[int])
	runType[int8](b, d, gen.Min[int8])
	runType[int16](b, d, gen.Min[int16])
	runType[int32](b, d, gen.Min[int32])
	runType[int64](b, d, gen.Min[int64])
	runType[uint](b, d, gen.Min[uint])
	runType[uint8](b, d, gen.Min[uint8])
	runType[uint16](b, d, gen.Min[uint16])
	runType[uint32](b, d, gen.Min[uint32])
	runType[uint64](b, d, gen.Min[uint64])
	runType[float32](b, d, gen.Min[float32])
	runType[float64](b, d, gen.Min[float64])
}

func BenchmarkMatrixMedian(b *testing.B) {
	d := matrixDim()
	runType[int](b, d, gen.Median[int])
	runType[int8](b, d, gen.Median[int8])
	runType[int16](b, d, gen.Median[int16])
	runType[int32](b, d, gen.Median[int32])
	runType[int64](b, d, gen.Median[int64])
	runType[uint](b, d, gen.Median[uint])
	runType[uint8](b, d, gen.Median[uint8])
	runType[uint16](b, d, gen.Median[uint16])
	runType[uint32](b, d, gen.Median[uint32])
	runType[uint64](b, d, gen.Median[uint64])
	runType[float32](b, d, gen.Median[float32])
	runType[float64](b, d, gen.Median[float64])
}

func BenchmarkMatrixMean(b *testing.B) {
	d := matrixDim()
	runType[int](b, d, gen.Mean[int])
	runType[int8](b, d, gen.Mean[int8])
	runType[int16](b, d, gen.Mean[int16])
	runType[int32](b, d, gen.Mean[int32])
	runType[int64](b, d, gen.Mean[int64])
	runType[uint](b, d, gen.Mean[uint])
	runType[uint8](b, d, gen.Mean[uint8])
	runType[uint16](b, d, gen.Mean[uint16])
	runType[uint32](b, d, gen.Mean[uint32])
	runType[uint64](b, d, gen.Mean[uint64])
	runType[float32](b, d, gen.Mean[float32])
	runType[float64](b, d, gen.Mean[float64])
}

func BenchmarkMatrixMode(b *testing.B) {
	d := matrixDim()
	runTypeSlice[int](b, d, gen.Mode[int])
	runTypeSlice[int8](b, d, gen.Mode[int8])
	runTypeSlice[int16](b, d, gen.Mode[int16])
	runTypeSlice[int32](b, d, gen.Mode[int32])
	runTypeSlice[int64](b, d, gen.Mode[int64])
	runTypeSlice[uint](b, d, gen.Mode[uint])
	runTypeSlice[uint8](b, d, gen.Mode[uint8])
	runTypeSlice[uint16](b, d, gen.Mode[uint16])
	runTypeSlice[uint32](b, d, gen.Mode[uint32])
	runTypeSlice[uint64](b, d, gen.Mode[uint64])
	runTypeSlice[float32](b, d, gen.Mode[float32])
	runTypeSlice[float64](b, d, gen.Mode[float64])
}
