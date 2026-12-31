package gen

import "github.com/montanaflynn/stats"

// Mode gets the mode — the most frequent value(s) — of a slice of
// any numeric type, with the root stats.Mode's tie contract: several
// values tied at the highest frequency are all returned (sorted
// ascending), a slice where every value is equally frequent has no
// mode and yields an empty non-nil slice, and a single-value input
// yields that value.
//
// Deviation from the root package: for single-value inputs the root
// Mode returns the input slice itself, aliasing it; gen.Mode returns
// a fresh one-element slice, honoring the gen package's invariant
// that results never alias inputs.
func Mode[T Number](input []T) ([]T, error) {
	l := len(input)
	switch l {
	case 1:
		return []T{input[0]}, nil
	case 0:
		return nil, stats.ErrEmptyInput
	}

	c := sortedCopyDif(input)
	// Traverse the sorted slice, tracking the longest repeating run.
	mode := make([]T, 5)
	cnt, maxCnt := 1, 1
	for i := 1; i < l; i++ {
		switch {
		case c[i] == c[i-1]:
			cnt++
		case cnt == maxCnt && maxCnt != 1:
			mode = append(mode, c[i-1])
			cnt = 1
		case cnt > maxCnt:
			mode = append(mode[:0], c[i-1])
			maxCnt, cnt = cnt, 1
		default:
			cnt = 1
		}
	}
	switch {
	case cnt == maxCnt:
		mode = append(mode, c[l-1])
	case cnt > maxCnt:
		mode = append(mode[:0], c[l-1])
		maxCnt = cnt
	}

	// Every value equally frequent (or all distinct) means no mode.
	if maxCnt == 1 || len(mode)*maxCnt == l && maxCnt != l {
		return []T{}, nil
	}

	return mode, nil
}
