package values

import (
	"fmt"
	"math/big"
	"math/rand"
	"strings"
)

// BigInts are texts of whole numbers around the limits of int32, int64, a float64 and a word.
var BigInts = []string{
	"0", "1", "-1", "2", "-2", "3", "-3", "7", "10", "-10", "255", "256", "1000003",
	"0x7fffffff", "-0x80000000", "0xffffffff", "0x100000000", "-0x100000001",
	"0x1fffffffffffff", "0x20000000000000", "0x20000000000001", "-0x1fffffffffffff", "-0x20000000000000", "-0x20000000000001",
	"0x7fffffffffffffff", "0x8000000000000000", "-0x8000000000000000", "-0x8000000000000001", "0xffffffffffffffff", "0x10000000000000000", "-0x10000000000000001",
	"1000000000000000000", "12345678901234567", "99999999999999999999", "1000000000000000000000000000000", "-0x7fffffffffffffffffffffffffffffff",
	"0x1ffffffffffffffffffffff", "0x55555555555555555555555555555555", "265613988875874769338781322035779626829233452653394495974574961739092490901302182994384699044001",
	"0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", "-0x8000000000000000000000000000000000000000000000000000000000000000",
}

// FewBigInts are enough where three of them come together.
var FewBigInts = []string{"0", "1", "-1", "2", "3", "-7", "10", "65537", "0x20000000000001", "-0x8000000000000000", "0x10000000000000000", "0x1ffffffffffffffffffffff"}

// BigRats are texts for Rat.
var BigRats = []string{
	"0", "1", "-1", "1/2", "-1/2", "1/3", "2/3", "-22/7", "355/113", "10/4", "0.1", "-0.125", "1e10", "1e-10", "3.14159265358979323846", "1/1000000007",
	"9007199254740993/2", "9007199254740993/9007199254740992", "18446744073709551617/18446744073709551616", "-1e40", "1/123456789012345678901234567890", "5e-324", "1.7976931348623157e308", "0x1p-1075",
}

// BigFloats are texts for Float.
var BigFloats = []string{
	"0", "-0", "1", "-1", "0.5", "1.5", "-2.5", "3", "0.1", "-0.3", "3.14159265358979323846264338327950288419716939937510582097494459", "1e10", "1e-10", "123456789.125",
	"0x1.fffffffffffffp1023", "0x1p-1074", "0x1.8p-1075", "0x1p-1075", "-1e400", "1e-400", "0x1.00000000000008p0", "0x1.00000000000018p0", "0x1.ffffffp0", "0x1.000001p0", "0x1.000003p-3",
	"9007199254740993", "18446744073709551615", "-9223372036854775808", "9223372036854775807.5", "0x.ffffffffffffffffffffffffp0", "Inf", "-Inf",
}

// BigTexts are right and wrong texts for numbers of any size.
var BigTexts = []string{
	"", "+", "-", "0", "-0", "+0", "00", "007", "08", "0b", "0b101", "0B102", "0o17", "0O8", "0xff", "0XFg", "0x", "x", "1_000", "1__0", "_1", "1_", "0_7", "0x_f", "0b_1",
	"12345678901234567890123456789012345678901234567890", "-99999999999999999999", "zZ", "Zz", "abcxyzABCXYZ", " 1", "1 ", "1.", ".5", "1.5", "-1.25", "1..2", ".", "1e3", "1E-3", "1e", "1e+", "1e+05", "1p3", "1P-3",
	"0x1p3", "0x1.8p1", "0x.8", "0b1.1", "0b1.1e2", "0o1.4", "0x1e3", "1e1000", "1e-1000", "1e99999999999", "1/2", "-4/6", "4/-6", "1/0", "0/5", "1/ 2", "0x10/0b11", "1.5/2", "1/1.5", "2/010", "1_0/2_0", "1e1_0", "1.2_3",
	"Inf", "inf", "+Inf", "-inf", "NaN", "é", "1é", "٣", "123456789.987654321e-5", "3602879701896397/36028797018963968", "0.1e0x1", "1e3x", "1e3 ", "0x1p3_0", "0_1.5", "1/3x",
}

// BigFormats are what fmt can be asked to write a number with.
var BigFormats = []string{
	"%v", "%d", "%s", "%b", "%o", "%O", "%x", "%X", "%q", "%c", "%e", "%f", "%g", "%G", "%E", "%F", "%t", "%+d", "% d", "%#x", "%#X", "%#o", "%#b", "%#d", "%8d", "%-8d|", "%08d", "%+08d", "%.5d", "%.0d", "%12.5d", "%-12.5d|", "%012.5d", "%#12x", "%#012x", "% x", "%+x",
	"%.3f", "%.0f", "%12.3f", "%-12.3f|", "%012.3f", "%+.3f", "% .3f", "%.3e", "%.10g", "%.1g", "%+g", "%40.20f", "%.3x", "%+v", "%#v", "%T", "%6.2v", "%.30v",
}

// BigInt reads one of the BigInts.
func BigInt(s string) *big.Int {
	z, ok := new(big.Int).SetString(s, 0)
	if !ok {
		panic(s)
	}
	return z
}

// BigRat reads one of the BigRats.
func BigRat(s string) *big.Rat {
	z, ok := new(big.Rat).SetString(s)
	if !ok {
		panic(s)
	}
	return z
}

// BigFloat reads one of the BigFloats.
func BigFloat(s string, prec uint, mode big.RoundingMode) *big.Float {
	z, _, err := big.ParseFloat(s, 0, prec, mode)
	if err != nil {
		panic(err)
	}
	return z
}

// ShowBigFloat says everything that there is to know about a Float.
func ShowBigFloat(x *big.Float) string {
	return fmt.Sprintln(x.Text('p', 0), x.Acc(), x.Prec(), x.MinPrec(), x.Mode(), x.Signbit())
}

// Caught runs f and says what it panics with.
func Caught(f func()) (text string) {
	defer func() {
		if r := recover(); r != nil {
			text = fmt.Sprintf("%T %v", r, r)
		}
	}()
	f()
	return "fine"
}

// AnyBigInt returns a whole number of up to 400 bits, with long rows of the same bit now and then.
func AnyBigInt(r *rand.Rand) *big.Int {
	z := new(big.Int)
	for n := r.Intn(5); n >= 0; n-- {
		k := r.Intn(80)
		z.Lsh(z, uint(k))
		switch r.Intn(4) {
		case 0:
		case 1:
			z.Add(z, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(k)), big.NewInt(1)))
		default:
			z.Add(z, new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(k))))
		}
	}
	if r.Intn(2) == 0 {
		z.Neg(z)
	}
	return z
}

// AnyBigFloat returns a Float with any precision and mode.
func AnyBigFloat(r *rand.Rand) *big.Float {
	z := new(big.Float).SetPrec(uint(1 + r.Intn(200))).SetMode(big.RoundingMode(r.Intn(6)))
	switch r.Intn(12) {
	case 0:
		return z
	case 1:
		return z.SetInf(r.Intn(2) == 0)
	}
	z.SetInt(AnyBigInt(r))
	return z.SetMantExp(z, r.Intn(400)-200)
}

// AnyNumberText returns a text that looks like a number, and mostly is one.
func AnyNumberText(r *rand.Rand) string {
	var b strings.Builder
	b.WriteString([]string{"", "-", "+", ""}[r.Intn(4)])
	digits, exps := "0123456789", "eEpP"
	switch r.Intn(8) {
	case 0:
		b.WriteString("0x")
		digits, exps = "0123456789abcdefABCDEF", "pP"
	case 1:
		b.WriteString("0b")
		digits = "01"
	case 2:
		b.WriteString("0o")
		digits = "01234567"
	}
	point := r.Intn(3) != 0
	for i := range 1 + r.Intn(60) {
		if point && r.Intn(10) == 0 {
			b.WriteByte('.')
			point = false
		}
		if i > 0 && r.Intn(100) == 0 {
			b.WriteByte('_')
		}
		b.WriteByte(digits[r.Intn(len(digits))])
	}
	if r.Intn(3) != 0 {
		b.WriteByte(exps[r.Intn(len(exps))])
		b.WriteString([]string{"", "-", "+", "-"}[r.Intn(4)])
		for range 1 + r.Intn(3) {
			b.WriteByte(digits[r.Intn(2)])
		}
	}
	if r.Intn(40) == 0 {
		b.WriteString([]string{"x", " ", ".", "_", "é", "1", "e5"}[r.Intn(7)])
	}
	return b.String()
}
