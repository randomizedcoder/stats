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
	windows := len(input) - window + 1
	if useMovingDeque(window, windows) {
		return movingExtreme(input, window, false), nil
	}
	output := make([]T, windows)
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
	windows := len(input) - window + 1
	if useMovingDeque(window, windows) {
		return movingExtreme(input, window, true), nil
	}
	output := make([]T, windows)
	for i := range output {
		// Max cannot fail here since every window is non-empty
		max, _ := Max(input[i : i+window])
		output[i] = max
	}
	return output, nil
}

func useMovingDeque(window, windows int) bool {
	// Scanning saves deque bookkeeping for small windows and avoids
	// allocating a deque when only a few output values are needed.
	return window >= 32 && windows >= 64
}

// movingExtreme keeps candidate indexes in a ring. An index enters and
// leaves at most once. Equal values keep the oldest index, including signed
// zeros. NaNs outrank numbers, and ties retain the first NaN's payload.
func movingExtreme[T Number](input []T, window int, maximum bool) []T {
	output := make([]T, len(input)-window+1)
	var stack [64]int
	deque := stack[:]
	if window > len(stack) {
		deque = make([]int, window)
	}

	head, size := 0, 0
	for i, value := range input {
		start := i - window + 1
		if size > 0 && deque[head] < start {
			head++
			if head == window {
				head = 0
			}
			size--
		}

		valueIsNaN := isNaN(value)
		for size > 0 {
			back := head + size - 1
			if back >= window {
				back -= window
			}
			previous := input[deque[back]]
			better := value < previous
			if maximum {
				better = value > previous
			}
			if !better && (!valueIsNaN || isNaN(previous)) {
				break
			}
			size--
		}

		tail := head + size
		if tail >= window {
			tail -= window
		}
		deque[tail] = i
		size++

		if start >= 0 {
			output[start] = input[deque[head]]
		}
	}
	return output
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
