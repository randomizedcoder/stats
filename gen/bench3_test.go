package gen_test

import (
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Suite 3: the Tier 2 delegation families (design-benchmarks §7.3),
// answering H3 (gen matches the manual conversion dance) and H4
// (the delegation tax for [float64] = root + one conversion copy).
// The type matrix is {float64, uint32, int64} plus the root and
// manual-uint32 arms, like suite 2. Mean/Variance/StandardDeviation/
// Covariance/WeightedMean are single-pass families; Percentile,
// Quartile and its derivatives and MAD are sort-bound (size 8 is
// noise); all rows use the random pattern.

func BenchmarkGenMean(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRoot(b, d, stats.Mean)
		runType[float64](b, d, gen.Mean[float64])
		runType[uint32](b, d, gen.Mean[uint32])
		runType[int64](b, d, gen.Mean[int64])
		runManual[uint32](b, d, stats.Mean)
	}
}

func BenchmarkGenVariance(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRoot(b, d, stats.Variance)
		runType[float64](b, d, gen.Variance[float64])
		runType[uint32](b, d, gen.Variance[uint32])
		runType[int64](b, d, gen.Variance[int64])
		runManual[uint32](b, d, stats.Variance)
	}
}

func BenchmarkGenStandardDeviation(b *testing.B) {
	for _, d := range suite2Dims("") {
		runRoot(b, d, stats.StandardDeviation)
		runType[float64](b, d, gen.StandardDeviation[float64])
		runType[uint32](b, d, gen.StandardDeviation[uint32])
		runType[int64](b, d, gen.StandardDeviation[int64])
		runManual[uint32](b, d, stats.StandardDeviation)
	}
}

func BenchmarkGenCovariance(b *testing.B) {
	// Both inputs are the same dataset: covariance(x, x) does the
	// full two-pass work and every arm sees identical values.
	for _, d := range suite2Dims("") {
		runRoot(b, d, func(in stats.Float64Data) (float64, error) {
			return stats.Covariance(in, in)
		})
		runType[float64](b, d, func(in []float64) (float64, error) {
			return gen.Covariance(in, in)
		})
		runType[uint32](b, d, func(in []uint32) (uint32, error) {
			return gen.Covariance(in, in)
		})
		runType[int64](b, d, func(in []int64) (int64, error) {
			return gen.Covariance(in, in)
		})
		runManual[uint32](b, d, func(in stats.Float64Data) (float64, error) {
			return stats.Covariance(in, in)
		})
	}
}

func BenchmarkGenWeightedMean(b *testing.B) {
	// Data and weights are the same dataset: the random pattern is
	// non-negative for floats and unsigned, so it is valid as
	// weights. int64 is dropped from the matrix because full-range
	// random int64 values are negative half the time, and root
	// rejects negative weights.
	for _, d := range suite2Dims("") {
		runRoot(b, d, func(in stats.Float64Data) (float64, error) {
			return stats.WeightedMean(in, in)
		})
		runType[float64](b, d, func(in []float64) (float64, error) {
			return gen.WeightedMean(in, in)
		})
		runType[uint32](b, d, func(in []uint32) (uint32, error) {
			return gen.WeightedMean(in, in)
		})
		runManual[uint32](b, d, func(in stats.Float64Data) (float64, error) {
			return stats.WeightedMean(in, in)
		})
	}
}

func BenchmarkGenPercentileT2(b *testing.B) {
	for _, d := range suite2Dims("sortbound") {
		runRoot(b, d, func(in stats.Float64Data) (float64, error) {
			return stats.Percentile(in, 25)
		})
		runType[float64](b, d, func(in []float64) (float64, error) {
			return gen.Percentile(in, 25)
		})
		runType[uint32](b, d, func(in []uint32) (uint32, error) {
			return gen.Percentile(in, 25)
		})
		runType[int64](b, d, func(in []int64) (int64, error) {
			return gen.Percentile(in, 25)
		})
		runManual[uint32](b, d, func(in stats.Float64Data) (float64, error) {
			return stats.Percentile(in, 25)
		})
	}
}

func BenchmarkGenQuartile(b *testing.B) {
	// The result is a struct: the arms time the full call and
	// surface Q2 as the scalar, through the standard sink.
	for _, d := range suite2Dims("sortbound") {
		runRoot(b, d, func(in stats.Float64Data) (float64, error) {
			q, err := stats.Quartile(in)
			return q.Q2, err
		})
		runType[float64](b, d, func(in []float64) (float64, error) {
			q, err := gen.Quartile(in)
			return q.Q2, err
		})
		runType[uint32](b, d, func(in []uint32) (uint32, error) {
			q, err := gen.Quartile(in)
			return q.Q2, err
		})
		runType[int64](b, d, func(in []int64) (int64, error) {
			q, err := gen.Quartile(in)
			return q.Q2, err
		})
		runManual[uint32](b, d, func(in stats.Float64Data) (float64, error) {
			q, err := stats.Quartile(in)
			return q.Q2, err
		})
	}
}

func BenchmarkGenInterQuartileRange(b *testing.B) {
	for _, d := range suite2Dims("sortbound") {
		runRoot(b, d, stats.InterQuartileRange)
		runType[float64](b, d, gen.InterQuartileRange[float64])
		runType[uint32](b, d, gen.InterQuartileRange[uint32])
		runType[int64](b, d, gen.InterQuartileRange[int64])
		runManual[uint32](b, d, stats.InterQuartileRange)
	}
}

func BenchmarkGenMidhinge(b *testing.B) {
	for _, d := range suite2Dims("sortbound") {
		runRoot(b, d, stats.Midhinge)
		runType[float64](b, d, gen.Midhinge[float64])
		runType[uint32](b, d, gen.Midhinge[uint32])
		runType[int64](b, d, gen.Midhinge[int64])
		runManual[uint32](b, d, stats.Midhinge)
	}
}

func BenchmarkGenTrimean(b *testing.B) {
	for _, d := range suite2Dims("sortbound") {
		runRoot(b, d, stats.Trimean)
		runType[float64](b, d, gen.Trimean[float64])
		runType[uint32](b, d, gen.Trimean[uint32])
		runType[int64](b, d, gen.Trimean[int64])
		runManual[uint32](b, d, stats.Trimean)
	}
}

func BenchmarkGenMedianAbsoluteDeviation(b *testing.B) {
	for _, d := range suite2Dims("sortbound") {
		runRoot(b, d, stats.MedianAbsoluteDeviation)
		runType[float64](b, d, gen.MedianAbsoluteDeviation[float64])
		runType[uint32](b, d, gen.MedianAbsoluteDeviation[uint32])
		runType[int64](b, d, gen.MedianAbsoluteDeviation[int64])
		runManual[uint32](b, d, stats.MedianAbsoluteDeviation)
	}
}
