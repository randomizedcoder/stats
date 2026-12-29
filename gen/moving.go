package gen

import "github.com/montanaflynn/stats"

// MovingMin calculates the rolling minimum of the input over a
// trailing window, in T. Only fully-populated windows produce
// output, so the result has len(input)-window+1 entries and entry i
// is the minimum of input[i : i+window]. The window must satisfy
// 1 <= window <= len(input) or ErrBounds is returned. An empty
// input returns ErrEmptyInput.
func MovingMin[T Number](input []T, window int) ([]T, error) {
	if len(input) == 0 {
		return nil, stats.ErrEmptyInput
	}
	if window < 1 || window > len(input) {
		return nil, stats.ErrBounds
	}
	output := make([]T, len(input)-window+1)
	for i := range output {
		// Min cannot fail here since every window is non-empty
		min, _ := Min(input[i : i+window])
		output[i] = min
	}
	return output, nil
}

// MovingMax calculates the rolling maximum of the input over a
// trailing window, in T. Only fully-populated windows produce
// output, so the result has len(input)-window+1 entries and entry i
// is the maximum of input[i : i+window]. The window must satisfy
// 1 <= window <= len(input) or ErrBounds is returned. An empty
// input returns ErrEmptyInput.
func MovingMax[T Number](input []T, window int) ([]T, error) {
	if len(input) == 0 {
		return nil, stats.ErrEmptyInput
	}
	if window < 1 || window > len(input) {
		return nil, stats.ErrBounds
	}
	output := make([]T, len(input)-window+1)
	for i := range output {
		// Max cannot fail here since every window is non-empty
		max, _ := Max(input[i : i+window])
		output[i] = max
	}
	return output, nil
}

// MovingMedian calculates the rolling median of the input over a
// trailing window, in T (each window's median follows the Median
// rounding rules). Only fully-populated windows produce output, so
// the result has len(input)-window+1 entries and entry i is the
// median of input[i : i+window]. The window must satisfy
// 1 <= window <= len(input) or ErrBounds is returned. An empty
// input returns ErrEmptyInput.
func MovingMedian[T Number](input []T, window int) ([]T, error) {
	if len(input) == 0 {
		return nil, stats.ErrEmptyInput
	}
	if window < 1 || window > len(input) {
		return nil, stats.ErrBounds
	}
	output := make([]T, len(input)-window+1)
	for i := range output {
		// Median cannot fail here since every window is non-empty
		median, _ := Median(input[i : i+window])
		output[i] = median
	}
	return output, nil
}

// MovingSum calculates the rolling sum of the input over a trailing
// window, in T; window sums wrap per Go semantics like Sum. Only
// fully-populated windows produce output, so the result has
// len(input)-window+1 entries and entry i is the sum of
// input[i : i+window]. The window must satisfy
// 1 <= window <= len(input) or ErrBounds is returned. An empty
// input returns ErrEmptyInput.
func MovingSum[T Number](input []T, window int) ([]T, error) {
	if len(input) == 0 {
		return nil, stats.ErrEmptyInput
	}
	if window < 1 || window > len(input) {
		return nil, stats.ErrBounds
	}
	output := make([]T, len(input)-window+1)
	for i := range output {
		// Sum cannot fail here since every window is non-empty
		sum, _ := Sum(input[i : i+window])
		output[i] = sum
	}
	return output, nil
}
