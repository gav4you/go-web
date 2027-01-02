package tools

import (
	"errors"
	"fmt"
	"math"
	"math/cmplx"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// resistance is what stands in the way of an alternating current.
type resistance complex128

func (r resistance) String() string {
	size, angle := cmplx.Polar(complex128(r))
	return fmt.Sprintf("%.1f Ω at %.1f°", size, angle*180/math.Pi)
}

func (r resistance) beside(other resistance) resistance { return 1 / (1/r + 1/other) }

// Waves calculates with complex numbers. Go on computers with ARM processors rounds their products
// in another way, so what it takes notes of is rounded or was exact from the beginning.
func Waves(s *conform.State, b *web.Browser, e web.Event) {
	// A sound of two tones is taken apart and put together again.
	sound := make([]complex128, 16)
	for i := range sound {
		t := 2 * math.Pi * float64(i) / 16
		sound[i] = complex(math.Sin(3*t)+math.Cos(5*t)/2, 0)
	}
	tones := transform(sound, -1)
	for i, z := range tones {
		if cmplx.Abs(z) > 1e-9 {
			s.Int(i)
			s.Text(fmt.Sprint(near(z)))
		}
	}
	far := 0.0
	for i, z := range transform(tones, 1) {
		far = max(far, cmplx.Abs(z/16-sound[i]))
	}
	s.Bool(far < 1e-12)

	// An ant turns left or right, and complex numbers are the places and the way that it goes.
	black, at, way := map[complex128]bool{}, 0i, complex128(1i)
	for range 500 {
		if black[at] {
			way *= 1i
			delete(black, at)
		} else {
			way *= -1i
			black[at] = true
		}
		at += way
	}
	s.Int(len(black), int(real(at)), int(imag(at)))
	s.Text(fmt.Sprint(at, way, black[0]))

	// Which points stay near for how long?
	var picture strings.Builder
	for y := 1.25; y >= 0; y -= 0.25 {
		for x := -2.0; x <= 0.5; x += 0.125 {
			c, z, n := complex(x, y), 0i, 0
			for ; n < 25 && real(z)*real(z)+imag(z)*imag(z) <= 4; n++ {
				z = z*z + c
			}
			picture.WriteByte("0123456789abcdefghijklmno#"[n])
		}
		picture.WriteByte('\n')
	}
	s.Text(picture.String())

	for _, p := range [][3]complex128{{1, -3, 2}, {1, 0, 4}, {2, 1i, 1}, {1 + 1i, 2, -1i}, {1, -2, 1}, {0, 2, 1}} {
		first, second, err := roots(p[0], p[1], p[2])
		s.Text(fmt.Sprintf("%v: %.4f, %.4f, %v", p, near(first), near(second), err))
	}

	coil, plate, wire := resistance(1i*314.16*0.5), resistance(1/(1i*314.16*20e-6)), resistance(100)
	parts := map[string]resistance{"all": coil + plate + wire, "beside": coil.beside(wire), "nothing": 0}
	s.Text(fmt.Sprint(parts, wire))

	small := complex64(0.5 + 0.25i)
	small *= small
	s.Float(float64(real(small)), float64(imag(small)))
	var held any = small
	_, wide := held.(complex128)
	s.Bool(wide, held == any(complex64(0.1875+0.25i)), small == 0.1875+0.25i)
	s.Text(fmt.Sprintf("%v %+.1f %g %T %q", small, -small, []complex64{small, 1i}, held, "1i"))
	s.Keep(small, near(tones[3]), resistance(2i), [1]complex128{-1})

	for _, text := range []string{"3-4i", "(1e3+Infi)", "i", "1+2", "1e400i"} {
		z, err := strconv.ParseComplex(text, 128)
		s.Text(fmt.Sprint(z, " ", err), strconv.FormatComplex(z, 'f', 2, 64))
		s.Bool(errors.Is(err, strconv.ErrRange), cmplx.IsInf(z))
	}
}

// transform gives the tones in a sound, or the sound of some tones. The length is a power of two.
func transform(list []complex128, sign float64) []complex128 {
	n := len(list)
	if n == 1 {
		return list
	}
	halves := [2][]complex128{}
	for i, z := range list {
		halves[i%2] = append(halves[i%2], z)
	}
	even, odd := transform(halves[0], sign), transform(halves[1], sign)
	result := make([]complex128, n)
	for i := range n / 2 {
		turned := odd[i] * cmplx.Rect(1, sign*2*math.Pi*float64(i)/float64(n))
		result[i], result[i+n/2] = even[i]+turned, even[i]-turned
	}
	return result
}

// roots solves a*x*x + b*x + c = 0.
func roots(a, b, c complex128) (first, second complex128, err error) {
	if a == 0 {
		return 0, 0, errors.New("no square")
	}
	d := cmplx.Sqrt(b*b - 4*a*c)
	return (-b + d) / (2 * a), (-b - d) / (2 * a), nil
}

// near rounds away what depends on the processor, also the sign of zero.
func near(z complex128) complex128 {
	round := func(x float64) float64 { return math.Round(x*1e6)/1e6 + 0 }
	return complex(round(real(z)), round(imag(z)))
}
