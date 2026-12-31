package gen_test

import (
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Describe has two costs: the five summary statistics every call
// pays, and the percentiles, which a per-percentile function sorts
// the data once for each. The cells time one and nine percentiles at
// every size (design-perf §7.2, target P1), so the difference between
// the two shows what each further percentile costs on each side.
var describeShapes = []struct {
	name        string
	percentiles []float64
}{
	{"percentiles=1", []float64{50}},
	{"percentiles=9", []float64{25, 50, 75, 90, 95, 99, 2.5, 97.5, 42}},
}

func BenchmarkGenDescribe(b *testing.B) {
	for _, size := range benchSizes {
		for _, pattern := range []string{"random", "sorted"} {
			d := benchDim{size, pattern}
			for _, shape := range describeShapes {
				b.Run("root/"+d.String()+"/"+shape.name, func(b *testing.B) {
					data := benchData[float64](size, pattern)
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						d, err := stats.Describe(data, false, &shape.percentiles)
						if err != nil {
							b.Fatal(err)
						}
						benchmarkSink = float64(d.Mean)
					}
				})
				b.Run("float64/"+d.String()+"/"+shape.name, func(b *testing.B) {
					data := benchData[float64](size, pattern)
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						d, err := gen.Describe(data, false, &shape.percentiles)
						if err != nil {
							b.Fatal(err)
						}
						benchmarkSink = float64(d.Mean)
					}
				})
				b.Run("uint32/"+d.String()+"/"+shape.name, func(b *testing.B) {
					data := benchData[uint32](size, pattern)
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						d, err := gen.Describe(data, false, &shape.percentiles)
						if err != nil {
							b.Fatal(err)
						}
						benchmarkSink = float64(d.Mean)
					}
				})
			}
		}
	}
}
