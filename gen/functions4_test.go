package gen_test

import (
	"errors"
	"math"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Tier 3 tables: float types only (the constraint refuses Integer
// instantiations at compile time — TestIntegerInstantiationRejected).
// As with Tier 2, exact-value rows appear only where float64
// arithmetic makes them hand-derivable; the parity oracle
// (parity4_test.go) pins everything else bitwise against root.

func TestEntropy(t *testing.T) {
	runScalarCases[float64](t, "Entropy", []scalarCase{
		{"positive: two equal halves is ln 2", []float64{1, 1}, math.Ln2, nil, false, false, false},
		{"boundary: single value carries no entropy", []float64{42}, 0, nil, false, false, false},
		{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
		{"corner: NaN data is NaN", []float64{1, math.NaN()}, 0, nil, true, true, false},
	}, gen.Entropy[float64])
	runScalarCases[float32](t, "Entropy", []scalarCase{
		{"positive: two equal halves is ln 2", []float64{1, 1}, math.Ln2, nil, false, false, false},
		{"boundary: single value carries no entropy", []float64{42}, 0, nil, false, false, false},
	}, gen.Entropy[float32])
}

func TestSigmoid(t *testing.T) {
	runSliceCases[float64](t, "Sigmoid", []sliceCase{
		{"positive: zero maps to a half", []float64{0, 0}, []float64{0.5, 0.5}, nil, false, false},
		{"corner: empty errors", nil, nil, stats.ErrEmptyInput, false, false},
	}, gen.Sigmoid[float64])
	runSliceCases[float32](t, "Sigmoid", []sliceCase{
		{"positive: zero maps to a half", []float64{0, 0}, []float64{0.5, 0.5}, nil, false, false},
	}, gen.Sigmoid[float32])
}

func TestSoftMax(t *testing.T) {
	runSliceCases[float64](t, "SoftMax", []sliceCase{
		{"positive: equal values split evenly", []float64{1, 1}, []float64{0.5, 0.5}, nil, false, false},
		{"corner: empty errors", nil, nil, stats.ErrEmptyInput, false, false},
	}, gen.SoftMax[float64])
	runSliceCases[float32](t, "SoftMax", []sliceCase{
		{"positive: equal values split evenly", []float64{1, 1}, []float64{0.5, 0.5}, nil, false, false},
	}, gen.SoftMax[float32])
}

func TestCorrelationFamily(t *testing.T) {
	t.Run("Correlation", func(t *testing.T) {
		runScalarCases[float64](t, "Correlation", []scalarCase{
			{"positive: identical data correlates to one", []float64{1, 2, 3}, 1, nil, false, false, false},
			{"corner: empty errors", nil, 0, stats.ErrEmptyInput, false, false, false},
			{"corner: single pair errors too few", []float64{1}, 0, stats.ErrTooFew, false, false, false},
			{"corner: constant data errors zero", []float64{7, 7}, 0, stats.ErrZero, false, false, false},
		}, func(in []float64) (float64, error) {
			return gen.Correlation(in, in)
		})
	})
	t.Run("Pearson", func(t *testing.T) {
		if got, err := gen.Pearson([]float64{1, 2, 3}, []float64{1, 2, 3}); err != nil || got != 1 {
			t.Errorf("Pearson = %v, %v; expected 1, nil", got, err)
		}
	})
	t.Run("Spearman", func(t *testing.T) {
		// Monotonic data gives +-1 even with rank ties broken evenly.
		if got, err := gen.Spearman([]float64{1, 2, 3}, []float64{2, 4, 6}); err != nil || got != 1 {
			t.Errorf("Spearman = %v, %v; expected 1, nil", got, err)
		}
		if got, err := gen.Spearman([]float64{1, 2, 3}, []float64{6, 4, 2}); err != nil || got != -1 {
			t.Errorf("Spearman reversed = %v, %v; expected -1, nil", got, err)
		}
		if _, err := gen.Spearman([]float64{}, []float64{}); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("Spearman empty err = %v, expected ErrEmptyInput", err)
		}
	})
	t.Run("KendallTau", func(t *testing.T) {
		if got, err := gen.KendallTau([]float64{1, 2, 3}, []float64{1, 2, 3}); err != nil || got != 1 {
			t.Errorf("KendallTau = %v, %v; expected 1, nil", got, err)
		}
		if got, err := gen.KendallTau([]float64{1, 2, 3}, []float64{3, 2, 1}); err != nil || got != -1 {
			t.Errorf("KendallTau reversed = %v, %v; expected -1, nil", got, err)
		}
		if _, err := gen.KendallTau([]float64{1}, []float64{1}); !errors.Is(err, stats.ErrTooFew) {
			t.Errorf("KendallTau single err = %v, expected ErrTooFew", err)
		}
		if _, err := gen.KendallTau([]float64{1, 2}, []float64{1}); !errors.Is(err, stats.ErrSize) {
			t.Errorf("KendallTau mismatch err = %v, expected ErrSize", err)
		}
	})
	t.Run("AutoCorrelation", func(t *testing.T) {
		// {1,2,3} at lag 1 has covariance 0 (the middle deltas are
		// zero), and at lag 2 it is -1/2 — all exact dyadic math.
		if got, err := gen.AutoCorrelation([]float64{1, 2, 3}, 1); err != nil || got != 0 {
			t.Errorf("AutoCorrelation lag 1 = %v, %v; expected 0, nil", got, err)
		}
		if got, err := gen.AutoCorrelation([]float64{1, 2, 3}, 2); err != nil || got != -0.5 {
			t.Errorf("AutoCorrelation lag 2 = %v, %v; expected -0.5, nil", got, err)
		}
		if _, err := gen.AutoCorrelation([]float64{1, 2, 3}, 3); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("AutoCorrelation lag too large err = %v, expected ErrBounds", err)
		}
		if _, err := gen.AutoCorrelation([]float64{7, 7, 7}, 1); !errors.Is(err, stats.ErrZero) {
			t.Errorf("AutoCorrelation constant err = %v, expected ErrZero", err)
		}
		if _, err := gen.AutoCorrelation([]float64{}, 1); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("AutoCorrelation empty err = %v, expected ErrEmptyInput", err)
		}
	})
}

func TestHypothesisTests(t *testing.T) {
	t.Run("TTest", func(t *testing.T) {
		// Two identical samples: t = 0 exactly (equal means, positive
		// pooled variance). The p-value at t=0 goes through the
		// incomplete beta function, so its exact bits are pinned by
		// the parity oracle rather than a table literal.
		got, p, err := gen.TTest([]float64{1, 2, 3}, []float64{1, 2, 3}, 0)
		if err != nil || got != 0 {
			t.Errorf("TTest identical = %v, %v, %v; expected t=0, nil error", got, p, err)
		}
		if !(p >= 0.5 && p <= 1) {
			t.Errorf("TTest identical p = %v, expected in [0.5, 1]", p)
		}
		if _, _, err := gen.TTest([]float64{}, []float64{}, 0); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("TTest empty err = %v, expected ErrEmptyInput", err)
		}
		if _, _, err := gen.TTest([]float64{1}, nil, 0); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("TTest one-sample n=1 err = %v, expected ErrBounds", err)
		}
	})
	t.Run("ZTest", func(t *testing.T) {
		// Sample equal to the population: z = 0, p = 1.
		got, p, err := gen.ZTest([]float64{2, 2, 2}, nil, 2, 1)
		if err != nil || got != 0 || p != 1 {
			t.Errorf("ZTest = %v, %v, %v; expected 0, 1, nil", got, p, err)
		}
		if _, _, err := gen.ZTest([]float64{1, 2}, nil, 0, 0); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("ZTest zero stddev err = %v, expected ErrBounds", err)
		}
		if _, _, err := gen.ZTest([]float64{}, nil, 0, 1); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("ZTest empty err = %v, expected ErrEmptyInput", err)
		}
	})
}

func TestGeometricDistribution(t *testing.T) {
	t.Run("ProbGeom", func(t *testing.T) {
		if got, err := gen.ProbGeom(1, 1, 0.5); err != nil || got != 0.5 {
			t.Errorf("ProbGeom(1,1,0.5) = %v, %v; expected 0.5, nil", got, err)
		}
		if got, err := gen.ProbGeom(2, 2, 0.5); err != nil || got != 0.25 {
			t.Errorf("ProbGeom(2,2,0.5) = %v, %v; expected 0.25, nil", got, err)
		}
		if _, err := gen.ProbGeom(2, 1, 0.5); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("ProbGeom a>b err = %v, expected ErrBounds", err)
		}
		if _, err := gen.ProbGeom(0, 1, 0.5); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("ProbGeom a<1 err = %v, expected ErrBounds", err)
		}
		if _, err := gen.ProbGeom(1, 1, 1.5); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("ProbGeom p>1 err = %v, expected ErrBounds", err)
		}
	})
	t.Run("ExpGeom", func(t *testing.T) {
		if got, err := gen.ExpGeom(0.5); err != nil || got != 2 {
			t.Errorf("ExpGeom(0.5) = %v, %v; expected 2, nil", got, err)
		}
		if _, err := gen.ExpGeom(2.0); !errors.Is(err, stats.ErrNegative) {
			t.Errorf("ExpGeom(2) err = %v, expected ErrNegative (root's sentinel, kept verbatim)", err)
		}
	})
	t.Run("VarGeom", func(t *testing.T) {
		if got, err := gen.VarGeom(0.5); err != nil || got != 2 {
			t.Errorf("VarGeom(0.5) = %v, %v; expected 2, nil", got, err)
		}
	})
}

func TestRoundT3(t *testing.T) {
	type roundCase struct {
		description string
		input       float64
		places      int
		expected    float64
		expectedErr error
	}
	cases := []roundCase{
		{"positive: two places of pi", 3.14159, 2, 3.14, nil},
		{"boundary: half rounds away from zero", 2.5, 0, 3, nil},
		{"negative: half rounds away from zero", -2.5, 0, -3, nil},
		{"corner: NaN errors", math.NaN(), 2, 0, stats.ErrNaN},
	}
	for _, tc := range cases {
		got, err := gen.Round(tc.input, tc.places)
		if tc.expectedErr != nil {
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("Round[%s] err = %v, expected %v", tc.description, err, tc.expectedErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("Round[%s] unexpected error: %v", tc.description, err)
			continue
		}
		if got != tc.expected {
			t.Errorf("Round[%s] = %v, expected %v", tc.description, got, tc.expected)
		}
	}
	// The classic 2.675 case is deliberately not a table row: the
	// float64 product 2.675*100 rounds back to exactly 267.5, so
	// Round gives 2.68 — while the float32 input 2.675 is a slightly
	// smaller value whose product stays below the tie and rounds to
	// 2.67. The two instantiations honestly disagree; each matches
	// root on its own conversion of the input, which the parity
	// oracle pins.
	if got, err := gen.Round(2.675, 2); err != nil || got != 2.68 {
		t.Errorf("Round(2.675, 2) = %v, %v; expected 2.68 (product rounds to the tie)", got, err)
	}
	if got, err := gen.Round(float32(2.675), 2); err != nil || got != 2.67 {
		t.Errorf("Round[float32](2.675, 2) = %v, %v; expected 2.67 (product stays below the tie)", got, err)
	}
}

func TestRegressionFamily(t *testing.T) {
	line := gen.Series[float64]{{X: 1, Y: 2}, {X: 2, Y: 4}, {X: 3, Y: 6}}

	t.Run("LinearRegression", func(t *testing.T) {
		got, err := gen.LinearRegression(line)
		if err != nil {
			t.Fatalf("LinearRegression: %v", err)
		}
		want := gen.Series[float64]{{X: 1, Y: 2}, {X: 2, Y: 4}, {X: 3, Y: 6}}
		if len(got) != len(want) {
			t.Fatalf("LinearRegression len = %d, expected %d", len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("LinearRegression[%d] = %+v, expected %+v", i, got[i], want[i])
			}
		}
		if _, err := gen.LinearRegression[float64](nil); !errors.Is(err, stats.ErrEmptyInput) {
			t.Errorf("LinearRegression empty err = %v, expected ErrEmptyInput", err)
		}
		// Constant X has no slope: ErrBounds.
		if _, err := gen.LinearRegression(gen.Series[float64]{{X: 1, Y: 1}, {X: 1, Y: 2}}); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("LinearRegression constant X err = %v, expected ErrBounds", err)
		}
	})
	t.Run("ExponentialRegression", func(t *testing.T) {
		exp := gen.Series[float64]{{X: 1, Y: 2}, {X: 2, Y: 4}, {X: 3, Y: 8}}
		got, err := gen.ExponentialRegression(exp)
		if err != nil {
			t.Fatalf("ExponentialRegression: %v", err)
		}
		if len(got) != 3 {
			t.Fatalf("ExponentialRegression len = %d, expected 3", len(got))
		}
		// A perfect exponential fits monotonically; the exp() in the
		// prediction path makes exact bits parity-oracle territory.
		if !(got[0].Y < got[1].Y && got[1].Y < got[2].Y) {
			t.Errorf("ExponentialRegression not monotone: %+v", got)
		}
		if _, err := gen.ExponentialRegression(gen.Series[float64]{{X: 1, Y: -1}, {X: 2, Y: 2}}); !errors.Is(err, stats.ErrYCoord) {
			t.Errorf("ExponentialRegression negative Y err = %v, expected ErrYCoord", err)
		}
	})
	t.Run("LogarithmicRegression", func(t *testing.T) {
		log := gen.Series[float64]{{X: 1, Y: 1}, {X: 2, Y: 2}, {X: 4, Y: 3}}
		got, err := gen.LogarithmicRegression(log)
		if err != nil {
			t.Fatalf("LogarithmicRegression: %v", err)
		}
		if len(got) != 3 {
			t.Fatalf("LogarithmicRegression len = %d, expected 3", len(got))
		}
		if _, err := gen.LogarithmicRegression(gen.Series[float64]{{X: 0, Y: 1}}); !errors.Is(err, stats.ErrBounds) {
			t.Errorf("LogarithmicRegression zero X err = %v, expected ErrBounds", err)
		}
	})
	t.Run("float32 arm", func(t *testing.T) {
		line32 := gen.Series[float32]{{X: 1, Y: 2}, {X: 2, Y: 4}, {X: 3, Y: 6}}
		got, err := gen.LinearRegression(line32)
		if err != nil {
			t.Fatalf("LinearRegression[float32]: %v", err)
		}
		want := gen.Series[float32]{{X: 1, Y: 2}, {X: 2, Y: 4}, {X: 3, Y: 6}}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("LinearRegression[float32][%d] = %+v, expected %+v", i, got[i], want[i])
			}
		}
	})
}
