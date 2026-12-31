//go:build goweb

// Package big is what page code gets for package math/big of the standard library. It counts with
// the browser's own numbers of any size.
package big

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"strconv"
	"strings"
)

// A whole is a whole number of any size. It has the form of an int64 in page code, only that
// nothing cuts it off, so the operators of Go can compare it, but not count with it. The functions
// that do are pieces of the runtime, see ../../../whole.go.
type whole int64

func addBig(x, y whole) whole
func subBig(x, y whole) whole
func mulBig(x, y whole) whole
func quoBig(x, y whole) whole // rounded towards 0
func remBig(x, y whole) whole // what is left of x then
func andBig(x, y whole) whole
func orBig(x, y whole) whole
func xorBig(x, y whole) whole
func shlBig(x whole, n uint) whole
func shrBig(x whole, n uint) whole // rounded down
func powBig(x, y whole) whole      // for y from 0 on
func modBig(x, y, m whole) whole   // x**y modulo m, from 0 to m-1
func gcdBig(x, y whole) whole
func rootBig(x whole) whole // rounded down
func bitsBig(x whole) int   // without the sign
func textBig(x whole, base int) string
func readBig(digits string, base int) whole
func bytesBig(x whole) []byte // without the sign
func ofBytesBig(b []byte) whole
func ofUintBig(x uint64) whole
func asBig(x whole) int64 // its last 64 bits
func floatBig(x whole) float64
func overBig(f float64, x whole) int // 1 if f is larger than x, and -1 if it is smaller

// MaxBase is the largest base for texts.
const MaxBase = 10 + ('z' - 'a' + 1) + ('Z' - 'A' + 1)

// A Word is a part of a number in Go. Here nothing has one.
type Word uint

// An Int is a whole number of any size.
type Int struct{ v whole }

func NewInt(x int64) *Int { return &Int{whole(x)} }

func (x *Int) Sign() int { return cmp.Compare(x.v, 0) }

func (z *Int) SetInt64(x int64) *Int {
	z.v = whole(x)
	return z
}

func (z *Int) SetUint64(x uint64) *Int {
	z.v = ofUintBig(x)
	return z
}

func (z *Int) Set(x *Int) *Int {
	if z != x {
		z.v = x.v
	}
	return z
}

func (z *Int) Abs(x *Int) *Int {
	z.v = amount(x.v)
	return z
}

func amount(x whole) whole {
	if x < 0 {
		return subBig(0, x)
	}
	return x
}

func (z *Int) Neg(x *Int) *Int {
	z.v = subBig(0, x.v)
	return z
}

func (z *Int) Add(x, y *Int) *Int {
	z.v = addBig(x.v, y.v)
	return z
}

func (z *Int) Sub(x, y *Int) *Int {
	z.v = subBig(x.v, y.v)
	return z
}

func (z *Int) Mul(x, y *Int) *Int {
	z.v = mulBig(x.v, y.v)
	return z
}

func (z *Int) MulRange(a, b int64) *Int {
	switch {
	case a > b:
		z.v = 1
	case a <= 0 && b >= 0:
		z.v = 0
	default:
		z.v = product(a, b)
	}
	return z
}

// product multiplies numbers of about the same length, which is faster than one after the other.
func product(a, b int64) whole {
	if a == b {
		return whole(a)
	}
	m := a + (b-a)/2
	return mulBig(product(a, m), product(m+1, b))
}

func (z *Int) Binomial(n, k int64) *Int {
	if k > n || k < 0 {
		z.v = 0
		return z
	}
	k = min(k, n-k)
	v := whole(1)
	for i := int64(1); i <= k; i++ {
		v = quoBig(mulBig(v, whole(n-i+1)), whole(i))
	}
	z.v = v
	return z
}

func (z *Int) Quo(x, y *Int) *Int {
	z.v = quoBig(x.v, y.v)
	return z
}

func (z *Int) Rem(x, y *Int) *Int {
	z.v = remBig(x.v, y.v)
	return z
}

func (z *Int) QuoRem(x, y, r *Int) (*Int, *Int) {
	z.v, r.v = quoBig(x.v, y.v), remBig(x.v, y.v)
	return z, r
}

func (z *Int) Div(x, y *Int) *Int {
	q := quoBig(x.v, y.v)
	if remBig(x.v, y.v) < 0 {
		if y.v < 0 {
			q = addBig(q, 1)
		} else {
			q = subBig(q, 1)
		}
	}
	z.v = q
	return z
}

func (z *Int) Mod(x, y *Int) *Int {
	z.v = modulo(x.v, y.v)
	return z
}

// modulo is what is left of x after a division by y, and never below 0.
func modulo(x, y whole) whole {
	r := remBig(x, y)
	if r < 0 {
		return addBig(r, amount(y))
	}
	return r
}

func (z *Int) DivMod(x, y, m *Int) (*Int, *Int) {
	v, q, r := y.v, quoBig(x.v, y.v), remBig(x.v, y.v)
	z.v, m.v = q, r
	if m == y && z != y {
		v = r // Go looks at y again after it has changed m.
	}
	if r < 0 {
		if v < 0 {
			z.v = addBig(z.v, 1)
			m.v = subBig(m.v, v)
		} else {
			z.v = subBig(z.v, 1)
			m.v = addBig(m.v, v)
		}
	}
	return z, m
}

const (
	Trunc = ToZero
	Floor = ToNegativeInf
	Round = ToNearestEven
	Ceil  = ToPositiveInf
)

func (z *Int) Divide(x, y, r *Int, mode RoundingMode) (*Int, *Int) {
	q, m := quoBig(x.v, y.v), remBig(x.v, y.v)
	if m != 0 {
		less := (x.v < 0) != (y.v < 0) // than 0
		away := false                  // whether to take the next number behind q, seen from 0
		switch mode {
		case Trunc:
		case Floor:
			away = less
		case Ceil:
			away = !less
		case Round:
			twice := shlBig(amount(m), 1)
			away = twice > amount(y.v) || twice == amount(y.v) && andBig(q, 1) != 0
		default:
			panic("unsupported rounding mode")
		}
		if away && less {
			q, m = subBig(q, 1), addBig(m, y.v)
		} else if away {
			q, m = addBig(q, 1), subBig(m, y.v)
		}
	}
	if z != nil {
		z.v = q
	}
	if r != nil {
		r.v = m
	}
	return z, r
}

func (x *Int) Cmp(y *Int) int {
	if x == y {
		return 0
	}
	return cmp.Compare(x.v, y.v)
}

func (x *Int) CmpAbs(y *Int) int { return cmp.Compare(amount(x.v), amount(y.v)) }

func (x *Int) Int64() int64   { return asBig(x.v) }
func (x *Int) Uint64() uint64 { return uint64(asBig(amount(x.v))) }
func (x *Int) IsInt64() bool  { return bitsBig(x.v) < 64 || x.v == -1<<63 }
func (x *Int) IsUint64() bool { return x.v >= 0 && bitsBig(x.v) <= 64 }

func (x *Int) Float64() (float64, Accuracy) {
	f := floatBig(x.v)
	return f, Accuracy(overBig(f, x.v))
}

func (z *Int) SetString(s string, base int) (*Int, bool) {
	if s == "" {
		return nil, false
	}
	below, s := sign(s)
	v, _, _, s, err := scan(s, base, false)
	if err != nil || s != "" {
		return nil, false
	}
	if below {
		v = subBig(0, v)
	}
	z.v = v
	return z, true
}

// sign takes a sign away from the beginning of a text, if there is one.
func sign(s string) (below bool, rest string) {
	if rest, ok := strings.CutPrefix(s, "-"); ok {
		return true, rest
	}
	return false, strings.TrimPrefix(s, "+")
}

var (
	errNoDigits = errors.New("number has no digits")
	errInvalSep = errors.New("'_' must separate successive digits")
)

// scan reads the number at the beginning of s, which has no sign. With base 0, the number says its
// base itself, and there can be a _ between two digits. count is how many digits it has or, if there
// is a point, how many come behind that, as a number below 0. rest is what follows.
func scan(s string, base int, point bool) (v whole, b, count int, rest string, err error) {
	if base != 0 && (base < 2 || base > MaxBase || point && base != 2 && base != 8 && base != 10 && base != 16) {
		panic("invalid number base " + strconv.Itoa(base))
	}
	b = base
	last, wrong := '.', false // the last sign: a _, 0 for any digit, or a point for anything else
	zero := false             // whether the base is 8 because of a 0 at the beginning
	begin := 0
	if base == 0 {
		b = 10
		if strings.HasPrefix(s, "0") {
			last, begin = '0', 1
			next := byte(0)
			if len(s) > 1 {
				next = s[1] | 0x20
			}
			switch {
			case next == 'b':
				b, begin = 2, 2
			case next == 'o':
				b, begin = 8, 2
			case next == 'x':
				b, begin = 16, 2
			case next != 0 && !point:
				b, zero = 8, true
			default:
				count = 1
			}
		}
	}
	text, places := "", -1
	s = s[begin:]
	from, end := 0, len(s)
loop:
	for i, c := range s {
		switch {
		case c == '.' && point:
			point = false
			wrong = wrong || last == '_'
			last = '.'
			places = count
			text += s[from:i]
			from = i + 1
		case c == '_' && base == 0:
			wrong = wrong || last != '0'
			last = '_'
			text += s[from:i]
			from = i + 1
		case digit(c, b) < b:
			last = '0'
			count++
		default:
			end = i
			break loop
		}
	}
	text += s[from:end]
	rest = s[end:]
	if wrong || last == '_' {
		err = errInvalSep
	}
	if count == 0 {
		if zero {
			return 0, 10, 1, rest, err
		}
		return 0, b, 0, rest, errNoDigits
	}
	if text != "" {
		v = readBig(text, b)
	}
	if places >= 0 {
		count = places - count
	}
	return v, b, count, rest, err
}

// digit is the value of c in this base, or too much.
func digit(c rune, base int) int {
	switch {
	case '0' <= c && c <= '9':
		return int(c - '0')
	case 'a' <= c && c <= 'z':
		return int(c-'a') + 10
	case 'A' <= c && c <= 'Z' && base <= 36:
		return int(c-'A') + 10
	case 'A' <= c && c <= 'Z':
		return int(c-'A') + 36
	}
	return MaxBase + 1
}

func (z *Int) SetBytes(buf []byte) *Int {
	z.v = ofBytesBig(buf)
	return z
}

func (x *Int) Bytes() []byte { return bytesBig(x.v) }

func (x *Int) FillBytes(buf []byte) []byte {
	clear(buf)
	b := bytesBig(x.v)
	if len(b) > len(buf) {
		panic("math/big: buffer too small to fit value")
	}
	copy(buf[len(buf)-len(b):], b)
	return buf
}

func (x *Int) BitLen() int { return bitsBig(x.v) }

func (x *Int) TrailingZeroBits() uint { return zeros(x.v) }

func zeros(x whole) uint {
	if x == 0 {
		return 0
	}
	return uint(bitsBig(andBig(x, subBig(0, x))) - 1)
}

func (z *Int) Exp(x, y, m *Int) *Int {
	v, e := x.v, y.v
	n := whole(0)
	if m != nil {
		n = amount(m.v)
	}
	if e < 0 {
		if n == 0 {
			z.v = 1
			return z
		}
		var ok bool
		if v, ok = inverse(v, n); !ok {
			return nil
		}
		e = subBig(0, e)
	}
	if n == 0 {
		z.v = powBig(v, e)
		return z
	}
	v = modBig(v, e, n)
	if v != 0 && x.v < 0 && y.v < 0 && andBig(e, 1) != 0 {
		// Go takes the sign of x a second time here: (-1)**-1 modulo 3 is 2, and Go says 1.
		v = subBig(n, v)
	}
	z.v = v
	return z
}

func (z *Int) GCD(x, y, a, b *Int) *Int {
	if x == nil && y == nil {
		z.v = gcdBig(a.v, b.v)
		return z
	}
	av, bv := a.v, b.v
	g, u := bezout(av, bv)
	v := whole(0)
	if bv != 0 {
		v = quoBig(subBig(g, mulBig(av, u)), bv)
	}
	z.v = g
	if x != nil {
		x.v = u
	}
	if y != nil {
		y.v = v
	}
	if av != 0 && bv != 0 {
		z.v = g // Two of the three can be the same.
	}
	return z
}

// bezout returns the largest number g that divides a and b, and the u for which g - a*u can be
// divided by b. There are many. This is the one that Euclid's way leads to, as in Go.
func bezout(a, b whole) (g, u whole) {
	x, y := amount(a), amount(b)
	if x == 0 {
		return y, 0
	}
	u, next := whole(1), whole(0)
	for y != 0 {
		q := quoBig(x, y)
		x, y = y, remBig(x, y)
		u, next = next, subBig(u, mulBig(q, next))
	}
	if a < 0 {
		u = subBig(0, u)
	}
	return x, u
}

func (z *Int) ModInverse(g, n *Int) *Int {
	v, ok := inverse(g.v, n.v)
	if !ok {
		return nil
	}
	z.v = v
	return z
}

func inverse(g, n whole) (whole, bool) {
	n = amount(n)
	if g < 0 {
		g = modulo(g, n)
	}
	d, x := bezout(g, n)
	if d != 1 {
		return 0, false
	}
	if x < 0 {
		x = addBig(x, n)
	}
	return x, true
}

func (z *Int) Rand(rnd *rand.Rand, n *Int) *Int {
	z.v = random(rnd, n.v)
	return z
}

// random returns a number below n. It asks rnd as often as Go does on a computer with 64 bits.
func random(rnd *rand.Rand, n whole) whole {
	if n <= 0 {
		return 0
	}
	size := bitsBig(n)
	for {
		v := whole(0)
		for i := 0; i < size; i += 64 {
			low := rnd.Uint32()
			word := addBig(shlBig(whole(rnd.Uint32()), 32), whole(low))
			v = addBig(v, shlBig(word, uint(i)))
		}
		if v = andBig(v, subBig(shlBig(1, uint(size)), 1)); v < n {
			return v
		}
	}
}

// Jacobi returns the Jacobi symbol (x/y), either +1, -1, or 0. The y argument must be an odd integer.
func Jacobi(x, y *Int) int {
	if andBig(y.v, 1) == 0 {
		panic("big: invalid 2nd argument to Int.Jacobi: need odd integer but got " + y.String())
	}
	return jacobi(x.v, y.v)
}

func jacobi(a, b whole) int {
	j := 1
	if b < 0 {
		if a < 0 {
			j = -1
		}
		b = subBig(0, b)
	}
	for {
		if b == 1 {
			return j
		}
		if a = modulo(a, b); a == 0 {
			return 0
		}
		s := zeros(a)
		if s&1 != 0 {
			if r := andBig(b, 7); r == 3 || r == 5 {
				j = -j
			}
		}
		c := shrBig(a, s)
		if andBig(b, 3) == 3 && andBig(c, 3) == 3 {
			j = -j
		}
		a, b = b, c
	}
}

func (z *Int) ModSqrt(x, p *Int) *Int {
	switch Jacobi(x, p) {
	case -1:
		return nil
	case 0:
		z.v = 0
		return z
	}
	z.v = modRoot(modulo(x.v, p.v), p.v)
	return z
}

// modRoot returns a number whose square is x modulo the prime p, the same one as Go.
func modRoot(x, p whole) whole {
	times := func(x, y whole) whole { return modulo(mulBig(x, y), p) }
	switch {
	case andBig(p, 3) == 3:
		return modBig(x, shrBig(addBig(p, 1), 2), p)
	case andBig(p, 7) == 5:
		twice := shlBig(x, 1)
		alpha := modBig(twice, shrBig(p, 3), p)
		beta := times(times(alpha, alpha), twice)
		return times(times(subBig(beta, 1), x), alpha)
	}
	s := subBig(p, 1)
	r := zeros(s)
	s = shrBig(s, r)
	n := whole(2)
	for jacobi(n, p) != -1 {
		n = addBig(n, 1)
	}
	y := modBig(x, shrBig(addBig(s, 1), 1), p)
	b := modBig(x, s, p)
	g := modBig(n, s, p)
	for {
		m := uint(0)
		for t := b; t != 1; m++ {
			t = times(t, t)
		}
		if m == 0 {
			return y
		}
		t := modBig(g, shlBig(1, r-m-1), p)
		g = times(t, t)
		y = times(y, t)
		b = times(b, g)
		r = m
	}
}

func (z *Int) Lsh(x *Int, n uint) *Int {
	z.v = shlBig(x.v, n)
	return z
}

func (z *Int) Rsh(x *Int, n uint) *Int {
	z.v = shrBig(x.v, n)
	return z
}

func (x *Int) Bit(i int) uint {
	if i < 0 {
		panic("negative bit index")
	}
	return uint(andBig(shrBig(x.v, uint(i)), 1))
}

func (z *Int) SetBit(x *Int, i int, b uint) *Int {
	v := x.v
	if old := x.Bit(i); b > 1 {
		panic("set bit is not 0 or 1")
	} else if old != b {
		v = xorBig(v, shlBig(1, uint(i)))
	}
	z.v = v
	return z
}

func (z *Int) And(x, y *Int) *Int {
	z.v = andBig(x.v, y.v)
	return z
}

func (z *Int) AndNot(x, y *Int) *Int {
	z.v = andBig(x.v, subBig(-1, y.v))
	return z
}

func (z *Int) Or(x, y *Int) *Int {
	z.v = orBig(x.v, y.v)
	return z
}

func (z *Int) Xor(x, y *Int) *Int {
	z.v = xorBig(x.v, y.v)
	return z
}

func (z *Int) Not(x *Int) *Int {
	z.v = subBig(-1, x.v)
	return z
}

func (z *Int) Sqrt(x *Int) *Int {
	if x.v < 0 {
		panic("square root of negative number")
	}
	z.v = rootBig(x.v)
	return z
}

func (x *Int) Text(base int) string {
	if x == nil {
		return "<nil>"
	}
	if base < 2 || base > MaxBase {
		panic("invalid base")
	}
	return textBig(x.v, base)
}

func (x *Int) Append(buf []byte, base int) []byte { return append(buf, x.Text(base)...) }

func (x *Int) String() string { return x.Text(10) }

// writeMultiple writes as Go does, which matters if s isn't one of package fmt.
func writeMultiple(s fmt.State, text string, count int) {
	if len(text) <= 0 || count <= 0 {
		return
	}
	if len(text) == 1 {
		if bw, ok := s.(io.ByteWriter); ok {
			for range count {
				bw.WriteByte(text[0])
			}
			return
		}
	}
	if sw, ok := s.(io.StringWriter); ok {
		for range count {
			sw.WriteString(text)
		}
		return
	}
	b := []byte(text)
	for range count {
		s.Write(b)
	}
}

func (x *Int) Format(s fmt.State, ch rune) {
	var base int
	switch ch {
	case 'b':
		base = 2
	case 'o', 'O':
		base = 8
	case 'd', 's', 'v':
		base = 10
	case 'x', 'X':
		base = 16
	default:
		fmt.Fprint(s, "%!"+string(ch)+"(big.Int="+x.String()+")")
		return
	}
	if x == nil {
		fmt.Fprint(s, "<nil>")
		return
	}
	sign := ""
	switch {
	case x.v < 0:
		sign = "-"
	case s.Flag('+'):
		sign = "+"
	case s.Flag(' '):
		sign = " "
	}
	prefix := ""
	if s.Flag('#') {
		switch ch {
		case 'b':
			prefix = "0b"
		case 'o':
			prefix = "0"
		case 'x':
			prefix = "0x"
		case 'X':
			prefix = "0X"
		}
	}
	if ch == 'O' {
		prefix = "0o"
	}
	digits := textBig(amount(x.v), base)
	if ch == 'X' {
		digits = strings.ToUpper(digits)
	}
	var left, zeros, right int
	precision, precisionSet := s.Precision()
	if precisionSet {
		switch {
		case len(digits) < precision:
			zeros = precision - len(digits)
		case digits == "0" && precision == 0:
			return
		}
	}
	length := len(sign) + len(prefix) + zeros + len(digits)
	if width, widthSet := s.Width(); widthSet && length < width {
		switch d := width - length; {
		case s.Flag('-'):
			right = d
		case s.Flag('0') && !precisionSet:
			zeros = d
		default:
			left = d
		}
	}
	writeMultiple(s, " ", left)
	writeMultiple(s, sign, 1)
	writeMultiple(s, prefix, 1)
	writeMultiple(s, "0", zeros)
	s.Write([]byte(digits))
	writeMultiple(s, " ", right)
}

func (x *Int) GobEncode() ([]byte, error) {
	if x == nil {
		return nil, nil
	}
	return append([]byte{gobSign(x.v)}, bytesBig(x.v)...), nil
}

// gobSign is the first byte that package encoding/gob gets: the version and the sign.
func gobSign(x whole) byte {
	if x < 0 {
		return 3
	}
	return 2
}

func (z *Int) GobDecode(buf []byte) error {
	if len(buf) == 0 {
		z.v = 0
		return nil
	}
	if buf[0]>>1 != 1 {
		return errors.New("Int.GobDecode: encoding version " + strconv.Itoa(int(buf[0]>>1)) + " not supported")
	}
	z.v = ofBytesBig(buf[1:])
	if buf[0]&1 != 0 {
		z.v = subBig(0, z.v)
	}
	return nil
}

func (x *Int) AppendText(b []byte) (text []byte, err error) { return x.Append(b, 10), nil }

func (x *Int) MarshalText() (text []byte, err error) { return x.AppendText(nil) }

func (z *Int) UnmarshalText(text []byte) error {
	if _, ok := z.SetString(string(text), 0); !ok {
		return errors.New("math/big: cannot unmarshal " + strconv.Quote(string(text)) + " into a *big.Int")
	}
	return nil
}

func (x *Int) MarshalJSON() ([]byte, error) {
	if x == nil {
		return []byte("null"), nil
	}
	return []byte(x.String()), nil
}

func (z *Int) UnmarshalJSON(text []byte) error {
	if string(text) == "null" {
		return nil
	}
	return z.UnmarshalText(text)
}
