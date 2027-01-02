package values

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// Texts that package strconv reads as numbers, or doesn't.
var (
	Wholes = []string{
		"", "0", "1", "9", "10", "+1", "-1", "-0", "+0", "+", "-", "+-1", "--1", " 1", "1 ", "1\n", "00", "007", "-007", "08", "a", "Z", "zz", "@", "[", "`", "{", "é", "1é", "\u0661", "１",
		"0x", "0x1F", "0X1f", "-0x1f", "0xg", "0x1p1", "0b", "0b101", "0B1", "0b2", "0b12", "0o", "0o17", "0O7", "0o8", "017", "018", "0x-1", "x1", "1x",
		"_", "_1", "1_", "1_000", "1__0", "0_7", "0_x1", "0x_1F", "0x1_F", "0x_", "0x1_", "0b_1", "0o_7", "+_1", "-1_0", "1_a", "a_b", "\xff", "1\xb2", "-\xc31",
		"127", "128", "-128", "-129", "255", "256", "300x", "200x", "32767", "32768", "65535", "65536", "2147483647", "2147483648", "-2147483648", "-2147483649", "4294967295", "4294967296",
		"9007199254740991", "9007199254740992", "9007199254740993", "9223372036854775807", "9223372036854775808", "-9223372036854775808", "-9223372036854775809", "18446744073709551615", "18446744073709551616",
		"18446744073709551615x", "18446744073709551616x", "99999999999999999999", "000000000000000000000000000000001", "0x7fffffffffffffff", "0xffffffffffffffff", "0x10000000000000000", "1777777777777777777777", "0b1000000000000000000000000000000000000000000000000000000000000000",
	}
	Decimals = []string{
		"", "0", "-0", "+0", "1", "+1", "-1", "1.5", ".5", "5.", "-.5", ".", "-", "+", "1..5", "1.5.5", "1,5", " 1", "1 ", "1\n", "é", "1é", "\xff", "1\xb2", "007", "0.", ".0", "-.0",
		"1e5", "1E5", "1e+5", "1e-5", "1e05", "1e", "1e+", "1e-", "e5", ".e5", "1e5.", "1e5e5", "1e1.5", "1ee5", "0e5", "0.0e-5", "1p5",
		"inf", "Inf", "INF", "+inf", "-inf", "infinity", "+Infinity", "-iNFINITY", "infinit", "infi", "in", "infx", "nan", "NaN", "NAN", "+nan", "-nan", "nanx", "na",
		"0.1", "0.2", "0.3", "123456789.125", "1e22", "1e23", "8.5e22", "9007199254740993", "9007199254740992.5", "9007199254740993.0000000000000000000000000001", "123456789012345678901234567890", "0.000000000000000000000000000000000000000001",
		"100000000000000016777215", "100000000000000016777216", "1.797693134862315708145274237317e308", "1.7976931348623157e308", "1.7976931348623158e308", "1.7976931348623159e308", "1.797693134862315807e308", "1.797693134862315808e308", "1e308", "2e308", "1e309", "1e310", "-1e309", "1e400", "1e400000", "1e1000000000000000000000",
		"1e-305", "1e-310", "1e-322", "1e-323", "5e-324", "4.9e-324", "3e-324", "2.5e-324", "2.4e-324", "2e-324", "1e-350", "1e-400000", "-1e-400000", "0e400000", "1e-1000000000000000000000",
		"4.9406564584124654e-324", "2.4703282292062327e-324", "2.4703282292062328e-324", "2.2250738585072011e-308", "2.2250738585072012e-308", "2.2250738585072014e-308", "6.631236846766476e-316",
		"1.00000000000000011102230246251565404236316680908203125", "1.00000000000000011102230246251565404236316680908203124", "1.00000000000000011102230246251565404236316680908203126", "1.00000000000000011102230246251565404236316680908203125" + strings.Repeat("0", 1000) + "1",
		"1.000000059604644775390625", "1.000000059604644775390624", "1.000000059604644775390626", "1.000000059604644775390625" + strings.Repeat("0", 1000) + "1", "1.00000017881393432617187499", "1.000000178813934326171875", "1.00000017881393432617187501",
		"340282346638528859811704183484516925440", "3.4028236e38", "-3.4028236e38", "3.402823567e38", "3.4028235678e38", "3.40282356779733661637539395458142568447e38", "3.40282356779733661637539395458142568448e38", "4951760157141521099596496896", "1e39", "1e40",
		"1e-37", "1e-38", "1e-39", "1e-44", "1e-45", "2e-45", "3e-45", "6e-45", "1.4e-45", "7e-46", "8e-46", "7.0064923216240853e-46", "7.0064923216240854e-46", "7.0064923216240853546186479164495806564013097093825788587853e-46", "7.0064923216240853546186479164495806564013097093825788587854e-46", "1e-46", "1e-70",
		"0." + strings.Repeat("0", 400) + "1e400", "1" + strings.Repeat("0", 400) + "e-400", strings.Repeat("9", 400) + "e-399", "0." + strings.Repeat("0", 10050) + "1e10051", "1" + strings.Repeat("0", 12345) + "e-123456",
		"1_000.5", "1_23.50_0_0e+1_2", "-1_0e0_1", "_1.5", "1_.5", "1._5", "1.5_", "1_e5", "1e_5", "1e5_", "1e+_5", "1__0.5", "0_1", "in_f", "na_n",
		"0x1p0", "0X1P0", "0x1", "0x1.8", "0x1p", "0x1p+", "0x", "0xp0", "0x.p0", "0x.8p1", "0x8.p-1", "-0x1.8p1", "+0x1.8p-1", "0x0p0", "-0x0p0", "0x0p99999", "0x1p1.5", "0x1e5", "0x1e5p0", "0xg.0p0", "0x1p99999", "0x1p-99999", "0x1p1000000000000", "0x1p-1000000000000",
		"0x1_0.8_0p1_0", "0x_1p0", "0x1_p0", "0x1p_1", "0x_.8p0", "0x._8p0", "0_x1p0", "0x1p1_", "0x__1p0", "0xA.bCdEfp3",
		"0x1p1023", "0x1p1024", "0x1.fffffffffffffp1023", "0x1.fffffffffffff7ffffffffffp1023", "0x1.fffffffffffff8p1023", "0x.00000000000001p1080", "0x1000000000000p-1100", "0x1p-1074", "0x1p-1075", "0x1.000000000000001p-1075", "0x1.8p-1074", "0x2.8p-1074", "0x0.fffffffffffffp-1022", "0x0.fffffffffffff8p-1022",
		"0x1.00000000000008p0", "0x1.00000000000007p0", "0x1.0000000000000800000000001p0", "0x1.00000000000018p0", "0x1.00000000000017ffffffffffffp0", "0x10000000000000080p0", "0x10000000000000081p0", "0x1.00000000000008" + strings.Repeat("0", 1000) + "1p0",
		"0x1p127", "0x1p128", "0x.ffffffp128", "0x.ffffff7fp128", "0x.ffffff8p128", "0x1.000001p0", "0x1.000003p0", "0x1.0000008p0", "0x1.0000011p0", "0x1p-149", "0x1p-150", "0x1.1p-150", "0x0.89aBcDp-125", "0x0.1234568p-125", "0x0.1234569p-125", "0x0.0000008p-125", "0x0.00000081p-125",
	}
	Quoted = []string{
		"", `"`, `'`, "`", `""`, `''`, "``", `"""`, `'''`, "```", `"abc"`, `'a'`, `'ab'`, `'é'`, `'😀'`, `'é`, `"é日😀"`, "`a\\n`", "`a\rb`", "`a\nb`", "`a`b`", "`a`b", `"a"b"`, `"a" `, ` "a"`, `"a'b"`, `'"'`, `"a\nb"`, "\"a\nb\"", "'\n'", "\"\t\r\x00\x7f\"",
		`"\a\b\f\n\r\t\v\\\""`, `"\'"`, `'\''`, `'\"'`, `'\\'`, `'\`, `"\`, `"\"`, `\`, `\n`, `"\q"`, `"\ "`, "\"\\\n\"", `"\é"`, `"\A"`, `"\X41"`,
		`"\x41\x7f"`, `"\x4"`, `"\xg0"`, `"\xc3\xa9"`, `"\xC3\xA9x"`, `"\xc3"`, `'\xff'`, `'\x41'`, `'\x41b'`, `"\x`, `"\u00e9\U0001f600"`, `"\u0041\u00E9"`, `"\ud800"`, `"\ud83d\ude00"`, `"\uFFFD"`, `"\u00g0"`, `"\u00"`, `"\U00110000"`, `"\U0010ffff"`, `"\Uffffffff"`, `"\U0000d800"`, `"\U0001f60"`, `'\u00e9'`, `'\u00e9x'`,
		`"\101\0"`, `"\000\377"`, `"\303\251"`, `"\400"`, `"\38"`, `"\08"`, `'\101'`, `"\1010"`, `"\777"`, `"a" + "b"`, `abc`, `é`, `"é`, "\u2028", "\"\u2028\ufeff\"",
		"\"\xff\"", "'\xff'", "`\xff`", "\"a\xc3\"", "\"\\xc3\xa9\"", "\"\xc3\\xa9\"", "'\xc3'", "'\xc3\\xa9'", "\xff\"a\"", "\"a\"\xff", "\"\ufffd\xef\xbf\"", "\"\\\xff\"",
	}
)

func wrong(err error) string {
	if err == nil {
		return "fine"
	}
	return err.Error()
}

// ReadInt reads an integer, with a sign and without, and writes it again.
func ReadInt(s *State, text string, base, size int) {
	i, err := strconv.ParseInt(text, base, size)
	s.I(int(i))
	s.T(wrong(err))
	s.B(errors.Is(err, strconv.ErrSyntax))
	u, err := strconv.ParseUint(text, base, size)
	s.I(int(u))
	s.T(wrong(err))
	s.B(errors.Is(err, strconv.ErrRange))
	if base >= 2 && base <= 36 {
		s.T(string(strconv.AppendUint(strconv.AppendInt([]byte("a"), i, base), u, base)))
	}
}

// any64 gives a number with 64 bits.
func any64(roll func(int) int) uint64 {
	return uint64(roll(1<<24))<<48 ^ uint64(roll(1<<24))<<24 ^ uint64(roll(1<<24))
}

// AnyInt writes a number in every way that could be read, and in some that can't.
func AnyInt(s *State, roll func(int) int) {
	n := uint64(1) << roll(64)
	switch roll(5) {
	case 0:
		n--
	case 1:
		n++
	case 2:
		n = any64(roll) >> roll(64)
	case 3:
		n = n - 1 + n
	}
	base := []int{2, 3, 7, 8, 10, 10, 10, 16, 16, 35, 36}[roll(11)]
	text := strconv.FormatUint(n, base)
	if roll(3) == 0 {
		text += string("0123456789abcxyz_@"[roll(18)])
	}
	if roll(2) == 0 {
		text = strings.ToUpper(text)
	}
	if roll(3) == 0 {
		i := roll(len(text) + 1)
		text = text[:i] + "_" + text[i:]
	}
	if roll(3) > 0 {
		text = []string{"0x", "0X", "0b", "0o", "0", "0_", "00", "0x_"}[roll(8)] + text
	}
	text = []string{"", "", "", "-", "-", "+", " ", "_"}[roll(8)] + text
	s.T(text)
	for _, size := range []int{0, 8, 32, 64, 1 + roll(64)} {
		ReadInt(s, text, base, size)
		ReadInt(s, text, 0, size)
	}
	s.All(strconv.Atoi(text))
	s.All(strconv.ParseInt(text, 10, 64))
}

// ReadFloat reads a number with a point.
func ReadFloat(s *State, text string) {
	for _, size := range []int{64, 32} {
		f, err := strconv.ParseFloat(text, size)
		s.F(f)
		s.T(wrong(err))
	}
}

// Halfway writes the number that lies exactly between two neighbours, with all of its
// digits, and what lies just below and just above it.
func Halfway(s *State, roll func(int) int) {
	bits, low, high := 53, -1075, 971
	if roll(2) == 0 {
		bits, low, high = 24, -150, 104
	}
	if roll(4) > 0 {
		low, high = max(low, -90), min(high, 90)
	}
	e := low + roll(high-low)
	if roll(12) == 0 {
		e = low // the smallest numbers have fewer bits
		bits = 1 + roll(bits)
	}
	n := 1<<(bits-1) + any64(roll)>>(65-bits)
	digits := []byte(strconv.FormatUint(2*n+1, 10))
	for i := range digits {
		digits[i] -= '0'
	}
	places := 0 // behind the point
	for ; e > 0; e-- {
		digits = times(digits, 2)
	}
	for ; e < 0; e++ { // half of it is five times as much, and a place further right
		digits = times(digits, 5)
		places++
	}
	exact := written(digits)
	i := len(digits) - 1
	for ; digits[i] == 0; i-- {
		digits[i] = 9
	}
	digits[i]--
	below := written(digits)
	for _, text := range []string{exact, exact + "0", below, below + "999", exact + "0000000000000000000000000001"} {
		text = place(text, len(exact)-places, roll)
		s.T(text)
		ReadFloat(s, text)
		ReadFloat(s, "-"+text)
		ReadJSON(s, text)
	}
}

// ReadJSON reads a number as JSON, which wants a digit before and behind the point.
func ReadJSON(s *State, text string) {
	if text[0] == '.' {
		text = "0" + text
	}
	var f float64
	if !strings.Contains(text+"e", ".e") {
		s.B(json.Unmarshal([]byte(text), &f) == nil)
	}
	s.F(f)
}

func times(digits []byte, n int) []byte {
	carry := 0
	for i := len(digits) - 1; i >= 0; i-- {
		carry += int(digits[i]) * n
		digits[i] = byte(carry % 10)
		carry /= 10
	}
	if carry > 0 {
		digits = append([]byte{byte(carry)}, digits...)
	}
	return digits
}

func written(digits []byte) string {
	var b strings.Builder
	for _, d := range digits {
		b.WriteByte('0' + d)
	}
	return b.String()
}

// place writes digits as a number: the point stands behind the first at of them, or an
// exponent says so.
func place(text string, at int, roll func(int) int) string {
	if roll(2) == 0 {
		i := roll(min(len(text), 25) + 1)
		return text[:i] + "." + text[i:] + "e" + strconv.Itoa(at-i)
	}
	if at <= 0 {
		return "." + strings.Repeat("0", -at) + text
	}
	if at > len(text) {
		return text + strings.Repeat("0", at-len(text))
	}
	return text[:at] + "." + text[at:]
}

// AnyFloat writes a number with any digits.
func AnyFloat(s *State, roll func(int) int) {
	var b strings.Builder
	digits, exponent := "0123456789", "e"
	if roll(3) == 0 {
		b.WriteString("0x")
		digits, exponent = "0123456789abcdefABCDEF", "p"
	}
	n := 1 + roll(12)
	if roll(4) == 0 {
		n = 1 + roll(40)
	}
	at := roll(n + 1)
	for i := range n {
		if i == at {
			b.WriteByte('.')
		}
		if roll(30) == 0 {
			b.WriteByte('_')
		}
		b.WriteByte(digits[roll(len(digits))])
	}
	if roll(4) > 0 || exponent == "p" {
		b.WriteString(exponent)
		switch around := []int{0, 0, 0, 38, -38, -45, 127, -149, 308, -308, -324, 1023, -1074}[roll(13)]; {
		case exponent == "p" || around > -400 && around < 400:
			b.WriteString(strconv.Itoa(around - n + roll(2*n+5)))
		default:
			b.WriteString(strconv.Itoa(roll(60) - 30))
		}
	}
	text := b.String()
	s.T(text)
	ReadFloat(s, text)
}

// Pieces of quoted texts.
var quoted = []string{
	"a", "é", "😀", "'", `"`, "`", "\n", "\r", " ", `\`, `\\`, `\'`, `\"`, `\n`, `\t`, `\a`, `\q`, "x", "u", "U", "0", "1", "7", "8", "f", "F", "00", "41", "c3", "d8",
	`\x41`, `\x7F`, `\x`, `\xc3\xa9`, `\101`, `\303\251`, `\u0041`, `\u00e9`, `\ud83d`, `\U0001F600`, `\U00110000`, `\u20`,
}

// AnyQuotation puts pieces of quoted texts together.
func AnyQuotation(s *State, roll func(int) int) {
	text := ""
	for range roll(6) {
		text += quoted[roll(len(quoted))]
	}
	if q := []string{`"`, `"`, `"`, "'", "'", "`", ""}[roll(7)]; roll(8) > 0 {
		text = q + text + q
	}
	s.T(text)
	Quotation(s, text)
}

// Quotation reads one letter after the other, and then all of them.
func Quotation(s *State, text string) {
	prefix, err := strconv.QuotedPrefix(text)
	s.T(prefix)
	s.T(wrong(err))
	for _, quote := range []byte{'\'', '"', '`', 0, 'a', '\\', 'x'} {
		for rest := text; ; {
			r, multibyte, tail, err := strconv.UnquoteChar(rest, quote)
			s.I(int(r))
			s.B(multibyte)
			s.T(tail)
			if err != nil {
				s.T(err.Error())
				break
			}
			rest = tail
		}
	}
	whole, err := strconv.Unquote(text)
	s.T(whole)
	s.T(wrong(err))
}
