package gen_test

import (
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/montanaflynn/stats/gen"
)

// Benchmarks use four sizes — allocation-dominated, cache-resident,
// L2-ish and memory-bandwidth — and five patterns. Individual
// benchmark families run the subset that exercises them (design-
// benchmarks §5, §7); the builder supports the full grid.
var benchSizes = []int{8, 1024, 131072, 1048576}

// BENCH_MAX_N drops every cell above the given size before the
// benchmarks are built. The dev tier sets it to 131072: the 1M
// cells are a quarter of every suite's cells and 92% of suite 4's
// wall time, and they confirm far more often than they change the
// picture a 131k cell already gives (docs/bench/results-*.md).
// Acceptance runs leave it unset.
func init() {
	raw := os.Getenv("BENCH_MAX_N")
	if raw == "" {
		return
	}
	max, err := strconv.Atoi(raw)
	if err != nil || max < 1 {
		log.Fatalf("BENCH_MAX_N must be a positive integer, got %q", raw)
	}
	benchSizes = capSizes(benchSizes, max)
}

// capSizes returns the sizes not above max, in their original
// order.
func capSizes(sizes []int, max int) []int {
	return slices.DeleteFunc(slices.Clone(sizes), func(s int) bool { return s > max })
}

// benchData builds the deterministic dataset for one (type, size,
// pattern) cell. The seed is fixed per construction, so every arm
// (root, gen, manual, pre-converted) measures the same values, and
// reruns on different machines see the same data.
func benchData[T gen.Number](size int, pattern string) []T {
	r := rand.New(rand.NewSource(1))
	d := make([]T, size)
	for i := range d {
		d[i] = randValue[T](r)
	}
	switch pattern {
	case "random":
	case "sorted":
		slices.Sort(d)
	case "reversed":
		slices.Sort(d)
		for i, j := 0, len(d)-1; i < j; i, j = i+1, j-1 {
			d[i], d[j] = d[j], d[i]
		}
	case "all-equal":
		v := d[0]
		for i := range d {
			d[i] = v
		}
	case "sawtooth":
		for i := range d {
			d[i] = T(i % 16)
		}
	}
	return d
}

// randValue draws one type-appropriate random value: full-range
// integers (mixed sign for signed types), [0,1) floats. The predeclared
// types are cased explicitly so each gets its full natural range; a
// named type falls through to the float path, which is deterministic
// and documented even though the benchmark matrix only instantiates
// predeclared types.
func randValue[T gen.Number](r *rand.Rand) T {
	var z T
	switch any(z).(type) {
	case float64:
		return T(r.Float64())
	case float32:
		return T(float32(r.Float64()))
	case uint8:
		return T(uint8(r.Uint32()))
	case uint16:
		return T(uint16(r.Uint32()))
	case uint32:
		return T(r.Uint32())
	case uint64:
		return T(r.Uint64())
	case uint:
		return T(r.Uint64())
	case int8:
		return T(int8(r.Uint32()))
	case int16:
		return T(int16(r.Uint32()))
	case int32:
		return T(int32(r.Uint32()))
	case int64:
		return T(int64(r.Uint64()))
	case int:
		return T(int(r.Uint64()))
	default:
		return T(r.Float64())
	}
}

func TestCapSizes(t *testing.T) {
	cases := []struct {
		description string
		sizes       []int
		max         int
		expected    []int
	}{
		{"cap at the third of four sizes drops the largest", []int{8, 1024, 131072, 1048576}, 131072, []int{8, 1024, 131072}},
		{"cap above the largest keeps every size", []int{8, 1024}, 1048576, []int{8, 1024}},
		{"cap equal to a size keeps that size (boundary)", []int{8, 1024, 131072}, 1024, []int{8, 1024}},
		{"cap below the smallest keeps none", []int{8, 1024}, 1, []int{}},
		{"cap preserves the original order", []int{131072, 8, 1024}, 1024, []int{8, 1024}},
		{"empty input stays empty", nil, 131072, []int{}},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			got := capSizes(tc.sizes, tc.max)
			if !slices.Equal(got, tc.expected) {
				t.Fatalf("capSizes(%v, %d) = %v, expected %v", tc.sizes, tc.max, got, tc.expected)
			}
		})
	}
}

func TestCapSizesLeavesInputUntouched(t *testing.T) {
	in := []int{8, 1024, 1048576}
	capSizes(in, 1024)
	if !slices.Equal(in, []int{8, 1024, 1048576}) {
		t.Fatalf("capSizes mutated its input: %v", in)
	}
}

func TestCapDims(t *testing.T) {
	in := []benchDim{{8, "random"}, {1024, "sorted"}, {1048576, "random"}}
	cases := []struct {
		description string
		max         int
		expected    []benchDim
	}{
		{"drops only the cells above the cap", 1024, []benchDim{{8, "random"}, {1024, "sorted"}}},
		{"cap below every size keeps none", 1, []benchDim{}},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			got := capDims(in, tc.max)
			if !slices.Equal(got, tc.expected) {
				t.Fatalf("capDims(%v, %d) = %v, expected %v", in, tc.max, got, tc.expected)
			}
		})
	}
	if len(in) != 3 {
		t.Fatalf("capDims mutated its input: %v", in)
	}
}

// KendallTau's n=1M cell is opt-in: it costs over an hour per arm
// and carries a ±12% interval, so the default tiers stop at 131k.
// The contract is relative to the suite's own cells, so it holds
// under any BENCH_MAX_N (the dev tier caps the sizes before these
// tests run, and the cap is a hard limit the opt-in cannot lift).
func TestKendallDims(t *testing.T) {
	t.Setenv("BENCH_KENDALL_FULL", "1")
	if got, want := kendallDims(), suite2Dims(""); !slices.Equal(got, want) {
		t.Fatalf("with BENCH_KENDALL_FULL=1, KendallTau cells = %v, expected the suite's own %v", got, want)
	}

	t.Setenv("BENCH_KENDALL_FULL", "")
	if got, want := kendallDims(), capDims(suite2Dims(""), kendallDefaultMaxSize); !slices.Equal(got, want) {
		t.Fatalf("by default, KendallTau cells = %v, expected %v (the suite's cells up to %d)", got, want, kendallDefaultMaxSize)
	}

	for _, d := range kendallDims() {
		if d.size > kendallDefaultMaxSize {
			t.Fatalf("default KendallTau cells include size %d, above %d", d.size, kendallDefaultMaxSize)
		}
	}
}
