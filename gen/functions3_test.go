package gen_test

import (
	"errors"
	"math"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Tier 2 tables. Values are hand-derived only where float64 arithmetic
// makes them exact (no transcendental or compensated intermediates);
// everything else is pinned by the parity oracle in parity3_test.go,
// which compares the float64 instantiation against the root package
// bitwise. Expected values apply the package truncation rule via
// T(expected) in the shared runners, so one row covers every type arm.

// The standard type matrix for Tier 2: float64 (exact), float32
// (widening), int32 (truncation), uint32 (unsigned error paths).
// int64/uint64 round out the matrix where the 2^53 rule shows up.
func TestMean(t *testing.T) {
	cases := []scalarCase{
		{"positive: one to five", []float64{1, 2, 3, 4, 5}, 3, nil, false, false, false},
		{"positive: fractional mean truncates toward zero in ints", []float64{1, 2}, 1.5, nil, false, false, false},
		{"boundary: single value", []float64{42}, 42, nil, false, false, false},
		{"boundary: zeros", []float64{0, 0, 0}, 0, nil, false, false, false},
		{"corner: empty input errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN data means NaN", []float64{1, math.NaN()}, 0, nil, true, true, false},
	}
	runScalarCases[float64](t, "Mean", cases, gen.Mean[float64])
	runScalarCases[float32](t, "Mean", cases, gen.Mean[float32])
	runScalarCases[int32](t, "Mean", cases, gen.Mean[int32])
	runScalarCases[uint32](t, "Mean", cases, gen.Mean[uint32])
	runScalarCases[int64](t, "Mean", cases, gen.Mean[int64])
	runScalarCases[uint64](t, "Mean", cases, gen.Mean[uint64])
}

func TestVarianceFamily(t *testing.T) {
	five := []float64{1, 2, 3, 4, 5}
	eight := []float64{2, 4, 4, 4, 5, 5, 7, 9}

	t.Run("Variance", func(t *testing.T) {
		runScalarCases[float64](t, "Variance", []scalarCase{
			{"positive: population variance of one to five", five, 2, nil, false, false, false},
			{"boundary: two values", []float64{1, 3}, 1, nil, false, false, false},
			{"boundary: single value is zero", []float64{7}, 0, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
			{"corner: NaN data is NaN", []float64{1, math.NaN()}, 0, nil, true, true, false},
		}, gen.Variance[float64])
		runScalarCases[int32](t, "Variance", []scalarCase{
			{"positive: population variance of one to five", five, 2, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.Variance[int32])
		runScalarCases[uint32](t, "Variance", []scalarCase{
			{"positive: population variance of one to five", five, 2, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.Variance[uint32])
	})

	t.Run("PopulationVariance", func(t *testing.T) {
		runScalarCases[float64](t, "PopulationVariance", []scalarCase{
			{"positive: one to five", five, 2, nil, false, false, false},
			{"boundary: single value is zero", []float64{7}, 0, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.PopulationVariance[float64])
	})

	t.Run("SampleVariance", func(t *testing.T) {
		runScalarCases[float64](t, "SampleVariance", []scalarCase{
			{"positive: one to five", five, 2.5, nil, false, false, false},
			{"positive: sample variance truncates toward zero in ints", five, 2.5, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
			{"corner: single value errors too few", []float64{7}, 0, stats.ErrTooFew, false, false, false},
		}, gen.SampleVariance[float64])
		runScalarCases[int32](t, "SampleVariance", []scalarCase{
			{"positive: truncates toward zero in ints", five, 2.5, nil, false, false, false},
			{"corner: single value errors too few", []float64{7}, 0, stats.ErrTooFew, false, false, false},
		}, gen.SampleVariance[int32])
	})

	t.Run("StandardDeviation", func(t *testing.T) {
		runScalarCases[float64](t, "StandardDeviation", []scalarCase{
			{"positive: classic set", eight, 2, nil, false, false, false},
			{"boundary: single value is zero, not an error", []float64{7}, 0, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.StandardDeviation[float64])
		runScalarCases[int32](t, "StandardDeviation", []scalarCase{
			{"positive: classic set", eight, 2, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.StandardDeviation[int32])
	})

	t.Run("StandardDeviationPopulation", func(t *testing.T) {
		runScalarCases[float64](t, "StandardDeviationPopulation", []scalarCase{
			{"positive: classic set", eight, 2, nil, false, false, false},
			{"boundary: single value is zero", []float64{7}, 0, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.StandardDeviationPopulation[float64])
	})

	t.Run("StandardDeviationSample", func(t *testing.T) {
		runScalarCases[float64](t, "StandardDeviationSample", []scalarCase{
			{"positive: one to five", five, math.Sqrt(2.5), nil, false, true, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
			{"corner: single value errors too few", []float64{7}, 0, stats.ErrTooFew, false, false, false},
		}, gen.StandardDeviationSample[float64])
		runScalarCases[int32](t, "StandardDeviationSample", []scalarCase{
			{"positive: one to five truncates to one", five, math.Sqrt(2.5), nil, false, false, false},
			{"corner: single value errors too few", []float64{7}, 0, stats.ErrTooFew, false, false, false},
		}, gen.StandardDeviationSample[int32])
	})
}

func TestDeviationFamily(t *testing.T) {
	five := []float64{1, 2, 3, 4, 5}
	eight := []float64{2, 4, 4, 4, 5, 5, 7, 9}

	t.Run("MedianAbsoluteDeviation", func(t *testing.T) {
		runScalarCases[float64](t, "MAD", []scalarCase{
			{"positive: one to five", five, 1, nil, false, false, false},
			{"boundary: single value is zero", []float64{7}, 0, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.MedianAbsoluteDeviation[float64])
		runScalarCases[int32](t, "MAD", []scalarCase{
			{"positive: one to five", five, 1, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.MedianAbsoluteDeviation[int32])
	})

	t.Run("MedianAbsoluteDeviationPopulation", func(t *testing.T) {
		runScalarCases[float64](t, "MADPopulation", []scalarCase{
			{"positive: same as MAD for one to five", five, 1, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.MedianAbsoluteDeviationPopulation[float64])
	})

	t.Run("SEM", func(t *testing.T) {
		runScalarCases[float64](t, "SEM", []scalarCase{
			{"positive: classic set", eight, math.Sqrt(32.0/7.0) / math.Sqrt(8.0), nil, false, true, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
			{"corner: single value errors too few", []float64{7}, 0, stats.ErrTooFew, false, false, false},
		}, gen.SEM[float64])
	})

	t.Run("CoefficientOfVariation", func(t *testing.T) {
		runScalarCases[float64](t, "CV", []scalarCase{
			{"positive: classic set is sample std over mean", eight, math.Sqrt(32.0/7.0) / 5, nil, false, true, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
			{"corner: single value errors too few", []float64{7}, 0, stats.ErrTooFew, false, false, false},
			{"corner: zero mean errors", []float64{-1, 1}, 0, stats.ErrZero, false, false, false},
		}, gen.CoefficientOfVariation[float64])
	})

	t.Run("RMS", func(t *testing.T) {
		runScalarCases[float64](t, "RMS", []scalarCase{
			{"positive: three four is the leg RMS", []float64{3, 4}, math.Sqrt(12.5), nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.RMS[float64])
		runScalarCases[int32](t, "RMS", []scalarCase{
			{"positive: truncates to three in ints", []float64{3, 4}, math.Sqrt(12.5), nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.RMS[int32])
	})
}

func TestMeansFamily(t *testing.T) {
	t.Run("GeometricMean", func(t *testing.T) {
		// The kernel computes exp(mean(ln)), so no fractional input has a
		// hand-derivable exact value; values are pinned by parity.
		runScalarCases[float64](t, "GeometricMean", []scalarCase{
			{"boundary: all ones is one", []float64{1, 1, 1}, 1, nil, false, false, false},
			{"corner: negative errors", []float64{-1, 2}, 0, stats.ErrNegative, false, false, true},
			{"corner: zero errors", []float64{0, 2}, 0, stats.ErrZero, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.GeometricMean[float64])
	})

	t.Run("HarmonicMean", func(t *testing.T) {
		runScalarCases[float64](t, "HarmonicMean", []scalarCase{
			{"boundary: all equal twos is exact", []float64{2, 2, 2}, 2, nil, false, false, false},
			{"corner: negative errors", []float64{-1, 2}, 0, stats.ErrNegative, false, false, true},
			{"corner: zero errors", []float64{0, 2}, 0, stats.ErrZero, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.HarmonicMean[float64])
	})
}

func TestWeightedMean(t *testing.T) {
	type wmCase struct {
		description   string
		data, weights []float64
		expected      float64
		expectedErr   error
	}
	cases := []wmCase{
		{"positive: weighted center", []float64{1, 2, 3}, []float64{1, 1, 2}, 2.25, nil},
		{"boundary: single pair", []float64{10}, []float64{4}, 10, nil},
		{"corner: length mismatch errors", []float64{1, 2}, []float64{1}, 0, stats.ErrSize},
		{"corner: empty errors", nil, nil, 0, stats.ErrEmptyInput},
		{"corner: negative weight errors", []float64{1, 2}, []float64{-1, 1}, 0, stats.ErrNegative},
		{"corner: all-zero weights error", []float64{1, 2}, []float64{0, 0}, 0, stats.ErrZero},
	}
	for _, tc := range cases {
		got, err := gen.WeightedMean(toSlice[float64](tc.data), toSlice[float64](tc.weights))
		if tc.expectedErr != nil {
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("WeightedMean[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("WeightedMean[%s] unexpected error: %v", tc.description, err)
			continue
		}
		if got != tc.expected {
			t.Errorf("WeightedMean[%s] = %v, expected %v", tc.description, got, tc.expected)
		}
	}
	// The truncation rule: 2.25 becomes 2 for integer T.
	if got, err := gen.WeightedMean([]int32{1, 2, 3}, []int32{1, 1, 2}); err != nil || got != 2 {
		t.Errorf("WeightedMean[int32] = %v, %v; expected 2, nil", got, err)
	}
}

func TestCovarianceFamily(t *testing.T) {
	type covCase struct {
		description  string
		data1, data2 []float64
		expected     float64
		expectedErr  error
	}
	// The Welford running mean makes general values hard to hand-derive
	// exactly; exact rows use inputs whose divisions are by powers of two.
	t.Run("CovariancePopulation", func(t *testing.T) {
		cases := []covCase{
			{"positive: doubled pairs", []float64{2, 4}, []float64{4, 8}, 2, nil},
			{"corner: empty errors", nil, nil, 0, stats.ErrEmptyInput},
			{"corner: length mismatch errors", []float64{1, 2}, []float64{1}, 0, stats.ErrSize},
		}
		for _, tc := range cases {
			got, err := gen.CovariancePopulation(toSlice[float64](tc.data1), toSlice[float64](tc.data2))
			if tc.expectedErr != nil {
				if !errors.Is(err, tc.expectedErr) {
					t.Errorf("CovariancePopulation[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
				}
				continue
			}
			if err != nil {
				t.Errorf("CovariancePopulation[%s] unexpected error: %v", tc.description, err)
				continue
			}
			if got != tc.expected {
				t.Errorf("CovariancePopulation[%s] = %v, expected %v", tc.description, got, tc.expected)
			}
		}
	})
	t.Run("Covariance", func(t *testing.T) {
		if _, err := gen.Covariance([]float64{1}, []float64{1}); !errors.Is(err, stats.ErrTooFew) {
			t.Errorf("Covariance single pair err = %v, expected ErrTooFew", err)
		}
		if _, err := gen.Covariance([]float64{}, []float64{}); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("Covariance empty err = %v, expected ErrEmptyInput", err)
		}
	})
}

func TestSkewnessKurtosisFamily(t *testing.T) {
	// Moment-based values with compensated intermediates are pinned by
	// parity; tables assert exact-zero and error structure.
	t.Run("Skewness", func(t *testing.T) {
		runScalarCases[float64](t, "Skewness", []scalarCase{
			{"positive: symmetric data is exactly zero", []float64{1, 2, 3}, 0, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
			{"corner: single value errors", []float64{7}, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.Skewness[float64])
	})
	t.Run("PopulationSkewness", func(t *testing.T) {
		runScalarCases[float64](t, "PopulationSkewness", []scalarCase{
			{"positive: symmetric data is exactly zero", []float64{1, 2, 3}, 0, nil, false, false, false},
			{"corner: single value errors", []float64{7}, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.PopulationSkewness[float64])
	})
	t.Run("SampleSkewness", func(t *testing.T) {
		runScalarCases[float64](t, "SampleSkewness", []scalarCase{
			{"positive: symmetric data is exactly zero", []float64{1, 2, 3}, 0, nil, false, false, false},
			{"corner: single value errors", []float64{7}, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.SampleSkewness[float64])
	})
	t.Run("Kurtosis", func(t *testing.T) {
		runScalarCases[float64](t, "Kurtosis", []scalarCase{
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
			{"corner: single value errors", []float64{7}, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.Kurtosis[float64])
	})
	t.Run("PopulationKurtosis", func(t *testing.T) {
		runScalarCases[float64](t, "PopulationKurtosis", []scalarCase{
			{"corner: single value errors", []float64{7}, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.PopulationKurtosis[float64])
	})
	t.Run("SampleKurtosis", func(t *testing.T) {
		runScalarCases[float64](t, "SampleKurtosis", []scalarCase{
			{"corner: single value errors", []float64{7}, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.SampleKurtosis[float64])
	})
}

func TestQuartileFamily(t *testing.T) {
	// Root's documented example: lower half {7,15,36}, upper half
	// {39,40,41}.
	classic := []float64{7, 15, 36, 39, 40, 41}

	t.Run("Quartile", func(t *testing.T) {
		got, err := gen.Quartile[float64](classic)
		if err != nil {
			t.Fatalf("Quartile: %v", err)
		}
		want := gen.Quartiles[float64]{Q1: 15, Q2: 37.5, Q3: 40}
		if got != want {
			t.Errorf("Quartile = %+v, expected %+v", got, want)
		}
		// The type matrix: 37.5 truncates toward zero for ints.
		gotI, err := gen.Quartile[int32](toSlice[int32](classic))
		if err != nil {
			t.Fatalf("Quartile[int32]: %v", err)
		}
		if wantI := (gen.Quartiles[int32]{Q1: 15, Q2: 37, Q3: 40}); gotI != wantI {
			t.Errorf("Quartile[int32] = %+v, expected %+v", gotI, wantI)
		}
		if _, err := gen.Quartile[float64](nil); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("Quartile empty err = %v, expected ErrEmptyInput", err)
		}
		if _, err := gen.Quartile[float64]([]float64{7}); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("Quartile single err = %v, expected ErrEmptyInput (halves are empty)", err)
		}
	})

	t.Run("InterQuartileRange", func(t *testing.T) {
		runScalarCases[float64](t, "IQR", []scalarCase{
			{"positive: classic set", classic, 25, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
			{"corner: single value errors", []float64{7}, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.InterQuartileRange[float64])
		runScalarCases[int32](t, "IQR", []scalarCase{
			{"positive: classic set", classic, 25, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.InterQuartileRange[int32])
	})

	t.Run("Midhinge", func(t *testing.T) {
		runScalarCases[float64](t, "Midhinge", []scalarCase{
			{"positive: classic set", classic, 27.5, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.Midhinge[float64])
		runScalarCases[int32](t, "Midhinge", []scalarCase{
			{"positive: 27.5 truncates toward zero in ints", classic, 27.5, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.Midhinge[int32])
	})

	t.Run("Trimean", func(t *testing.T) {
		runScalarCases[float64](t, "Trimean", []scalarCase{
			{"positive: classic set", classic, 32.5, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		}, gen.Trimean[float64])
	})
}

// Percentile, TrimmedMean, and the other extra-parameter functions
// get bespoke loops: the shared runners have no slot for the tuning
// parameter.
func TestPercentileT2(t *testing.T) {
	type pctCase struct {
		description string
		input       []float64
		percent     float64
		expected    float64
		expectedErr error
		nan         bool
	}
	cases := []pctCase{
		{"positive: quarter of one to four interpolates", []float64{1, 2, 3, 4}, 25, 1.75, nil, false},
		{"positive: interpolation truncates toward zero in ints", []float64{1, 2, 3, 4}, 25, 1.75, nil, false},
		{"boundary: hundredth is maximum", []float64{3, 1, 2}, 100, 3, nil, false},
		{"boundary: single value is itself", []float64{42}, 50, 42, nil, false},
		{"corner: empty errors", nil, 50, 0, stats.ErrEmptyInput, false},
		{"corner: percent out of range errors", []float64{1, 2}, 101, 0, stats.ErrBounds, false},
		{"corner: zero percent errors", []float64{1, 2}, 0, 0, stats.ErrBounds, false},
		{"corner: NaN percent errors", []float64{1, 2}, math.NaN(), 0, stats.ErrBounds, false},
		{"corner: NaN data is NaN", []float64{1, math.NaN()}, 50, 0, nil, true},
	}
	for _, tc := range cases {
		got, err := gen.Percentile(toSlice[float64](tc.input), tc.percent)
		if tc.expectedErr != nil {
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("Percentile[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("Percentile[%s] unexpected error: %v", tc.description, err)
			continue
		}
		if tc.nan {
			if got == got {
				t.Errorf("Percentile[%s] = %v, expected NaN", tc.description, got)
			}
			continue
		}
		if got != tc.expected {
			t.Errorf("Percentile[%s] = %v, expected %v", tc.description, got, tc.expected)
		}
	}
	// Integer arm: 1.75 truncates to 1.
	if got, err := gen.Percentile([]int32{1, 2, 3, 4}, 25); err != nil || got != 1 {
		t.Errorf("Percentile[int32] = %v, %v; expected 1, nil", got, err)
	}
}

func TestPercentileWeightedT2(t *testing.T) {
	if _, err := gen.PercentileWeighted([]float64{}, []float64{}, 50); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("PercentileWeighted empty err = %v, expected ErrEmptyInput", err)
	}
	if _, err := gen.PercentileWeighted([]float64{1, 2}, []float64{1}, 50); !errors.Is(err, stats.ErrSize) {
		t.Errorf("PercentileWeighted mismatch err = %v, expected ErrSize", err)
	}
	if _, err := gen.PercentileWeighted([]float64{1, 2}, []float64{1, 1}, 0); !errors.Is(err, stats.ErrBounds) {
		t.Errorf("PercentileWeighted zero percent err = %v, expected ErrBounds", err)
	}
	if _, err := gen.PercentileWeighted([]float64{1, 2}, []float64{-1, 1}, 50); !errors.Is(err, stats.ErrNegative) {
		t.Errorf("PercentileWeighted negative weight err = %v, expected ErrNegative", err)
	}
	if _, err := gen.PercentileWeighted([]float64{1, 2}, []float64{0, 0}, 50); !errors.Is(err, stats.ErrBounds) {
		t.Errorf("PercentileWeighted zero weights err = %v, expected ErrBounds", err)
	}
}

func TestPercentileOfScoreT2(t *testing.T) {
	// kind="mean": strictly below plus half equal, so 3 in {1,2,3,4} is
	// 100*(2 + 0.5)/4.
	got, err := gen.PercentileOfScore([]float64{1, 2, 3, 4}, 3)
	if err != nil {
		t.Fatalf("PercentileOfScore: %v", err)
	}
	if want := 62.5; got != want {
		t.Errorf("PercentileOfScore = %v, expected %v", got, want)
	}
	// The score is data-domain T, so integer scores truncate consistently.
	if gotI, err := gen.PercentileOfScore([]int32{1, 2, 3, 4}, 3); err != nil || gotI != 62 {
		t.Errorf("PercentileOfScore[int32] = %v, %v; expected 62, nil", gotI, err)
	}
	if _, err := gen.PercentileOfScore([]float64{}, 3); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("PercentileOfScore empty err = %v, expected ErrEmptyInput", err)
	}
	if _, err := gen.PercentileOfScore([]float64{1, 2}, math.NaN()); !errors.Is(err, stats.ErrBounds) {
		t.Errorf("PercentileOfScore NaN score err = %v, expected ErrBounds", err)
	}
	// 62.5 truncates to 62 for integer T in the same way.
	if got, err := gen.PercentileOfScore([]float64{1, 2, 3, 4}, 3); err != nil || got != 62.5 {
		t.Fatalf("sanity: got %v, %v", got, err)
	}
}

func TestTrimmedMean(t *testing.T) {
	type tmCase struct {
		description string
		input       []float64
		percent     float64
		expected    float64
		expectedErr error
	}
	cases := []tmCase{
		{"positive: trim one each tail of one to five", []float64{1, 2, 3, 4, 5}, 0.2, 3, nil},
		{"boundary: zero percent is the mean", []float64{1, 2, 3, 4, 5}, 0, 3, nil},
		{"boundary: unsorted input is sorted first", []float64{5, 1, 4, 2, 3}, 0.2, 3, nil},
		{"corner: empty errors", nil, 0, 0, stats.ErrEmptyInput},
		{"corner: half percent errors", []float64{1, 2, 3}, 0.5, 0, stats.ErrBounds},
		{"corner: negative percent errors", []float64{1, 2, 3}, -0.1, 0, stats.ErrBounds},
		{"corner: NaN percent errors", []float64{1, 2, 3}, math.NaN(), 0, stats.ErrBounds},
	}
	for _, tc := range cases {
		got, err := gen.TrimmedMean(toSlice[float64](tc.input), tc.percent)
		if tc.expectedErr != nil {
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("TrimmedMean[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("TrimmedMean[%s] unexpected error: %v", tc.description, err)
			continue
		}
		if got != tc.expected {
			t.Errorf("TrimmedMean[%s] = %v, expected %v", tc.description, got, tc.expected)
		}
	}
}

func TestEWMA(t *testing.T) {
	type ewmaCase struct {
		description string
		input       []float64
		alpha       float64
		expected    []float64
		expectedErr error
	}
	cases := []ewmaCase{
		{"positive: alpha half of ten twenty", []float64{10, 20}, 0.5, []float64{10, 15}, nil},
		{"positive: alpha one is the identity", []float64{3, 1, 2}, 1, []float64{3, 1, 2}, nil},
		{"boundary: single value is itself", []float64{7}, 0.5, []float64{7}, nil},
		{"corner: empty errors", nil, 0.5, nil, stats.ErrEmptyInput},
		{"corner: zero alpha errors", []float64{1, 2}, 0, nil, stats.ErrBounds},
		{"corner: alpha above one errors", []float64{1, 2}, 1.5, nil, stats.ErrBounds},
		{"corner: NaN alpha errors", []float64{1, 2}, math.NaN(), nil, stats.ErrBounds},
	}
	for _, tc := range cases {
		got, err := gen.EWMA(toSlice[float64](tc.input), tc.alpha)
		if tc.expectedErr != nil {
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("EWMA[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("EWMA[%s] unexpected error: %v", tc.description, err)
			continue
		}
		want := toSlice[float64](tc.expected)
		if !sliceEqualNaN(got, want) {
			t.Errorf("EWMA[%s] = %v, expected %v", tc.description, got, want)
		}
	}
	// Integer arm: 15 stays 15; fractional EWMA values truncate.
	if got, err := gen.EWMA([]int32{10, 20}, 0.5); err != nil || !sliceEqualNaN(got, []int32{10, 15}) {
		t.Errorf("EWMA[int32] = %v, %v; expected [10 15], nil", got, err)
	}
	if got, err := gen.EWMA([]int32{10, 21}, 0.5); err != nil || !sliceEqualNaN(got, []int32{10, 15}) {
		t.Errorf("EWMA[int32] = %v, %v; expected [10 15] (15.5 truncates), nil", got, err)
	}
}

func TestMovingFamily(t *testing.T) {
	t.Run("MovingAverage", func(t *testing.T) {
		got, err := gen.MovingAverage([]float64{1, 2, 3}, 2)
		if err != nil {
			t.Fatalf("MovingAverage: %v", err)
		}
		if want := []float64{1.5, 2.5}; !sliceEqualNaN(got, want) {
			t.Errorf("MovingAverage = %v, expected %v", got, want)
		}
		if got, err := gen.MovingAverage([]int32{1, 2, 3}, 2); err != nil || !sliceEqualNaN(got, []int32{1, 2}) {
			t.Errorf("MovingAverage[int32] = %v, %v; expected [1 2] (truncation), nil", got, err)
		}
		if _, err := gen.MovingAverage([]float64{1}, 2); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("MovingAverage window too large err = %v, expected ErrBounds", err)
		}
		if _, err := gen.MovingAverage([]float64{1}, 0); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("MovingAverage zero window err = %v, expected ErrBounds", err)
		}
		if _, err := gen.MovingAverage([]float64{}, 1); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("MovingAverage empty err = %v, expected ErrEmptyInput", err)
		}
	})
	t.Run("MovingStdDev", func(t *testing.T) {
		if _, err := gen.MovingStdDev([]float64{1, 2, 3}, 1); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("MovingStdDev window one err = %v, expected ErrBounds", err)
		}
		if _, err := gen.MovingStdDev([]float64{1, 2, 3}, 4); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("MovingStdDev window too large err = %v, expected ErrBounds", err)
		}
		if _, err := gen.MovingStdDev([]float64{}, 2); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("MovingStdDev empty err = %v, expected ErrEmptyInput", err)
		}
		// Window of two: each window's sample std is half the gap.
		got, err := gen.MovingStdDev([]float64{1, 3, 5}, 2)
		if err != nil {
			t.Fatalf("MovingStdDev: %v", err)
		}
		if want := []float64{math.Sqrt2, math.Sqrt2}; !sliceEqualNaN(got, want) {
			t.Errorf("MovingStdDev = %v, expected %v", got, want)
		}
	})
}

func TestZScoreT2(t *testing.T) {
	if _, err := gen.ZScore([]float64{}); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("ZScore empty err = %v, expected ErrEmptyInput", err)
	}
	if _, err := gen.ZScore([]float64{7}); !errors.Is(err, stats.ErrTooFew) {
		t.Errorf("ZScore single err = %v, expected ErrTooFew", err)
	}
	if _, err := gen.ZScore([]float64{2, 2, 2}); !errors.Is(err, stats.ErrZero) {
		t.Errorf("ZScore constant err = %v, expected ErrZero", err)
	}
	// Symmetric data: z-scores are -1, 0, 1 exactly (sd = 1).
	got, err := gen.ZScore([]float64{1, 2, 3})
	if err != nil {
		t.Fatalf("ZScore: %v", err)
	}
	if want := []float64{-1, 0, 1}; !sliceEqualNaN(got, want) {
		t.Errorf("ZScore = %v, expected %v", got, want)
	}
}

func TestRankT2(t *testing.T) {
	got, err := gen.Rank([]float64{3, 1, 2})
	if err != nil {
		t.Fatalf("Rank: %v", err)
	}
	if want := []float64{3, 1, 2}; !sliceEqualNaN(got, want) {
		t.Errorf("Rank = %v, expected %v", got, want)
	}
	// Ties share the average rank: {1,2,2,3} -> {1, 2.5, 2.5, 4}.
	got, err = gen.Rank([]float64{1, 2, 2, 3})
	if err != nil {
		t.Fatalf("Rank ties: %v", err)
	}
	if want := []float64{1, 2.5, 2.5, 4}; !sliceEqualNaN(got, want) {
		t.Errorf("Rank ties = %v, expected %v", got, want)
	}
	// Integer arm: 2.5 truncates to 2.
	if got, err := gen.Rank([]int32{1, 2, 2, 3}); err != nil || !sliceEqualNaN(got, []int32{1, 2, 2, 4}) {
		t.Errorf("Rank[int32] = %v, %v; expected [1 2 2 4], nil", got, err)
	}
	// NaN data ranks everything NaN.
	got, err = gen.Rank([]float64{1, math.NaN()})
	if err != nil {
		t.Fatalf("Rank NaN: %v", err)
	}
	if len(got) != 2 || got[0] == got[0] || got[1] == got[1] {
		t.Errorf("Rank NaN = %v, expected two NaNs", got)
	}
	if _, err := gen.Rank([]float64{}); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("Rank empty err = %v, expected ErrEmptyInput", err)
	}
}

func TestHistogramT2(t *testing.T) {
	counts, edges, err := gen.Histogram([]float64{1, 2, 3, 4, 5}, 2)
	if err != nil {
		t.Fatalf("Histogram: %v", err)
	}
	if want := []int{2, 3}; len(counts) != 2 || counts[0] != 2 || counts[1] != 3 {
		t.Errorf("Histogram counts = %v, expected %v", counts, want)
	}
	if want := []float64{1, 3, 5}; !sliceEqualNaN(edges, want) {
		t.Errorf("Histogram edges = %v, expected %v", edges, want)
	}
	// Integer arm: the edges are the T-domain of the same floats when
	// exactly representable, so 1, 3, 5 stay exact.
	countsI, edgesI, err := gen.Histogram([]int32{1, 2, 3, 4, 5}, 2)
	if err != nil {
		t.Fatalf("Histogram[int32]: %v", err)
	}
	if countsI[0] != 2 || countsI[1] != 3 || !sliceEqualNaN(edgesI, []int32{1, 3, 5}) {
		t.Errorf("Histogram[int32] = %v, %v; expected counts [2 3], edges [1 3 5]", countsI, edgesI)
	}
	if _, _, err := gen.Histogram([]float64{1, 2}, 0); !errors.Is(err, stats.ErrBounds) {
		t.Errorf("Histogram zero bins err = %v, expected ErrBounds", err)
	}
	if _, _, err := gen.Histogram([]float64{}, 2); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("Histogram empty err = %v, expected ErrEmptyInput", err)
	}
	if _, _, err := gen.Histogram([]float64{1, math.NaN()}, 2); !errors.Is(err, stats.ErrNaN) {
		t.Errorf("Histogram NaN err = %v, expected ErrNaN", err)
	}
	// All-equal input expands the range by 0.5 like numpy, which is not
	// representable in integers: the integer arm widens differently after
	// truncation but still succeeds.
	if _, edgesEq, err := gen.Histogram([]float64{7, 7}, 1); err != nil || !sliceEqualNaN(edgesEq, []float64{6.5, 7.5}) {
		t.Errorf("Histogram all-equal edges = %v, %v; expected [6.5 7.5], nil", edgesEq, err)
	}
}

func TestInterpT2(t *testing.T) {
	got, err := gen.Interp([]float64{2.5, 0, 10}, []float64{1, 4}, []float64{10, 40})
	if err != nil {
		t.Fatalf("Interp: %v", err)
	}
	// 2.5 is the midpoint: 25; below the first knot clamps to 10;
	// above the last clamps to 40.
	if want := []float64{25, 10, 40}; !sliceEqualNaN(got, want) {
		t.Errorf("Interp = %v, expected %v", got, want)
	}
	// Exact knot hits return the exact value.
	got, err = gen.Interp([]float64{4}, []float64{1, 4}, []float64{10, 40})
	if err != nil {
		t.Fatalf("Interp knot: %v", err)
	}
	if want := []float64{40}; !sliceEqualNaN(got, want) {
		t.Errorf("Interp knot = %v, expected %v", got, want)
	}
	if _, err := gen.Interp([]float64{}, []float64{1}, []float64{1}); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("Interp empty x err = %v, expected ErrEmptyInput", err)
	}
	if _, err := gen.Interp([]float64{1}, []float64{}, []float64{}); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("Interp empty xp err = %v, expected ErrEmptyInput", err)
	}
	if _, err := gen.Interp([]float64{1}, []float64{1, 2}, []float64{1}); !errors.Is(err, stats.ErrSize) {
		t.Errorf("Interp mismatch err = %v, expected ErrSize", err)
	}
	if _, err := gen.Interp([]float64{1}, []float64{2, 1}, []float64{1, 2}); !errors.Is(err, stats.ErrBounds) {
		t.Errorf("Interp unsorted xp err = %v, expected ErrBounds", err)
	}
	// Integer arm with dyadic interpolation fractions: x=3 between
	// knots 0 and 4 is t=3/4, so 30 is exact, and the clamps survive.
	gotI, err := gen.Interp([]int32{3, -5, 10}, []int32{0, 4}, []int32{0, 40})
	if err != nil {
		t.Fatalf("Interp[int32]: %v", err)
	}
	if want := []int32{30, 0, 40}; !sliceEqualNaN(gotI, want) {
		t.Errorf("Interp[int32] = %v, expected %v", gotI, want)
	}
}

func TestRescaleT2(t *testing.T) {
	runSliceCases[float64](t, "Rescale", []sliceCase{
		{"positive: endpoints and middle", []float64{0, 5, 10}, []float64{0, 0.5, 1}, nil, false, false},
		{"corner: all equal errors zero", []float64{7, 7}, nil, stats.ErrZero, false, false},
		{"corner: empty errors", nil, nil, stats.ErrEmptyInput, false, false},
	}, gen.Rescale[float64])
	// Integer rescale collapses fractional interiors to truncation.
	got, err := gen.Rescale([]int32{0, 5, 10})
	if err != nil {
		t.Fatalf("Rescale[int32]: %v", err)
	}
	if want := []int32{0, 0, 1}; !sliceEqualNaN(got, want) {
		t.Errorf("Rescale[int32] = %v, expected %v", got, want)
	}
}

func TestPercentChangeT2(t *testing.T) {
	runSliceCases[float64](t, "PercentChange", []sliceCase{
		{"positive: doubling", []float64{1, 2, 4}, []float64{1, 1}, nil, false, false},
		{"negative: halving", []float64{4, 2, 1}, []float64{-0.5, -0.5}, nil, false, true},
		{"boundary: single value yields empty", []float64{42}, []float64{}, nil, false, false},
		{"corner: empty errors", nil, nil, stats.ErrEmptyInput, false, false},
		{"corner: zero denominator is positive infinity", []float64{0, 1}, []float64{math.Inf(1)}, nil, true, false},
		{"corner: zero over zero is NaN", []float64{0, 0}, []float64{math.NaN()}, nil, true, false},
	}, gen.PercentChange[float64])
	// Integer arm: 1 and -0.5 truncate to 1 and 0... -0.5 truncates
	// toward zero to 0 (Go conversion), and 1 stays 1.
	got, err := gen.PercentChange([]int32{1, 2, 4})
	if err != nil {
		t.Fatalf("PercentChange[int32]: %v", err)
	}
	if want := []int32{1, 1}; !sliceEqualNaN(got, want) {
		t.Errorf("PercentChange[int32] = %v, expected %v", got, want)
	}
	got, err = gen.PercentChange([]int32{4, 2, 1})
	if err != nil {
		t.Fatalf("PercentChange[int32] halving: %v", err)
	}
	if want := []int32{0, 0}; !sliceEqualNaN(got, want) {
		t.Errorf("PercentChange[int32] halving = %v, expected %v (truncation of -0.5)", got, want)
	}
}

func TestDistancesT2(t *testing.T) {
	t.Run("EuclideanDistance", func(t *testing.T) {
		if got, err := gen.EuclideanDistance([]float64{0, 0}, []float64{3, 4}); err != nil || got != 5 {
			t.Errorf("EuclideanDistance = %v, %v; expected 5, nil", got, err)
		}
		if _, err := gen.EuclideanDistance([]float64{1}, []float64{1, 2}); !errors.Is(err, stats.ErrSize) {
			t.Errorf("EuclideanDistance mismatch err = %v, expected ErrSize", err)
		}
		if _, err := gen.EuclideanDistance([]float64{}, []float64{}); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("EuclideanDistance empty err = %v, expected ErrEmptyInput", err)
		}
		// Integer arm: 5 is exact.
		if got, err := gen.EuclideanDistance([]int32{0, 0}, []int32{3, 4}); err != nil || got != 5 {
			t.Errorf("EuclideanDistance[int32] = %v, %v; expected 5, nil", got, err)
		}
	})
	t.Run("ManhattanDistance", func(t *testing.T) {
		if got, err := gen.ManhattanDistance([]float64{1, 2}, []float64{4, 6}); err != nil || got != 7 {
			t.Errorf("ManhattanDistance = %v, %v; expected 7, nil", got, err)
		}
		if got, err := gen.ManhattanDistance([]int64{1, 2}, []int64{4, 6}); err != nil || got != 7 {
			t.Errorf("ManhattanDistance[int64] = %v, %v; expected 7, nil", got, err)
		}
		if _, err := gen.ManhattanDistance([]float64{1}, []float64{1, 2}); !errors.Is(err, stats.ErrSize) {
			t.Errorf("ManhattanDistance mismatch err = %v, expected ErrSize", err)
		}
	})
	t.Run("MinkowskiDistance", func(t *testing.T) {
		// Lambda 2 is Euclidean, lambda 1 is Manhattan.
		if got, err := gen.MinkowskiDistance([]float64{0, 0}, []float64{3, 4}, 2); err != nil || got != 5 {
			t.Errorf("MinkowskiDistance lambda 2 = %v, %v; expected 5, nil", got, err)
		}
		if got, err := gen.MinkowskiDistance([]float64{1, 2}, []float64{4, 6}, 1); err != nil || got != 7 {
			t.Errorf("MinkowskiDistance lambda 1 = %v, %v; expected 7, nil", got, err)
		}
		if _, err := gen.MinkowskiDistance([]float64{1}, []float64{1, 2}, 2); !errors.Is(err, stats.ErrSize) {
			t.Errorf("MinkowskiDistance mismatch err = %v, expected ErrSize", err)
		}
		if _, err := gen.MinkowskiDistance([]float64{1, 2}, []float64{1, 2}, 0); !errors.Is(err, stats.ErrInfValue) {
			t.Errorf("MinkowskiDistance lambda zero err = %v, expected ErrInfValue", err)
		}
		if _, err := gen.MinkowskiDistance([]float64{1, 2}, []float64{1, 2}, -1); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("MinkowskiDistance negative lambda err = %v, expected ErrBounds", err)
		}
		// Infinite lambda limits to the Chebyshev distance.
		if got, err := gen.MinkowskiDistance([]float64{1, 2}, []float64{4, 6}, math.Inf(1)); err != nil || got != 4 {
			t.Errorf("MinkowskiDistance infinite lambda = %v, %v; expected 4, nil", got, err)
		}
	})
}

func TestQuartileOutliersT2(t *testing.T) {
	// Bulk [1..8] with two mild outliers (-12, 20) and two extreme
	// outliers (-20, 30): quartiles are Q1=1.5, Q2=4.5, Q3=7.5, IQR 6,
	// so the inner fences are at -7.5 and 16.5 and the outer at -16.5
	// and 25.5. The classification is exact in float64.
	input := []float64{1, 2, 3, 4, 5, 6, 7, 8, 20, 30, -12, -20}
	got, err := gen.QuartileOutliers[float64](input)
	if err != nil {
		t.Fatalf("QuartileOutliers: %v", err)
	}
	if !sliceEqualNaN(got.Mild, []float64{-12, 20}) || !sliceEqualNaN(got.Extreme, []float64{-20, 30}) {
		t.Errorf("QuartileOutliers mild = %v, extreme = %v; expected [-12 20], [-20 30]", got.Mild, got.Extreme)
	}
	if _, err := gen.QuartileOutliers[float64](nil); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("QuartileOutliers empty err = %v, expected ErrEmptyInput", err)
	}
	if _, err := gen.QuartileOutliers[float64]([]float64{7}); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("QuartileOutliers single err = %v, expected ErrEmptyInput", err)
	}
	// Integer arm keeps the same classification: the fences live in the
	// float64 kernel and these values are exactly representable.
	gotI, err := gen.QuartileOutliers[int32](toSlice[int32](input))
	if err != nil {
		t.Fatalf("QuartileOutliers[int32]: %v", err)
	}
	if !sliceEqualNaN(gotI.Mild, []int32{-12, 20}) || !sliceEqualNaN(gotI.Extreme, []int32{-20, 30}) {
		t.Errorf("QuartileOutliers[int32] mild = %v, extreme = %v; expected [-12 20], [-20 30]", gotI.Mild, gotI.Extreme)
	}
}

func TestDescribeT2(t *testing.T) {
	five := []float64{1, 2, 3, 4, 5}
	pcts := []float64{25, 50, 75}
	d, err := gen.Describe[float64](five, false, &pcts)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if d.Count != 5 || d.Mean != 3 || d.Max != 5 || d.Min != 1 || d.Range != 4 {
		t.Errorf("Describe fields wrong: %+v", d)
	}
	if len(d.DescriptionPercentiles) != 3 {
		t.Fatalf("Describe percentiles = %d entries, expected 3", len(d.DescriptionPercentiles))
	}
	for i, want := range []float64{2, 3, 4} {
		if got := d.DescriptionPercentiles[i]; got.Percentile != pcts[i] || got.Value != want {
			t.Errorf("Describe percentile[%d] = %+v, expected {%v %v}", i, got, pcts[i], want)
		}
	}
	if d.AllowedNaN {
		t.Error("Describe AllowedNaN = true, expected false")
	}
	// Integer arm: Mean 3 exact, Std sqrt(2) truncates to 1.
	dI, err := gen.Describe[int32](toSlice[int32](five), false, &pcts)
	if err != nil {
		t.Fatalf("Describe[int32]: %v", err)
	}
	if dI.Count != 5 || dI.Mean != 3 || dI.Max != 5 || dI.Min != 1 || dI.Range != 4 {
		t.Errorf("Describe[int32] fields wrong: %+v", dI)
	}
	if dI.Std != 1 {
		t.Errorf("Describe[int32] Std = %d, expected 1 (truncation of sqrt(2))", dI.Std)
	}
	// DescribePercentileFunc with a custom function.
	double := func(in []float64, p float64) (float64, error) {
		v, err := gen.Percentile(in, p)
		if err != nil {
			return 0, err
		}
		return v * 2, nil
	}
	d2, err := gen.DescribePercentileFunc[float64](five, false, &pcts, double)
	if err != nil {
		t.Fatalf("DescribePercentileFunc: %v", err)
	}
	for i, want := range []float64{4, 6, 8} {
		if got := d2.DescriptionPercentiles[i]; got.Value != want {
			t.Errorf("DescribePercentileFunc percentile[%d] = %+v, expected value %v", i, got, want)
		}
	}
	// Empty errors without allowNaN, through either entry point.
	if _, err := gen.Describe[float64](nil, false, &pcts); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("Describe empty err = %v, expected ErrEmptyInput", err)
	}
	if _, err := gen.DescribePercentileFunc[float64](nil, false, &pcts, double); !errors.Is(err, stats.ErrEmptyInput) {
		t.Errorf("DescribePercentileFunc empty err = %v, expected ErrEmptyInput", err)
	}
	// With allowNaN it succeeds with zero stats, and each percentile
	// row is admitted with the zero error-path value (the documented
	// zero-value-on-error deviation from root's NaN).
	d3, err := gen.Describe[float64](nil, true, &pcts)
	if err != nil {
		t.Fatalf("Describe allowNaN empty: %v", err)
	}
	if d3.Count != 0 || !d3.AllowedNaN || len(d3.DescriptionPercentiles) != 3 {
		t.Errorf("Describe allowNaN empty = %+v, expected zeroed with three zero-value percentiles", d3)
	}
	for i, p := range d3.DescriptionPercentiles {
		if p.Value != 0 {
			t.Errorf("Describe allowNaN percentile[%d] = %+v, expected zero value", i, p)
		}
	}
	// String matches the root layout (population std of {1,2,3} is
	// sqrt(2/3), printed to two decimals as 0.82).
	d4, _ := gen.Describe[float64]([]float64{1, 2, 3}, false, &[]float64{50})
	wantStr := "count\t3\nmean\t2.00\nstd\t0.82\nmax\t3.00\nmin\t1.00\nrange\t2.00\n50.00%\t2.00\nNaN OK\tfalse"
	if gotStr := d4.String(2); gotStr != wantStr {
		t.Errorf("Describe.String =\n%s\nexpected\n%s", gotStr, wantStr)
	}
}
