package gen_test

import (
	"errors"
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// Sample and StableSample draw from a wall-clock-seeded source, so
// the tests pin semantics — membership, counts, order, errors, value
// fidelity — not exact draws.

func TestSample(t *testing.T) {
	type sampleCase struct {
		description string
		input       []float64
		takenum     int
		replacement bool
		expectedLen int
		expectedErr error
	}
	cases := []sampleCase{
		{"positive: with replacement draws all", []float64{1, 2, 3}, 5, true, 5, nil},
		{"positive: without replacement draws subset", []float64{1, 2, 3}, 2, false, 2, nil},
		{"boundary: takenum zero draws nothing", []float64{1, 2}, 0, true, 0, nil},
		{"boundary: without replacement full length", []float64{1, 2}, 2, false, 2, nil},
		{"boundary: single value with replacement", []float64{9}, 3, true, 3, nil},
		{"corner: without replacement beyond length errors", []float64{1, 2}, 3, false, 0, stats.ErrBounds},
		{"corner: negative takenum errors", []float64{1, 2}, -1, true, 0, stats.ErrBounds},
		{"corner: empty input errors", nil, 1, true, 0, stats.ErrEmptyInput},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			runSample[float64](t, tc.input, tc.takenum, tc.replacement, tc.expectedLen, tc.expectedErr)
			runSample[float32](t, tc.input, tc.takenum, tc.replacement, tc.expectedLen, tc.expectedErr)
			runSample[int32](t, tc.input, tc.takenum, tc.replacement, tc.expectedLen, tc.expectedErr)
			runSample[uint32](t, tc.input, tc.takenum, tc.replacement, tc.expectedLen, tc.expectedErr)
			runSample[uint64](t, tc.input, tc.takenum, tc.replacement, tc.expectedLen, tc.expectedErr)
		})
	}
}

func runSample[T gen.Number](t *testing.T, input []float64, takenum int, replacement bool, expectedLen int, expectedErr error) {
	t.Helper()
	d := toSlice[T](input)
	got, err := gen.Sample(d, takenum, replacement)
	if expectedErr != nil {
		if !errors.Is(err, expectedErr) {
			t.Errorf("Sample err = %v, expected %v", err, expectedErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("Sample unexpected error: %v", err)
	}
	if len(got) != expectedLen {
		t.Fatalf("Sample len = %d, expected %d", len(got), expectedLen)
	}
	for _, v := range got {
		if !slices.Contains(d, v) {
			t.Errorf("Sample drew %v, not present in input", v)
		}
	}
}

func TestStableSample(t *testing.T) {
	type stableCase struct {
		description string
		input       []float64
		takenum     int
		expectedLen int
		expectedErr error
	}
	cases := []stableCase{
		{"positive: subset keeps input order", []float64{5, 1, 4, 2, 3}, 3, 3, nil},
		{"boundary: takenum zero draws nothing", []float64{1, 2}, 0, 0, nil},
		{"boundary: full length returns the set", []float64{3, 1, 2}, 3, 3, nil},
		{"boundary: single value", []float64{9}, 1, 1, nil},
		{"corner: beyond length errors", []float64{1, 2}, 3, 0, stats.ErrBounds},
		{"corner: negative takenum errors", []float64{1, 2}, -1, 0, stats.ErrBounds},
		{"corner: empty input errors", nil, 1, 0, stats.ErrEmptyInput},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			runStable[float64](t, tc.input, tc.takenum, tc.expectedLen, tc.expectedErr)
			runStable[float32](t, tc.input, tc.takenum, tc.expectedLen, tc.expectedErr)
			runStable[int32](t, tc.input, tc.takenum, tc.expectedLen, tc.expectedErr)
			runStable[uint32](t, tc.input, tc.takenum, tc.expectedLen, tc.expectedErr)
			runStable[uint64](t, tc.input, tc.takenum, tc.expectedLen, tc.expectedErr)
		})
	}
}

func runStable[T gen.Number](t *testing.T, input []float64, takenum, expectedLen int, expectedErr error) {
	t.Helper()
	d := toSlice[T](input)
	got, err := gen.StableSample(d, takenum)
	if expectedErr != nil {
		if !errors.Is(err, expectedErr) {
			t.Errorf("StableSample err = %v, expected %v", err, expectedErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("StableSample unexpected error: %v", err)
	}
	if len(got) != expectedLen {
		t.Fatalf("StableSample len = %d, expected %d", len(got), expectedLen)
	}
	// Order preservation: the drawn values must appear in the same
	// relative order as in the input.
	idxs := make([]int, len(got))
	for i, v := range got {
		idxs[i] = slices.Index(d, v)
		if idxs[i] < 0 {
			t.Fatalf("StableSample drew %v, not present in input", v)
		}
	}
	if !slices.IsSorted(idxs) {
		t.Errorf("StableSample result %v is not in input order (indices %v)", got, idxs)
	}
}

// TestSampleUint64ExactValues pins the reason Sample is Tier 1:
// values never convert through float64, so uint64 values above 2^53
// survive exactly — where a float64 detour would round them. Every
// drawn value must be an exact member of the input, and the input
// deliberately contains values that cannot round-trip float64, so
// membership itself proves no conversion happened.
func TestSampleUint64ExactValues(t *testing.T) {
	big := []uint64{1 << 60, (1 << 61) + 1, math.MaxUint64, 1 << 53}
	// The canary values must fail the float64 round trip on every
	// architecture. MaxUint64 cannot serve: float64(MaxUint64)
	// rounds up to 2^64, and the int64 conversion of that saturates
	// back to MaxUint64 on arm64 (FCVTZU) while wrapping on amd64 —
	// so it stays in the data but out of the canary. (1<<61)+1
	// rounds down to 2^61 and converts to a different value on every
	// architecture.
	for _, v := range []uint64{(1 << 61) + 1} {
		if uint64(float64(v)) == v {
			t.Fatalf("test bug: %d was expected not to round-trip float64", v)
		}
	}
	r := rand.New(rand.NewSource(3))
	for i := 0; i < 50; i++ {
		takenum := r.Intn(len(big) + 1)
		got, err := gen.StableSample(big, takenum)
		if err != nil {
			t.Fatalf("StableSample: %v", err)
		}
		for _, v := range got {
			if !slices.Contains(big, v) {
				t.Fatalf("StableSample produced %d, not an exact input value", v)
			}
		}
	}
}

// TestSampleDoesNotPerturbGlobalSource mirrors the root package's
// TestRandomFunctionsLeaveGlobalSourceAlone: gen's sampler uses its
// own locked source, so the global rand stream is untouched. The
// suite may have consumed global values before this test, so a
// local source is aligned with the stream first.
func TestSampleDoesNotPerturbGlobalSource(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5}
	for name, call := range map[string]func(){
		"SampleReplace": func() { _, _ = gen.Sample(data, 3, true) },
		"Sample":        func() { _, _ = gen.Sample(data, 3, false) },
		"StableSample":  func() { _, _ = gen.StableSample(data, 3) },
	} {
		local := rand.New(rand.NewSource(1))
		seen := rand.Int63()
		for i := 0; local.Int63() != seen; i++ {
			if i >= 1<<20 {
				t.Fatalf("%s: global math/rand stream is not the deterministic randautoseed sequence", name)
			}
		}

		call()
		if got, want := rand.Int63(), local.Int63(); got != want {
			t.Errorf("%s drew from the global math/rand source", name)
		}
	}
}
