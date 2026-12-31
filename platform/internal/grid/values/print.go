package values

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
)

// Types with methods that print them, for package fmt.
type (
	Text  struct{ X, Y int } // String
	Point struct{ X, Y int } // String on a pointer
	Code  struct{ N int }    // GoString
	Form  struct{ N int }    // Format, which says what it gets
	Echo  struct{ V any }    // Format, which hands it on
	Both2 struct{ N int }    // Error and String
	Wrong int                // String panics, with something else for each value
	Sides struct {           // fields that another package can use, and others
		Text
		Point
		inner
		quiet
		T    Text
		t    Text
		P    Tag
		p    Tag
		A, a any
		L    []Text
		l    []Text
		M    map[Tag]Text
		m    map[Tag]Text
		N    [2]Tag
		n    [2]Tag
		_    int
	}
	inner struct {
		Text
		In Tag
		in Tag
	}
	quiet interface{ quiet() int }
	Hold  struct { // what is in a field that nobody else can use, is out of reach, too
		h, H Held
		l, L []Held
		m, M map[Tag]Held
		p, P any
	}
	Held struct {
		Text
		T Text
		A any
		L []Text
	}
	Deep struct {
		In  struct{ In struct{ In any } }
		Few [][]string
		Map map[string][]map[int]bool
	}
	Bytes []byte
	Octet uint8
)

func (t Text) String() string   { return "(" + strconv.Itoa(t.X) + "|" + strconv.Itoa(t.Y) + ")" }
func (p *Point) String() string { return "<" + strconv.Itoa(p.X) + "|" + strconv.Itoa(p.Y) + ">" }
func (c Code) GoString() string { return "Code!" + strconv.Itoa(c.N) }
func (b Both2) Error() string   { return "error " + strconv.Itoa(b.N) }
func (b Both2) String() string  { return "string " + strconv.Itoa(b.N) }
func (e Echo) Format(s fmt.State, verb rune) {
	fmt.Fprintf(s, "{"+fmt.FormatString(s, verb)+"}", e.V)
}
func (f Form) Format(s fmt.State, verb rune) {
	if f.N == 13 {
		panic("no luck")
	}
	wid, has := s.Width()
	prec, too := s.Precision()
	fmt.Fprint(s, string(verb), " ", wid, has, prec, too)
	for _, flag := range "+-# 0x" {
		if s.Flag(int(flag)) {
			s.Write([]byte(string(flag)))
		}
	}
	io := s.(interface {
		WriteString(string) (int, error)
	})
	n, err := io.WriteString("é")
	fmt.Fprint(s, n, err, f.N)
}

func (w Wrong) String() string {
	var list []int
	var none *Point
	var table map[string]int
	var empty any
	switch w {
	case 0:
		panic("a text")
	case 1:
		panic(errors.New("an error"))
	case 2:
		panic(Text{3, 4})
	case 3:
		return strconv.Itoa(list[w])
	case 4:
		return strconv.Itoa(none.X)
	case 5:
		table["a"] = 1
	case 6:
		return empty.(string)
	case 7:
		return strconv.Itoa(1 / len(list))
	case 8:
		panic(5.5)
	case 9:
		panic(nil)
	case 10:
		panic([]any{"a", 1, Tag("b")})
	case 11:
		panic(empty)
	case 12:
		return fmt.Sprint(Wrong(0), Wrong(1))
	}
	return "right"
}

var held = Held{Text{1, 2}, Text{3, 4}, Text{5, 6}, []Text{{7, 8}}}

// Show has values of every kind that prints without an address in it.
var Show = []any{
	nil, true, false, 0, 1, -1, 42, 1 << 60, math.MinInt64, int8(-128), Num(5), int16(300), 'x', 'é', '😀', '\n', rune(-1), rune(0xd800), rune(0x110000), int64(7),
	uint8(200), uint16(0), uint32(65), Word(8364), uint64(math.MaxUint64), uint(12), Long(1 << 63), Octet(9),
	0.0, -zero, 1.0, -1.5, 2.5, 3.14159, 100000.0, 1000000.0, 123456789.125, 1e21, 1e-7, 1.0 / 3, 5e-324, math.MaxFloat64, zero / zero, 1 / zero, -1 / zero, float32(0.1), float32(1 << 24), Deg(2.5),
	0i, 1 + 2i, complex(-zero, -zero), -1.5 - 1e21i, complex(zero/zero, 1/zero), complex(-1/zero, zero/zero), complex64(0.1 - 0.1i), Wave(1 << 24), Wave(1e-7i), []complex128{1i, -2}, []Wave{0.1}, [1]complex64{3i}, map[complex64]Wave{1i: 2, -1i: 3}, struct{ C complex128 }{5}, []any{1i, complex64(2)},
	"", "a", "héllo", "日本語", "a\"b\\c", "`", "\x00\n\t\u200b\u00a0", "😀", "%d", "\ufffd\ufeff\U0010ffff", Tag("x"), Tag(""),
	"\xff", "a\xc3b\xa9", Tag("\xc3"), "\xa9", []string{"\xc3", "\xa9"}, map[string]int{"\xff": 1, "\xc3": 2, "é": 3, "\ufffd": 4, "\xe6\x97": 5}, [2]Tag{"\xf0\x9f", "\x92\xa9"}, []byte("\xc3a"), errors.New("\xc3"), Pair{1, "\xa9"}, []any{"\xc3", Tag("\xa9")},
	[]byte("hé"), []byte(nil), []byte{}, Bytes("ab"), [3]byte{1, 2, 255}, []Octet{1, 2}, []uint16{1, 2},
	[]int{1, -2, 3}, []int(nil), []int{}, []string{"a", "b c", ""}, []float64{1.5, 1e21}, []bool{true}, [2]bool{true}, [0]int{}, [][]int{{1}, nil, {2, 3}},
	[]any{1, "a", nil, 2.5, Tag("t"), []any{nil}}, []any(nil), []Tag{"a", "b"}, []error{nil, Tag("e")}, Names{"q"},
	map[string]int{"z": 1, "a": 2, "é": 3, "\uffff": 4, "😀": 5}, map[string]int(nil), map[int]string{10: "a", 9: "b", -1: "c"}, map[bool]float64{true: 1, false: 0.5}, map[Tag]any{"k": nil}, map[uint64]bool{1 << 63: true, 3: false}, Table{"a": 1},
	struct{}{}, struct {
		X int
		Y string
	}{1, "a"}, &struct{ X any }{nil}, struct{ E error }{}, struct{ F func() }{}, struct{ P *Text }{},
	&[]int{1, -2}, new([]string), (*[]int)(nil), &[]any{1, "a"}, &map[string]int{"z": 1, "a": 2}, new(map[int]bool), &[2]bool{true}, &Names{"q"}, &Table{"a": 1}, &[]*Pair{nil},
	Loose{1, []int{2}}, None{}, Pair{1, "a"}, &Pair{1, "a"}, (*Pair)(nil), Boxed{In: 1, Two: [2]any{"a", nil}}, Outer{Pair{2, "b"}, 1.5},
	Text{1, 2}, &Text{1, 2}, (*Text)(nil), Point{1, 2}, &Point{1, 2}, (*Point)(nil), Code{7}, &Code{7}, Form{3}, &Form{3}, Form{13}, (*Form)(nil), Echo{5}, Echo{"a"}, Echo{Echo{1.5}}, Echo{nil}, Both2{1},
	Sides{}, Sides{Text: Text{1, 2}, inner: inner{Text{3, 4}, "i", "j"}, quiet: Word(5), T: Text{5, 6}, t: Text{7, 8}, P: "p", p: "q", A: Text{9, 10}, a: Text{11, 12}, L: []Text{{1, 1}}, l: []Text{{2, 2}}, M: map[Tag]Text{"a": {3, 3}}, m: map[Tag]Text{"b": {4, 4}}, N: [2]Tag{"c"}, n: [2]Tag{"", "d"}},
	Hold{}, Hold{h: held, H: held, l: []Held{held}, L: []Held{held}, m: map[Tag]Held{"a": held}, M: map[Tag]Held{"b": held}, p: held, P: held}, []any{Hold{h: held}},
	Deep{Few: [][]string{{"a"}, nil}, Map: map[string][]map[int]bool{"k": {{1: true}, nil}}}, []Text{{1, 2}}, map[string]Text{"a": {1, 2}}, []Code{{1}}, []Form{{2}}, struct {
		T Text
		t Text
	}{Text{1, 2}, Text{3, 4}},
	errors.New("an error"), io.EOF, &strconv.NumError{Func: "F", Num: "n\n", Err: Tag("a")}, fmt.Errorf("no %d", 5), errors.Join(Tag("a"), Tag("b")),
	Wrong(0), Wrong(1), Wrong(2), Wrong(3), Wrong(4), Wrong(5), Wrong(6), Wrong(7), Wrong(8), Wrong(9), Wrong(10), Wrong(11), Wrong(12), Wrong(20), []Wrong{0, 20}, struct{ W Wrong }{1},
}

// How has what can stand between % and the verb.
var How = []string{"", "+", "-", "#", " ", "0", "+#", "# ", "-0", "+0", "0 ", "#0", "+ ", "8", "-8", "08", "+8", "+08", " 08", "#8", "#08", "#-8", "20", "-20", "020", "+-020", "#020", "# 020", "1", ".", ".0", ".1", ".3", ".8", ".12", "+.0", "#.0", "#.3", "+.3", " .3", "8.3", "-8.3", "08.3", "#8.3", "+08.3", "#+08.3", "20.1", "020.12", "8.0", "08.0", "3.8"}

// Verbs has one for each way to print, and some that Go doesn't know.
var Verbs = []rune("vdboOxXcqUeEfFgGstTwzyé!")

// Lists of values with one type each, for formats that are known when a page is built.
var (
	XPair   = []Pair{{}, {1, "a"}, {-5, "é\n"}}
	XpPair  = []*Pair{nil, {1, "a"}}
	XText   = []Text{{}, {1, -2}}
	XpText  = []*Text{nil, {1, -2}}
	XPoint  = []Point{{}, {1, -2}}
	XpPoint = []*Point{nil, {1, -2}}
	XCode   = []Code{{}, {7}}
	XForm   = []Form{{}, {3}, {13}}
	XpForm  = []*Form{nil, {3}}
	XEcho   = []Echo{{}, {5}, {"a"}, {Echo{1.5}}, {Tag("t")}, {Text{1, 2}}}
	XBoth2  = []Both2{{}, {1}}
	XWrong  = []Wrong{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 20}
	XSides  = []Sides{{}, {Text: Text{1, 2}, inner: inner{Text{3, 4}, "i", "j"}, T: Text{5, 6}, t: Text{7, 8}, L: []Text{{1, 1}}, M: map[Tag]Text{"a": {3, 3}}}}
	XHold   = []Hold{{}, {h: held, H: held, l: []Held{held}, p: Tag("p"), P: Tag("P")}}
	XNames  = []Names{nil, {}, {"a", ""}}
	XBytes  = []Bytes{nil, {}, Bytes("a\"é\n")}
	XTable  = []Table{nil, {}, {"b": 1, "a": 2}}
	XMake   = []Make{nil}
	Xpints  = []*[]int{nil, {}, {1, -2, 3}}
	Xpmap   = []*map[string]int{nil, {}, {"b": 1, "a": 2}}
	Xptwo   = []*[2]string{nil, {"a\"", ""}}
	XpNames = []*Names{nil, {"a", ""}}
	XShape  = []Shape{nil, Num(2), Pair{2, "ab"}, pair, (*Pair)(nil), Few{2, 3}, Table{"a": 1}, Table(nil), Make(nil), None{}}
	Xints   = [][]int{nil, {}, {1, -2, 3}}
	Xtexts  = [][]string{nil, {}, {"a", "b c", ""}, {"\xc3", "\xa9"}}
	Xbytes  = [][]byte{nil, {}, []byte("a\"é\n"), {'a', 0, 255}, {0xa9, 0xc3}}
	Xthree  = [][3]byte{{}, {1, 2, 255}}
	Xmap    = []map[string]int{nil, {}, {"b": 1, "a": 2, "é": 3}, {"\xff": 1, "\xa9": 2, "é": 3, "💩": 4, "\xc3": 5}}
	Xrows   = []map[Tag]any{nil, {"k": nil, "a": 1.5, "b": []any{"c"}}}
	Xanys   = [][]any{nil, {}, {1, "a", nil, Tag("t"), Text{1, 2}}}
	Xerrors = [][]error{nil, {nil, Loose{}, Tag("e"), Tag("")}}
	Xfunc   = []func(){nil}
	Xempty  = []struct{}{{}}
	Xdeep   = []Deep{{}, {Few: [][]string{{"a"}, nil}, Map: map[string][]map[int]bool{"k": {{1: true}, nil}}}}
)

// Nils has what prints an address of zero, and what has none.
var Nils = []any{nil, (*Pair)(nil), (*Text)(nil), (*Form)(nil), (func())(nil), Make(nil), []int(nil), Names(nil), map[string]int(nil), Table(nil), []byte(nil), 5, "a", true, 1.5, struct{}{}, [1]int{1}, Tag("a"), errors.New("e") == nil}

// Formats has odd ones, for the operands of Lists.
var (
	Formats = []string{"", "%", "%%", "%5%", "%-05.3%", "100%", "% ", "%d", "%d %d", "%d%d%d%d%d", "%d %s %v", "%[1]d", "%[2]d %[1]d", "%[3]d", "%[2]*[1]d", "%[2]*.[1]*[3]f", "%[3]*.[2]*[1]f", "%.[2]*[1]f", "%6.2f", "%[5]d %[2]d %d", "%d %d %#[1]x %#x", "%[d", "%]d", "%[]d", "%[-3]d", "%[99]d", "%[3]", "%[1].2d", "%[1]2d", "%3.[2]d", "%.[2]d", "%d %d %d %#[1]o %#o %#o", "%[5]d %[2]d %d", "%d %[3]d %d", "%.[]", "%.-3d", "%2147483648d", "%-2147483648d", "%.2147483648d", "%1000001d", "%.1000001d|", "%*d", "%-*d|", "%*d|%*d", "%.*f", "%*.*f", "%0*d", "%.*[1]d", "%*%", "%*% %d", "%*", "%.*", "%[1]*d", "%.3", "%.", "%-", "%+", "%#", "%0", "%8", "%-.3", "%é", "%日", "%😀 %d", "%!", "%z %d", "é%dü%s日", "%v %v %v", "%+v", "%[1]v %v", "%s", "%w", "%w %w", "%[2]w %[1]w", "%[1]w %[1]w", "%d %w", "%T %T", "%s%s", "%v%v", "%s\xa9", "\xc3%s", "%\xff", "%\xc3%s", "%5\xa9 %d", "\xff%d\xc3\xa9%s", "%2s\xa9%-2s\xa9", "%.1s%.2s", "%[2]s%[1]s"}
	Lists   = [][]any{nil, {1}, {1, 2}, {"a"}, {5, -7, 3.25}, {3.25, 5, -7}, {-5, 5}, {uint8(3), 1.5}, {nil}, {nil, nil}, {"a", 2, "c", 4}, {2.5, 2, 9}, {1 << 40, 5}, {io.EOF}, {io.EOF, Tag("t")}, {5, io.EOF}, {Num(4), 6}, {true, int64(2), 1.5}, {"\xc3", "\xa9"}, {Tag("\xe6"), "\x97\xa5"}}
)

// Bits gives numbers that look random, with every exponent.
func Bits(n int) uint64 {
	x := uint64(n)*0x9e3779b97f4a7c15 + 0x1234567890abcdef
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}

// Sheet is a writer that keeps what it gets, and gives an error once it has enough.
type Sheet struct {
	Got  string
	Room int
}

func (p *Sheet) Write(b []byte) (int, error) {
	if len(b) > p.Room {
		return 0, io.ErrShortWrite
	}
	p.Room -= len(b)
	p.Got += string(b)
	return len(b), nil
}

// E takes notes of an error.
func (s *State) E(err error) {
	s.T(fmt.Sprintf("%T", err))
	if err == nil {
		return
	}
	s.T(err.Error())
	s.A(errors.Unwrap(err))
	if list, ok := err.(interface{ Unwrap() []error }); ok {
		for _, x := range list.Unwrap() {
			s.A(x)
		}
	}
}
