package gen

import (
	"math"

	"github.com/montanaflynn/stats"
)

// validateData mirrors the root package's distance-input checks.
func validateData[T Number](x, y []T) error {
	if len(x) == 0 || len(y) == 0 {
		return stats.ErrEmptyInput
	}
	if len(x) != len(y) {
		return stats.ErrSize
	}
	return nil
}

// ChebyshevDistance computes the Chebyshev distance — the largest
// absolute coordinate difference — between two slices of any
// numeric type. If any coordinate difference is a floating NaN the
// distance is NaN. The absolute difference is computed with the
// conditional form (subtrahend chosen so unsigned types never wrap)
// and is exact for floats, matching math.Abs bitwise.
func ChebyshevDistance[T Number](dataPointX, dataPointY []T) (T, error) {
	err := validateData(dataPointX, dataPointY)
	if err != nil {
		var zero T
		return zero, err
	}
	// Floats take a widened monomorphic loop (results-phase2.md:
	// the conditional form costs a compare+select per element over
	// root's single-instruction math.Abs, +28…+174%). The
	// difference of two float32s is exact in float64, so widening
	// changes no values; the parity oracle verifies.
	if isFloatType[T]() {
		var distance float64
		for i := 0; i < len(dataPointY); i++ {
			tempDistance := math.Abs(float64(dataPointX[i]) - float64(dataPointY[i]))
			// Keep a NaN difference, since NaN never compares greater
			if distance < tempDistance || tempDistance != tempDistance {
				distance = tempDistance
			}
		}
		return T(distance), nil
	}
	var distance T
	for i := 0; i < len(dataPointY); i++ {
		a, b := dataPointX[i], dataPointY[i]
		var tempDistance T
		if a >= b {
			tempDistance = a - b
		} else {
			tempDistance = b - a
		}
		// Keep a NaN difference, since NaN never compares greater
		if distance < tempDistance || isNaN(tempDistance) {
			distance = tempDistance
		}
	}
	return distance, nil
}
