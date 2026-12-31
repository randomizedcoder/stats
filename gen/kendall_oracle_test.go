// perf-ab: head-only
// (it calls the accessors in kendall_internal_test.go).
package gen_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// checkKendall runs one input through the O(n log n) count and the
// root package's quadratic loop and demands the same error or the
// same float64, bit for bit.
func checkKendall(t *testing.T, where string, x, y []float64) {
	t.Helper()
	got, err := gen.KendallTauFastForOracle(x, y)
	want, wantErr := stats.KendallTau(x, y)
	if (err == nil) != (wantErr == nil) || (err != nil && !errors.Is(err, wantErr)) {
		t.Fatalf("%s: err = %v, root = %v", where, err, wantErr)
	}
	if err != nil {
		return
	}
	if math.Float64bits(got) != math.Float64bits(want) {
		t.Fatalf("%s: tau = %v (%#x), root = %v (%#x)\nx = %v\ny = %v", where, got, got, want, want, x, y)
	}
}

func TestKendallTauFastMatchesRoot(t *testing.T) {
	inf, ninf := math.Inf(1), math.Inf(-1)
	nan, _ := nans[float64]()
	cases := []struct {
		description string
		x, y        []float64
	}{
		{"empty", nil, nil},
		{"one empty", []float64{1}, nil},
		{"one pair is too few", []float64{1}, []float64{2}},
		{"sizes differ", []float64{1, 2}, []float64{1, 2, 3}},
		{"a NaN in x", []float64{1, nan, 3}, []float64{1, 2, 3}},
		{"a NaN in y", []float64{1, 2, 3}, []float64{1, nan, 3}},
		{"constant x", []float64{2, 2, 2}, []float64{1, 2, 3}},
		{"constant y", []float64{1, 2, 3}, []float64{2, 2, 2}},
		{"all equal", []float64{1, 1}, []float64{1, 1}},
		{"concordant", []float64{1, 2, 3}, []float64{10, 20, 30}},
		{"discordant", []float64{1, 2, 3}, []float64{30, 20, 10}},
		{"ties in x only", []float64{1, 1, 2, 2}, []float64{1, 2, 3, 4}},
		{"ties in y only", []float64{1, 2, 3, 4}, []float64{1, 1, 2, 2}},
		{"ties in both, overlapping", []float64{1, 1, 2, 2}, []float64{1, 2, 1, 2}},
		{"equal infinities in x, y increasing", []float64{inf, inf, inf}, []float64{1, 2, 3}},
		{"equal infinities in x, y decreasing", []float64{inf, inf, inf}, []float64{3, 2, 1}},
		{"equal negative infinities in x", []float64{ninf, ninf, ninf}, []float64{3, 1, 2}},
		{"equal infinities in x, y tied", []float64{inf, inf, inf}, []float64{5, 5, 6}},
		{"equal infinities in y, x increasing", []float64{1, 2, 3}, []float64{inf, inf, inf}},
		{"equal infinities in y, x decreasing", []float64{3, 2, 1}, []float64{inf, inf, inf}},
		{"equal infinities in y, x mixed", []float64{2, 3, 1}, []float64{inf, inf, inf}},
		{"equal infinities in both", []float64{inf, inf, inf}, []float64{inf, inf, inf}},
		{"equal infinities in both, mixed signs", []float64{inf, ninf, inf}, []float64{ninf, ninf, inf}},
		{"infinities and finites in x", []float64{inf, 1, ninf, 1, inf}, []float64{1, 2, 3, 4, 5}},
		{"infinities and finites in y", []float64{1, 2, 3, 4, 5}, []float64{inf, 2, ninf, 4, inf}},
		{"infinities on both sides, shuffled", []float64{1, inf, 3, ninf, 5, inf}, []float64{ninf, 2, inf, 4, inf, 6}},
		{"equal infinities in y beside a tie in x", []float64{1, 1, 2}, []float64{inf, 7, inf}},
		{"equal infinities in x beside a tie in y", []float64{inf, 7, inf}, []float64{1, 1, 2}},
		{"the two zero signs", []float64{0.0, 0.0, 1}, []float64{math.Copysign(0, -1), 2, 3}},
		{"just above the crossover", make([]float64, 0), nil},
	}
	last := &cases[len(cases)-1]
	// Two interleaved ramps with ties: 300 pairs, both branches of every rule.
	last.x, last.y = make([]float64, 300), make([]float64, 300)
	for i := range last.x {
		last.x[i] = float64(i % 7)
		last.y[i] = float64((i*13)%5) + float64(i)/1000
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			checkKendall(t, tc.description, tc.x, tc.y)
			checkKendall(t, tc.description+" (read the other way)", tc.y, tc.x)
		})
	}
}

func TestKendallTauFastMatchesRootRandom(t *testing.T) {
	// Every pair of patterns at every length to 300; the lengths
	// that matter to the run structure (several runs, long runs) on
	// a subset of pairs, since the root package's loop is quadratic.
	lengths := []int{0, 1, 2, 3, 4, 5, 8, 13, 40, 100, 255, 256, 257, 300}
	longLengths := []int{1000, 1025, 4096}
	longPatterns := map[string]bool{"random": true, "heavy-ties": true, "inf": true, "all-equal": true, "sorted": true}
	cases := []struct {
		description string
		expected    string
	}{
		{"every pair of patterns", "the root package's error or its float64, bit for bit, at every length"},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			r := oracleRng(0x6b656e64616c6c)
			for _, px := range oraclePatterns {
				for _, py := range oraclePatterns {
					sizes := lengths
					if longPatterns[px] && longPatterns[py] {
						sizes = append(slices.Clone(lengths), longLengths...)
					}
					for _, n := range sizes {
						trials := 3
						if n > 300 {
							trials = 1
						}
						for trial := 0; trial < trials; trial++ {
							x := randomInput[float64](uint64(n)*7919+uint64(trial)*104729+1, n, px)
							y := randomInput[float64](uint64(n)*7919+uint64(trial)*104729+2, n, py)
							checkKendall(t, "as generated", x, y)
							// and once shuffled together, so equal values from
							// the same pattern meet across the two arrays
							perm := r.Perm(n)
							ys := make([]float64, n)
							for i, p := range perm {
								ys[i] = y[p]
							}
							checkKendall(t, "permuted", x, ys)
						}
					}
				}
			}
		})
	}
}

// TestKendallTauCrossoverIsExact checks the public function on both
// sides of the crossover constant, where it switches between the two
// implementations.
func TestKendallTauCrossoverIsExact(t *testing.T) {
	cases := []struct {
		description string
		expected    string
	}{
		{"one below the crossover", "root's value through the delegated call"},
		{"at the crossover", "root's value through the sorted count"},
		{"one above the crossover", "root's value through the sorted count"},
	}
	for i, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			n := gen.KendallCrossoverNForTest() - 1 + i
			x := randomInput[float64](uint64(n), n, "heavy-ties")
			y := randomInput[float64](uint64(n)+1, n, "sawtooth")
			got, err := gen.KendallTau[float64](x, y)
			want, wantErr := stats.KendallTau(x, y)
			if err != nil || wantErr != nil {
				t.Fatalf("err = %v, root = %v", err, wantErr)
			}
			if math.Float64bits(got) != math.Float64bits(want) {
				t.Fatalf("tau = %v, root = %v", got, want)
			}
		})
	}
}
