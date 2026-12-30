package gen_test

import (
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Suite 6 — the case study (design-benchmarks §7.6): the motivating
// scenario end to end, the table that goes in the upstream PR
// description.
//
//  1. "Median of a uint32 sensor array": arm G (gen.Median[uint32],
//     Tier 1 native) vs arm M (the manual convert → root → convert
//     dance every root-only user writes today), at the three sizes
//     that matter to the story.
//  2. "float32 pipeline": mean → stdev → z-score staying float32 via
//     gen vs the manual pipeline that converts to float64 once, runs
//     root, and converts back once. Tier 2 gen calls convert per
//     call, so this table prices that honestly.

func caseStudyDims() []benchDim {
	// 8, 1024, 1048576 per the design; the 131072 point adds nothing
	// to the story.
	return []benchDim{
		{8, "random"},
		{1024, "random"},
		{1048576, "random"},
	}
}

func BenchmarkCaseStudyMedianUint32(b *testing.B) {
	for _, d := range caseStudyDims() {
		runType[uint32](b, d, gen.Median[uint32])
		runManual[uint32](b, d, stats.Median)
	}
}

func BenchmarkCaseStudyFloat32Pipeline(b *testing.B) {
	for _, d := range caseStudyDims() {
		// Arm G: the pipeline stays float32 at every call boundary.
		b.Run("float32-pipeline/"+d.String(), func(b *testing.B) {
			data := benchData[float32](d.size, d.pattern)
			benchSlice(b, data, func(in []float32) ([]float32, error) {
				m, err := gen.Mean(in)
				if err != nil {
					return nil, err
				}
				sd, err := gen.StandardDeviation(in)
				if err != nil {
					return nil, err
				}
				_ = m
				if sd == 0 {
					return nil, stats.ErrZero
				}
				z := make([]float32, len(in))
				for i, v := range in {
					z[i] = (v - m) / sd
				}
				return z, nil
			})
		})
		// Arm M: convert once to float64, run the root pipeline, and
		// fuse the convert-back with the z-score loop. Arm G converts
		// the input in twice (once per kernel call), each with its
		// own allocation; that extra pass is the finding this table
		// reports.
		b.Run("manual-float32-pipeline/"+d.String(), func(b *testing.B) {
			data := benchData[float32](d.size, d.pattern)
			benchSlice(b, data, func(in []float32) ([]float32, error) {
				f64 := make([]float64, len(in))
				for i, v := range in {
					f64[i] = float64(v)
				}
				m, err := stats.Mean(f64)
				if err != nil {
					return nil, err
				}
				sd, err := stats.StandardDeviation(f64)
				if err != nil {
					return nil, err
				}
				_ = m
				if sd == 0 {
					return nil, stats.ErrZero
				}
				z := make([]float32, len(in))
				for i, v := range f64 {
					z[i] = float32((v - m) / sd)
				}
				return z, nil
			})
		})
		// Arm N: the same pipeline with no conversions at all, as a
		// float64 user would run it — the floor.
		b.Run("float64-pipeline/"+d.String(), func(b *testing.B) {
			data := benchData[float64](d.size, d.pattern)
			benchSlice(b, data, func(in []float64) ([]float64, error) {
				m, err := stats.Mean(in)
				if err != nil {
					return nil, err
				}
				sd, err := stats.StandardDeviation(in)
				if err != nil {
					return nil, err
				}
				_ = m
				if sd == 0 {
					return nil, stats.ErrZero
				}
				z := make([]float64, len(in))
				for i, v := range in {
					z[i] = (v - m) / sd
				}
				return z, nil
			})
		})
	}
}
