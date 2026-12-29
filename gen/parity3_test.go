package gen_test

import (
	"math"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Tier 2 parity: the delegation wrappers must be bitwise identical
// to the root package for float64 instantiations, on the same corner
// corpus as Tier 1 (NaNs, infinities, MaxFloat64, -0, sorted,
// reversed, seeded randoms). Delegation makes this true by
// construction; the oracle pins the plumbing — the conversion in and
// out, the error pass-through, and any future refactor away from
// delegation.

func parityT2Scalar(t *testing.T, name string, root func(stats.Float64Data) (float64, error), g func([]float64) (float64, error)) {
	t.Helper()
	for _, in := range parityCorpus() {
		want, wantErr := root(in)
		got, err := g(in)
		assertParity(t, name, in, want, wantErr, got, err)
	}
}

func parityT2Slice(t *testing.T, name string, root func(stats.Float64Data) ([]float64, error), g func([]float64) ([]float64, error)) {
	t.Helper()
	for _, in := range parityCorpus() {
		want, wantErr := root(in)
		got, err := g(in)
		assertSliceParity(t, name, in, want, wantErr, got, err)
	}
}

func TestParityTier2Means(t *testing.T) {
	parityT2Scalar(t, "Mean", stats.Mean, gen.Mean[float64])
	parityT2Scalar(t, "GeometricMean", stats.GeometricMean, gen.GeometricMean[float64])
	parityT2Scalar(t, "HarmonicMean", stats.HarmonicMean, gen.HarmonicMean[float64])
	parityT2Scalar(t, "WeightedMean",
		func(in stats.Float64Data) (float64, error) { return stats.WeightedMean(in, in) },
		func(in []float64) (float64, error) { return gen.WeightedMean(in, in) })
}

func TestParityTier2Variance(t *testing.T) {
	parityT2Scalar(t, "Variance", stats.Variance, gen.Variance[float64])
	parityT2Scalar(t, "PopulationVariance", stats.PopulationVariance, gen.PopulationVariance[float64])
	parityT2Scalar(t, "SampleVariance", stats.SampleVariance, gen.SampleVariance[float64])
	parityT2Scalar(t, "Covariance",
		func(in stats.Float64Data) (float64, error) { return stats.Covariance(in, in) },
		func(in []float64) (float64, error) { return gen.Covariance(in, in) })
	parityT2Scalar(t, "CovariancePopulation",
		func(in stats.Float64Data) (float64, error) { return stats.CovariancePopulation(in, in) },
		func(in []float64) (float64, error) { return gen.CovariancePopulation(in, in) })
}

func TestParityTier2Moments(t *testing.T) {
	parityT2Scalar(t, "Skewness", stats.Skewness, gen.Skewness[float64])
	parityT2Scalar(t, "PopulationSkewness", stats.PopulationSkewness, gen.PopulationSkewness[float64])
	parityT2Scalar(t, "SampleSkewness", stats.SampleSkewness, gen.SampleSkewness[float64])
	parityT2Scalar(t, "Kurtosis", stats.Kurtosis, gen.Kurtosis[float64])
	parityT2Scalar(t, "PopulationKurtosis", stats.PopulationKurtosis, gen.PopulationKurtosis[float64])
	parityT2Scalar(t, "SampleKurtosis", stats.SampleKurtosis, gen.SampleKurtosis[float64])
}

func TestParityTier2Deviation(t *testing.T) {
	parityT2Scalar(t, "StandardDeviation", stats.StandardDeviation, gen.StandardDeviation[float64])
	parityT2Scalar(t, "StandardDeviationPopulation", stats.StandardDeviationPopulation, gen.StandardDeviationPopulation[float64])
	parityT2Scalar(t, "StandardDeviationSample", stats.StandardDeviationSample, gen.StandardDeviationSample[float64])
	parityT2Scalar(t, "SEM", stats.SEM, gen.SEM[float64])
	parityT2Scalar(t, "CoefficientOfVariation", stats.CoefficientOfVariation, gen.CoefficientOfVariation[float64])
	parityT2Scalar(t, "RMS", stats.RMS, gen.RMS[float64])
	parityT2Scalar(t, "MedianAbsoluteDeviation", stats.MedianAbsoluteDeviation, gen.MedianAbsoluteDeviation[float64])
	parityT2Scalar(t, "MedianAbsoluteDeviationPopulation", stats.MedianAbsoluteDeviationPopulation, gen.MedianAbsoluteDeviationPopulation[float64])
}

func TestParityTier2Percentiles(t *testing.T) {
	parityT2Scalar(t, "Percentile",
		func(in stats.Float64Data) (float64, error) { return stats.Percentile(in, 25) },
		func(in []float64) (float64, error) { return gen.Percentile(in, 25) })
	parityT2Scalar(t, "PercentileWeighted",
		func(in stats.Float64Data) (float64, error) { return stats.PercentileWeighted(in, in, 25) },
		func(in []float64) (float64, error) { return gen.PercentileWeighted(in, in, 25) })
	parityT2Scalar(t, "PercentileOfScore",
		func(in stats.Float64Data) (float64, error) { return stats.PercentileOfScore(in, 2) },
		func(in []float64) (float64, error) { return gen.PercentileOfScore(in, 2) })
	parityT2Scalar(t, "PercentileOfScore/NaN-score",
		func(in stats.Float64Data) (float64, error) { return stats.PercentileOfScore(in, math.NaN()) },
		func(in []float64) (float64, error) { return gen.PercentileOfScore(in, math.NaN()) })
	parityT2Scalar(t, "TrimmedMean",
		func(in stats.Float64Data) (float64, error) { return stats.TrimmedMean(in, 0.2) },
		func(in []float64) (float64, error) { return gen.TrimmedMean(in, 0.2) })
}

func TestParityTier2Quartiles(t *testing.T) {
	parityT2Scalar(t, "InterQuartileRange", stats.InterQuartileRange, gen.InterQuartileRange[float64])
	parityT2Scalar(t, "Midhinge", stats.Midhinge, gen.Midhinge[float64])
	parityT2Scalar(t, "Trimean", stats.Trimean, gen.Trimean[float64])

	// Quartile returns a struct: compare each field bitwise.
	for _, in := range parityCorpus() {
		want, wantErr := stats.Quartile(in)
		got, err := gen.Quartile[float64](in)
		if (wantErr == nil) != (err == nil) || (wantErr != nil && wantErr != err) {
			t.Errorf("Quartile err = %v, root = %v (input %v)", err, wantErr, in)
			continue
		}
		if wantErr != nil {
			continue
		}
		assertParity(t, "Quartile.Q1", in, want.Q1, nil, got.Q1, nil)
		assertParity(t, "Quartile.Q2", in, want.Q2, nil, got.Q2, nil)
		assertParity(t, "Quartile.Q3", in, want.Q3, nil, got.Q3, nil)
	}

	// QuartileOutliers returns two slices: compare both bitwise.
	for _, in := range parityCorpus() {
		want, wantErr := stats.QuartileOutliers(in)
		got, err := gen.QuartileOutliers[float64](in)
		if (wantErr == nil) != (err == nil) || (wantErr != nil && wantErr != err) {
			t.Errorf("QuartileOutliers err = %v, root = %v (input %v)", err, wantErr, in)
			continue
		}
		if wantErr != nil {
			continue
		}
		assertSliceParity(t, "QuartileOutliers.Mild", in, want.Mild, nil, got.Mild, nil)
		assertSliceParity(t, "QuartileOutliers.Extreme", in, want.Extreme, nil, got.Extreme, nil)
	}
}

func TestParityTier2Slices(t *testing.T) {
	parityT2Slice(t, "EWMA",
		func(in stats.Float64Data) ([]float64, error) { return stats.EWMA(in, 0.5) },
		func(in []float64) ([]float64, error) { return gen.EWMA(in, 0.5) })
	parityT2Slice(t, "MovingAverage",
		func(in stats.Float64Data) ([]float64, error) { return stats.MovingAverage(in, 3) },
		func(in []float64) ([]float64, error) { return gen.MovingAverage(in, 3) })
	parityT2Slice(t, "MovingStdDev",
		func(in stats.Float64Data) ([]float64, error) { return stats.MovingStdDev(in, 3) },
		func(in []float64) ([]float64, error) { return gen.MovingStdDev(in, 3) })
	parityT2Slice(t, "ZScore", stats.ZScore, gen.ZScore[float64])
	parityT2Slice(t, "Rank", stats.Rank, gen.Rank[float64])
	parityT2Slice(t, "Rescale", stats.Rescale, gen.Rescale[float64])
	parityT2Slice(t, "PercentChange", stats.PercentChange, gen.PercentChange[float64])
}

func TestParityTier2HistogramInterp(t *testing.T) {
	for _, in := range parityCorpus() {
		wantCounts, wantEdges, wantErr := stats.Histogram(in, 3)
		gotCounts, gotEdges, err := gen.Histogram[float64](in, 3)
		if (wantErr == nil) != (err == nil) || (wantErr != nil && wantErr != err) {
			t.Errorf("Histogram err = %v, root = %v (input %v)", err, wantErr, in)
			continue
		}
		if wantErr != nil {
			continue
		}
		if len(gotCounts) != len(wantCounts) {
			t.Errorf("Histogram counts = %v, root = %v (input %v)", gotCounts, wantCounts, in)
			continue
		}
		for i := range wantCounts {
			if gotCounts[i] != wantCounts[i] {
				t.Errorf("Histogram counts[%d] = %d, root = %d (input %v)", i, gotCounts[i], wantCounts[i], in)
			}
		}
		assertSliceParity(t, "Histogram.edges", in, wantEdges, nil, gotEdges, nil)
	}

	// Interp with strictly increasing knots 1..n: x is the corpus
	// input, xp the knots, fp the input again.
	for _, in := range parityCorpus() {
		xp := make([]float64, len(in))
		for i := range xp {
			xp[i] = float64(i + 1)
		}
		want, wantErr := stats.Interp(in, xp, in)
		got, err := gen.Interp[float64](in, xp, in)
		assertSliceParity(t, "Interp", in, want, wantErr, got, err)
	}
}

func TestParityTier2Distances(t *testing.T) {
	parityT2Scalar(t, "EuclideanDistance",
		func(in stats.Float64Data) (float64, error) { return stats.EuclideanDistance(in, in) },
		func(in []float64) (float64, error) { return gen.EuclideanDistance(in, in) })
	parityT2Scalar(t, "ManhattanDistance",
		func(in stats.Float64Data) (float64, error) { return stats.ManhattanDistance(in, in) },
		func(in []float64) (float64, error) { return gen.ManhattanDistance(in, in) })
	parityT2Scalar(t, "MinkowskiDistance",
		func(in stats.Float64Data) (float64, error) { return stats.MinkowskiDistance(in, in, 3) },
		func(in []float64) (float64, error) { return gen.MinkowskiDistance(in, in, 3) })
}

func TestParityTier2Describe(t *testing.T) {
	pcts := []float64{25, 50, 75}
	for _, in := range parityCorpus() {
		for _, allowNaN := range []bool{false, true} {
			want, wantErr := stats.Describe(in, allowNaN, &pcts)
			got, err := gen.Describe[float64](in, allowNaN, &pcts)
			if (wantErr == nil) != (err == nil) || (wantErr != nil && wantErr != err) {
				t.Errorf("Describe allowNaN=%v err = %v, root = %v (input %v)", allowNaN, err, wantErr, in)
				continue
			}
			if wantErr != nil {
				continue
			}
			if got.Count != want.Count || got.AllowedNaN != want.AllowedNaN {
				t.Errorf("Describe flags = %+v, root = %+v (input %v)", got, want, in)
				continue
			}
			assertParity(t, "Describe.Mean", in, want.Mean, nil, got.Mean, nil)
			assertParity(t, "Describe.Std", in, want.Std, nil, got.Std, nil)
			assertParity(t, "Describe.Max", in, want.Max, nil, got.Max, nil)
			assertParity(t, "Describe.Min", in, want.Min, nil, got.Min, nil)
			assertParity(t, "Describe.Range", in, want.Range, nil, got.Range, nil)
			if len(got.DescriptionPercentiles) != len(want.DescriptionPercentiles) {
				t.Errorf("Describe percentiles = %d entries, root = %d (input %v)",
					len(got.DescriptionPercentiles), len(want.DescriptionPercentiles), in)
				continue
			}
			for i := range want.DescriptionPercentiles {
				wp := want.DescriptionPercentiles[i]
				gp := got.DescriptionPercentiles[i]
				if wp.Percentile != gp.Percentile {
					t.Errorf("Describe percentile[%d].Percentile = %v, root = %v (input %v)", i, gp.Percentile, wp.Percentile, in)
				}
				if !bothNaN(gp.Value, wp.Value) && math.Float64bits(gp.Value) != math.Float64bits(wp.Value) {
					t.Errorf("Describe percentile[%d].Value = %v, root = %v (input %v)", i, gp.Value, wp.Value, in)
				}
			}
			if got.String(2) != want.String(2) {
				t.Errorf("Describe.String mismatch (input %v):\ngen:\n%s\nroot:\n%s", in, got.String(2), want.String(2))
			}
		}
	}
}

func TestParityTier2DescribePercentileFunc(t *testing.T) {
	pcts := []float64{25, 50}
	// The gen percentile function must see the same T-domain data and
	// produce the same values root's Describe does with its own.
	for _, in := range parityCorpus() {
		want, wantErr := stats.DescribePercentileFunc(in, false, &pcts, stats.Percentile)
		got, err := gen.DescribePercentileFunc[float64](in, false, &pcts, gen.Percentile[float64])
		if (wantErr == nil) != (err == nil) || (wantErr != nil && wantErr != err) {
			t.Errorf("DescribePercentileFunc err = %v, root = %v (input %v)", err, wantErr, in)
			continue
		}
		if wantErr != nil {
			continue
		}
		assertParity(t, "DescribePercentileFunc.Mean", in, want.Mean, nil, got.Mean, nil)
		for i := range want.DescriptionPercentiles {
			if !bothNaN(got.DescriptionPercentiles[i].Value, want.DescriptionPercentiles[i].Value) &&
				math.Float64bits(got.DescriptionPercentiles[i].Value) != math.Float64bits(want.DescriptionPercentiles[i].Value) {
				t.Errorf("DescribePercentileFunc percentile[%d] = %v, root = %v (input %v)",
					i, got.DescriptionPercentiles[i].Value, want.DescriptionPercentiles[i].Value, in)
			}
		}
	}
}

func TestTier2Float64Limit(t *testing.T) {
	// The documented 2^53 limit: int64 values above 2^53 round once
	// through the float64 kernel. 2^53+1 rounds to even (2^53), and
	// 2^53-1 is exact, so the mean is (2^53 + (2^53-1))/2 computed
	// in float64 arithmetic = 2^53 after the sum rounds to 2^54.
	in := []int64{1<<53 + 1, 1<<53 - 1}
	got, err := gen.Mean(in)
	if err != nil {
		t.Fatalf("Mean: %v", err)
	}
	if want := int64(1) << 53; got != want {
		t.Errorf("Mean above 2^53 = %d, expected %d (one rounding, documented)", got, want)
	}
	// A uint64 arm: the same values fit unsigned.
	gotU, err := gen.Mean([]uint64{1<<53 + 1, 1<<53 - 1})
	if err != nil {
		t.Fatalf("Mean[uint64]: %v", err)
	}
	if want := uint64(1) << 53; gotU != want {
		t.Errorf("Mean[uint64] above 2^53 = %d, expected %d", gotU, want)
	}
	// Variance at that magnitude: both values round to 2^53 and
	// 2^53-1, whose float64 population variance is 0.5 — and the
	// Tier 2 truncation rule makes the int64 result 0.
	v, err := gen.Variance(in)
	if err != nil {
		t.Fatalf("Variance: %v", err)
	}
	if v != 0 {
		t.Errorf("Variance above 2^53 = %d, expected 0 (0.5 truncates toward zero, documented)", v)
	}
	// The untruncated float64 view, for the record.
	vf, err := gen.Variance([]float64{float64(1<<53 + 1), float64(1<<53 - 1)})
	if err != nil {
		t.Fatalf("Variance float view: %v", err)
	}
	if vf != 0.5 {
		t.Errorf("Variance float view = %v, expected 0.5", vf)
	}
}
