package gen

import "github.com/montanaflynn/stats"

// Coordinate holds the data in a series of any float type.
type Coordinate[T Float] struct {
	X T
	Y T
}

// Series is a container for a series of data of any float type.
type Series[T Float] []Coordinate[T]

func seriesToF64[T Float](s Series[T]) stats.Series {
	// Monomorphic per-type loops, for the same reason as toF64's
	// (results-phase4.md): the generic struct conversion pays the
	// shape-stencil tax per element; the float64 case is a plain
	// field copy. Named float types fall back to the generic loop.
	// The cases match the named types: a Series[float64] value's
	// dynamic type is Series[float64], not []Coordinate[float64].
	switch c := any(s).(type) {
	case Series[float64]:
		out := make(stats.Series, len(c))
		for i, p := range c {
			out[i] = stats.Coordinate{X: p.X, Y: p.Y}
		}
		return out
	case Series[float32]:
		out := make(stats.Series, len(c))
		for i, p := range c {
			out[i] = stats.Coordinate{X: float64(p.X), Y: float64(p.Y)}
		}
		return out
	}
	out := make(stats.Series, len(s))
	for i, c := range s {
		out[i] = stats.Coordinate{X: float64(c.X), Y: float64(c.Y)}
	}
	return out
}

func seriesFromF64[T Float](s stats.Series) Series[T] {
	switch any(T(0)).(type) {
	case float64:
		out := make(Series[float64], len(s))
		for i, c := range s {
			out[i] = Coordinate[float64]{X: c.X, Y: c.Y}
		}
		return any(out).(Series[T])
	case float32:
		out := make(Series[float32], len(s))
		for i, c := range s {
			out[i] = Coordinate[float32]{X: float32(c.X), Y: float32(c.Y)}
		}
		return any(out).(Series[T])
	}
	out := make(Series[T], len(s))
	for i, c := range s {
		out[i] = Coordinate[T]{X: T(c.X), Y: T(c.Y)}
	}
	return out
}

// LinearRegression finds the least squares linear regression on a
// data series of any float type, returning the fitted points. A
// series without at least two distinct X values is an error, like
// the root package.
func LinearRegression[T Float](s Series[T]) (Series[T], error) {
	r, err := stats.LinearRegression(seriesToF64(s))
	if err != nil {
		return nil, err
	}
	return seriesFromF64[T](r), nil
}

// ExponentialRegression finds an exponential regression on a data
// series of any float type, returning the fitted points. Every Y
// must be positive, like the root package.
func ExponentialRegression[T Float](s Series[T]) (Series[T], error) {
	r, err := stats.ExponentialRegression(seriesToF64(s))
	if err != nil {
		return nil, err
	}
	return seriesFromF64[T](r), nil
}

// LogarithmicRegression finds a logarithmic regression on a data
// series of any float type, returning the fitted points. Every X
// must be positive, like the root package.
func LogarithmicRegression[T Float](s Series[T]) (Series[T], error) {
	r, err := stats.LogarithmicRegression(seriesToF64(s))
	if err != nil {
		return nil, err
	}
	return seriesFromF64[T](r), nil
}
