package gen_test

import (
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// benchmarkSink stores every benchmark's result so the compiler cannot
// discard the work under measurement (see TestBenchmarksWriteSink).
var benchmarkSink float64

// mustOk runs op once outside the timed region and fatals if it
// errors: a benchmark that only ever measures the error-return path
// would silently time nothing.
func mustOk[T gen.Number](b *testing.B, op func() (T, error)) {
	b.Helper()
	v, err := op()
	if err != nil {
		b.Fatalf("setup: %v (result %v)", err, v)
	}
}

// benchScalar times a scalar-producing operation over data, storing
// the result and its error state in the sink each iteration. Shared
// by every arm (root, gen, manual) so the timed shapes match.
func benchScalar[T gen.Number](b *testing.B, data []T, op func([]T) (T, error)) {
	b.Helper()
	b.ReportAllocs()
	mustOk(b, func() (T, error) { return op(data) })
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, err := op(data)
		benchmarkSink, _ = float64(v), err
	}
}

// benchIndex times an index-producing operation (ArgMin/ArgMax) the
// same way; the index lands in the sink like any scalar.
func benchIndex[T gen.Number](b *testing.B, data []T, op func([]T) (int, error)) {
	b.Helper()
	b.ReportAllocs()
	if _, err := op(data); err != nil {
		b.Fatalf("setup: %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ix, err := op(data)
		benchmarkSink, _ = float64(ix), err
	}
}

// benchSlice times a slice-producing operation (Mode, and later
// quantile and sample functions); a representative element of the
// result is stored in the sink.
func benchSlice[T gen.Number](b *testing.B, data []T, op func([]T) ([]T, error)) {
	b.Helper()
	b.ReportAllocs()
	r, err := op(data)
	if err != nil {
		b.Fatalf("setup: %v", err)
	}
	_ = r
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r, err := op(data)
		if len(r) > 0 {
			benchmarkSink, _ = float64(r[len(r)-1]), err
		} else {
			benchmarkSink = float64(len(r))
		}
	}
}

// benchmarkRoot adapts a root package function so it can be timed on
// []float64 data in the same benchScalar harness, keeping the arm
// shapes identical.
func benchmarkRoot(f func(stats.Float64Data) (float64, error)) func([]float64) (float64, error) {
	return func(d []float64) (float64, error) { return f(d) }
}

// assertNoAlloc fails the test if fn allocates. It is the enforcement
// point for hypothesis H5 (Tier 1 functions allocate nothing); each
// Tier 1 function's test calls it per type, over data sized to cross
// the small-size special cases.
func assertNoAlloc[T gen.Number](t *testing.T, fn func() (T, error)) {
	t.Helper()
	// Warm up any lazily-initialized state (none today, but the
	// harness should not start lying if that changes).
	_, _ = fn()
	allocs := testing.AllocsPerRun(100, func() {
		v, err := fn()
		benchmarkSink, _ = float64(v), err
	})
	if allocs != 0 {
		t.Errorf("op allocated %v times per run, expected 0", allocs)
	}
}
