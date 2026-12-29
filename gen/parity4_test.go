package gen_test

import (
	"math"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Tier 3 parity: the Float-constrained delegation wrappers must be
// bitwise identical to root for float64 instantiations, on the same
// corner corpus as Tiers 1 and 2.

func TestParityTier3Scalars(t *testing.T) {
	parityT2Scalar(t, "Entropy", stats.Entropy, gen.Entropy[float64])
	parityT2Scalar(t, "Correlation",
		func(in stats.Float64Data) (float64, error) { return stats.Correlation(in, in) },
		func(in []float64) (float64, error) { return gen.Correlation(in, in) })
	parityT2Scalar(t, "Pearson",
		func(in stats.Float64Data) (float64, error) { return stats.Pearson(in, in) },
		func(in []float64) (float64, error) { return gen.Pearson(in, in) })
	parityT2Scalar(t, "Spearman",
		func(in stats.Float64Data) (float64, error) { return stats.Spearman(in, in) },
		func(in []float64) (float64, error) { return gen.Spearman(in, in) })
	parityT2Scalar(t, "KendallTau",
		func(in stats.Float64Data) (float64, error) { return stats.KendallTau(in, in) },
		func(in []float64) (float64, error) { return gen.KendallTau(in, in) })
	parityT2Scalar(t, "AutoCorrelation",
		func(in stats.Float64Data) (float64, error) { return stats.AutoCorrelation(in, 1) },
		func(in []float64) (float64, error) { return gen.AutoCorrelation(in, 1) })
	parityT2Slice(t, "Sigmoid", stats.Sigmoid, gen.Sigmoid[float64])
	parityT2Slice(t, "SoftMax", stats.SoftMax, gen.SoftMax[float64])
}

func TestParityTier3Hypothesis(t *testing.T) {
	for _, in := range parityCorpus() {
		wantT, wantP, wantErr := stats.TTest(in, nil, 2)
		gotT, gotP, err := gen.TTest[float64](in, nil, 2)
		if (wantErr == nil) != (err == nil) {
			t.Errorf("TTest err = %v, root = %v (input %v)", err, wantErr, in)
			continue
		}
		if wantErr != nil {
			continue
		}
		assertParity(t, "TTest.t", in, wantT, nil, gotT, nil)
		assertParity(t, "TTest.p", in, wantP, nil, gotP, nil)

		wantZ, wantZP, wantZErr := stats.ZTest(in, nil, 2, 1.5)
		gotZ, gotZP, zErr := gen.ZTest[float64](in, nil, 2, 1.5)
		if (wantZErr == nil) != (zErr == nil) {
			t.Errorf("ZTest err = %v, root = %v (input %v)", zErr, wantZErr, in)
			continue
		}
		if wantZErr != nil {
			continue
		}
		assertParity(t, "ZTest.z", in, wantZ, nil, gotZ, nil)
		assertParity(t, "ZTest.p", in, wantZP, nil, gotZP, nil)
	}
}

func TestParityTier3Geometric(t *testing.T) {
	for _, p := range []float64{0, 0.5, 1, 1e-300, 1 - 1e-15, 2, -1, math.NaN(), math.Inf(1)} {
		want, wantErr := stats.ProbGeom(1, 5, p)
		got, err := gen.ProbGeom[float64](1, 5, p)
		assertParity(t, "ProbGeom", []float64{p}, want, wantErr, got, err)

		wantE, wantEErr := stats.ExpGeom(p)
		gotE, errE := gen.ExpGeom[float64](p)
		assertParity(t, "ExpGeom", []float64{p}, wantE, wantEErr, gotE, errE)

		wantV, wantVErr := stats.VarGeom(p)
		gotV, errV := gen.VarGeom[float64](p)
		assertParity(t, "VarGeom", []float64{p}, wantV, wantVErr, gotV, errV)
	}
}

func TestParityTier3Round(t *testing.T) {
	values := []float64{0, 1, -1, 0.5, -0.5, 2.5, 2.675, 3.14159,
		math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64,
		math.Inf(1), math.Inf(-1)}
	for _, v := range values {
		for _, places := range []int{-3, 0, 2, 10} {
			want, wantErr := stats.Round(v, places)
			got, err := gen.Round[float64](v, places)
			assertParity(t, "Round", []float64{v}, want, wantErr, got, err)
		}
	}
	if _, err := gen.Round[float64](math.NaN(), 2); err == nil {
		t.Error("Round NaN should error")
	}
}

func TestParityTier3Regression(t *testing.T) {
	// Build series from each corpus input: X = 1..n, Y = the data,
	// plus a mirrored variant with X descending to hit the sort
	// orderings inside the regressions.
	for _, in := range parityCorpus() {
		s := make(stats.Series, len(in))
		sRev := make(stats.Series, len(in))
		for i, v := range in {
			s[i] = stats.Coordinate{X: float64(i + 1), Y: v}
			sRev[i] = stats.Coordinate{X: float64(len(in) - i), Y: v}
		}
		gs := make(gen.Series[float64], len(in))
		gsRev := make(gen.Series[float64], len(in))
		for i, c := range s {
			gs[i] = gen.Coordinate[float64]{X: c.X, Y: c.Y}
		}
		for i, c := range sRev {
			gsRev[i] = gen.Coordinate[float64]{X: c.X, Y: c.Y}
		}

		for name, rootFn := range map[string]func(stats.Series) (stats.Series, error){
			"LinearRegression":      stats.LinearRegression,
			"ExponentialRegression": stats.ExponentialRegression,
			"LogarithmicRegression": stats.LogarithmicRegression,
		} {
			for _, variant := range []struct {
				rootIn stats.Series
				genIn  gen.Series[float64]
			}{{s, gs}, {sRev, gsRev}} {
				want, wantErr := rootFn(variant.rootIn)
				var got gen.Series[float64]
				var err error
				switch name {
				case "LinearRegression":
					got, err = gen.LinearRegression(variant.genIn)
				case "ExponentialRegression":
					got, err = gen.ExponentialRegression(variant.genIn)
				case "LogarithmicRegression":
					got, err = gen.LogarithmicRegression(variant.genIn)
				}
				if (wantErr == nil) != (err == nil) {
					t.Errorf("%s err = %v, root = %v (input %v)", name, err, wantErr, variant.rootIn)
					continue
				}
				if wantErr != nil {
					continue
				}
				if len(got) != len(want) {
					t.Errorf("%s len = %d, root = %d (input %v)", name, len(got), len(want), variant.rootIn)
					continue
				}
				for i := range want {
					wx, wy := float64(want[i].X), float64(want[i].Y)
					gx, gy := float64(got[i].X), float64(got[i].Y)
					if math.Float64bits(gx) != math.Float64bits(wx) || math.Float64bits(gy) != math.Float64bits(wy) {
						t.Errorf("%s[%d] = (%v, %v), root = (%v, %v) (input %v)",
							name, i, gx, gy, wx, wy, variant.rootIn)
					}
				}
			}
		}
	}
}
