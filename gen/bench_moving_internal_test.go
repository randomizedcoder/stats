package gen

import (
	"fmt"
	"testing"
)

// BenchmarkMovingCrossover times a scan of every window against the
// deque that replaces it, on the same data, at the windows around
// which the crossovers fall and for every type the two paths treat
// alike (floats and integers). The scan is the loop MovingMin runs
// when the deque is off: one call to Min per output value. The
// constants in useMovingDeque are set from its results
// (docs/bench/results-perf.md, P3).
func BenchmarkMovingCrossover(b *testing.B) {
	for _, window := range []int{8, 12, 16, 20, 24, 28, 32} {
		b.Run(fmt.Sprintf("float64/window=%d", window), func(b *testing.B) {
			benchMovingCrossover[float64](b, window)
		})
		b.Run(fmt.Sprintf("float32/window=%d", window), func(b *testing.B) {
			benchMovingCrossover[float32](b, window)
		})
		b.Run(fmt.Sprintf("int64/window=%d", window), func(b *testing.B) {
			benchMovingCrossover[int64](b, window)
		})
		b.Run(fmt.Sprintf("int32/window=%d", window), func(b *testing.B) {
			benchMovingCrossover[int32](b, window)
		})
		b.Run(fmt.Sprintf("uint64/window=%d", window), func(b *testing.B) {
			benchMovingCrossover[uint64](b, window)
		})
		b.Run(fmt.Sprintf("uint32/window=%d", window), func(b *testing.B) {
			benchMovingCrossover[uint32](b, window)
		})
		b.Run(fmt.Sprintf("int8/window=%d", window), func(b *testing.B) {
			benchMovingCrossover[int8](b, window)
		})
		b.Run(fmt.Sprintf("uint8/window=%d", window), func(b *testing.B) {
			benchMovingCrossover[uint8](b, window)
		})
	}
}

func benchMovingCrossover[T Number](b *testing.B, window int) {
	b.Helper()
	data := microData[T](100_000, "random")
	windows := len(data) - window + 1
	b.Run("scan", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			output := make([]T, windows)
			for j := range output {
				// Min cannot fail here since every window is non-empty
				output[j], _ = Min(data[j : j+window])
			}
			benchmarkSink = float64(output[0])
		}
	})
	b.Run("deque", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			benchmarkSink = float64(movingExtreme(data, window, false)[0])
		}
	})
}
