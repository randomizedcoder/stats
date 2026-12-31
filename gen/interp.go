package gen

import "github.com/montanaflynn/stats"

// Interp gets the linearly interpolated values of a slice of any
// numeric type at the points x, given the sample points xp and
// values fp, matching numpy.interp and the root package. The
// fractional interpolation truncates toward zero for integer T.
func Interp[T Number](x, xp, fp []T) ([]T, error) {
	f, err := stats.Interp(toF64(x), toF64(xp), toF64(fp))
	if err != nil {
		return nil, err
	}
	return fromF64[T](f), nil
}
