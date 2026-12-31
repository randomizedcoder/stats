package gen_test

import (
	"math"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// NaN payloads are not part of the root package's contract (any NaN
// is "a NaN"; hardware NaNs differ by sign bit), so the oracle
// treats two NaNs as equal and stays bitwise-strict everywhere
// else.
func bothNaN(a, b float64) bool { return a != a && b != b }

// Parity oracle for the WP4 functions: gen[float64] must match root
// bitwise over the shared corpus (plus paired-input and parameter
// variations where the function takes extra arguments).

type sliceFn struct {
	root func(stats.Float64Data) ([]float64, error)
	gen  func([]float64) ([]float64, error)
}

func TestParityCumulative(t *testing.T) {
	for _, d := range parityCorpus() {
		for name, pair := range map[string]sliceFn{
			"CumulativeSum":     {stats.CumulativeSum, gen.CumulativeSum[float64]},
			"CumulativeProduct": {stats.CumulativeProduct, gen.CumulativeProduct[float64]},
			"CumulativeMin":     {stats.CumulativeMin, gen.CumulativeMin[float64]},
			"CumulativeMax":     {stats.CumulativeMax, gen.CumulativeMax[float64]},
			"Diff":              {stats.Diff, gen.Diff[float64]},
		} {
			want, wantErr := pair.root(d)
			got, gotErr := pair.gen(d)
			assertSliceParity(t, name, d, want, wantErr, got, gotErr)
		}
	}
}

func TestParityRange(t *testing.T) {
	for _, d := range parityCorpus() {
		want, wantErr := stats.Range(d)
		got, gotErr := gen.Range[float64](d)
		assertParity(t, "Range", d, want, wantErr, got, gotErr)
	}
}

func TestParityProduct(t *testing.T) {
	for _, d := range parityCorpus() {
		want, wantErr := stats.Product(d)
		got, gotErr := gen.Product[float64](d)
		assertParity(t, "Product", d, want, wantErr, got, gotErr)
	}
}

type movingFn struct {
	root func(stats.Float64Data, int) ([]float64, error)
	gen  func([]float64, int) ([]float64, error)
}

func TestParityMoving(t *testing.T) {
	for _, d := range parityCorpus() {
		for _, window := range []int{1, 2, 3, 5} {
			if window > len(d) {
				continue
			}
			for name, pair := range map[string]movingFn{
				"MovingMin":    {stats.MovingMin, gen.MovingMin[float64]},
				"MovingMax":    {stats.MovingMax, gen.MovingMax[float64]},
				"MovingMedian": {stats.MovingMedian, gen.MovingMedian[float64]},
				"MovingSum":    {stats.MovingSum, gen.MovingSum[float64]},
			} {
				want, wantErr := pair.root(d, window)
				got, gotErr := pair.gen(d, window)
				assertSliceParity(t, name, d, want, wantErr, got, gotErr)
			}
		}
	}
}

func TestParityClip(t *testing.T) {
	bounds := [][2]float64{{0, 1}, {0.5, 0.6}, {math.Inf(-1), math.Inf(1)}, {2, 2}}
	for _, d := range parityCorpus() {
		for _, b := range bounds {
			want, wantErr := stats.Clip(d, b[0], b[1])
			got, gotErr := gen.Clip[float64](d, b[0], b[1])
			assertSliceParity(t, "Clip", d, want, wantErr, got, gotErr)
		}
	}
}

func TestParityWinsorize(t *testing.T) {
	for _, d := range parityCorpus() {
		for _, percent := range []float64{0, 0.1, 0.2, 0.499} {
			want, wantErr := stats.Winsorize(d, percent)
			got, gotErr := gen.Winsorize[float64](d, percent)
			assertSliceParity(t, "Winsorize", d, want, wantErr, got, gotErr)
		}
	}
}

func TestParityPercentileNearestRank(t *testing.T) {
	percents := []float64{0, 0.5, 1, 25, 33.3, 50, 64.4, 66.6, 75, 90, 99.9, 100}
	for _, d := range parityCorpus() {
		for _, p := range percents {
			want, wantErr := stats.PercentileNearestRank(d, p)
			got, gotErr := gen.PercentileNearestRank[float64](d, p)
			assertParity(t, "PercentileNearestRank", d, want, wantErr, got, gotErr)
		}
	}
}

func TestParityChebyshevDistance(t *testing.T) {
	corpus := parityCorpus()
	for i, x := range corpus {
		for _, y := range corpus[i:] {
			want, wantErr := stats.ChebyshevDistance(x, y)
			got, gotErr := gen.ChebyshevDistance[float64](x, y)
			assertParity(t, "ChebyshevDistance", x, want, wantErr, got, gotErr)
		}
	}
}

// assertSliceParity is the slice-valued form of assertParity.
func assertSliceParity(t *testing.T, name string, input, want []float64, wantErr error, got []float64, gotErr error) {
	t.Helper()
	if (wantErr == nil) != (gotErr == nil) {
		t.Errorf("%s err = %v, root = %v (input %v)", name, gotErr, wantErr, input)
		return
	}
	if wantErr != nil {
		return
	}
	if len(got) != len(want) {
		t.Errorf("%s = %v, root = %v (input %v)", name, got, want, input)
		return
	}
	for i := range got {
		if bothNaN(got[i], want[i]) {
			continue
		}
		if math.Float64bits(got[i]) != math.Float64bits(want[i]) {
			t.Errorf("%s[%d] = %v (%x), root = %v (%x) (input %v)",
				name, i, got[i], math.Float64bits(got[i]), want[i], math.Float64bits(want[i]), input)
		}
	}
}
