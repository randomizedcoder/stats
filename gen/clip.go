package gen

import "github.com/montanaflynn/stats"

// Clip clamps each value in a slice of any numeric type into the
// inclusive range between min and max. The bounds are of T — the
// data's own domain — unlike the root package's float64 bounds. A
// min greater than max, or a floating NaN bound, returns
// ErrBounds. An empty slice is an error. The result is always a
// fresh slice; the input is left untouched.
func Clip[T Number](input []T, min, max T) ([]T, error) {
	if len(input) == 0 {
		return nil, stats.ErrEmptyInput
	}
	if isNaN(min) || isNaN(max) || min > max {
		return nil, stats.ErrBounds
	}
	c := make([]T, len(input))
	for i, v := range input {
		switch {
		case v < min:
			c[i] = min
		case v > max:
			c[i] = max
		default:
			c[i] = v
		}
	}
	return c, nil
}
