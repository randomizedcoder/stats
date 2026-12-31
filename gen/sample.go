package gen

import (
	"math/rand"
	"slices"
	"sync"
	"time"

	"github.com/montanaflynn/stats"
)

// genRng is this package's own random source, seeded once and never
// the global one, mirroring the root package's design (§2.6 of
// docs/design-generics.md): sampling cannot perturb user seeds.
var (
	genRngMu sync.Mutex
	genRng   = rand.New(rand.NewSource(time.Now().UnixNano()))
)

// Sample returns takenum samples from a slice of any numeric type,
// with or without replacement, never converting values out of T (a
// uint64 above 2^53 survives exactly, where a float64 round trip
// would not). Errors and semantics match the root package: an empty
// input is an error, a negative takenum is ErrBounds, and sampling
// without replacement beyond the input length is ErrBounds.
func Sample[T Number](input []T, takenum int, replacement bool) ([]T, error) {
	if len(input) == 0 {
		return nil, stats.ErrEmptyInput
	}
	if takenum < 0 {
		return nil, stats.ErrBounds
	}

	length := len(input)
	if replacement {
		result := []T{}
		genRngMu.Lock()
		for i := 0; i < takenum; i++ {
			idx := genRng.Intn(length)
			result = append(result, input[idx])
		}
		genRngMu.Unlock()
		return result, nil
	} else if takenum <= length {
		genRngMu.Lock()
		perm := genRng.Perm(length)
		genRngMu.Unlock()
		result := []T{}
		for _, idx := range perm[0:takenum] {
			result = append(result, input[idx])
		}
		return result, nil
	}

	return nil, stats.ErrBounds
}

// StableSample returns takenum samples from a slice of any numeric
// type without replacement, keeping the original order of the data,
// never converting values out of T. Errors match the root package.
func StableSample[T Number](input []T, takenum int) ([]T, error) {
	if len(input) == 0 {
		return nil, stats.ErrEmptyInput
	}
	if takenum < 0 {
		return nil, stats.ErrBounds
	}

	length := len(input)
	if takenum <= length {
		genRngMu.Lock()
		perm := genRng.Perm(length)
		genRngMu.Unlock()
		perm = perm[0:takenum]
		// Sort perm before applying
		slices.Sort(perm)
		result := []T{}
		for _, idx := range perm {
			result = append(result, input[idx])
		}
		return result, nil
	}

	return nil, stats.ErrBounds
}
