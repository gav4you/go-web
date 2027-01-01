//go:build goweb

package big

import (
	"cmp"
	"errors"
	"math"
	"strconv"
	"strings"
)

// A Rat is a fraction. Its denominator b is always above 0, only that a new Rat has 0 there, which
// means 1.
type Rat struct{ a, b Int }

func NewRat(a, b int64) *Rat { return new(Rat).SetFrac64(a, b) }

func (x *Rat) below() whole {
	if x.b.v == 0 {
		return 1
	}
	return x.b.v
}

// set makes z the fraction a/b in its shortest form.
func (z *Rat) set(a, b whole) *Rat {
	if b < 0 {
		a, b = subBig(0, a), subBig(0, b)
	}
	if d := gcdBig(a, b); d != 1 {
		a, b = quoBig(a, d), quoBig(b, d)
	}
	z.a.v, z.b.v = a, b
	return z
}

func (z *Rat) SetFloat64(f float64) *Rat {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	part, exp := math.Frexp(f)
	a := whole(part * (1 << 53))
	if exp -= 53; exp < 0 {
		return z.set(a, shlBig(1, uint(-exp)))
	}
	return z.set(shlBig(a, uint(exp)), 1)
}

// quotient returns the float next to a/b that has this many bits and is a multiple of 2**least.
// Between two, it takes the even one. For what is below half of 2**least, that is left to who rounds
// the result, and a number that isn't 0 can become an exact 0 then, as in Go.
func quotient(a, b whole, bits, least int) (f float64, exact bool) {
	if a < 0 {
		f, exact = quotient(subBig(0, a), b, bits, least)
		return -f, exact
	}
	if a == 0 {
		return 0, true
	}
	exp := bitsBig(a) - bitsBig(b) - bits
	// a/b is between 2**(bits-1) and 2**(bits+1) times 2**exp. Of two that fit, the larger one is right.
	if exp++; shlBig(a, uint(max(0, -exp))) < shlBig(b, uint(max(0, exp)+bits-1)) {
		exp--
	}
	if exp+bits >= least {
		exp = max(exp, least)
	}
	a, b = shlBig(a, uint(max(0, -exp))), shlBig(b, uint(max(0, exp)))
	q, r := quoBig(a, b), remBig(a, b)
	if twice := shlBig(r, 1); twice > b || twice == b && andBig(q, 1) != 0 {
		q = addBig(q, 1)
	}
	return math.Ldexp(floatBig(q), exp), r == 0
}

func (x *Rat) Float32() (f float32, exact bool) {
	v, exact := quotient(x.a.v, x.below(), 24, -149)
	f = float32(v)
	return f, exact && !math.IsInf(float64(f), 0)
}

func (x *Rat) Float64() (f float64, exact bool) {
	f, exact = quotient(x.a.v, x.below(), 53, -1074)
	return f, exact && !math.IsInf(f, 0)
}

func (z *Rat) SetFrac(a, b *Int) *Rat {
	if b.v == 0 {
		panic("division by zero")
	}
	return z.set(a.v, b.v)
}

func (z *Rat) SetFrac64(a, b int64) *Rat {
	if b == 0 {
		panic("division by zero")
	}
	return z.set(whole(a), whole(b))
}

func (z *Rat) SetInt(x *Int) *Rat {
	z.a.v, z.b.v = x.v, 1
	return z
}

func (z *Rat) SetInt64(x int64) *Rat {
	z.a.v, z.b.v = whole(x), 1
	return z
}

func (z *Rat) SetUint64(x uint64) *Rat {
	z.a.v, z.b.v = ofUintBig(x), 1
	return z
}

func (z *Rat) Set(x *Rat) *Rat {
	z.a.v, z.b.v = x.a.v, x.below()
	return z
}

func (z *Rat) Abs(x *Rat) *Rat {
	z.a.v, z.b.v = amount(x.a.v), x.below()
	return z
}

func (z *Rat) Neg(x *Rat) *Rat {
	z.a.v, z.b.v = subBig(0, x.a.v), x.below()
	return z
}

func (z *Rat) Inv(x *Rat) *Rat {
	if x.a.v == 0 {
		panic("division by zero")
	}
	a, b := x.below(), x.a.v
	if b < 0 {
		a, b = subBig(0, a), subBig(0, b)
	}
	z.a.v, z.b.v = a, b
	return z
}

func (x *Rat) Sign() int { return x.a.Sign() }

func (x *Rat) IsInt() bool { return x.below() == 1 }

func (x *Rat) Num() *Int { return &x.a }

func (x *Rat) Denom() *Int {
	if x.b.v == 0 {
		return NewInt(1)
	}
	return &x.b
}

func (x *Rat) Cmp(y *Rat) int {
	return cmp.Compare(mulBig(x.a.v, y.below()), mulBig(y.a.v, x.below()))
}

func (z *Rat) Add(x, y *Rat) *Rat {
	a, b := x.below(), y.below()
	return z.set(addBig(mulBig(x.a.v, b), mulBig(y.a.v, a)), mulBig(a, b))
}

func (z *Rat) Sub(x, y *Rat) *Rat {
	a, b := x.below(), y.below()
	return z.set(subBig(mulBig(x.a.v, b), mulBig(y.a.v, a)), mulBig(a, b))
}

func (z *Rat) Mul(x, y *Rat) *Rat {
	return z.set(mulBig(x.a.v, y.a.v), mulBig(x.below(), y.below()))
}

func (z *Rat) Quo(x, y *Rat) *Rat {
	if y.a.v == 0 {
		panic("division by zero")
	}
	return z.set(mulBig(x.a.v, y.below()), mulBig(x.below(), y.a.v))
}

func (z *Rat) SetString(s string) (*Rat, bool) {
	if a, b, ok := strings.Cut(s, "/"); ok {
		if _, ok := z.a.SetString(a, 0); !ok {
			return nil, false
		}
		v, _, _, rest, err := scan(b, 0, false)
		if err != nil || rest != "" || v == 0 {
			return nil, false
		}
		return z.set(z.a.v, v), true
	}
	less, s := sign(s)
	v, base, count, s, err := scan(s, 0, true)
	if err != nil {
		return nil, false
	}
	exp, two, s, err := exponent(s, true, true)
	if err != nil || s != "" {
		return nil, false
	}
	if v == 0 {
		z.a.v, z.b.v = 0, 1
		return z, true
	}
	// Digits behind a point count for less.
	fives, twos := int64(0), int64(0)
	if count < 0 {
		switch base {
		case 10:
			fives, twos = int64(count), int64(count)
		case 2:
			twos = int64(count)
		case 8:
			twos = int64(count) * 3
		case 16:
			twos = int64(count) * 4
		}
	}
	if twos += exp; !two {
		fives += exp
	}
	if fives > 1e6 || fives < -1e6 || twos > 1e7 || twos < -1e7 {
		return nil, false // Go doesn't take a larger exponent either
	}
	if less {
		v = subBig(0, v)
	}
	d := whole(1)
	if fives > 0 {
		v = mulBig(v, powBig(5, whole(fives)))
	} else {
		d = powBig(5, whole(-fives))
	}
	return z.set(shlBig(v, uint(max(0, twos))), shlBig(d, uint(max(0, -twos)))), true
}

// exponent reads what can follow the digits of a number: an e or, if both are allowed, a p, which
// says that it counts in powers of two.
func exponent(s string, both, separated bool) (exp int64, two bool, rest string, err error) {
	switch {
	case strings.HasPrefix(s, "e"), strings.HasPrefix(s, "E"):
	case both && (strings.HasPrefix(s, "p") || strings.HasPrefix(s, "P")):
		two = true
	default:
		return 0, false, s, nil
	}
	less, s := sign(s[1:])
	text, last, wrong := "", '.', false
	from, end := 0, len(s)
	for i, c := range s {
		if '0' <= c && c <= '9' {
			last = '0'
		} else if c == '_' && separated {
			wrong = wrong || last != '0'
			last = '_'
			text += s[from:i]
			from = i + 1
		} else {
			end = i
			break
		}
	}
	text += s[from:end]
	rest = s[end:]
	if text == "" {
		return 0, two, rest, errNoDigits
	}
	if less {
		text = "-" + text
	}
	exp, err = strconv.ParseInt(text, 10, 64)
	if err == nil && (wrong || last == '_') {
		err = errInvalSep
	}
	return exp, two, rest, err
}

func (x *Rat) String() string { return x.a.String() + "/" + textBig(x.below(), 10) }

func (x *Rat) RatString() string {
	if x.IsInt() {
		return x.a.String()
	}
	return x.String()
}

func (x *Rat) FloatString(prec int) string {
	b := x.below()
	if b == 1 {
		if prec > 0 {
			return x.a.String() + "." + strings.Repeat("0", prec)
		}
		return x.a.String()
	}
	prec = max(prec, 0)
	// Half a unit more, so that cutting the rest off rounds the number.
	a := mulBig(amount(x.a.v), powBig(10, whole(prec)))
	s := textBig(quoBig(addBig(shlBig(a, 1), b), shlBig(b, 1)), 10)
	if n := prec + 1 - len(s); n > 0 {
		s = strings.Repeat("0", n) + s
	}
	if n := len(s) - prec; prec > 0 {
		s = s[:n] + "." + s[n:]
	}
	if x.a.v < 0 {
		s = "-" + s
	}
	return s
}

func (x *Rat) FloatPrec() (n int, exact bool) {
	b := x.below()
	twos := zeros(b)
	b = shrBig(b, twos)
	fives := uint(0)
	// First by large powers of 5, so that a long number takes no more than some divisions.
	for i, list := uint(1), []whole{5}; i > 0; {
		if p := list[len(list)-1]; remBig(b, p) == 0 {
			b = quoBig(b, p)
			fives += i
			list = append(list, mulBig(p, p))
			i *= 2
		} else {
			list = list[:len(list)-1]
			i /= 2
		}
	}
	return int(max(twos, fives)), b == 1
}

func (x *Rat) GobEncode() ([]byte, error) {
	if x == nil {
		return nil, nil
	}
	a := bytesBig(x.a.v)
	n := len(a)
	b := []byte{gobSign(x.a.v), byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)}
	b = append(b, a...)
	return append(b, bytesBig(x.b.v)...), nil
}

func (z *Rat) GobDecode(buf []byte) error {
	if len(buf) == 0 {
		*z = Rat{}
		return nil
	}
	if len(buf) < 5 {
		return errors.New("Rat.GobDecode: buffer too small")
	}
	if buf[0]>>1 != 1 {
		return errors.New("Rat.GobDecode: encoding version " + strconv.Itoa(int(buf[0]>>1)) + " not supported")
	}
	n := 5 + (int(buf[1])<<24 | int(buf[2])<<16 | int(buf[3])<<8 | int(buf[4]))
	if len(buf) < n {
		return errors.New("Rat.GobDecode: buffer too small")
	}
	z.a.v, z.b.v = ofBytesBig(buf[5:n]), ofBytesBig(buf[n:])
	if buf[0]&1 != 0 {
		z.a.v = subBig(0, z.a.v)
	}
	return nil
}

func (x *Rat) AppendText(b []byte) ([]byte, error) { return append(b, x.RatString()...), nil }

func (x *Rat) MarshalText() (text []byte, err error) { return x.AppendText(nil) }

func (z *Rat) UnmarshalText(text []byte) error {
	if _, ok := z.SetString(string(text)); !ok {
		return errors.New("math/big: cannot unmarshal " + strconv.Quote(string(text)) + " into a *big.Rat")
	}
	return nil
}
