package gen_test

import (
	"errors"
	"math"
	"math/rand"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/gen"
)

// The parity oracle: for float64 instantiations, every gen function
// must be bitwise identical to the root package on the same input,
// and must return the same error sentinels. Root's own suite validates
// it against scipy; this validates gen against root, corner inputs
// included.

func parityCorpus() [][]float64 {
	r := rand.New(rand.NewSource(42))
	inf, ninf := math.Inf(1), math.Inf(-1)
	nan := math.NaN()
	corpus := [][]float64{
		{1},
		{1, 2}, {2, 1}, {1, 1}, {-1, 1}, {-4, -3},
		{nan}, {1, nan, 3}, {nan, 2}, {1, 2, nan, 4}, {1, 2, 3, nan},
		{inf}, {ninf}, {inf, inf}, {ninf, ninf}, {ninf, inf}, {ninf, 0, inf},
		{1, inf, 3}, {1, ninf, 3},
		{math.MaxFloat64, math.MaxFloat64}, {-math.MaxFloat64, math.MaxFloat64},
		{-math.MaxFloat64, -math.MaxFloat64},
		{math.SmallestNonzeroFloat64, math.MaxFloat64},
		{0, math.Copysign(0, -1)},
		{1, 1, 1}, {1, 1, 2, 2, 3}, {1, 2, 2, 3, 3},
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
		{5, 5, 5, 5, 5, 5, 5, 5},
	}
	for _, n := range []int{2, 3, 7, 16, 31, 32, 33, 64, 100, 512} {
		d := make([]float64, n)
		for i := range d {
			d[i] = r.Float64()*2000 - 1000
		}
		corpus = append(corpus, d)
		// Integer-valued data exercises Mode's run tracking the way
		// real integer callers will.
		e := make([]float64, n)
		for i := range e {
			e[i] = math.Trunc(r.Float64() * 8)
		}
		corpus = append(corpus, e)
		// Sorted and reversed orderings
		f := append([]float64(nil), d...)
		sortFloat64s(f)
		corpus = append(corpus, f, reversedFloat64s(f))
	}
	return corpus
}

func sortFloat64s(d []float64) {
	for i := 1; i < len(d); i++ {
		for j := i; j > 0 && d[j] < d[j-1]; j-- {
			d[j], d[j-1] = d[j-1], d[j]
		}
	}
}

func reversedFloat64s(d []float64) []float64 {
	out := make([]float64, len(d))
	for i, v := range d {
		out[len(d)-1-i] = v
	}
	return out
}

func TestParityMin(t *testing.T) {
	for _, d := range parityCorpus() {
		want, wantErr := stats.Min(d)
		got, gotErr := gen.Min[float64](d)
		assertParity(t, "Min", d, want, wantErr, got, gotErr)
	}
}

func TestParityMax(t *testing.T) {
	for _, d := range parityCorpus() {
		want, wantErr := stats.Max(d)
		got, gotErr := gen.Max[float64](d)
		assertParity(t, "Max", d, want, wantErr, got, gotErr)
	}
}

func TestParityArgMin(t *testing.T) {
	for _, d := range parityCorpus() {
		want, wantErr := stats.ArgMin(d)
		got, gotErr := gen.ArgMin[float64](d)
		assertParity(t, "ArgMin", d, float64(want), wantErr, float64(got), gotErr)
	}
}

func TestParityArgMax(t *testing.T) {
	for _, d := range parityCorpus() {
		want, wantErr := stats.ArgMax(d)
		got, gotErr := gen.ArgMax[float64](d)
		assertParity(t, "ArgMax", d, float64(want), wantErr, float64(got), gotErr)
	}
}

func TestParitySum(t *testing.T) {
	for _, d := range parityCorpus() {
		want, wantErr := stats.Sum(d)
		got, gotErr := gen.Sum[float64](d)
		assertParity(t, "Sum", d, want, wantErr, got, gotErr)
	}
}

func TestParityMedian(t *testing.T) {
	for _, d := range parityCorpus() {
		want, wantErr := stats.Median(d)
		got, gotErr := gen.Median[float64](d)
		assertParity(t, "Median", d, want, wantErr, got, gotErr)
	}
}

func TestParityMode(t *testing.T) {
	for _, d := range parityCorpus() {
		want, wantErr := stats.Mode(d)
		got, gotErr := gen.Mode[float64](d)
		if !errors.Is(gotErr, wantErr) || gotErr != wantErr {
			t.Errorf("Mode err = %v, root = %v (input %v)", gotErr, wantErr, d)
			continue
		}
		if len(got) != len(want) {
			t.Errorf("Mode = %v, root = %v (input %v)", got, want, d)
			continue
		}
		for i := range got {
			if math.Float64bits(got[i]) != math.Float64bits(want[i]) {
				t.Errorf("Mode[%d] = %v, root = %v (input %v)", i, got[i], want[i], d)
			}
		}
	}
}

// assertParity compares one scalar result against root: error
// identity, then bitwise equality of values (NaN counts as equal to
// NaN, and -0 vs +0 counts as a difference).
func assertParity(t *testing.T, name string, input []float64, want float64, wantErr error, got float64, gotErr error) {
	t.Helper()
	if !errors.Is(gotErr, wantErr) || gotErr != wantErr {
		t.Errorf("%s err = %v, root = %v (input %v)", name, gotErr, wantErr, input)
		return
	}
	if wantErr != nil {
		return
	}
	if bothNaN(got, want) {
		return
	}
	if math.Float64bits(got) != math.Float64bits(want) {
		t.Errorf("%s = %v (%x), root = %v (%x) (input %v)",
			name, got, math.Float64bits(got), want, math.Float64bits(want), input)
	}
}
