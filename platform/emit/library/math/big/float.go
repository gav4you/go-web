//go:build goweb

package big

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

const (
	MaxExp  = math.MaxInt32
	MinExp  = math.MinInt32
	MaxPrec = math.MaxUint32
)

// A Float is mant * 2**unit, rounded to prec bits. mant can have one bit more than that: then all
// others are 0. It is above 0 if form is finite, and means nothing otherwise.
type Float struct {
	prec uint32
	mode RoundingMode
	acc  Accuracy
	form form
	neg  bool
	mant whole
	unit int
}

type form byte

const (
	zero form = iota
	finite
	inf
)

// ErrNaN is what a calculation panics with that has no result.
type ErrNaN struct{ msg string }

func (err ErrNaN) Error() string { return err.msg }

func NewFloat(x float64) *Float {
	if math.IsNaN(x) {
		panic(ErrNaN{"NewFloat(NaN)"})
	}
	return new(Float).SetFloat64(x)
}

// exp is the exponent of Go: the number is below 2**exp, and not below half of that.
func (x *Float) exp() int { return x.unit + bitsBig(x.mant) }

func makeAcc(above bool) Accuracy {
	if above {
		return Above
	}
	return Below
}

func (z *Float) SetPrec(prec uint) *Float {
	z.acc = Exact
	if prec == 0 {
		z.prec = 0
		if z.form == finite {
			z.acc, z.form = makeAcc(z.neg), zero
		}
		return z
	}
	old := z.prec
	z.prec = uint32(min(prec, MaxPrec))
	if z.prec < old {
		z.round(false)
	}
	return z
}

func (z *Float) SetMode(mode RoundingMode) *Float {
	z.mode, z.acc = mode, Exact
	return z
}

func (x *Float) Prec() uint { return uint(x.prec) }

func (x *Float) MinPrec() uint {
	if x.form != finite {
		return 0
	}
	return uint(bitsBig(x.mant)) - zeros(x.mant)
}

func (x *Float) Mode() RoundingMode { return x.mode }

func (x *Float) Acc() Accuracy { return x.acc }

func (x *Float) Sign() int {
	switch {
	case x.form == zero:
		return 0
	case x.neg:
		return -1
	}
	return 1
}

func (x *Float) MantExp(mant *Float) (exp int) {
	if x.form == finite {
		exp = x.exp()
	}
	if mant != nil {
		mant.Copy(x)
		mant.unit -= exp
	}
	return exp
}

func (z *Float) SetMantExp(mant *Float, exp int) *Float {
	z.Copy(mant)
	if z.form == finite {
		z.set(z.mant, z.unit+exp, false)
	}
	return z
}

func (x *Float) Signbit() bool { return x.neg }

func (x *Float) IsInf() bool { return x.form == inf }

func (x *Float) IsInt() bool {
	return x.form == zero || x.form == finite && x.unit+int(zeros(x.mant)) >= 0
}

// set makes z the number mant * 2**unit, which is above 0, with the sign that z has. more says that
// something smaller comes after the last bit.
func (z *Float) set(mant whole, unit int, more bool) *Float {
	z.mant, z.unit, z.form = mant, unit, finite
	if exp := z.exp(); exp < MinExp {
		z.acc, z.form = makeAcc(z.neg), zero
	} else if exp > MaxExp {
		z.acc, z.form = makeAcc(!z.neg), inf
	} else {
		z.round(more)
	}
	return z
}

// round leaves no more bits than z.prec says. If there is more, there are more bits than that.
func (z *Float) round(more bool) {
	z.acc = Exact
	if z.form != finite {
		return
	}
	n := bitsBig(z.mant) - int(z.prec)
	if n <= 0 {
		return
	}
	mant := shrBig(z.mant, uint(n))
	rest := subBig(z.mant, shlBig(mant, uint(n)))
	half := shlBig(1, uint(n-1))
	if rest != 0 || more {
		up := false
		switch z.mode {
		case ToNearestEven:
			up = rest > half || rest == half && (more || andBig(mant, 1) != 0)
		case ToNearestAway:
			up = rest >= half
		case AwayFromZero:
			up = true
		case ToNegativeInf:
			up = z.neg
		case ToPositiveInf:
			up = !z.neg
		}
		z.acc = makeAcc(up != z.neg)
		if up {
			mant = addBig(mant, 1)
		}
	}
	z.mant, z.unit = mant, z.unit+n
	if z.exp() > MaxExp {
		z.form = inf
	}
}

func (z *Float) setWhole(neg bool, x whole, prec uint32) *Float {
	if z.prec == 0 {
		z.prec = prec
	}
	z.acc, z.neg, z.form = Exact, neg, zero
	if x != 0 {
		z.set(x, 0, false)
	}
	return z
}

func (z *Float) SetUint64(x uint64) *Float { return z.setWhole(false, ofUintBig(x), 64) }

func (z *Float) SetInt64(x int64) *Float { return z.setWhole(x < 0, amount(whole(x)), 64) }

func (z *Float) SetFloat64(x float64) *Float {
	if z.prec == 0 {
		z.prec = 53
	}
	if math.IsNaN(x) {
		panic(ErrNaN{"Float.SetFloat64(NaN)"})
	}
	z.acc, z.neg = Exact, math.Signbit(x)
	switch {
	case x == 0:
		z.form = zero
	case math.IsInf(x, 0):
		z.form = inf
	default:
		mant, exp := math.Frexp(math.Abs(x))
		z.set(whole(mant*(1<<53)), exp-53, false)
	}
	return z
}

func (z *Float) SetInt(x *Int) *Float {
	return z.setWhole(x.v < 0, amount(x.v), uint32(max(bitsBig(x.v), 64)))
}

func (z *Float) SetRat(x *Rat) *Float {
	if x.IsInt() {
		return z.SetInt(&x.a)
	}
	var a, b Float
	a.SetInt(&x.a)
	b.SetInt(&x.b)
	if z.prec == 0 {
		z.prec = max(a.prec, b.prec)
	}
	return z.Quo(&a, &b)
}

func (z *Float) SetInf(signbit bool) *Float {
	z.acc, z.form, z.neg = Exact, inf, signbit
	return z
}

func (z *Float) Set(x *Float) *Float {
	z.acc = Exact
	if z != x {
		z.form, z.neg, z.mant, z.unit = x.form, x.neg, x.mant, x.unit
		if z.prec == 0 {
			z.prec = x.prec
		} else if z.prec < x.prec {
			z.round(false)
		}
	}
	return z
}

func (z *Float) Copy(x *Float) *Float {
	if z != x {
		*z = *x
	}
	return z
}

// cut is the whole part of a finite number, without its sign.
func (x *Float) cut() whole {
	if x.unit < 0 {
		return shrBig(x.mant, uint(-x.unit))
	}
	return shlBig(x.mant, uint(x.unit))
}

func (x *Float) Uint64() (uint64, Accuracy) {
	switch {
	case x.form == zero:
		return 0, Exact
	case x.neg:
		return 0, Above
	case x.form == inf || x.exp() > 64:
		return math.MaxUint64, Below
	case x.exp() <= 0:
		return 0, Below
	case x.MinPrec() <= 64: // so Go says it about 1.5, too
		return uint64(asBig(x.cut())), Exact
	}
	return uint64(asBig(x.cut())), Below
}

func (x *Float) Int64() (int64, Accuracy) {
	switch {
	case x.form == zero:
		return 0, Exact
	case x.form == inf || x.exp() > 64 || x.exp() == 64 && !(x.neg && x.MinPrec() == 1):
		if x.neg {
			return math.MinInt64, Above
		}
		return math.MaxInt64, Below
	}
	i := x.cut()
	if x.neg {
		i = subBig(0, i)
	}
	if x.IsInt() {
		return asBig(i), Exact
	}
	return asBig(i), makeAcc(x.neg)
}

// float rounds a finite number to a float with this many bits, whose smallest one is 2**least and
// whose largest ones are below 2**most.
func (x *Float) float(bits, least, most int) (float64, Accuracy) {
	sign := 1.0
	if x.neg {
		sign = -1
	}
	exp := x.exp()
	bits = min(bits, exp-least)
	if bits < 0 || bits == 0 && x.MinPrec() == 1 { // at most half of the smallest one
		return sign * 0, makeAcc(x.neg)
	}
	if bits == 0 {
		return sign * math.Ldexp(1, least), makeAcc(!x.neg)
	}
	var r Float
	r.prec = uint32(bits)
	r.Set(x)
	if r.form == inf || r.exp() > most {
		return math.Inf(int(sign)), makeAcc(!x.neg)
	}
	// In Sqrt, x has more bits than x.prec, so nothing was rounded. There Go drops the rest.
	return sign * math.Ldexp(floatBig(r.withBits(bits)), r.exp()-bits), r.acc
}

func (x *Float) Float32() (float32, Accuracy) {
	if x.form == finite {
		f, acc := x.float(24, -149, 128)
		return float32(f), acc
	}
	f, acc := x.Float64()
	return float32(f), acc
}

func (x *Float) Float64() (float64, Accuracy) {
	switch {
	case x.form == finite:
		return x.float(53, -1074, 1024)
	case x.form == inf && x.neg:
		return math.Inf(-1), Exact
	case x.form == inf:
		return math.Inf(1), Exact
	case x.neg:
		return math.Copysign(0, -1), Exact
	}
	return 0, Exact
}

func (x *Float) Int(z *Int) (*Int, Accuracy) {
	if x.form == inf {
		return nil, makeAcc(x.neg)
	}
	if z == nil {
		z = new(Int)
	}
	if x.form == zero {
		z.v = 0
		return z, Exact
	}
	z.v = x.cut()
	if x.neg {
		z.v = subBig(0, z.v)
	}
	if x.IsInt() {
		return z, Exact
	}
	return z, makeAcc(x.neg)
}

func (x *Float) Rat(z *Rat) (*Rat, Accuracy) {
	if x.form == inf {
		return nil, makeAcc(x.neg)
	}
	if z == nil {
		z = new(Rat)
	}
	if x.form == zero {
		return z.SetInt64(0), Exact
	}
	mant := x.mant
	if x.neg {
		mant = subBig(0, mant)
	}
	return z.set(shlBig(mant, uint(max(0, x.unit))), shlBig(1, uint(max(0, -x.unit)))), Exact
}

func (z *Float) Abs(x *Float) *Float {
	z.Set(x)
	z.neg = false
	return z
}

func (z *Float) Neg(x *Float) *Float {
	z.Set(x)
	z.neg = !z.neg
	return z
}

// align returns the parts of two finite numbers in front of the same unit. If the smaller one is so
// small that it only matters that it is there, something else can stand for it.
func (z *Float) align(x, y *Float) (xm, ym whole, unit int) {
	xm, ym = x.mant, y.mant
	xu, yu := x.unit, y.unit
	// Nothing below this changes the result.
	far := max(x.exp(), y.exp()) - int(z.prec) - 4
	if xu < yu && x.exp() < min(far, yu) {
		xm, xu = 1, min(far, yu)-1
	} else if yu < xu && y.exp() < min(far, xu) {
		ym, yu = 1, min(far, xu)-1
	}
	unit = min(xu, yu)
	return shlBig(xm, uint(xu-unit)), shlBig(ym, uint(yu-unit)), unit
}

// sum makes z the sum of two finite numbers, of which the second one has the sign yneg.
func (z *Float) sum(x, y *Float, yneg bool) *Float {
	xneg := x.neg
	xm, ym, unit := z.align(x, y)
	switch {
	case xneg == yneg:
		z.neg = xneg
		return z.set(addBig(xm, ym), unit, false)
	case xm > ym:
		z.neg = xneg
		return z.set(subBig(xm, ym), unit, false)
	case xm < ym:
		z.neg = yneg
		return z.set(subBig(ym, xm), unit, false)
	}
	z.acc, z.form, z.neg = Exact, zero, z.mode == ToNegativeInf
	return z
}

func (z *Float) nan(msg string) {
	z.acc, z.form, z.neg = Exact, zero, false
	panic(ErrNaN{msg})
}

func (z *Float) Add(x, y *Float) *Float {
	if z.prec == 0 {
		z.prec = max(x.prec, y.prec)
	}
	switch {
	case x.form == finite && y.form == finite:
		return z.sum(x, y, y.neg)
	case x.form == inf && y.form == inf && x.neg != y.neg:
		z.nan("addition of infinities with opposite signs")
	case x.form == zero && y.form == zero:
		z.acc, z.form, z.neg = Exact, zero, x.neg && y.neg
		return z
	case x.form == inf || y.form == zero:
		return z.Set(x)
	}
	return z.Set(y)
}

func (z *Float) Sub(x, y *Float) *Float {
	if z.prec == 0 {
		z.prec = max(x.prec, y.prec)
	}
	switch {
	case x.form == finite && y.form == finite:
		return z.sum(x, y, !y.neg)
	case x.form == inf && y.form == inf && x.neg == y.neg:
		z.nan("subtraction of infinities with equal signs")
	case x.form == zero && y.form == zero:
		z.acc, z.form, z.neg = Exact, zero, x.neg && !y.neg
		return z
	case x.form == inf || y.form == zero:
		return z.Set(x)
	}
	return z.Neg(y)
}

func (z *Float) Mul(x, y *Float) *Float {
	if z.prec == 0 {
		z.prec = max(x.prec, y.prec)
	}
	z.neg = x.neg != y.neg
	switch {
	case x.form == finite && y.form == finite:
		return z.set(mulBig(x.mant, y.mant), x.unit+y.unit, false)
	case x.form == zero && y.form == inf || x.form == inf && y.form == zero:
		z.nan("multiplication of zero with infinity")
	}
	z.acc, z.form = Exact, max(x.form, y.form) // inf, or zero with something finite
	if z.form == finite {
		z.form = zero
	}
	return z
}

func (z *Float) Quo(x, y *Float) *Float {
	if z.prec == 0 {
		z.prec = max(x.prec, y.prec)
	}
	z.neg = x.neg != y.neg
	switch {
	case x.form == finite && y.form == finite:
		n := max(0, int(z.prec)+2+bitsBig(y.mant)-bitsBig(x.mant))
		a, b, unit := shlBig(x.mant, uint(n)), y.mant, x.unit-n-y.unit
		return z.set(quoBig(a, b), unit, remBig(a, b) != 0)
	case x.form == y.form:
		z.nan("division of zero by zero or infinity by infinity")
	}
	form := inf
	if x.form == zero || y.form == inf {
		form = zero
	}
	z.acc, z.form = Exact, form
	return z
}

func (x *Float) Cmp(y *Float) int {
	a, b := x.order(), y.order()
	if a != b || a*a != 1 {
		return sign3(a - b)
	}
	if d := x.exp() - y.exp(); d != 0 {
		return a * sign3(d)
	}
	unit := min(x.unit, y.unit)
	xm, ym := shlBig(x.mant, uint(x.unit-unit)), shlBig(y.mant, uint(y.unit-unit))
	switch {
	case xm < ym:
		return -a
	case xm > ym:
		return a
	}
	return 0
}

func sign3(n int) int { return min(1, max(-1, n)) }

// order is -2 for -Inf, -1 for any finite number below 0, and so on.
func (x *Float) order() int {
	n := int(x.form)
	if x.neg {
		n = -n
	}
	return n
}

// Sqrt goes the same way as Go's, since its last bit is not always the nearest one.
func (z *Float) Sqrt(x *Float) *Float {
	if z.prec == 0 {
		z.prec = x.prec
	}
	if x.Sign() == -1 {
		panic(ErrNaN{"square root of negative operand"})
	}
	if x.form != finite {
		z.acc, z.form, z.neg = Exact, x.form, x.neg
		return z
	}
	prec := z.prec
	b := x.MantExp(z)
	z.prec = prec
	z.unit += b % 2
	// This finds 1/√z by solving 1/t² - z = 0 for t.
	var u, v, t Float
	three := NewFloat(3)
	f, _ := z.Float64()
	t.SetFloat64(1 / math.Sqrt(f))
	for t.prec < z.prec+32 {
		t.prec *= 2
		u.prec, v.prec = t.prec, t.prec
		u.Mul(&t, &t)
		u.Mul(z, &u)
		v.Sub(three, &u)
		u.Mul(&t, &v)
		u.unit--
		t.Set(&u)
	}
	z.Mul(z, &t)
	return z.SetMantExp(z, b/2)
}

func (z *Float) SetString(s string) (*Float, bool) {
	if f, _, err := z.Parse(s, 0); err == nil {
		return f, true
	}
	return nil, false
}

func (z *Float) Parse(s string, base int) (f *Float, b int, err error) {
	switch s {
	case "Inf", "inf", "+Inf", "+inf":
		return z.SetInf(false), 0, nil
	case "-Inf", "-inf":
		return z.SetInf(true), 0, nil
	case "":
		z.form, z.neg = zero, false
		return nil, 0, io.EOF
	}
	neg, s := sign(s)
	z.form, z.neg = zero, neg // also when there is an error
	mant, b, count, s, err := scan(s, base, true)
	if err != nil {
		return nil, b, err
	}
	exp, two, s, err := exponent(s, true, base == 0)
	if err != nil {
		return nil, b, err
	}
	prec := z.prec
	if prec == 0 {
		prec = 64
	}
	if mant == 0 {
		z.prec, z.acc = prec, Exact
	} else {
		fives := 0
		if count < 0 {
			switch b {
			case 10:
				fives = count
			case 8:
				count *= 3
			case 16:
				count *= 4
			}
		} else {
			count = 0
		}
		if !two {
			fives += int(exp)
		}
		// Go looks at this before it takes the powers of 5 into account.
		if e := int64(count) + exp + int64(bitsBig(mant)); e < MinExp || e > MaxExp {
			return nil, b, errors.New("exponent overflow")
		}
		z.prec, z.mant, z.unit, z.form = prec, mant, count+int(exp), finite
		p := new(Float).SetPrec(z.Prec() + 64)
		if fives < 0 {
			z.Quo(z, p.power(uint(-fives)))
		} else if fives > 0 {
			z.Mul(z, p.power(uint(fives)))
		} else {
			z.round(false)
		}
	}
	if s != "" {
		err = errors.New("expected end of string, found " + strconv.QuoteRune(rune(s[0])))
	}
	return z, b, err
}

// power sets z to 5**n in the same steps as Go, which can round each time.
func (z *Float) power(n uint) *Float {
	z.setWhole(false, powBig(5, whole(min(n, 27))), 0)
	if n <= 27 {
		return z
	}
	n -= 27
	f := new(Float).SetPrec(z.Prec() + 64).SetUint64(5)
	for n > 0 {
		if n&1 != 0 {
			z.Mul(z, f)
		}
		f.Mul(f, f)
		n >>= 1
	}
	return z
}

func ParseFloat(s string, base int, prec uint, mode RoundingMode) (f *Float, b int, err error) {
	return new(Float).SetPrec(prec).SetMode(mode).Parse(s, base)
}

// A decimal is 0.mant * 10**exp, without any 0 at the end.
type decimal struct {
	mant string
	exp  int
}

func (d *decimal) at(i int) byte {
	if 0 <= i && i < len(d.mant) {
		return d.mant[i]
	}
	return '0'
}

// newDecimal has all digits of mant * 2**unit.
func newDecimal(mant whole, unit int) *decimal {
	n := min(int(zeros(mant)), max(0, -unit))
	mant, unit = shrBig(mant, uint(n)), unit+n
	if unit < 0 {
		mant = mulBig(mant, powBig(5, whole(-unit)))
	} else {
		mant = shlBig(mant, uint(unit))
	}
	s := textBig(mant, 10)
	d := &decimal{s, len(s) + min(unit, 0)}
	d.trim()
	return d
}

func (d *decimal) trim() {
	if d.mant = strings.TrimRight(d.mant, "0"); d.mant == "" {
		d.exp = 0
	}
}

func (d *decimal) round(n int) {
	if n < 0 || n >= len(d.mant) {
		return
	}
	if d.mant[n:] == "5" && n > 0 && (d.mant[n-1]-'0')&1 != 0 || d.mant[n:] > "5" {
		d.roundUp(n)
	} else {
		d.roundDown(n)
	}
}

func (d *decimal) roundUp(n int) {
	if n < 0 || n >= len(d.mant) {
		return
	}
	if d.mant = strings.TrimRight(d.mant[:n], "9"); d.mant == "" {
		d.mant = "1"
		d.exp++
		return
	}
	last := len(d.mant) - 1
	d.mant = d.mant[:last] + string(rune(d.mant[last]+1))
}

func (d *decimal) roundDown(n int) {
	if n < 0 || n >= len(d.mant) {
		return
	}
	d.mant = d.mant[:n]
	d.trim()
}

// shorten takes digits away as long as there is no other number with x.prec bits nearer to d.
func (d *decimal) shorten(x *Float) {
	if d.mant == "" {
		return
	}
	s := bitsBig(x.mant) - int(x.prec) - 1
	mant, unit := shlBig(x.mant, uint(max(0, -s))), x.unit+s
	mant = shrBig(mant, uint(max(0, s)))
	lower, upper := newDecimal(subBig(mant, 1), unit), newDecimal(addBig(mant, 1), unit)
	inclusive := andBig(mant, 2) == 0
	for i := range len(d.mant) {
		l, m, u := lower.at(i), d.mant[i], upper.at(i)
		down := l != m || inclusive && i+1 == len(lower.mant)
		up := m != u && (inclusive || m+1 < u || i+1 < len(upper.mant) || i >= len(upper.mant) && m < '9')
		switch {
		case down && up:
			d.round(i + 1)
			return
		case down:
			d.roundDown(i + 1)
			return
		case up:
			d.roundUp(i + 1)
			return
		}
	}
}

func (x *Float) String() string { return x.Text('g', 10) }

func (x *Float) Append(buf []byte, fmt byte, prec int) []byte {
	return append(buf, x.Text(fmt, prec)...)
}

func (x *Float) Text(format byte, prec int) string {
	sign := ""
	if x.neg {
		sign = "-"
	}
	if x.form == inf {
		if !x.neg {
			sign = "+"
		}
		return sign + "Inf"
	}
	switch format {
	case 'b':
		return sign + x.textB()
	case 'p':
		return sign + x.textP()
	case 'x':
		return sign + x.textX(prec)
	}
	d := &decimal{}
	if x.form == finite {
		d = newDecimal(x.mant, x.unit)
	}
	shortest := prec < 0
	if shortest {
		d.shorten(x)
		switch format {
		case 'e', 'E':
			prec = len(d.mant) - 1
		case 'f':
			prec = max(len(d.mant)-d.exp, 0)
		case 'g', 'G':
			prec = len(d.mant)
		}
	} else {
		switch format {
		case 'e', 'E':
			d.round(1 + prec)
		case 'f':
			d.round(d.exp + prec)
		case 'g', 'G':
			prec = max(prec, 1)
			d.round(prec)
		}
	}
	switch format {
	case 'e', 'E':
		return sign + d.textE(format, prec)
	case 'f':
		return sign + d.textF(prec)
	case 'g', 'G':
		most := prec
		if most > len(d.mant) && len(d.mant) >= d.exp {
			most = len(d.mant)
		}
		if shortest {
			most = 6
		}
		if exp := d.exp - 1; exp < -4 || exp >= most {
			return sign + d.textE(format+'e'-'g', min(prec, len(d.mant))-1)
		}
		if prec > d.exp {
			prec = len(d.mant)
		}
		return sign + d.textF(max(prec-d.exp, 0))
	}
	return "%" + string(rune(format))
}

func (d *decimal) textE(format byte, prec int) string {
	s := string(rune(d.at(0)))
	if prec > 0 {
		s += "." + d.digits(1, prec)
	}
	exp := 0
	if d.mant != "" {
		exp = d.exp - 1
	}
	return s + string(rune(format)) + exponentText(exp, "+")
}

// exponentText writes an exponent with at least two digits.
func exponentText(exp int, plus string) string {
	if exp < 0 {
		plus, exp = "-", -exp
	}
	if exp < 10 {
		plus += "0"
	}
	return plus + strconv.Itoa(exp)
}

func (d *decimal) textF(prec int) string {
	s := "0"
	if d.exp > 0 {
		s = d.digits(0, d.exp)
	}
	if prec > 0 {
		s += "." + d.digits(d.exp, prec)
	}
	return s
}

// digits returns n digits from the place i on, which can be before the first one.
func (d *decimal) digits(i, n int) string {
	s := ""
	if i < 0 {
		s = strings.Repeat("0", min(-i, n))
	}
	from := min(max(i, 0), len(d.mant))
	s += d.mant[from:min(from+n-len(s), len(d.mant))]
	return s + strings.Repeat("0", n-len(s))
}

// withBits returns the mantissa with this many bits.
func (x *Float) withBits(n int) whole {
	s := n - bitsBig(x.mant)
	return shrBig(shlBig(x.mant, uint(max(0, s))), uint(max(0, -s)))
}

func (x *Float) textB() string {
	if x.form == zero {
		return "0"
	}
	e := x.exp() - int(x.prec)
	s := textBig(x.withBits(int(x.prec)), 10) + "p"
	if e >= 0 {
		s += "+"
	}
	return s + strconv.Itoa(e)
}

func (x *Float) textX(prec int) string {
	if x.form == zero {
		if prec > 0 {
			return "0x0." + strings.Repeat("0", prec) + "p+00"
		}
		return "0x0p+00"
	}
	n := uint(0)
	if prec < 0 {
		n = 1 + (x.MinPrec()-1+3)/4*4
	} else {
		n = 1 + 4*uint(prec)
	}
	x = new(Float).SetPrec(n).SetMode(x.mode).Set(x)
	s := textBig(x.withBits(int(n)), 16)
	if len(s) > 1 {
		s = "1." + s[1:]
	}
	return "0x" + s + "p" + exponentText(x.exp()-1, "+")
}

func (x *Float) textP() string {
	if x.form == zero {
		return "0"
	}
	e := x.exp()
	s := "0x." + strings.TrimRight(textBig(x.withBits((bitsBig(x.mant)+3)/4*4), 16), "0") + "p"
	if e >= 0 {
		s += "+"
	}
	return s + strconv.Itoa(e)
}

func (x *Float) Format(s fmt.State, format rune) {
	prec, hasPrec := s.Precision()
	if !hasPrec {
		prec = 6
	}
	switch format {
	case 'e', 'E', 'f', 'b', 'p', 'x':
	case 'F':
		format = 'f'
	case 'v':
		format = 'g'
		fallthrough
	case 'g', 'G':
		if !hasPrec {
			prec = -1
		}
	default:
		fmt.Fprint(s, "%!"+string(format)+"(*big.Float="+x.String()+")")
		return
	}
	text, sign := x.Text(byte(format), prec), ""
	switch {
	case text[0] == '-':
		sign, text = "-", text[1:]
	case text[0] == '+':
		sign, text = "+", text[1:]
		if s.Flag(' ') {
			sign = " "
		}
	case s.Flag('+'):
		sign = "+"
	case s.Flag(' '):
		sign = " "
	}
	padding := 0
	if width, hasWidth := s.Width(); hasWidth && width > len(sign)+len(text) {
		padding = width - len(sign) - len(text)
	}
	switch {
	case s.Flag('0') && !x.IsInf():
		writeMultiple(s, sign, 1)
		writeMultiple(s, "0", padding)
		s.Write([]byte(text))
	case s.Flag('-'):
		writeMultiple(s, sign, 1)
		s.Write([]byte(text))
		writeMultiple(s, " ", padding)
	default:
		writeMultiple(s, " ", padding)
		writeMultiple(s, sign, 1)
		s.Write([]byte(text))
	}
}

func (x *Float) AppendText(b []byte) ([]byte, error) {
	if x == nil {
		return append(b, "<nil>"...), nil
	}
	return x.Append(b, 'g', -1), nil
}

func (x *Float) MarshalText() (text []byte, err error) { return x.AppendText(nil) }

func (z *Float) UnmarshalText(text []byte) error {
	_, _, err := z.Parse(string(text), 0)
	if err != nil {
		err = errors.New("math/big: cannot unmarshal " + strconv.Quote(string(text)) + " into a *big.Float (" + err.Error() + ")")
	}
	return err
}
