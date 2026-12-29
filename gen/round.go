package gen

import "github.com/montanaflynn/stats"

// Round rounds a value of any float type to a specific decimal
// place, like the root package: the classic x*10^places, round,
// divide sequence. A NaN input is an error.
func Round[T Float](input T, places int) (T, error) {
	f, err := stats.Round(float64(input), places)
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
