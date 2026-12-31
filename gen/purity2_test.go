package gen_test

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/montanaflynn/stats/gen"
)

// Purity and allocation coverage for the WP4 functions, mirroring
// purity_test.go's WP3 coverage.

func TestPurityInputsUnmodifiedWP4(t *testing.T) {
	for _, tc := range []struct {
		description string
		input       []float64
	}{
		{"positive: typical", []float64{5, 3, 8, 1, 9, 2, 7}},
		{"boundary: single value", []float64{42}},
		{"boundary: all equal", []float64{7, 7, 7, 7}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			runPurityWP4[float64](t, tc.input)
			runPurityWP4[float32](t, tc.input)
			runPurityWP4[int32](t, tc.input)
			runPurityWP4[uint32](t, tc.input)
			runPurityWP4[uint64](t, tc.input)
		})
	}
}

func runPurityWP4[T gen.Number](t *testing.T, input []float64) {
	t.Helper()
	d := toSlice[T](input)
	orig := append([]T(nil), d...)
	x := append([]T(nil), d...)
	calls := map[string]func(){
		"CumulativeSum":         func() { _, _ = gen.CumulativeSum(d) },
		"CumulativeProduct":     func() { _, _ = gen.CumulativeProduct(d) },
		"CumulativeMin":         func() { _, _ = gen.CumulativeMin(d) },
		"CumulativeMax":         func() { _, _ = gen.CumulativeMax(d) },
		"Diff":                  func() { _, _ = gen.Diff(d) },
		"Range":                 func() { _, _ = gen.Range(d) },
		"Product":               func() { _, _ = gen.Product(d) },
		"Clip":                  func() { _, _ = gen.Clip(d, d[0], d[len(d)-1]) },
		"Winsorize":             func() { _, _ = gen.Winsorize(d, 0.2) },
		"PercentileNearestRank": func() { _, _ = gen.PercentileNearestRank(d, 50) },
		"ChebyshevDistance":     func() { _, _ = gen.ChebyshevDistance(d, x) },
		"MovingMin":             func() { _, _ = gen.MovingMin(d, 2) },
		"MovingMax":             func() { _, _ = gen.MovingMax(d, 2) },
		"MovingMedian":          func() { _, _ = gen.MovingMedian(d, 2) },
		"MovingSum":             func() { _, _ = gen.MovingSum(d, 2) },
		"Sample":                func() { _, _ = gen.Sample(d, len(d)/2, false) },
		"StableSample":          func() { _, _ = gen.StableSample(d, len(d)/2) },
	}
	for name, call := range calls {
		call()
		if len(d) != len(orig) {
			t.Fatalf("%s[%T] changed input length", name, d)
		}
		for i := range d {
			if d[i] != orig[i] {
				t.Errorf("%s[%T] modified its input at %d", name, d, i)
			}
		}
	}
}

// TestGenWP4AllocFree extends H5's enforcement to the scan-only WP4
// functions: Range, Product and ChebyshevDistance allocate nothing.
func TestGenWP4AllocFree(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	for _, size := range []int{1, 2, 8, 64, 1000} {
		d := make([]float64, size)
		for i := range d {
			d[i] = r.Float64()*100 - 50
		}
		t.Run(fmt.Sprintf("size%d", size), func(t *testing.T) {
			runAllocFreeWP4[float64](t, d)
			runAllocFreeWP4[float32](t, d)
			runAllocFreeWP4[int32](t, d)
			runAllocFreeWP4[uint32](t, d)
			runAllocFreeWP4[uint64](t, d)
		})
	}
}

func runAllocFreeWP4[T gen.Number](t *testing.T, input []float64) {
	t.Helper()
	d := toSlice[T](input)
	x := append([]T(nil), d...)
	assertNoAlloc(t, func() (T, error) { return gen.Range(d) })
	assertNoAlloc(t, func() (T, error) { return gen.Product(d) })
	assertNoAlloc(t, func() (T, error) { return gen.ChebyshevDistance(d, x) })
}

// TestGenWP4Allocations pins the one-output-slice functions.
func TestGenWP4Allocations(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	data := make([]uint32, 64)
	for i := range data {
		data[i] = r.Uint32()
	}
	pins := []struct {
		name  string
		call  func()
		alloc float64
	}{
		{"CumulativeSum: exactly the result slice", func() { _, _ = gen.CumulativeSum(data) }, 1},
		{"Diff: exactly the result slice", func() { _, _ = gen.Diff(data) }, 1},
		{"Clip: exactly the result slice", func() { _, _ = gen.Clip(data, 1000, 3000000000) }, 1},
		{"Winsorize: sorted copy + result", func() { _, _ = gen.Winsorize(data, 0.1) }, 2},
		{"PercentileNearestRank: exactly the sort copy", func() { _, _ = gen.PercentileNearestRank(data, 50) }, 1},
		{"MovingSum: exactly the output slice", func() { _, _ = gen.MovingSum(data, 4) }, 1},
	}
	for _, pin := range pins {
		pin.call()
		if allocs := testing.AllocsPerRun(100, pin.call); allocs != pin.alloc {
			t.Errorf("%s allocated %v times, expected exactly %v", pin.name, allocs, pin.alloc)
		}
	}
}
