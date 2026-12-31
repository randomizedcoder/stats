package gen_test

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/montanaflynn/stats/gen"
)

// Purity: gen functions never modify their inputs and never return
// slices that alias them. The root package's Mode violates both for
// single-value inputs (returns the input itself); gen commits to the
// stricter contract, so it is pinned here.

func TestPurityInputsUnmodified(t *testing.T) {
	for _, tc := range []struct {
		description string
		input       []float64
	}{
		{"positive: typical", []float64{5, 3, 8, 1, 9, 2, 7}},
		{"boundary: single value", []float64{42}},
		{"boundary: two values", []float64{2, 1}},
		{"boundary: all equal", []float64{7, 7, 7, 7}},
		{"corner: empty", nil},
	} {
		t.Run(tc.description, func(t *testing.T) {
			runPurity[float64](t, tc.input)
			runPurity[float32](t, tc.input)
			runPurity[int8](t, tc.input)
			runPurity[int32](t, tc.input)
			runPurity[uint32](t, tc.input)
			runPurity[uint64](t, tc.input)
		})
	}
}

func runPurity[T gen.Number](t *testing.T, input []float64) {
	t.Helper()
	d := toSlice[T](input)
	orig := append([]T(nil), d...)
	calls := map[string]func([]T){
		"Min":    func(x []T) { _, _ = gen.Min(x) },
		"Max":    func(x []T) { _, _ = gen.Max(x) },
		"Sum":    func(x []T) { _, _ = gen.Sum(x) },
		"ArgMin": func(x []T) { _, _ = gen.ArgMin(x) },
		"ArgMax": func(x []T) { _, _ = gen.ArgMax(x) },
		"Median": func(x []T) { _, _ = gen.Median(x) },
		"Mode":   func(x []T) { _, _ = gen.Mode(x) },
	}
	names := make([]string, 0, len(calls))
	for name := range calls {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		calls[name](d)
		if !slices.Equal(d, orig) {
			t.Errorf("%s[%T] modified its input", name, d)
		}
	}
}

// TestModeResultDoesNotAliasInput pins the no-aliasing invariant for
// every Mode outcome shape, including the single-value case where the
// root package returns the input itself.
func TestModeResultDoesNotAliasInput(t *testing.T) {
	for _, tc := range []struct {
		description string
		input       []float64
	}{
		{"single value: root aliases here, gen must not", []float64{42}},
		{"typical mode", []float64{1, 2, 2, 3}},
		{"all equal", []float64{5, 5, 5}},
		{"all distinct: empty result", []float64{1, 2, 3}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			checkModeNoAlias[float64](t, tc.input)
			checkModeNoAlias[int32](t, tc.input)
			checkModeNoAlias[uint32](t, tc.input)
		})
	}
}

func checkModeNoAlias[T gen.Number](t *testing.T, input []float64) {
	t.Helper()
	d := toSlice[T](input)
	r, err := gen.Mode(d)
	if err != nil {
		t.Fatalf("Mode(%v): %v", input, err)
	}
	if len(r) > 0 && &r[0] == &d[0] {
		t.Errorf("Mode[%T] result aliases input", d)
	}
}

// TestGenTier1AllocFree pins H5: the scan-only Tier 1 functions
// allocate nothing, at every type and across the sizes that trigger
// small-input special cases.
func TestGenTier1AllocFree(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for _, size := range []int{1, 2, 8, 64, 1000} {
		d := make([]float64, size)
		for i := range d {
			d[i] = r.Float64()*100 - 50
		}
		t.Run(fmt.Sprintf("size%d", size), func(t *testing.T) {
			runAllocFree[float64](t, d)
			runAllocFree[float32](t, d)
			runAllocFree[int32](t, d)
			runAllocFree[uint32](t, d)
			runAllocFree[int64](t, d)
			runAllocFree[uint64](t, d)
		})
	}
}

func runAllocFree[T gen.Number](t *testing.T, input []float64) {
	t.Helper()
	d := toSlice[T](input)
	assertNoAlloc(t, func() (T, error) { return gen.Min(d) })
	assertNoAlloc(t, func() (T, error) { return gen.Max(d) })
	assertNoAlloc(t, func() (T, error) { return gen.Sum(d) })
	// Index results go through a zero-value return of T.
	assertNoAlloc(t, func() (T, error) {
		_, err := gen.ArgMin(d)
		return d[0], err
	})
	assertNoAlloc(t, func() (T, error) {
		_, err := gen.ArgMax(d)
		return d[0], err
	})
}

// TestGenSortAllocations pins the copy-makers' allocation counts.
// Median's sort copy is exactly one allocation. Mode is two more:
// the sortedCopyDif copy (only when unsorted) and its result slice.
// The third unsorted alloc is a faithful-port quirk inherited from
// the root package: root's `make([]float64, 5)` preallocates five
// zero slots that are never returned, and the all-distinct path's
// final append grows past cap 5 and reallocs. Kept verbatim so gen
// is identical to root on float64, allocation profile included; a
// root-side `make([]float64, 0, 5)` fix is noted for upstream in
// docs/implementation-progress.md.
func TestGenSortAllocations(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	unsorted := make([]uint32, 64)
	for i := range unsorted {
		unsorted[i] = r.Uint32()
	}
	sorted := append([]uint32(nil), unsorted...)
	slices.Sort(sorted)

	allocs := testing.AllocsPerRun(100, func() {
		_, _ = gen.Median(unsorted)
	})
	if allocs != 1 {
		t.Errorf("Median allocated %v times, expected exactly 1 (the sort copy)", allocs)
	}

	allocs = testing.AllocsPerRun(100, func() {
		_, _ = gen.Mode(unsorted)
	})
	if allocs != 3 {
		t.Errorf("Mode on unsorted allocated %v times, expected exactly 3 (copy + result + quirk realloc)", allocs)
	}

	allocs = testing.AllocsPerRun(100, func() {
		_, _ = gen.Mode(sorted)
	})
	if allocs != 2 {
		t.Errorf("Mode on sorted allocated %v times, expected exactly 2 (result + quirk realloc)", allocs)
	}
}
