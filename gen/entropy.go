package gen

import "github.com/montanaflynn/stats"

// Entropy gets the Shannon entropy of a slice of any float type, in
// nats, delegating to the hardened float64 kernel (including its
// subnormal-aware log). The input is treated as an unnormalized
// distribution; values are divided by the sum first, like the root
// package.
func Entropy[T Float](input []T) (T, error) {
	f, err := stats.Entropy(toF64(input))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
