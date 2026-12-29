package gen

import "github.com/montanaflynn/stats"

// ProbGeom gets the probability that the first success of a
// geometric random variable with success probability p occurs on
// trial a through b inclusive. p is data-domain, so it is of type T.
func ProbGeom[T Float](a int, b int, p T) (T, error) {
	f, err := stats.ProbGeom(a, b, float64(p))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// ExpGeom gets the expected number of trials until the first success
// of a geometric random variable with success probability p.
func ExpGeom[T Float](p T) (T, error) {
	f, err := stats.ExpGeom(float64(p))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// VarGeom gets the variance of the number of trials until the first
// success of a geometric random variable with success probability p.
func VarGeom[T Float](p T) (T, error) {
	f, err := stats.VarGeom(float64(p))
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}
