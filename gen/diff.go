package gen

import "github.com/montanaflynn/stats"

// Diff calculates the successive differences of a slice of any
// numeric type, returning input[i] - input[i-1] for each i in
// 1..len(input)-1, exactly like the root package. The output has
// length len(input) - 1; a single-element input returns an empty
// slice. For unsigned types a decrease wraps per Go semantics —
// the same arithmetic a hand-written loop produces — because the
// signed-difference result genuinely is not representable.
func Diff[T Number](input []T) ([]T, error) {
	if len(input) == 0 {
		return nil, stats.ErrEmptyInput
	}
	diff := make([]T, len(input)-1)
	for i := 1; i < len(input); i++ {
		diff[i-1] = input[i] - input[i-1]
	}
	return diff, nil
}
