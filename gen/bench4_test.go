package gen_test

import (
	"os"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Suite 4: the Tier 3 Float-only families (design-benchmarks §7.4):
// correlation cluster, entropy, sigmoid/softmax, regression. Arms
// N/G/M on the float types only ({float64, float32} + root +
// manual-float32), since the constraint refuses everything else.
// Sizes follow the suite-2 classes: single-pass families get the
// elementwise set, Spearman (which ranks, so it sorts) the
// sortbound set.

func BenchmarkGenEntropy(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRoot(b, d, stats.Entropy)
		runType[float64](b, d, gen.Entropy[float64])
		runType[float32](b, d, gen.Entropy[float32])
		runManual[float32](b, d, stats.Entropy)
	}
}

func BenchmarkGenSigmoid(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRootSlice(b, d, func(d []float64) ([]float64, error) { return stats.Sigmoid(d) })
		runTypeSlice[float64](b, d, gen.Sigmoid[float64])
		runTypeSlice[float32](b, d, gen.Sigmoid[float32])
		runManualSlice[float32](b, d, func(d []float32) ([]float32, error) {
			f64 := make([]float64, len(d))
			for i, v := range d {
				f64[i] = float64(v)
			}
			r, err := stats.Sigmoid(f64)
			out := make([]float32, len(r))
			for i, v := range r {
				out[i] = float32(v)
			}
			return out, err
		})
	}
}

func BenchmarkGenSoftMax(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRootSlice(b, d, func(d []float64) ([]float64, error) { return stats.SoftMax(d) })
		runTypeSlice[float64](b, d, gen.SoftMax[float64])
		runTypeSlice[float32](b, d, gen.SoftMax[float32])
	}
}

func BenchmarkGenCorrelation(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRoot(b, d, func(in stats.Float64Data) (float64, error) {
			return stats.Correlation(in, in)
		})
		runType[float64](b, d, func(in []float64) (float64, error) {
			return gen.Correlation(in, in)
		})
		runType[float32](b, d, func(in []float32) (float32, error) {
			return gen.Correlation(in, in)
		})
		runManual[float32](b, d, func(in stats.Float64Data) (float64, error) {
			return stats.Correlation(in, in)
		})
	}
}

func BenchmarkGenSpearman(b *testing.B) {
	for _, d := range suite2Dims("sortbound") {
		runRoot(b, d, func(in stats.Float64Data) (float64, error) {
			return stats.Spearman(in, in)
		})
		runType[float64](b, d, func(in []float64) (float64, error) {
			return gen.Spearman(in, in)
		})
		runType[float32](b, d, func(in []float32) (float32, error) {
			return gen.Spearman(in, in)
		})
		runManual[float32](b, d, func(in stats.Float64Data) (float64, error) {
			return stats.Spearman(in, in)
		})
	}
}

// kendallDefaultMaxSize is the largest KendallTau cell the default
// tiers run. KendallTau is O(n²): at n=1M one iteration is 11.5
// minutes on the pinned amd64 core, so that cell costs more than an
// hour per arm and still carries a ±12% interval at n=10
// (docs/bench/results-phase4.md) — the least informative and most
// expensive cell in the inventory, because the kernel amortizes
// the conversions at every size. It runs with BENCH_KENDALL_FULL=1;
// its acceptance record for both machines is on file.
const kendallDefaultMaxSize = 131072

func kendallDims() []benchDim {
	if os.Getenv("BENCH_KENDALL_FULL") == "1" {
		return suite2Dims("")
	}
	return capDims(suite2Dims(""), kendallDefaultMaxSize)
}

func BenchmarkGenKendallTau(b *testing.B) {
	for _, d := range kendallDims() {
		runRoot(b, d, func(in stats.Float64Data) (float64, error) {
			return stats.KendallTau(in, in)
		})
		runType[float64](b, d, func(in []float64) (float64, error) {
			return gen.KendallTau(in, in)
		})
		runType[float32](b, d, func(in []float32) (float32, error) {
			return gen.KendallTau(in, in)
		})
	}
}

func BenchmarkGenAutoCorrelation(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRoot(b, d, func(in stats.Float64Data) (float64, error) {
			return stats.AutoCorrelation(in, 1)
		})
		runType[float64](b, d, func(in []float64) (float64, error) {
			return gen.AutoCorrelation(in, 1)
		})
		runType[float32](b, d, func(in []float32) (float32, error) {
			return gen.AutoCorrelation(in, 1)
		})
	}
}

// benchSeriesData builds a regression series from the deterministic
// benchmark data: X is the index, Y the datum.
func benchSeriesRoot(d benchDim) stats.Series {
	data := benchData[float64](d.size, d.pattern)
	s := make(stats.Series, len(data))
	for i, v := range data {
		s[i] = stats.Coordinate{X: float64(i), Y: v}
	}
	return s
}

func benchSeriesGen[T gen.Float](d benchDim) gen.Series[T] {
	data := benchData[T](d.size, d.pattern)
	s := make(gen.Series[T], len(data))
	for i, v := range data {
		s[i] = gen.Coordinate[T]{X: T(i), Y: v}
	}
	return s
}

func BenchmarkGenLinearRegression(b *testing.B) {
	for _, d := range suite2Dims("") {
		root := benchSeriesRoot(d)
		b.Run("root/"+d.String(), func(b *testing.B) {
			timeSeriesRoot(b, func() (stats.Series, error) { return stats.LinearRegression(root) })
		})
		g64 := benchSeriesGen[float64](d)
		b.Run("float64/"+d.String(), func(b *testing.B) {
			benchSeries(b, func() (gen.Series[float64], error) { return gen.LinearRegression(g64) })
		})
		g32 := benchSeriesGen[float32](d)
		b.Run("float32/"+d.String(), func(b *testing.B) {
			benchSeries(b, func() (gen.Series[float32], error) { return gen.LinearRegression(g32) })
		})
		b.Run("manual-float32/"+d.String(), func(b *testing.B) {
			f64 := make(stats.Series, len(g32))
			for i, c := range g32 {
				f64[i] = stats.Coordinate{X: float64(c.X), Y: float64(c.Y)}
			}
			benchSeries(b, func() (gen.Series[float32], error) {
				r, err := stats.LinearRegression(f64)
				out := make(gen.Series[float32], len(r))
				for i, c := range r {
					out[i] = gen.Coordinate[float32]{X: float32(c.X), Y: float32(c.Y)}
				}
				return out, err
			})
		})
	}
}

// timeSeriesRoot times a root series-producing operation with the
// standard sink discipline.
func timeSeriesRoot(b *testing.B, op func() (stats.Series, error)) {
	b.Helper()
	b.ReportAllocs()
	if _, err := op(); err != nil {
		b.Fatalf("setup: %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, err := op()
		benchmarkSink, _ = float64(len(s)), err
	}
}

// benchSeries times a series-producing operation with the standard
// sink discipline; the sink stores the series length.
func benchSeries[T gen.Float](b *testing.B, op func() (gen.Series[T], error)) {
	b.Helper()
	b.ReportAllocs()
	if _, err := op(); err != nil {
		b.Fatalf("setup: %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, err := op()
		benchmarkSink, _ = float64(len(s)), err
	}
}
