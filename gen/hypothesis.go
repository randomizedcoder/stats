package gen

import "github.com/montanaflynn/stats"

// TTest performs a two-sample independent (equal variance) or
// one-sample Student's t-test on slices of any float type, returning
// the t statistic and two-tailed p-value, both as T. The
// populationMean is data-domain, so it is of type T.
func TTest[T Float](data1, data2 []T, populationMean T) (T, T, error) {
	t, p, err := stats.TTest(toF64(data1), toF64(data2), float64(populationMean))
	if err != nil {
		var zero T
		return zero, zero, err
	}
	return T(t), T(p), nil
}

// ZTest performs a two-sample or one-sample Z-test on slices of any
// float type, returning the z statistic and two-tailed p-value, both
// as T. The population mean and standard deviation are data-domain,
// so they are of type T.
func ZTest[T Float](data1, data2 []T, populationMean, populationStdDev T) (T, T, error) {
	z, p, err := stats.ZTest(toF64(data1), toF64(data2), float64(populationMean), float64(populationStdDev))
	if err != nil {
		var zero T
		return zero, zero, err
	}
	return T(z), T(p), nil
}
