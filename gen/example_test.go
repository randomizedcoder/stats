package gen_test

import (
	"fmt"

	"github.com/montanaflynn/stats/gen"
)

// The package exists for data that is not float64: the uint32
// sensor array, the float32 pipeline, the int64 counters. Each
// example shows a type root's API cannot serve without a manual
// conversion round trip.

func ExampleMin() {
	min, _ := gen.Min([]int8{3, -1, 7})
	fmt.Println(min)
	// Output: -1
}

func ExampleMean() {
	// float32 data stays float32 end to end — no allocation for
	// the conversion, no precision lost to a float64 detour.
	mean, err := gen.Mean([]float32{1.5, 2.5, 3.5})
	fmt.Println(mean, err)
	// Output: 2.5 <nil>
}

func ExampleMedian() {
	// The motivating case: a median of uint32 sensor values with
	// no float64 conversion. Above 2^24 a float64 detour would
	// round the values; gen.Median does not convert them.
	median, err := gen.Median([]uint32{16777217, 16777216, 3})
	fmt.Println(median, err)
	// Output: 16777216 <nil>
}

func ExampleMode() {
	mode, err := gen.Mode([]uint16{2, 2, 3})
	fmt.Println(mode, err)
	// Output: [2] <nil>
}

func ExampleStandardDeviation() {
	sd, err := gen.StandardDeviation([]float32{1, 2, 3, 4})
	fmt.Println(sd, err)
	// Output: 1.118034 <nil>
}

func ExampleQuartileOutliers() {
	outliers, err := gen.QuartileOutliers([]float32{-10, 1, 2, 3, 4, 100})
	if err != nil {
		fmt.Println(err)
		return
	}
	// Median-of-halves: Q1 = 1, Q3 = 4, IQR = 3; both -10 and 100
	// sit outside the 3×IQR fence, so both are extreme.
	fmt.Println(outliers.Mild, outliers.Extreme)
	// Output: [] [-10 100]
}

func ExampleDescribe() {
	d, err := gen.Describe([]float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, false, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%d %.4f %.0f %.4f\n", d.Count, d.Mean, d.Max, d.Std)
	// Output: 10 5.5000 10 2.8723
}

func ExampleRound() {
	rounded, err := gen.Round(float32(3.14159), 2)
	fmt.Println(rounded, err)
	// Output: 3.14 <nil>
}

func ExampleCorrelation() {
	// A perfectly linear pair: exactly 1, in float32 as in float64.
	r, err := gen.Correlation([]float32{1, 2, 3}, []float32{2, 4, 6})
	fmt.Println(r, err)
	// Output: 1 <nil>
}

func ExampleLinearRegression() {
	series := gen.Series[float32]{
		{X: 0, Y: 1},
		{X: 1, Y: 3},
		{X: 2, Y: 5},
	}
	points, err := gen.LinearRegression(series)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, p := range points {
		fmt.Printf("(%.0f, %.0f)\n", p.X, p.Y)
	}
	// Output:
	// (0, 1)
	// (1, 3)
	// (2, 5)
}

func ExampleQuartiles() {
	// Median-of-halves quartiles: Q1 = 2.5, Q2 = 4.5, Q3 = 6.5 on
	// the float64 view; the uint32 instantiation truncates back to
	// the integer domain, exactly like an explicit uint32 conversion
	// of root's results.
	q, err := gen.Quartile([]uint32{1, 2, 3, 4, 5, 6, 7, 8})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(q.Q1, q.Q2, q.Q3)
	// Output: 2 4 6
}

func ExampleSoftMax() {
	probs, err := gen.SoftMax([]float32{0.1, 0.2, 0.7})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%.4f\n", probs)
	// Output: [0.2546 0.2814 0.4640]
}
