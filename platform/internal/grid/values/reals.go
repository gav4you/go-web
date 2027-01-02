package values

import "math"

// Reals has the numbers at which functions of package math change the way that they take, NaN first.
var Reals = func() []float64 {
	list := []float64{zero / zero}
	for _, x := range []float64{
		0, 5e-324, 1.1e-308, 2.2250738585072014e-308, 1e-300, 1e-160, 1.0 / (1 << 54), 1.0 / (1 << 28), 1.0 / (1 << 13), 1e-10, 1e-3, 0.1, 0.25, 0.3, 0.34657359027997264, 0.4142135623730951, 0.46632, 0.5, 0.625, 0.66, 0.75, 0.84375, 0.85, 0.9999999999999999,
		1, 1.0000000000000002, 1.0397207708399179, 1.25, 1.5, 2, 2.414213562373095, 2.5, 2.857142857142857, 3, 3.5, 4, 4.5, 5, 6, 7, 8, 10, 20.5, 21, 22, 27.5, 28, 33, 44.1, 100, 170.6, 171.62, 172, 255,
		709.782712893384, 709.79, 710.4758600739439, 745.1332191019411, 745.2, 1000, 1023, 1024, 1074, 1075, 65536, 1<<29 - 1, 1 << 29, 1<<29 + 1, 1 << 31, 1 << 32, 1e10, most, most + 1, 1 << 58, 1 << 63, 1 << 64, 1e19, 1e22, 1e100, 1 << 129, 1e155, 1 << 302, 1e300, math.MaxFloat64 / 2, math.MaxFloat64, 1 / zero,
		math.Pi / 4, math.Pi / 2, math.Pi * 3 / 4, math.Pi, math.Pi * 2, math.Pi * 100, math.Pi * 1e6,
	} {
		list = append(list, x, -x)
	}
	return list
}()

// Lists for functions with several parameters.
var (
	FewReals  = []float64{zero / zero, 0, -zero, 5e-324, -1e-300, 1e-160, 0.1, -0.5, 0.75, 1, -1, 1.5, 2, -3, 10, 1000.5, most, -1e16, 1e155, 1e300, -math.MaxFloat64, 1 / zero, -1 / zero}
	Exponents = []int{math.MinInt64, -1 << 31, -3000, -2099, -1200, -1100, -1076, -1075, -1074, -1073, -1053, -1052, -1023, -1022, -1021, -400, -324, -323, -100, -33, -32, -31, -2, -1, 0, 1, 2, 3, 10, 31, 32, 33, 99, 100, 307, 308, 309, 1000, 1022, 1023, 1024, 1025, 2046, 2098, 2099, 3000, 1 << 31, math.MaxInt64}
	Degrees   = []int{-41, -40, -3, -2, -1, 0, 1, 2, 3, 4, 5, 33, 40, 100}
)

// Real makes a number of any size, but never NaN, because page code stops where something asks
// for the bits of that.
func Real(roll func(int) int) float64 {
	part := func() float64 { return (float64(roll(1<<26))*(1<<27) + float64(roll(1<<27))) / (1 << 53) }
	switch roll(9) {
	case 0:
		return part()
	case 1:
		return part()*40 - 20
	case 2:
		return float64(roll(2000) - 1000)
	case 3:
		return float64(roll(20000)-10000) / 100
	case 4:
		return Reals[roll(len(Reals)-1)+1]
	case 5:
		return (part() - 0.5) * math.Ldexp(1, roll(2090)-1075)
	case 6:
		return part()*1500 - 750 // where math.Exp has a result
	case 7:
		return 1 + (part()-0.5)/float64(int(1)<<roll(50))
	}
	return (part() - 0.5) * 1e6
}
