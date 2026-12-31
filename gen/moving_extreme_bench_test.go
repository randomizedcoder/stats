package gen_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/montanaflynn/stats/gen"
)

// BenchmarkMovingExtrema measures the scan and deque crossover on large
// inputs, including the stack and heap deque widths.
func BenchmarkMovingExtrema(b *testing.B) {
	floats := benchData[float64](100_000, "random")
	counters := benchData[uint32](100_000, "random")
	windows := []int{3, 16, 32, 64, 100, 1000}
	benchMovingExtrema(b, "random/float64", floats, windows)
	benchMovingExtrema(b, "random/uint32", counters, windows)

	withNaNs := benchData[float64](100_000, "random")
	for i := 0; i < len(withNaNs); i += 50 {
		withNaNs[i] = math.NaN()
	}
	benchMovingExtrema(b, "nan/float64", withNaNs, []int{32, 1000})
	benchMovingExtrema(b, "rising/float64", benchData[float64](100_000, "sorted"), []int{32, 1000})
	benchMovingExtrema(b, "equal/float64", benchData[float64](100_000, "all-equal"), []int{32, 1000})
	for i := range withNaNs {
		withNaNs[i] = math.NaN()
	}
	benchMovingExtrema(b, "allnan/float64", withNaNs, []int{1000})
}

func benchMovingExtrema[T gen.Number](b *testing.B, dataset string, input []T, windows []int) {
	b.Helper()
	for _, op := range []struct {
		name string
		run  func([]T, int) ([]T, error)
	}{
		{"min", gen.MovingMin[T]},
		{"max", gen.MovingMax[T]},
	} {
		for _, window := range windows {
			b.Run(fmt.Sprintf("%s/%s/window=%d", op.name, dataset, window), func(b *testing.B) {
				benchSlice(b, input, func(input []T) ([]T, error) {
					return op.run(input, window)
				})
			})
		}
	}
}
