// perf-ab: head-only
package gen

// This file names kendallTau and kendallCrossoverN, which exist only
// since the sorted pair count; the marker above keeps perf-ab from
// copying it onto a base revision, where it would not compile.

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/montanaflynn/stats"
)

// KendallTauFastForOracle exposes kendallTau to the external oracle
// tests at every size, below the crossover included. It exists only
// in the test build and is not API.
func KendallTauFastForOracle(x, y []float64) (float64, error) { return kendallTau(x, y) }

// KendallCrossoverNForTest reports the crossover to the external tests.
func KendallCrossoverNForTest() int { return kendallCrossoverN }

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
