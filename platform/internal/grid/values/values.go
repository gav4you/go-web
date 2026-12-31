// Package values holds the values that package grid tries, and the notes that
// its functions take. All of it is page code, so it runs in browsers, too.
package values

import (
	"errors"
	"math"
)

// State holds the notes of one case.
type State struct{ Notes []Note }

// Note is one result: a whole number, a float, a text, yes or no, the type of what is
// in an interface, or a long text.
type Note struct {
	Kind  int // 0 for Int, 1 for Float, 2 for Text, 3 for Bool, 4 for Any, 5 for Text
	Int   int
	Float float64
	Text  string
	Bool  bool
	Any   any
}

func (s *State) I(n int)     { s.Notes = append(s.Notes, Note{Kind: 0, Int: n}) }
func (s *State) F(x float64) { s.Notes = append(s.Notes, Note{Kind: 1, Float: x}) }
func (s *State) T(x string)  { s.Notes = append(s.Notes, Note{Kind: 2, Text: x}) }
func (s *State) B(x bool)    { s.Notes = append(s.Notes, Note{Kind: 3, Bool: x}) }

// L takes a note of a text with many lines, of which only a sum goes to the browser.
func (s *State) L(x string) { s.Notes = append(s.Notes, Note{Kind: 5, Text: x}) }

// Types of our own are translated as what they are made of.
type (
	Num  int8
	Word uint32
	Long uint64
	Tag  string
	Deg  float32
)

const most = 1<<53 - 1 // the largest integer that a browser holds exactly

// Constants would not get past Go's compiler in the lists below.
var (
	zero   float64
	zero32 float32
)

// The values of each type.
var (
	Xint8    = []int8{-128, -127, -100, -7, -1, 0, 1, 2, 3, 7, 10, 100, 126, 127}
	XNum     = []Num{-128, -127, -7, -1, 0, 1, 2, 3, 7, 126, 127}
	Xint16   = []int16{-32768, -32767, -256, -7, -1, 0, 1, 2, 3, 7, 10, 255, 256, 32766, 32767}
	Xint32   = []int32{-1 << 31, -1<<31 + 1, -65536, -7, -1, 0, 1, 2, 3, 7, 10, 65535, 65536, 46341, 1<<31 - 2, 1<<31 - 1}
	Xint64   = []int64{math.MinInt64, math.MinInt64 + 1, -1<<62 - 1, -most - 2, -most - 1, -most, 1 - most, -1 << 52, -1<<32 - 1, -1 << 32, -1<<31 - 1, -1 << 31, -100, -7, -1, 0, 1, 2, 3, 7, 10, 255, 65536, 94906265, 94906267, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1 << 52, most - 1, most, most + 1, most + 2, 1<<60 + 1<<36 + 1, math.MaxInt64 - 1, math.MaxInt64}
	Xint     = []int{math.MinInt64, math.MinInt64 + 1, -1<<62 - 1, -most - 2, -most - 1, -most, 1 - most, -1 << 52, -1<<32 - 1, -1 << 32, -1<<31 - 1, -1 << 31, -100, -7, -1, 0, 1, 2, 3, 7, 10, 255, 65536, 94906265, 94906267, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1 << 52, most - 1, most, most + 1, most + 2, 1<<60 + 1<<36 + 1, math.MaxInt64 - 1, math.MaxInt64}
	Xuint8   = []uint8{0, 1, 2, 3, 7, 10, 100, 127, 128, 200, 254, 255}
	Xuint16  = []uint16{0, 1, 2, 3, 7, 10, 255, 256, 32767, 32768, 65534, 65535}
	Xuint32  = []uint32{0, 1, 2, 3, 7, 10, 65535, 65536, 65537, 1<<31 - 1, 1 << 31, 1<<32 - 2, 1<<32 - 1}
	XWord    = []Word{0, 1, 2, 3, 7, 10, 65535, 65536, 65537, 1<<31 - 1, 1 << 31, 1<<32 - 2, 1<<32 - 1}
	Xuint64  = []uint64{0, 1, 2, 3, 7, 10, 255, 65536, 94906265, 94906267, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1 << 52, most - 1, most, most + 1, most + 2, 1<<60 + 1<<36 + 1, math.MaxInt64, 1 << 63, 1<<63 + 1<<39 + 1, math.MaxUint64 - 1, math.MaxUint64}
	Xuintptr = []uintptr{0, 1, 5, 255, 1 << 32, most, most + 1, 1<<63 + 1, math.MaxUint64}
	Xuint    = []uint{0, 1, 2, 3, 7, 10, 255, 65536, 94906265, 94906267, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1 << 52, most - 1, most, most + 1, most + 2, 1<<60 + 1<<36 + 1, math.MaxInt64, 1 << 63, 1<<63 + 1<<39 + 1, math.MaxUint64 - 1, math.MaxUint64}
	XLong    = []Long{0, 1, 2, 3, 7, 10, 255, 65536, 94906265, 94906267, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1 << 52, most - 1, most, most + 1, most + 2, 1<<60 + 1<<36 + 1, math.MaxInt64, 1 << 63, 1<<63 + 1<<39 + 1, math.MaxUint64 - 1, math.MaxUint64}

	Xfloat64 = []float64{0, zero / zero, 1 / zero, -1 / zero, -zero, -5e-324, 5e-324, 2.2250738585072014e-308, 0.1, 0.5, -0.5, 1, -1, 1.5, -1.5, 2.5, 3, 255, 256, 1.0 / 3, 123456.789, 1<<31 - 1, 1 << 31, -1<<31 - 1, 1 << 32, 1e15, 1e16, most, most + 1, most + 3, -most - 1, 1 << 62, -1 << 63, 1<<63 - 1024, 1 << 63, 1<<64 - 2048, 1 << 64, 1e20, 1e21, 1e22, 1e-6, 1e-7, 1.2345e-7, 1e300, math.MaxFloat64, -math.MaxFloat64, math.Pi, 127.9, 128, -128.9, -129}
	Xfloat32 = []float32{0, zero32 / zero32, 1 / zero32, -1 / zero32, -zero32, math.SmallestNonzeroFloat32, 0.1, 0.5, -0.5, 1, -1, 1.5, -2.5, 3, 1.0 / 3, 1<<24 - 1, 1 << 24, 1<<24 + 2, 1 << 31, 1e10, 1e-7, math.MaxFloat32, -math.MaxFloat32, math.Pi}
	XDeg     = []Deg{0, Deg(zero32 / zero32), Deg(1 / zero32), Deg(-zero32), 0.1, 0.5, 1, 1.5, -2.5, 3, 1.0 / 3, 1 << 24, math.MaxFloat32, math.Pi}

	Xstring = append([]string{"", "a", "b", "ab", "abc", "aé", "é", "éa", "日本", "a日b", "😀", "x😀y", "\uffff", "\ue000", "\U00010000", "\x00", "a\x00b", " ", " a ", "\t\n", "\u00a0x\u00a0", "\u0085", "\u200b", "\u2028", "\ufeff", "\ufeffa", "\ufffd", "A", "É", "ß", "ẞ", "İ", "ı", "ſ", "\u212a", "Ǆ", "ǅ", "ŉ", "ΐ", "ᾳ", "ᾼ", "σς Σ", "ΑΣ", "ﬀ", "a,b,,c", ",", ",,", "0", "-0", "1 ", "\"", "\\", "<&>", "e\u0301", "a b  c", "\r\n", "$&", "$1", "a.b", "[", "^a"}, Torn...)
	// Torn has texts with bytes that are no letter, and some letters that have the same
	// units of UTF-16 as page code takes for these, or bytes of the same numbers.
	Torn   = []string{"\xff", "a\xffb", "\xc3", "a\xc3", "é\xc3", "\xa9", "\xa9b", "\xa9é", "\xc3\xc3\xa9", "é\xa9", "\xe2\x82", "\xe2", "\x82\xac", "\xac", "\xf0\x9f", "\x92\xa9", "\xf0", "😀\xf0\x9f", "\xed\xa0\x80", "\xed\xb3\x83", "\xf4\x90\x80\x80", "\xc0\x80", "\xe0\x80\xaf", "\xf8\x88", "\xbf\x80", "€", "💩", "Ã", "©", "\U0010fca9"}
	XTag   = []Tag{"", "a", "ab", "é", "😀", "\uffff"}
	Xbool  = []bool{false, true}
	Xerror = []error{nil, errors.New(""), errors.New("a")}
)

// Other lists.
var (
	Shifts  = []int{-1, 0, 1, 2, 6, 7, 8, 9, 15, 16, 21, 30, 31, 32, 33, 52, 53, 62, 63, 64, 65, 100, 1000}
	Counts  = []uint8{0, 1, 7, 8, 9, 16, 31, 32, 33, 53, 63, 64, 65, 255}
	Places  = []int{-1000, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, 20, most}
	Sizes   = []int{-1000, -1, 0, 1, 2, 3, 7, 20}
	Runes   = []rune{-1, 0, 1, 'a', 0x7f, 0x80, 0xff, 0x7ff, 0x800, 0xd7ff, 0xd800, 0xdbff, 0xdc00, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff, 0x110000, 1<<31 - 1, -1 << 31}
	Numbers = []string{"", "0", "-0", "+5", "-", "+", "--1", "+-1", "007", "1_000", " 1", "1 ", "9007199254740991", "-9007199254740991", "9007199254740993", "-9007199254740993", "9223372036854775807", "-9223372036854775808", "9223372036854775808", "-9223372036854775809", "+9223372036854775806", "00000000000000000000000001", "18446744073709551615", "-18446744073709551615", "18446744073709551616", "-18446744073709551616", "18446744073709551620", "000000000000000000018446744073709551616", "123456789012345678901234567890", "\a\b\f\n\r\t\v\x00\x1f\x7f", "\\", "\u0085\u00a0\u00ad\u200b\u2028\ufeff\ue000\U000e0001", "a é日😀", "0x10", "1e3", "1.0", "１", "a", "\"", "é"}
)

// JSON holds texts for the fields of an object. Large also has integers with more
// digits than a number of JavaScript.
var (
	JSON = []string{
		"0", "-0", "1", "-1", "1.0", "1.5", "1e3", "1E2", "1e+2", "10e-1", "1e400", "-1e400", "1e-400", "127", "128", "-128", "-129", "255", "256", "32767", "32768", "65535", "65536", "2147483647", "2147483648", "-2147483649", "4294967295", "4294967296", "9007199254740991", "-9007199254740991", "1e15", "0.1", "0.30000000000000004", "5e-324", "1.7976931348623157e308",
		"true", "false", "null", `"a"`, `""`, `"\ud800"`, `"\udc00\ud800"`, `"\ud83d\ude00"`, `"\u00e9"`, `"é"`, "\"\n\"", "\"\t\"", "\"\x7f\"", "\"\u2028\"", "\"\xff\"", "\"a\xc3\"", "\"\xe6\x97a\"", "\"\\udcc3\"", "\"\\ud83d\xdca9\"", "\xff", "\xc3\"a\"", "{\"\xff\":1}", "{\"\xff\":1,\"\xfe\":2}", "{\"a\xc3\":1}", `"\/"`, `"\x"`, `"\u12"`, `"\\"`, `"1"`,
		"[]", "[1]", "[1,2,3,4]", "[1,]", "[,1]", `["a","b"]`, `[null]`, `[true]`, `[1,"a"]`, `[1,null,3]`,
		"{}", `{"a":1}`, `{"a":"b"}`, `{"a":true}`, `{"a":null}`, `{"E":1}`, `{"e":2}`, `{"E":"x"}`, `{"E":true}`, `{"E":null}`, `{"a":1,"a":2}`, `{"1":1}`, `{"1":"x"}`, `{"1":true}`, `{"01":1}`, `{"-1":1}`, `{"+1":1}`, `{"1.0":1}`, `{"300":"x"}`, `{"70000":true}`, `{"":1}`, `{"a":1,}`, `{a:1}`,
		"nul", "01", "-", "+1", ".5", "1.", "1e", "--1", "0x1", "'a'", `"a`, "NaN", "Infinity", "-Infinity", "undefined", "// x", "1 2", "[1", `{"a"`, "", " 1 ", "\u00a01", "\ufeff1", "tru", "True",
	}
	// Digits holds what could be a json.Number.
	Digits = []string{
		"", "0", "-0", "1", "1.50", "-0.0", "1.0", "10", "100000000000000000000.10", "1e5", "1E+05", "1e-05", "-1.5E-300", "1e400", "123456789012345678901234567890", "-123456789012345678901234567890", "9007199254740993", "-1234567890123456",
		"x", "01", "00", "-01", " 1", "1 ", "\n1", "1\n", "NaN", "-", "--1", "1.", ".5", "-.5", "+1", "1e", "1e+", "1ee5", "1.5.2", "1e5.5", "0x10", "1_0", "1é", "é", "<", "١", "\\", "\"", "null",
	}
	Large = append([]string{"9007199254740992", "-9007199254740992", "9223372036854775807", "9223372036854775808", "-9223372036854775808", "-9223372036854775809", "18446744073709551615", "18446744073709551616", "123456789012345678", "1000000000000000", "1e21", `{"9223372036854775807":1}`, `{"-9223372036854775808":1}`, `{"18446744073709551615":1}`, `{"18446744073709551616":1}`, `{"9007199254740993":1,"9007199254740992":2}`, `{"01":1,"1":2}`, `{"1":1,"01":2}`, `{"+1":1,"1":2}`, `[9007199254740993]`, `[1.5,"0.5"]`, `["0.5",1.5]`, `[1.5,[0.5]]`, `[2.5,true]`, `{"a":1,"a":"x"}`, `{"a":"x","a":1}`, `{"a":1.5,"b":"0.5"}`}, JSON...)
	// Objects are texts for a whole object.
	Objects = append([]string{`{"A":1,"A":"x"}`, `{"A":"x","A":2}`, `{"c":{"D":4},"c":{"D":null}}`, `{"c":{"D":4},"c":null}`, `{"\u0041":7,"A":8}`, `{"0:A":7,"A":8,"A":9}`, `{"x":{"y":1,"y":2},"A":3}`, `{"__proto__":{"A":1},"A":2}`, `{"A":1,"a":2}`, `{"a":2,"A":1}`, `{"a":3}`, `{"b":3}`, `{"c":{"D":4}}`, `{"C":{"d":4}}`, `{"c":{"D":4},"C":{"D":"x"}}`, `{"E":5,"-":6}`, `{"E":"x"}`, `{"gh":7}`, `{"GH":8}`, `{"gH":9}`, `{"Gh":1,"gh":2,"GH":3}`, `{"x":{"y":[1,{"z":null}]}}`, " {} ", "\n{\"A\"\t:\r1 }", `{"A":1}x`, `{"A":1}{}`, "\ufeff{}", "\u00a0{}", `{"A":1,"c":[]}`, `{"c":1,"A":2}`, `{"A":1.5,"Gh":2}`, `{"Gh":2,"A":1.5}`, `{"ſ":1}`, `{"\u0041":7}`, `{"Gh":1,"c":{"D":true},"A":4}`}, Large...)
)
