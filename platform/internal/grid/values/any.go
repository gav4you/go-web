package values

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Types with methods, for interfaces.
type (
	Pair struct {
		X int
		Y string
	}
	Loose struct { // can't be compared
		X int
		L []int
	}
	None  struct{}
	Few   [2]int
	Names []string
	Table map[string]int
	Make  func(int) int
	Boxed struct {
		In  any
		Two [2]any
	}
	Outer struct { // has the methods of Pair
		Pair
		Z float64
	}
	Inner struct{ *Pair } // and those of *Pair
	Shell struct{ Shape } // and those of what is in it
)

type (
	Shape interface{ Area() int }
	Sayer interface {
		Say(more ...int) (string, int)
	}
	Both interface {
		Shape
		Sayer
	}
	Mover interface{ Move(by int) int }
	Quiet interface{ quiet() int } // no other package can have it
)

func (p Pair) Area() int { return p.X * len(p.Y) }

// Move changes the original.
func (p *Pair) Move(by int) int { p.X += by; return p.X }

// Say changes a copy.
func (p Pair) Say(more ...int) (string, int) {
	for _, n := range more {
		p.X += n
	}
	return p.Y + strconv.Itoa(p.X), len(more)
}
func (n Num) Area() int { return int(n) * 2 }
func (f Few) Area() int { f[0]++; return f[0] * f[1] }
func (l Names) Say(more ...int) (string, int) {
	return strings.Join(l, "+"), len(l) - len(more)
}
func (t Table) Area() int         { return len(t) }
func (m Make) Area() int          { return m(3) }
func (None) Area() int            { return 7 }
func (l Loose) Move(by int) int   { l.X += by; return l.X }
func (w Word) quiet() int         { return int(w) }
func (l Long) Error() string      { return "long " + strconv.Itoa(int(l%1000)) }
func (d Deg) String() string      { return "a Deg" }
func (t Tag) Error() string       { return "tag " + string(t) }
func (t Tag) Is(err error) bool   { return t == "is" && err == io.EOF }
func (b *Boxed) Error() string    { return "boxed" }
func (b *Boxed) Unwrap() error    { err, _ := b.In.(error); return err }
func (o Outer) Unwrap() []error   { return []error{nil, Tag(o.Y), Long(o.X)} }
func (o Outer) Error() string     { return "outer" }
func (l Loose) Error() string     { return "loose" }
func (s Shell) Is(err error) bool { return s.Shape == nil }
func (s Shell) Error() string     { return "shell" }

func double(n int) int { return n * 2 }

var (
	pair       = &Pair{1, "a"}
	list       = []int{1}
	first      = errors.New("first")
	_, unread  = strconv.Atoi("x")
	_, toolong = strconv.Atoi("99999999999999999999")
)

// Any has values of every type that page code can put into an interface, some of
// them twice.
var Any = []any{
	nil, false, true,
	0, 1, 1, -1, 1 << 60, 1 << 60, int8(1), Num(1), Num(3), int16(1), int32(1), 'a', int64(1), int64(1 << 60),
	uint8(1), uint16(1), uint32(1), Word(1), uint64(1), uint64(1 << 63), uint64(1 << 63), uint(1), Long(1), Long(1 << 63), uintptr(1), uintptr(1 << 63),
	0.0, -zero, zero / zero, 1.0, 1.5, 1 / zero, float32(1), float32(0.1), 0.1, Deg(1),
	0i, complex(-zero, -zero), complex(zero, zero/zero), 1 + 0i, 1i, 1i, complex64(1i), complex64(1), complex64(0.1i), Wave(1i), [1]complex128{1i}, struct{ C complex64 }{1i},
	"", "a", "1", Tag("a"), Tag(""), Tag("is"),
	Pair{}, Pair{1, "a"}, Pair{1, "a"}, struct {
		X int
		Y string
	}{1, "a"}, struct{ X int }{1}, pair, pair, &Pair{1, "a"}, (*Pair)(nil),
	Loose{}, Loose{1, list}, None{}, struct{}{},
	[2]int{2, 3}, Few{2, 3}, Few{}, [2]string{"a"}, [1]any{1}, [1]any{nil}, [1]any{list}, [0]int{},
	[]int(nil), []int{}, list, Names{"a", "b"}, Names(nil), []any{1, nil}, []any(nil), []byte("a"),
	map[string]int(nil), map[string]int{"a": 1}, Table{"a": 1}, map[string]any{"a": 1}, map[int]bool{},
	(func())(nil), func() {}, double, Make(double),
	Boxed{}, Boxed{In: 1}, Boxed{In: 1, Two: [2]any{"a", nil}}, Boxed{In: 1, Two: [2]any{"a", nil}}, Boxed{In: list}, Boxed{Two: [2]any{1, list}},
	Outer{Pair{2, "b"}, 1.5}, Inner{}, Inner{pair}, Shell{}, Shell{Num(4)}, Shell{pair}, Shell{Shell{Few{2, 3}}}, Shell{Make(double)},
	first, errors.New("first"), io.EOF, unread, toolong, &Boxed{In: first}, &Boxed{In: Tag("a")}, &Boxed{In: 5}, (*Boxed)(nil),
	errors.Join(nil), errors.Join(first, Tag("b")), errors.Join(errors.Join(io.EOF, nil), &Boxed{In: Loose{}}),
}

// Some has fewer of them.
var Some = []any{nil, true, 1, 1, int8(1), 1.0, zero / zero, 1i, "a", Tag("a"), Pair{1, "a"}, Pair{1, "a"}, pair, list, [1]any{1}, [1]any{list}, Boxed{In: 1}, Boxed{In: list}, None{}, double, first}

// Shapes has values of every kind that can have methods.
var Shapes = []Shape{nil, Num(2), Pair{2, "ab"}, pair, (*Pair)(nil), Few{2, 3}, &Few2{Few: Few{4, 5}}, Table{"a": 1}, Table(nil), Make(double), Make(nil), None{}, &None{}, Outer{Pair{3, "c"}, 1}, &Outer{Pair{4, "d"}, 2}, Inner{&Pair{5, "e"}}, Inner{}, Shell{Num(6)}, Shell{}, Shell{&Pair{7, "f"}}, &Shell{Shell{Few{1, 2}}}}

// Few2 has an array with methods.
type Few2 struct{ Few }

// Errors has errors that hold others in every way.
var Errors = []error{nil, first, errors.New("first"), io.EOF, unread, toolong, strconv.ErrSyntax, Tag("a"), Tag("a"), Tag("is"), Tag("b"), Long(2), Loose{}, Loose{1, list}, Outer{Pair{2, "b"}, 0}, Shell{}, Shell{Num(1)}, (*Boxed)(nil), &Boxed{}, &Boxed{In: first}, &Boxed{In: Tag("a")}, &Boxed{In: &Boxed{In: Loose{}}}, errors.Join(first), errors.Join(nil, first, Tag("b")), errors.Join(errors.Join(io.EOF), &Boxed{In: Long(2)}), &Boxed{In: errors.Join(Tag("a"), Tag("is"))}}

// A takes notes of the type and the value of what is in an interface.
func (s *State) A(v any) {
	s.Notes = append(s.Notes, Note{Kind: 4, Any: v})
	switch v := v.(type) {
	case bool:
		s.B(v)
	case int:
		s.I(v)
	case int8:
		s.I(int(v))
	case Num:
		s.I(int(v))
	case int16:
		s.I(int(v))
	case int32:
		s.I(int(v))
	case int64:
		s.I(int(v))
	case uint8:
		s.I(int(v))
	case uint16:
		s.I(int(v))
	case uint32:
		s.I(int(v))
	case Word:
		s.I(int(v))
	case uint64:
		s.I(int(v))
	case uint:
		s.I(int(v))
	case Long:
		s.I(int(v))
	case uintptr:
		s.I(int(v))
	case float64:
		s.F(v)
	case float32:
		s.F(float64(v))
	case Deg:
		s.F(float64(v))
	case complex128:
		s.C(v)
	case complex64:
		s.C(complex128(v))
	case Wave:
		s.C(complex128(v))
	case string:
		s.T(v)
	case Tag:
		s.T(string(v))
	case Pair:
		s.I(v.X)
		s.T(v.Y)
	case *Pair:
		if v == nil {
			s.T("nil")
			break
		}
		s.I(v.X)
		s.T(v.Y)
	case Loose:
		s.I(v.X)
		s.A(v.L)
	case [2]int:
		s.I(v[0])
		s.I(v[1])
	case Few:
		s.I(v[0])
		s.I(v[1])
	case [2]string:
		s.T(v[0] + "," + v[1])
	case [1]any:
		s.A(v[0])
	case []int:
		s.B(v == nil)
		for _, x := range v {
			s.I(x)
		}
	case Names:
		s.B(v == nil)
		s.T(strings.Join(v, ","))
	case []any:
		s.B(v == nil)
		for _, x := range v {
			s.A(x)
		}
	case []byte:
		s.T(string(v))
	case map[string]int:
		s.B(v == nil)
		s.I(len(v))
		s.I(v["a"])
	case Table:
		s.B(v == nil)
		s.I(len(v))
		s.I(v["a"])
	case map[string]any:
		s.I(len(v))
		s.A(v["a"])
	case func():
		s.B(v == nil)
	case func(int) int:
		s.I(v(4))
	case Make:
		s.I(v(5))
	case Boxed:
		s.A(v.In)
		s.A(v.Two[0])
		s.A(v.Two[1])
	case Outer:
		s.A(v.Pair)
		s.F(v.Z)
	case Inner:
		s.A(v.Pair)
	case Shell:
		s.A(v.Shape)
	case struct{ F *Pair }:
		s.A(v.F)
	case [1]*Pair:
		s.A(v[0])
	case []*Pair:
		for _, x := range v {
			s.A(x)
		}
	case struct{ F Shape }:
		s.A(v.F)
	case [1]Shape:
		s.A(v[0])
	case []Shape:
		for _, x := range v {
			s.A(x)
		}
	case struct{ F Inner }:
		s.A(v.F)
	case [1]Inner:
		s.A(v[0])
	case []Inner:
		for _, x := range v {
			s.A(x)
		}
	case error:
		s.T(v.Error())
	default:
		s.T(bare(fmt.Sprintf("%+v", v)))
	}
}

// bare takes the addresses out of a text, because they are others each time.
func bare(text string) string {
	all := ""
	for {
		before, after, ok := strings.Cut(text, "0x")
		all += before
		if !ok {
			return all
		}
		all += "0x"
		text = strings.TrimLeft(after, "0123456789abcdef")
	}
}

// All takes notes of all values.
func (s *State) All(list ...any) {
	s.I(len(list))
	for _, v := range list {
		s.A(v)
	}
}

// Short takes notes of all values, but not of their types, as one text.
func (s *State) Short(list ...any) {
	var all State
	all.All(list...)
	text := ""
	for _, n := range all.Notes {
		switch n.Kind {
		case 0:
			text += strconv.Itoa(n.Int) + " "
		case 1:
			text += strconv.Itoa(int(n.Float*10)) + " "
		case 2:
			text += n.Text + " "
		case 3:
			if n.Bool {
				text += "yes "
			} else {
				text += "no "
			}
		}
	}
	s.T(text)
}

// Told turns what Say gives into one text.
func Told(text string, n int) string { return text + ":" + strconv.Itoa(n) }
