package values

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Wave is a type of our own that is made of complex numbers.
type Wave complex64

// C takes a note of a complex number.
func (s *State) C(z complex128) {
	s.F(real(z))
	s.F(imag(z))
}

// waves makes every complex number that has two of these as its parts.
func waves[T ~complex64 | ~complex128](parts ...float64) []T {
	var list []T
	for _, i := range parts {
		for _, r := range parts {
			list = append(list, T(complex(r, i)))
		}
	}
	return list
}

// The sign of the NaN that zero/zero gives depends on the processor, and a few results have this sign.
var (
	Xcomplex128 = waves[complex128](0, -zero, 1, -2.5, 0.1, 1e200, 1/zero, -1/zero, math.NaN())
	Xcomplex64  = waves[complex64](0, -zero, 1, -2.5, 0.1, 1e30, 1/zero, -1/zero, math.NaN())
	XWave       = waves[Wave](0, -zero, 1, 1.0/3, 1e-30, 1/zero, math.NaN())

	// Waves are those with which functions of package math/cmplx take another way.
	Waves    = waves[complex128](math.NaN(), 0, -zero, 5e-324, -1e-300, 1e-160, 1e-9, 0.1, -0.5, 0.75, 1, -1, 1.5, 2, -3, math.Pi/2, math.Pi, 10, 711, 1000.5, 1<<29, -1e16, 1e155, 1e300, -math.MaxFloat64, 1/zero, -1/zero)
	FewWaves = waves[complex128](math.NaN(), 0, -zero, -0.5, 1, 3, -1e10, 1/zero, -1/zero)
)

// Twofolds are texts that package strconv reads as complex numbers, or doesn't.
var Twofolds = []string{
	"", "(", ")", "()", "(1)", "((1))", "(1", "1)", ")1(", "1", "-1", "+1", "i", "+i", "-i", "(i)", "1i", "-1i", "+1i", "(1i)", "0", "-0", "-0i", "-0-0i", "-0+0i", "0-0i",
	"1+2i", "1-2i", "-1+2i", "-1-2i", "+1+2i", "(1+2i)", "(-1-2i)", "((1+2i))", "(1+2i", "1+2i)", "(1+2i))", "1+i", "1-i", "1+2", "1-2", "1i+2", "1i+2i", "2i+1", "1+2ii", "1+2i3", "1+2I", "1+2j", "i2", "1i2",
	"1++2i", "1+-2i", "1-+2i", "1--2i", "1+++2i", "1+", "1-", "1++", "1+-", "++1", "+-1i", "1 + 2i", " 1+2i", "1+2i ", "( 1+2i)", "1+2 i", "1\n+2i", "1*2i", "1,2i", "é", "1é", "1+é", "1+2é", "\xff", "1\xb2", "1+2i\xff", "(\xc3)", "(1+2\xc3)",
	"1.5+2.5i", ".5+.5i", "5.+5.i", ".+.i", "1.+.i", "1e5+1e5i", "1e+5+1e+5i", "1e-5-1e-5i", "1e5-1e5i", "1e+5i", "1e+i", "1e+-5i", "1E5+2E5i", "1e5e5i", "0.1+0.2i", "123456789.125-0.000000001i",
	"NaN", "NaNi", "nan+nani", "NaN+NaNi", "NaN-NaNi", "1+NaNi", "1-NaNi", "1++NaNi", "+NaNi", "-NaNi", "Inf", "Infi", "+Infi", "-Infi", "Inf+Infi", "-Inf-Infi", "inf+infinityi", "infinity-INFi", "1+Infi", "1-Infi", "1++Infi", "Infin+Infini", "infinit+1i", "Inf+NaNi",
	"1e400", "1e400i", "-1e400i", "1e400+1i", "1+1e400i", "1e400-1e400i", "(-1e400+1e400i)", "1e400+x", "1e400+1", "x+1e400i", "1e39", "1e39+1i", "1-1e39i", "3.4028236e38+3.4028235e38i", "1e-50+1e-50i", "1e-400-1e-400i",
	"0x1p-2+0x1p3i", "0x1.8p1i", "0x1+0x1i", "0x1p0+0x1i", "0x1p5000+1i", "0b1+1i", "1_000+1i", "0x1_0p0+0x_1p0i", "0x1p0-0X.8P1i", "0x1pi", "0x10p-0i", "0xi", "0x1p1+NaNi",
	"100000000000000016777215+100000000000000016777216i", "0.30000000000000004+0.1i", "4.9e-324+2e-324i", "1.7976931348623159e308+1.7976931348623157e308i",
}

// ReadComplex reads a complex number, with parts of either size.
func ReadComplex(s *State, text string) {
	for _, size := range []int{128, 64, 0, 32} {
		z, err := strconv.ParseComplex(text, size)
		s.C(z)
		s.T(wrong(err))
	}
}

// AnyComplex writes a complex number in a way that could be read, or nearly so.
func AnyComplex(s *State, roll func(int) int) {
	number := func() string {
		x := math.Float64frombits(any64(roll))
		if roll(2) == 0 {
			x = float64(roll(2000)-1000) / 8
		}
		if x != x {
			x = 1.25
		}
		return strconv.FormatFloat(x, "eEfgGx"[roll(6)], roll(9)-1, 64)
	}
	z := complex(float64(roll(1<<20))/64, -float64(roll(1<<28))*1e-9)
	text := strconv.FormatComplex(z, "eEfgGx"[roll(6)], roll(20)-1, 64<<roll(2))
	if roll(4) > 0 {
		text = number()
		if second := number(); second[0] == '-' || second[0] == '+' {
			text += second + "i"
		} else {
			text += "+" + second + "i"
		}
	}
	if roll(3) == 0 {
		at := roll(len(text) + 1)
		switch odd := []string{"+", "-", "i", "(", ")", "e", ".", "0", " ", "x", "_", "NaN", "Inf"}[roll(13)]; roll(3) {
		case 0:
			text = text[:at] + odd + text[at:]
		case 1:
			text = text[:at] + strings.Replace(text[at:], "0", odd, 1)
		default:
			text = text[:at] + text[min(at+1, len(text)):]
		}
	}
	s.T(text)
	ReadComplex(s, text)
}

// WriteComplex writes a complex number as package strconv can.
func WriteComplex(s *State, z complex128, verb byte) {
	var text []string
	for _, p := range []int{-1, 0, 1, 3, 17} {
		text = append(text, strconv.FormatComplex(z, verb, p, 128), strconv.FormatComplex(z, verb, p, 64))
	}
	s.L(strings.Join(text, " "))
}

// Turns does with complex numbers what generic code can do with them.
func Turns[T ~complex64 | ~complex128](s *State, v, w T) {
	x := v*w + v
	x /= w
	s.A(x)
	s.A([]T{v - w, -v, 2i * w, 1 / v})
	s.B(v == w)
	s.B(x != 0)
	s.B(any(v) == any(w))
	type pair struct{ A, B T }
	p := pair{v, w}
	p.A += p.B
	s.B(p == pair{v + w, w})
	at := &p.B
	*at *= 1i
	s.T(fmt.Sprint(p, p.A, []T{p.B}))
	s.T(fmt.Sprintf("%v %.2f %T", v, w, v))
	m := map[T]T{v: w}
	m[w] += v
	s.I(len(m))
	s.A(m[v])
	switch v {
	case w, 0:
		s.I(1)
	case 1, T(0.1):
		s.I(2)
	}
	s.F(real(complex128(v)))
	s.F(float64(imag(complex64(w))))
}
