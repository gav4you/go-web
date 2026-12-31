//go:build goweb

// Package fmt is what page code gets for package fmt of the standard library. It goes the
// same way as Go's own code, see ../LICENSE, with two differences. It puts texts together
// instead of bytes. And what Go finds out by reflection, the class of a value knows here,
// see the wishes $kind and $parts in ../../interfaces.go.
//
// A page gets only the functions that it needs. What a constant format says is translated
// when the page is built, see ../../print.go. When the type of a value only shows later,
// there is told for a type with a method that prints it, and show for the verb v without
// flags. Everything else goes through a printer, pp.
package fmt

type State interface {
	Write(b []byte) (n int, err error)
	Width() (wid int, ok bool)
	Precision() (prec int, ok bool)
	Flag(c int) bool
}

type Formatter interface{ Format(f State, verb rune) }
type Stringer interface{ String() string }
type GoStringer interface{ GoString() string }

// The kinds of types, as kindNumber in interfaces.go gives them.
const (
	aBool = iota + 1
	anInt
	aUint
	aFloat32
	aFloat64
	aString
	aFunc // or a channel, which looks the same
	aPointer
	aStruct
	anArray
	aSlice
	aMap
	aByteArray
	aByteSlice
	aComplex64
	aComplex128
)

// kindOf gives the kind of the type of x.
func kindOf(x any) int32

// partsOf gives what is in x: the fields of a struct, the elements of a list, or the keys
// and elements of a map, each key before its element and in order. It only looks at the next
// one when it is asked for that. So like in Go, a method that prints one part can change
// those that come after it, in a list or behind a pointer.
func partsOf(x any) func(yield func(i int, part any) bool)

// leadsTo gives what the pointer x leads to if that has parts, and nil otherwise.
func leadsTo(x any) any

// accessTo says whether another package could use field i of the struct x.
func accessTo(x any, i int) int32

const (
	open     = iota
	embedded // no: the field is embedded, and its type isn't exported. But it could use what is in it
	hidden   // no
)

// The value in x, for some kinds.
func asInt(x any) int64
func asFloat(x any) float64
func asComplex(x any) complex128
func asText(x any) string
func asBytes(x any) []byte
func word(x any) string       // of a bool or an integer
func isNilPointer(x any) bool // and false for other kinds
func addressOf(x any) int64   // 0 for nil

// float writes x as short as possible, and f32 gives the shortest number that is the
// same as x in a float32.
func float(x float64) string
func f32(x float64) float64

// twofold does the same for a complex number, and small says that its parts are float32.
func twofold(z complex128, small bool) string

// try calls f. how says what happened. It lets everything pass that f panics with if
// again is set.
func try(f func() string, again bool) (s string, value any, how int32)

const (
	fine     = iota
	broken   // f panicked, and s is what is printed for that
	panicked // f panicked with value
)

// show prints x with the verb v and no flags, and label gives the names of fields for %+v.
// A method of x gets verb.
func show(x any, verb rune, label func(x any, i int) string) string {
	if x == nil {
		return none(verb)
	}
	return plain(x, verb, label, false, open, false)
}

func none(verb rune) string {
	if verb == 'v' {
		return "<nil>"
	}
	return "%!" + string(verb) + "(<nil>)"
}

// fieldName gives the name of field i of the struct x.
func fieldName(x any, i int) string

// plain prints x, which is not nil. deep is set for what is inside something else, and
// access says whether another package could use that.
func plain(x any, verb rune, label func(x any, i int) string, deep bool, access int32, again bool) string {
	if access == open {
		s, ok := own(x, verb, label != nil, again, func(x any) string {
			return plain(x, 'v', nil, false, open, true)
		})
		if ok {
			return s
		}
	}
	kind := kindOf(x)
	if complexes() {
		if kind > aByteSlice {
			return twofold(asComplex(x), kind == aComplex64)
		}
	}
	switch kind {
	case aBool, anInt, aUint:
		return word(x)
	case aFloat32:
		return float(f32(asFloat(x)))
	case aFloat64:
		return float(asFloat(x))
	case aString:
		return asText(x)
	case aFunc, aPointer:
		at := addressOf(x)
		if at == 0 {
			return "<nil>"
		}
		if !deep && kind == aPointer {
			if to := leadsTo(x); to != nil {
				return "&" + plain(to, verb, label, true, access, again)
			}
		}
		return "0x" + based(at, 16)
	}
	s := ""
	for i, y := range partsOf(x) {
		if i > 0 {
			if kind == aMap && i%2 == 1 {
				s += ":"
			} else {
				s += " "
			}
		}
		inner := access
		if kind == aStruct {
			if label != nil {
				s += label(x, i) + ":"
			}
			if access != hidden {
				inner = accessTo(x, i)
			}
		} else if access != open {
			inner = hidden
		}
		if y == nil {
			s += "<nil>"
		} else {
			s += plain(y, verb, label, true, inner, again)
		}
	}
	switch kind {
	case aStruct:
		return "{" + s + "}"
	case aMap:
		return "map[" + s + "]"
	}
	return "[" + s + "]"
}

// told prints x, which is nil or has a method for that.
func told(x any, verb rune) string {
	if x == nil {
		return none(verb)
	}
	s, _ := own(x, verb, false, false, simple)
	return s
}

// simple prints what a method panicked with.
func simple(x any) string {
	if throws() {
		return plain(x, 'v', nil, false, open, true)
	} else { // it is a text, an integer or a bool, or has a method that prints it
		if s, ok := own(x, 'v', false, true, simple); ok {
			return s
		}
		return word(x)
	}
}

// throws reports whether the page panics with anything else than simple names, formats
// whether it has a method Format, and complexes whether it has complex numbers. All are
// known when a page is built, and then it only gets one side of the if. See facts in
// ../../print.go.
func throws() bool
func formats() bool
func complexes() bool

// own prints x with a method that it has for that, if there is one. again is set for a
// value that a method panicked with, and rest prints such a value.
func own(x any, verb rune, names, again bool, rest func(x any) string) (string, bool) {
	if verb == 'w' {
		verb = 'v'
	}
	if formats() {
		if y, ok := x.(Formatter); ok {
			p := &pp{w: -1, p: -1}
			if names {
				p.f = plusV
			}
			s, _ := call(x, verb, "Format", again, rest, func() string {
				y.Format(p, verb)
				return ""
			})
			return p.buf + s, true
		}
	}
	switch y := x.(type) {
	case error:
		s, _ := call(x, verb, "Error", again, rest, y.Error)
		return s, true
	case Stringer:
		s, _ := call(x, verb, "String", again, rest, y.String)
		return s, true
	}
	return "", false
}

// call calls a method of x. If it panics, call gives what is printed for that, and false.
func call(x any, verb rune, method string, again bool, rest func(x any) string, f func() string) (string, bool) {
	missing := isNilPointer(x)
	s, value, how := try(f, again && !missing)
	if how == fine {
		return s, true
	}
	if missing {
		return "<nil>", false
	}
	if how == panicked {
		s = rest(value)
	}
	return "%!" + string(verb) + "(PANIC=" + method + " method: " + s + ")", false
}

func Sprint(a ...any) string {
	s := ""
	texts := false
	for i, x := range a {
		text := x != nil && kindOf(x) == aString
		if i > 0 && !text && !texts {
			s += " "
		}
		s += show(x, 'v', nil)
		texts = text
	}
	return s
}

func Sprintln(a ...any) string {
	s := ""
	for i, x := range a {
		if i > 0 {
			s += " "
		}
		s += show(x, 'v', nil)
	}
	return s + "\n"
}

// out writes to the browser's console, and printed also says how many bytes that were.
func out(s string)

func printed(s string) (int, error) {
	out(s)
	return len(s), nil
}

func Print(a ...any) (n int, err error)                 { return printed(Sprint(a...)) }
func Println(a ...any) (n int, err error)               { return printed(Sprintln(a...)) }
func Printf(format string, a ...any) (n int, err error) { return printed(Sprintf(format, a...)) }

type writer interface {
	Write(p []byte) (n int, err error)
}

func write(w writer, s string) (n int, err error) { return w.Write([]byte(s)) }

func Fprint(w writer, a ...any) (n int, err error)   { return write(w, Sprint(a...)) }
func Fprintln(w writer, a ...any) (n int, err error) { return write(w, Sprintln(a...)) }
func Fprintf(w writer, format string, a ...any) (n int, err error) {
	return write(w, Sprintf(format, a...))
}

func Append(b []byte, a ...any) []byte                 { return append(b, Sprint(a...)...) }
func Appendln(b []byte, a ...any) []byte               { return append(b, Sprintln(a...)...) }
func Appendf(b []byte, format string, a ...any) []byte { return append(b, Sprintf(format, a...)...) }
