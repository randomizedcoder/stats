package gen_test

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Suite 2: benchmarks for the WP4 functions. The type matrix is
// deliberately reduced to {float64, uint32, int64} plus the root and
// manual-uint32 arms — the full type claims are established by
// suite 1; suite 2 answers the per-family cost questions. Sizes are
// {8, 1024, 1048576} for elementwise families, {1024, 1048576} for
// sort-bound ones, and {1024, window 4} for the moving family (whose
// cost scales with window×length), plus one {131072, window 1000}
// cell per moving family for the deque regime. All rows use the
// random pattern.

func suite2Dims(family string) []benchDim {
	switch family {
	case "sortbound":
		return dims("random")[1:] // drop size 8: sorting 8 elements is noise
	case "moving":
		return []benchDim{{1024, "random"}}
	default:
		return dims("random")
	}
}

func BenchmarkGenCumulativeSum(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRootSlice(b, d, func(d []float64) ([]float64, error) { return stats.CumulativeSum(d) })
		runTypeSlice[float64](b, d, gen.CumulativeSum[float64])
		runTypeSlice[uint32](b, d, gen.CumulativeSum[uint32])
		runTypeSlice[int64](b, d, gen.CumulativeSum[int64])
		runManualSlice[uint32](b, d, func(d []uint32) ([]uint32, error) {
			f64 := make([]float64, len(d))
			for i, v := range d {
				f64[i] = float64(v)
			}
			r, err := stats.CumulativeSum(f64)
			out := make([]uint32, len(r))
			for i, v := range r {
				out[i] = uint32(v)
			}
			return out, err
		})
	}
}

func BenchmarkGenCumulativeMin(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRootSlice(b, d, func(d []float64) ([]float64, error) { return stats.CumulativeMin(d) })
		runTypeSlice[float64](b, d, gen.CumulativeMin[float64])
		runTypeSlice[uint32](b, d, gen.CumulativeMin[uint32])
		runTypeSlice[int64](b, d, gen.CumulativeMin[int64])
	}
}

func BenchmarkGenDiff(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRootSlice(b, d, func(d []float64) ([]float64, error) { return stats.Diff(d) })
		runTypeSlice[float64](b, d, gen.Diff[float64])
		runTypeSlice[uint32](b, d, gen.Diff[uint32])
		runTypeSlice[int64](b, d, gen.Diff[int64])
	}
}

func BenchmarkGenClip(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRootSlice(b, d, func(d []float64) ([]float64, error) { return stats.Clip(d, 0.25, 0.75) })
		b.Run("float64/"+d.String(), func(b *testing.B) {
			benchSlice(b, benchData[float64](d.size, d.pattern), func(d []float64) ([]float64, error) {
				return gen.Clip(d, 0.25, 0.75)
			})
		})
		b.Run("uint32/"+d.String(), func(b *testing.B) {
			benchSlice(b, benchData[uint32](d.size, d.pattern), func(d []uint32) ([]uint32, error) {
				return gen.Clip(d, 1000000000, 3000000000)
			})
		})
		b.Run("int64/"+d.String(), func(b *testing.B) {
			benchSlice(b, benchData[int64](d.size, d.pattern), func(d []int64) ([]int64, error) {
				return gen.Clip(d, -1000000000, 1000000000)
			})
		})
	}
}

func BenchmarkGenProduct(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRoot(b, d, stats.Product)
		runType[float64](b, d, gen.Product[float64])
		runType[uint32](b, d, gen.Product[uint32])
		runType[int64](b, d, gen.Product[int64])
		runManual[uint32](b, d, stats.Product)
	}
}

func BenchmarkGenRange(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRoot(b, d, stats.Range)
		runType[float64](b, d, gen.Range[float64])
		runType[uint32](b, d, gen.Range[uint32])
		runType[int64](b, d, gen.Range[int64])
		runManual[uint32](b, d, stats.Range)
	}
}

func BenchmarkGenChebyshevDistance(b *testing.B) {
	for _, d := range suite2Dims("") {
		b.Run("root/"+d.String(), func(b *testing.B) {
			x := benchData[float64](d.size, d.pattern)
			y := benchData[float64](d.size, "reversed")
			benchScalar(b, x, func(x []float64) (float64, error) { return stats.ChebyshevDistance(x, y) })
		})
		runPair[float64](b, d)
		runPair[uint32](b, d)
		runPair[int64](b, d)
	}
}

func runPair[T gen.Number](b *testing.B, d benchDim) {
	b.Helper()
	b.Run(typeName[T]()+"/"+d.String(), func(b *testing.B) {
		x := benchData[T](d.size, d.pattern)
		y := benchData[T](d.size, "reversed")
		benchScalar(b, x, func(x []T) (T, error) { return gen.ChebyshevDistance(x, y) })
	})
}

func BenchmarkGenPercentileNearestRank(b *testing.B) {
	for _, d := range suite2Dims("sortbound") {
		runRoot(b, d, func(d stats.Float64Data) (float64, error) {
			return stats.PercentileNearestRank(d, 50)
		})
		runType[float64](b, d, func(d []float64) (float64, error) {
			return gen.PercentileNearestRank(d, 50)
		})
		runType[uint32](b, d, func(d []uint32) (uint32, error) {
			return gen.PercentileNearestRank(d, 50)
		})
		runType[int64](b, d, func(d []int64) (int64, error) {
			return gen.PercentileNearestRank(d, 50)
		})
	}
}

func BenchmarkGenWinsorize(b *testing.B) {
	for _, d := range suite2Dims("sortbound") {
		runRootSlice(b, d, func(d []float64) ([]float64, error) { return stats.Winsorize(d, 0.1) })
		b.Run("float64/"+d.String(), func(b *testing.B) {
			benchSlice(b, benchData[float64](d.size, d.pattern), func(d []float64) ([]float64, error) {
				return gen.Winsorize(d, 0.1)
			})
		})
		b.Run("uint32/"+d.String(), func(b *testing.B) {
			benchSlice(b, benchData[uint32](d.size, d.pattern), func(d []uint32) ([]uint32, error) {
				return gen.Winsorize(d, 0.1)
			})
		})
		b.Run("int64/"+d.String(), func(b *testing.B) {
			benchSlice(b, benchData[int64](d.size, d.pattern), func(d []int64) ([]int64, error) {
				return gen.Winsorize(d, 0.1)
			})
		})
	}
}

// The moving families run at two windows. The default cells use
// window 4 at n=1024, where the per-window scan is the right
// algorithm; the wide cells use window wideMovingWindow over tens of
// thousands of windows, the shape the monotonic deque exists for
// (gen/moving.go enables it from window 12 for floats and 24 for
// integers, over 64+ windows).
// Without the wide cells no suite would time the deque at all.
//
// The linear families (min, max, sum) take 131072 elements. The
// median sorts every window, so at that length its cell costs
// several seconds and a gigabyte of allocation per op; its cell is
// a sixteenth as long, which still leaves 15,000 windows — far into
// the deque regime — at a price a dev-tier run can afford. Both
// lengths are gated on the tier keeping the 131072 size class.
const (
	wideMovingWindow     = 1000
	wideMovingGate       = 131072
	wideMovingSize       = 131072
	wideMovingMedianSize = 16384
)

func wideMovingDim(size int) (benchDim, bool) {
	if !slices.Contains(benchSizes, wideMovingGate) {
		return benchDim{}, false
	}
	return benchDim{size, fmt.Sprintf("random,w=%d", wideMovingWindow)}, true
}

// crossoverMovingWindows holds the windows at which gen/moving.go
// switches from scanning each window to the deque (12 for floats,
// 24 for integers) and the window between them that the design
// target names. Every other cell in the suite either always scans
// or always uses the deque; these time the switch itself, so a
// change to the constants shows as a base-versus-head difference.
var crossoverMovingWindows = []int{12, 16, 24}

func crossoverMovingDims() []benchDim {
	if !slices.Contains(benchSizes, wideMovingGate) {
		return nil
	}
	dims := make([]benchDim, 0, len(crossoverMovingWindows))
	for _, window := range crossoverMovingWindows {
		dims = append(dims, benchDim{wideMovingSize, fmt.Sprintf("random,w=%d", window)})
	}
	return dims
}

func BenchmarkGenMovingMin(b *testing.B) {
	for _, d := range suite2Dims("moving") {
		runMovingFamily(b, d, 4, stats.MovingMin, gen.MovingMin[float64], gen.MovingMin[uint32], gen.MovingMin[int64])
	}
	if d, ok := wideMovingDim(wideMovingSize); ok {
		runMovingFamily(b, d, wideMovingWindow, stats.MovingMin, gen.MovingMin[float64], gen.MovingMin[uint32], gen.MovingMin[int64])
	}
	for _, d := range crossoverMovingDims() {
		window, _ := strconv.Atoi(strings.TrimPrefix(d.pattern, "random,w="))
		runMovingFamily(b, d, window, stats.MovingMin, gen.MovingMin[float64], gen.MovingMin[uint32], gen.MovingMin[int64])
	}
}

func BenchmarkGenMovingMedian(b *testing.B) {
	for _, d := range suite2Dims("moving") {
		runMovingFamily(b, d, 4, stats.MovingMedian, gen.MovingMedian[float64], gen.MovingMedian[uint32], gen.MovingMedian[int64])
	}
	if d, ok := wideMovingDim(wideMovingMedianSize); ok {
		runMovingFamily(b, d, wideMovingWindow, stats.MovingMedian, gen.MovingMedian[float64], gen.MovingMedian[uint32], gen.MovingMedian[int64])
	}
}

func BenchmarkGenMovingSum(b *testing.B) {
	for _, d := range suite2Dims("moving") {
		runMovingFamily(b, d, 4, stats.MovingSum, gen.MovingSum[float64], gen.MovingSum[uint32], gen.MovingSum[int64])
	}
	if d, ok := wideMovingDim(wideMovingSize); ok {
		runMovingFamily(b, d, wideMovingWindow, stats.MovingSum, gen.MovingSum[float64], gen.MovingSum[uint32], gen.MovingSum[int64])
	}
}

func runMovingFamily(b *testing.B, d benchDim, window int,
	root func(stats.Float64Data, int) ([]float64, error),
	genF func([]float64, int) ([]float64, error),
	genU func([]uint32, int) ([]uint32, error),
	genI func([]int64, int) ([]int64, error),
) {
	b.Helper()
	// A label may carry a suffix after a comma ("random,w=1000");
	// the data pattern is what precedes it.
	dataPattern, _, _ := strings.Cut(d.pattern, ",")
	b.Run("root/"+d.String(), func(b *testing.B) {
		benchSlice(b, benchData[float64](d.size, dataPattern), func(d []float64) ([]float64, error) {
			return root(d, window)
		})
	})
	b.Run("float64/"+d.String(), func(b *testing.B) {
		benchSlice(b, benchData[float64](d.size, dataPattern), func(d []float64) ([]float64, error) {
			return genF(d, window)
		})
	})
	b.Run("uint32/"+d.String(), func(b *testing.B) {
		benchSlice(b, benchData[uint32](d.size, dataPattern), func(d []uint32) ([]uint32, error) {
			return genU(d, window)
		})
	})
	b.Run("int64/"+d.String(), func(b *testing.B) {
		benchSlice(b, benchData[int64](d.size, dataPattern), func(d []int64) ([]int64, error) {
			return genI(d, window)
		})
	})
}

// runTypeSlice is runType for slice-valued functions.
func runTypeSlice[T gen.Number](b *testing.B, d benchDim, op func([]T) ([]T, error)) {
	b.Helper()
	b.Run(typeName[T]()+"/"+d.String(), func(b *testing.B) {
		benchSlice(b, benchData[T](d.size, d.pattern), op)
	})
}

// runRootSlice times a root slice-valued call on float64 data.
func runRootSlice(b *testing.B, d benchDim, f func([]float64) ([]float64, error)) {
	b.Helper()
	b.Run("root/"+d.String(), func(b *testing.B) {
		benchSlice(b, benchData[float64](d.size, d.pattern), f)
	})
}

// runManualSlice times arm M for slice-valued functions.
func runManualSlice[T gen.Number](b *testing.B, d benchDim, f func([]T) ([]T, error)) {
	b.Helper()
	b.Run("manual-"+typeName[T]()+"/"+d.String(), func(b *testing.B) {
		benchSlice(b, benchData[T](d.size, d.pattern), f)
	})
}
