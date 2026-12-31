package gen_test

import (
	"math/rand"
	"os"
	"slices"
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

// kendallPairDims lists the KendallTauPairs cells. By default only
// n=1024: with two variables that are not the same the root
// package's loop branches unpredictably and is several times slower
// than on a variable compared with itself, and at 131,072 one
// iteration takes minutes. The larger sizes run with
// BENCH_KENDALL_FULL=1.
func kendallPairDims() []benchDim {

	sizes := []int{1024}
	if os.Getenv("BENCH_KENDALL_FULL") == "1" {
		sizes = nil
		for _, d := range dims("random") {
			if d.size >= 1024 {
				sizes = append(sizes, d.size)
			}
		}
	}
	var out []benchDim
	for _, size := range sizes {
		for _, pattern := range []string{"shuffled", "reversed", "ties", "all-equal-x"} {
			out = append(out, benchDim{size, pattern})
		}
	}
	return out
}

// benchPair returns two variables of the size in the relation named
// by the pattern, from the benchmark's seeded generator: shuffled is
// one a permutation of the other, reversed one the negation of the
// sorted other, and ties values from a small alphabet in both.
func benchPair(size int, pattern string) (x, y []float64) {
	r := rand.New(rand.NewSource(7))
	x = benchData[float64](size, "random")
	switch pattern {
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
			x[i] = float64(r.Intn(8))
			y = append(y, float64(r.Intn(5)))
		}
	case "all-equal-x":
		// One run of the whole length: the worst pattern for the
		// sorted count, whose cost does not fall when x is equal.
		for i := range x {
			x[i] = 1
			y = append(y, float64(r.Intn(1000)))
		}
	}
	return x, y
}

// BenchmarkGenKendallTauPairs times KendallTau on two variables that
// are not the same: the relationship between them decides how the
// root package's pair loop branches and how many runs of equal x the
// sorted count meets, down to the one run of all-equal-x.
func BenchmarkGenKendallTauPairs(b *testing.B) {
	for _, d := range kendallPairDims() {
		x, y := benchPair(d.size, d.pattern)
		b.Run("root/"+d.String(), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkSink, _ = stats.KendallTau(x, y)
			}
		})
		b.Run("float64/"+d.String(), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkSink, _ = gen.KendallTau(x, y)
			}
		})
		b.Run("float32/"+d.String(), func(b *testing.B) {
			x32, y32 := toSlice[float32](x), toSlice[float32](y)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				v, _ := gen.KendallTau(x32, y32)
				benchmarkSink = float64(v)
			}
		})
	}
}
