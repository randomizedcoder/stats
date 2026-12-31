package gen_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// The moving extrema against the per-window scalar reference over
// random inputs (design-perf §6): every oracle pattern, on float64,
// float32, int64, uint32 and a named uint64, with windows chosen to
// land on both sides of each crossover constant in gen/moving.go —
// the window width and the number of complete windows. The fixed
// vectors in moving_extreme_test.go cover the constants themselves;
// this covers everything around them.
func TestMovingExtremaRandom(t *testing.T) {
	const expected = "bitwise equal to the scalar reference on every window, input unchanged"
	type oracleCase struct {
		description string
		pattern     string
		expected    string
	}
	cases := make([]oracleCase, 0, len(oraclePatterns))
	for _, pattern := range oraclePatterns {
		cases = append(cases, oracleCase{pattern, pattern, expected})
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			checkMovingExtremaRandom[float64](t, tc.pattern)
			checkMovingExtremaRandom[float32](t, tc.pattern)
			checkMovingExtremaRandom[int64](t, tc.pattern)
			checkMovingExtremaRandom[uint32](t, tc.pattern)
			checkMovingExtremaRandom[namedUint64](t, tc.pattern)
		})
	}
}

type namedUint64 uint64

const (
	// randomSeeds x randomTrials inputs per (pattern, type): 22,000
	// trials in all. The scalar reference costs O(n*w) a window, so
	// the sweep is sized to stay well under a second.
	randomSeeds  = 10
	randomTrials = 40
)

// crossoverWindows are the window widths around gen/moving.go's
// two window crossovers (float and integer types), with their
// neighbours, and around its crossover for the number of complete
// windows.
var crossoverWindows = []int{1, 2, 11, 12, 13, 23, 24, 25, 63, 64, 65, 66}

func checkMovingExtremaRandom[T gen.Number](t *testing.T, pattern string) {
	t.Helper()
	r := oracleRng(0x6d6f76696e67)
	for seed := uint64(0); seed < randomSeeds; seed++ {
		for trial := 0; trial < randomTrials; trial++ {
			var window int
			if r.IntN(2) == 0 {
				window = crossoverWindows[r.IntN(len(crossoverWindows))]
			} else {
				window = 1 + r.IntN(200)
			}
			// The number of complete windows is the second
			// crossover: put it on either side of 64, or further
			// out.
			windows := []int{63, 64, 65}[r.IntN(3)]
			if r.IntN(2) == 0 {
				windows += r.IntN(200)
			}
			n := window - 1 + windows
			input := randomInput[T](seed*randomTrials+uint64(trial), n, pattern)
			where := fmt.Sprintf("%s n=%d: ", typeName[T](), n)
			checkMovingExtrema(t, where, input, []int{window}, oracleEqual[T])

			// Root agrees bit for bit whenever the input has no
			// NaN: with one, gen returns the first NaN's own
			// payload where root returns the canonical NaN (a
			// documented gen difference, not a moving one).
			if f, ok := any(input).([]float64); ok && !slices.ContainsFunc(f, math.IsNaN) {
				for _, op := range []struct {
					name   string
					moving func([]float64, int) ([]float64, error)
					root   func(stats.Float64Data, int) ([]float64, error)
				}{
					{"min", gen.MovingMin[float64], stats.MovingMin},
					{"max", gen.MovingMax[float64], stats.MovingMax},
				} {
					got, err := op.moving(f, window)
					want, wantErr := op.root(f, window)
					if err != nil || wantErr != nil || !slices.EqualFunc(got, want, oracleEqual[float64]) {
						t.Fatalf("%s%s window %d: gen and root disagree (%v, %v)", where, op.name, window, err, wantErr)
					}
				}
			}
		}
	}
}
