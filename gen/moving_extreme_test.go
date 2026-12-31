package gen_test

import (
	"math"
	"slices"
	"testing"

	"github.com/montanaflynn/stats/gen"
)

func TestMovingExtremaFloat64(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	firstNaN := math.Float64frombits(0x7ff8000000000001)
	secondNaN := math.Float64frombits(0x7ff8000000000002)
	ties := make([]float64, 192)
	mixed := make([]float64, len(ties))
	allNaNs := make([]float64, len(ties))
	for i := range ties {
		allNaNs[i] = firstNaN
		if i%2 == 0 {
			ties[i] = negativeZero
			allNaNs[i] = secondNaN
		}
		mixed[i] = float64((i*7)%13 - 6)
	}
	mixed[0] = math.Inf(-1)
	mixed[33], mixed[34], mixed[98] = firstNaN, secondNaN, firstNaN
	mixed[110] = math.Inf(1)
	mixed[len(mixed)-1] = secondNaN

	cases := []struct {
		description string
		input       []float64
		windows     []int
	}{
		{"equal extrema preserve the first zero's sign", ties, []int{11, 12, 23, 24, 64, 65}},
		{"the first NaN payload survives until it leaves", mixed, []int{11, 12, 23, 24, 64, 65}},
		{"all NaNs preserve payloads through ring wrap", allNaNs, []int{12, 24, 64, 65}},
		{"crossover for the number of complete windows", mixed, []int{len(mixed) - 63, len(mixed) - 62, len(mixed)}},
		{"the deque wraps on increasing values", benchData[float64](192, "sorted"), []int{12, 24, 64, 65}},
		{"the deque wraps on decreasing values", benchData[float64](192, "reversed"), []int{12, 24, 64, 65}},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			checkMovingExtrema(t, "", tc.input, tc.windows, func(a, b float64) bool {
				return math.Float64bits(a) == math.Float64bits(b)
			})
		})
	}
}

func TestMovingExtremaNamedUint64(t *testing.T) {
	type counter uint64
	input := make([]counter, 192)
	for i := range input {
		input[i] = math.MaxUint64 - counter((i*7)%23)
	}
	checkMovingExtrema(t, "", input, []int{32, 64, 65}, func(a, b counter) bool { return a == b })
}

// where prefixes every failure with the trial that caused it, for
// callers that draw thousands of inputs.
func checkMovingExtrema[T gen.Number](t *testing.T, where string, input []T, windows []int, equal func(T, T) bool) {
	t.Helper()
	before := slices.Clone(input)
	for _, op := range []struct {
		name   string
		moving func([]T, int) ([]T, error)
		scalar func([]T) (T, error)
	}{
		{"min", gen.MovingMin[T], gen.Min[T]},
		{"max", gen.MovingMax[T], gen.Max[T]},
	} {
		for _, window := range windows {
			got, err := op.moving(input, window)
			if err != nil || len(got) != len(before)-window+1 {
				t.Fatalf("%s%s window %d: got %d results and error %v", where, op.name, window, len(got), err)
			}
			for i, value := range got {
				expected, _ := op.scalar(before[i : i+window])
				if !equal(value, expected) {
					t.Fatalf("%s%s window %d at %d: got %v, want %v", where, op.name, window, i, value, expected)
				}
			}
			if !slices.EqualFunc(input, before, equal) {
				t.Fatalf("%s%s window %d modified the input", where, op.name, window)
			}
		}
	}
}
