//go:build goweb

// Package math has the functions for which a browser has something that gives exactly what Go
// gives. All others come from the source of Go, with the same steps and so the same last digit.
// The functions without a body are in ../../runtime.go.
package math

func Abs(x float64) float64
func Ceil(x float64) float64
func Copysign(f, sign float64) float64
func Dim(x, y float64) float64
func Floor(x float64) float64
func Inf(sign int) float64
func IsInf(f float64, sign int) bool
func IsNaN(f float64) (is bool)
func Max(x, y float64) float64
func Min(x, y float64) float64
func Mod(x, y float64) float64
func Modf(f float64) (integer float64, fractional float64)
func NaN() float64
func Round(x float64) float64
func RoundToEven(x float64) float64
func Signbit(x float64) bool
func Sqrt(x float64) float64
func Trunc(x float64) float64

func Float32bits(f float32) uint32
func Float32frombits(b uint32) float32
func Float64bits(f float64) uint64
func Float64frombits(b uint64) float64

// FMA doesn't ask for the bits of NaN, which a browser doesn't tell.
func FMA(x, y, z float64) float64 {
	if x != x || y != y || z != z {
		return NaN()
	}
	return FMAOfGo(x, y, z)
}

func Frexp(f float64) (frac float64, exp int)

func Ldexp(frac float64, exp int) float64 {
	if frac == 0 || frac-frac != 0 {
		return frac
	}
	frac, e := Frexp(frac)
	exp += e - 1 // a very large one begins again with the smallest, as in Go
	if exp < -1075 {
		return Copysign(0, frac)
	}
	if exp > 1023 {
		return Copysign(Inf(1), frac)
	}
	return scaled(frac, exp)
}

// scaled returns 2*x*2**n, rounded once. x is at least 0.5 and less than 1.
func scaled(x float64, n int) float64
