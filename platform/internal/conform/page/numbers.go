package page

import (
	"math"
	"strconv"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

func integers(s *conform.State, b *web.Browser, e web.Event) {
	list := []int{0, 1, -1, 2, -2, 7, -7, 10, 1000003, -1000003, 1 << 31, -(1 << 31), 1<<31 - 1, 1<<40 + 3, -(1<<40 + 3), 1<<53 - 1, -(1<<53 - 1)}
	for _, x := range list {
		s.Int(-x, +x, ^x)
		for _, y := range list {
			s.Bool(x < y, x <= y, x == y, x != y, x > y, x >= y)
			if x < 1<<50 && x > -(1<<50) && y < 1<<50 && y > -(1<<50) {
				s.Int(x+y, x-y)
			}
			if x < 1<<21 && x > -(1<<21) && y < 1<<31 && y > -(1<<31) {
				s.Int(x * y)
			}
			if y != 0 {
				s.Int(x/y, x%y)
			}
			s.Int(min(x, y), max(x, y, 5))
		}
		s.Int(x/2, x/-2, x%2, x%-3, x/7, x%7, x>>1, x>>3, x>>60)
	}
	n := 17
	n += 4
	n -= 2
	n *= 3
	n /= 2
	n %= 11
	n <<= 3
	n >>= 1
	n++
	n--
	n |= 9
	n &= 13
	n ^= 6
	n &^= 1
	s.Int(n)
	const big = 1 << 80
	s.Int(big>>78, big/(1<<79))
	var u uint = 5
	u = u*u - 1
	s.Int(int(u), int(u/7), int(u%7), int(u>>1), int(u<<4))
	for k := uint(0); k < 20; k += 3 {
		s.Int(1<<k, 255>>k, -256>>k)
	}
	i64 := int64(1) << 52
	s.Int(int(i64), int(i64/3), int(-i64%1000))
}

func small(s *conform.State, b *web.Browser, e web.Event) {
	for _, n := range []int{0, 1, 100, 127, 128, 200, 255, 256, 32767, 32768, 65535, 65536, 1 << 31, 1<<32 - 1, 1 << 32, 1<<40 + 77, -1, -128, -129, -40000, -(1 << 31), -(1<<40 + 77)} {
		a, c, d := int8(n), int16(n), int32(n)
		s.Int(int(a), int(c), int(d), int(uint8(n)), int(uint16(n)), int(uint32(n)))
		s.Int(int(a*a), int(a+a), int(a-100), int(-a), int(^a), int(a<<1), int(a>>1))
		s.Int(int(c*c), int(c+c), int(c-100), int(-c), int(^c), int(c<<9), int(c>>3))
		s.Int(int(d*d), int(d+d), int(d-100), int(-d), int(^d), int(d<<17), int(d>>5))
		x, y, z := uint8(n), uint16(n), uint32(n)
		s.Int(int(x*x), int(x+x), int(x-100), int(-x), int(^x), int(x<<3), int(x>>1))
		s.Int(int(y*y), int(y+y), int(y-100), int(-y), int(^y), int(y<<9), int(y>>3))
		s.Int(int(z*z), int(z+z), int(z-100), int(-z), int(^z), int(z<<17), int(z>>5))
		s.Int(int(z&0xff00ff), int(z|0xf000000f), int(z^0xffffffff), int(z&^0xffff), int(d&-4), int(d|1), int(d^-1))
		if a != 0 {
			s.Int(int(100/a), int(100%a), int(-128/a), int(-128%a))
		}
		if d != 0 {
			s.Int(int(math.MinInt32/d), int(math.MinInt32%d))
		}
		for k := range 40 {
			s.Int(int(d<<k), int(d>>k), int(z<<k), int(z>>k), int(a<<k), int(a>>k), int(x<<k))
		}
		a++
		x--
		z += 1 << 31
		d *= 65599
		s.Int(int(a), int(x), int(z), int(d))
	}
	// A hash that needs exact 32-bit arithmetic.
	h := uint32(2166136261)
	for _, c := range []byte("The quick brown fox") {
		h ^= uint32(c)
		h *= 16777619
	}
	s.Int(int(h))
	r := 'a' + 2
	s.Text(string(r))
}

func bits(s *conform.State, b *web.Browser, e web.Event) {
	list := []int{0, 1, -1, 5, -5, 255, -256, 1 << 30, 1 << 31, 1<<32 + 5, -(1<<32 + 5), 1<<45 + 1<<7, -(1<<45 + 1<<7), 1<<52 - 1, -(1<<52 - 1)}
	for _, x := range list {
		for _, y := range list {
			s.Int(x&y, x|y, x^y, x&^y)
			if x >= 0 && y >= 0 {
				p, q := uint(x), uint(y)
				s.Int(int(p&q), int(p|q), int(p^q), int(p&^q))
			}
		}
		for k := range 6 {
			s.Int(x >> (k * 11))
			if x < 1<<31 && x > -(1<<31) {
				s.Int(x << k)
			}
		}
	}
}

func floats(s *conform.State, b *web.Browser, e web.Event) {
	list := []float64{0, 1, -1, 0.1, 0.2, 0.3, -2.5, 3.5, 1e21, 1e-7, 123456789.125, 5e-324, math.MaxFloat64, 1.0 / 3}
	for _, x := range list {
		s.Float(-x, x/3, math.Sqrt(math.Abs(x)), math.Floor(x), math.Ceil(x), math.Trunc(x))
		for _, y := range list {
			s.Float(x+y, x-y, x*y, min(x, y), max(x, y))
			if y != 0 {
				s.Float(x / y)
			}
			s.Bool(x < y, x == y, x >= y)
		}
		if x < 1e15 && x > -1e15 {
			s.Int(int(x), int(int32(int(x))))
		}
		f := float32(x)
		s.Float(float64(f), float64(f*f), float64(f+0.1), float64(f/3), float64(-f))
	}
	zero := 0.0
	s.Float(1/zero, -1/zero, zero/zero, zero*-1)
	s.Bool(math.IsNaN(zero/zero), zero/zero == zero/zero, zero/zero != zero/zero)
	n := 7
	s.Float(float64(n)/2, float64(n/2), math.Pi, math.E*float64(n))
	total := 0.0
	for i := range 100 {
		total += 1 / float64(i+1)
	}
	s.Float(total)
	total -= 5
	total *= 2
	total /= 3
	s.Float(total)
	s.Text(strconv.Itoa(int(total * 1000)))
}
