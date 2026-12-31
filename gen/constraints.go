package gen

// Number is every predeclared numeric type, plus named types with
// those underlying types (type Count uint32 satisfies Number).
//
// Defined locally rather than imported from golang.org/x/exp: the
// repo has zero dependencies and that is worth nine lines of
// interface.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Integer is every predeclared integer type, plus named types with
// those underlying types.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// Float is float32 and float64, plus named types with those
// underlying types. Functions whose result is inherently fractional
// (correlations, probabilities, entropies) constrain to Float: an
// integer instantiation would truncate every result to 0 or ±1 and
// so is a compile error, not a silent wrong answer.
type Float interface {
	~float32 | ~float64
}
