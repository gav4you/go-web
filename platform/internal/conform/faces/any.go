package faces

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

type (
	point struct{ X, Y int }
	small int8
	pair  struct {
		Key   string
		Value any
	}
	empty struct{}
)

func (p point) String() string { return "(" + strconv.Itoa(p.X) + "," + strconv.Itoa(p.Y) + ")" }

// describe is what a program does without fmt.
func describe(v any) string {
	switch v := v.(type) {
	case nil:
		return "nil"
	case bool:
		if v {
			return "yes"
		}
		return "no"
	case int, int64, uint8:
		if n, ok := v.(int); ok {
			return "int " + strconv.Itoa(n)
		}
		if n, ok := v.(int64); ok {
			return "int64 " + strconv.Itoa(int(n))
		}
		return "byte " + strconv.Itoa(int(v.(byte)))
	case string:
		return `"` + v + `"`
	case []any:
		var parts []string
		for _, e := range v {
			parts = append(parts, describe(e))
		}
		return "[" + strings.Join(parts, " ") + "]"
	case map[string]any:
		return "map of " + strconv.Itoa(len(v)) + " with " + describe(v["a"])
	case error:
		return "error " + v.Error()
	case stringer:
		return "text " + v.String()
	case func() string:
		return "calls " + v()
	case *point:
		v.X++ // never here, because it has a String method, too
		return "never"
	case pair:
		v.Key += "!"
		return v.Key + ": " + describe(v.Value)
	case *any:
		return "pointer to any"
	default:
		if _, ok := v.(interface{ Unwrap() error }); ok {
			return "wraps"
		}
		return "something else"
	}
}

// Values puts values of all types into variables, lists, tables and fields.
func Values(s *conform.State, b *web.Browser, e web.Event) {
	const big = 1 << 40
	p := &point{1, 2}
	list := []any{nil, true, 5, int64(big), byte(200), "text", 'x', 1.5, float32(0.1), small(-3), point{3, 4}, p, pair{"k", p},
		[]any{1, "two", []any{nil}}, map[string]any{"a": pair{"in", 3}, "b": nil}, errors.New("wrong"), func() string { return "me" },
		empty{}, [2]any{1, nil}, []int(nil), (*point)(nil), "a" + "b", big, big / 2.0, len("abc"), 1 << 3, -0.0, uint64(1<<64 - 1), !true}
	for i, v := range list {
		if i != 20 { // a String method without a receiver would stop the page
			s.Text(describe(v))
		}
	}
	p.X = 50
	s.Text(describe(list[11]), describe(list[12]))
	s.Keep(list[:16]...)
	s.Keep(list[17:]...)
	s.Keep()
	s.Keep(list[:5], list[10:12])
	s.Keep(any(list[2]), list[2] == 5, list[2] == int8(5), list[1] == true, list[0] == nil, any(nil) == nil, list[21] == "ab")

	// Values that are equal, and have the same type.
	n := 5
	var x any = n
	s.Bool(x == n, x == 5, x == 5.0, x == int64(5), x == small(5), any(n) == x, x != "5", 5 == x)
	x = point{1, 2}
	s.Bool(x == point{1, 2}, x == any(point{1, 2}), x == *p, x == any(p), point{1, 2} == x)
	x = [2]any{1, "a"}
	y := x.([2]any)
	s.Bool(x == [2]any{1, "a"}, x == [2]any{1, "b"}, x == y)
	y[1] = "b"
	s.Bool(x == y, x == [2]any{y[0], "a"})
	s.Bool(pair{"a", 1} == pair{"a", 1}, pair{"a", 1} == pair{"a", int8(1)}, pair{"a", p} == pair{"a", p})

	// A switch compares, too.
	for _, v := range []any{1, 1.0, "1", nil, '1', point{}, true, small(1)} {
		switch v {
		case 1:
			s.Int(1)
		case "1", '1':
			s.Int(2)
		case nil:
			s.Int(3)
		case point{}:
			s.Int(4)
		case len(list) > 3:
			s.Int(5)
		default:
			s.Int(6)
		}
	}

	// Lists and tables hold what was put in, not the variable.
	where := point{1, 1}
	table := map[string]any{"value": where, "pointer": &where, "list": []int{1}}
	many := append([]any{where}, where, &where)
	array := [3]any{where, where}
	where.X = 9
	array[2] = where
	table["list"].([]int)[0]++
	s.Text(describe(table["value"]), describe(table["pointer"]), describe(many[1]), describe(many[2]), describe(array[0]), describe(array[2]))
	s.Int(table["list"].([]int)[0], len(table), len(many))
	other := array
	other[0] = "new"
	_, isPoint := array[0].(point)
	s.Bool(isPoint, table["missing"] == nil)
	for _, v := range many {
		if p, ok := v.(point); ok {
			p.X = 100
		} else if p, ok := v.(*point); ok {
			p.X = 200
		}
	}
	s.Int(where.X, many[0].(point).X)
	s.Keep(table["value"], table["pointer"], many, array)
	copy(many, list[4:6])
	s.Keep(many...)
	delete(table, "value")
	_, still := table["value"]
	s.Bool(still)
	clear(many)
	s.Bool(many[0] == nil, len(many) == 3)

	// Pointers to variables of an interface type, in structs and functions.
	box := &pair{Value: where}
	set := func(v any) (old any) { old, box.Value = box.Value, v; return }
	s.Text(describe(set(4)), describe(set(nil)), describe(set(box)), describe(box.Value == any(box)))
	first, rest := box.Value.(*pair)
	s.Bool(first == box, rest)
	var numbers []any
	for i := range 3 {
		numbers = append(numbers, i, func() any { return i })
	}
	for _, v := range numbers {
		if f, ok := v.(func() any); ok {
			v = f()
		}
		s.Keep(v)
	}
}

// Switches leaves type switches in every way.
func Switches(s *conform.State, b *web.Browser, e web.Event) {
	things := []any{1, "a", nil, 2.5, point{1, 2}, &point{3, 4}, []string{"x"}, errDivide, true, square{3}, meters(4), 'r', num(6)}
	kind := func(v any) (what string, size int) {
		switch v := v.(type) {
		case int:
			return "int", v
		case string:
			size = len(v)
		case point, *point:
			what = "point"
			if _, ok := v.(*point); ok {
				what += "er"
			}
		case error:
			what, size = v.Error(), 1
		case conform.Shape:
			what, size = v.Name(), v.Area()
		case expr:
			size, _ = v.eval(nil)
		case nil:
			what = "nil"
			_ = v == nil
		default:
			what = "other"
		}
		return what + ".", size + 1
	}
	for _, v := range things {
		what, size := kind(v)
		s.Text(what)
		s.Int(size)
	}

	// Without a variable, with one that is computed first, and inside of loops.
	count := 0
	next := func() any { count++; return things[count%len(things)] }
outer:
	for i := 0; i < 20; i++ {
		switch v := next(); w := v.(type) {
		case string:
			continue
		case nil:
			for {
				break outer
			}
		case float64, bool:
			if w == true || w == 2.5 {
				break
			}
			s.Text("never")
		case interface{ String() string }:
			s.Text(w.String())
			if i > 4 {
				continue outer
			}
			fallsOut := func() string { return w.String() + "!" }
			s.Text(fallsOut())
		}
		s.Int(i)
		if count == 1 {
			count = 2
		}
	}
	s.Int(count)
	switch next().(type) {
	}
	switch next(); {
	case count > 100:
	default:
		s.Int(count)
	}
	switch x := any(count).(type) {
	default:
		s.Text("default first")
	case int:
		x++
		s.Int(x, count)
	}
	switch any(point{}).(type) {
	case conform.Shape, stringer:
		s.Text("one of two")
	}

	// Each case has a variable of its own, and a struct in it is a copy.
	var v any = point{1, 1}
	var held []func() int
	for range 3 {
		switch p := v.(type) {
		case point:
			p.X *= 2
			held = append(held, func() int { p.X++; return p.X })
			v = p
		}
	}
	for _, f := range held {
		s.Int(f(), f())
	}
	s.Keep(v)
	if p, ok := v.(point); ok && p.X > 1 {
		p.X = 0
		s.Int(p.X)
	} else if q, ok := v.(*point); ok {
		q.X = 1
	}
	s.Int(v.(point).X, v.(interface{ String() string }).(point).Y)

	// An assertion that fails gives the zero value.
	a, ok := v.(square)
	s.Int(a.Side)
	c, ok2 := v.(*point)
	d, ok3 := v.([2]int)
	f, ok4 := v.(conform.Shape)
	_, ok5 := v.(error)
	s.Bool(ok, ok2, ok3, ok4, ok5, c == nil, f == nil)
	s.Int(d[0], len(d))
	var g, h any = 1, "x"
	g, h = h, g
	i, isInt := h.(int)
	var isText bool
	_, isText = g.(string)
	s.Int(i)
	s.Bool(isInt, isText)
	table := map[string]int{}
	table["a"], isInt = h.(int)
	s.Int(table["a"])
	s.Bool(isInt)
}

// status is an error that says itself what it is.
type status int

func (c status) Error() string { return "status " + strconv.Itoa(int(c)) }
func (c status) Is(target error) bool {
	return target == errDivide && c == 500 || target == io.EOF && c == 0
}

type wrapper struct {
	text string
	list []error
}

func (w wrapper) Error() string   { return w.text }
func (w wrapper) Unwrap() []error { return w.list }

type temporary interface{ Temporary() bool }

func (c status) Temporary() bool { return c >= 500 }

// Errors makes, wraps and finds them.
func Errors(s *conform.State, b *web.Browser, e web.Event) {
	_, number := strconv.Atoi("12x")
	_, far := strconv.Atoi("99999999999999999999")
	var into struct{ A int }
	broken := json.Unmarshal([]byte(`{"A": "text"}`), &into)
	cut := json.Unmarshal([]byte(`{"A": `), &into)
	twice := errors.New("division by zero")
	all := []error{nil, errDivide, twice, unknown{"x"}, unknown{"y"}, &failed{num(1), errDivide}, &failed{num(1), &failed{num(2), status(500)}},
		status(500), status(0), errors.Join(nil, unknown{"x"}, nil, status(404)), errors.Join(nil, nil), wrapper{"two", []error{number, io.EOF}},
		number, far, broken, cut, io.EOF, wrapper{"nothing", nil}, &failed{in: name("x"), err: errors.Join(errDivide, far)}}
	for i, err := range all {
		if err == nil {
			s.Int(i)
			continue
		}
		s.Bool(err == errDivide)
		for _, target := range []error{nil, errDivide, unknown{"x"}, status(500), io.EOF, strconv.ErrSyntax, strconv.ErrRange, errors.ErrUnsupported} {
			s.Bool(errors.Is(err, target))
		}
		var u unknown
		var f *failed
		var c status
		var t temporary
		var n *strconv.NumError
		var j *json.UnmarshalTypeError
		var y *json.SyntaxError
		s.Bool(errors.As(err, &u), errors.As(err, &f), errors.As(err, &c), errors.As(err, &t), errors.As(err, &n), errors.As(err, &j), errors.As(err, &y))
		s.Text(u.name)
		s.Int(int(c))
		if f != nil {
			s.Text(f.in.String())
		}
		if t != nil {
			s.Bool(t.Temporary())
		}
		if n != nil {
			s.Text(n.Func, n.Num, n.Err.Error())
			s.Bool(n.Err == strconv.ErrSyntax)
		}
		if j == nil && y == nil { // the texts of these are other ones in a page
			s.Text(err.Error())
		}
		if c, ok := errors.AsType[status](err); ok {
			s.Int(int(c) + 1)
		}
		s.Bool(errors.Unwrap(err) == nil, errors.Unwrap(err) == errDivide)
	}
	s.Bool(errors.Is(nil, nil), errors.Is(nil, errDivide), errDivide == twice)

	// A function that returns a nil pointer as an error returns one that isn't nil.
	check := func(n int) error {
		var f *failed
		if n > 1 {
			f = &failed{num(n), errDivide}
		}
		return f
	}
	s.Bool(check(1) == nil, check(1) == (*failed)(nil), check(2) == nil)
	try := func(n int) (_ int, err error) {
		if n == 0 {
			return
		}
		if err = check(n); n > 2 {
			return n, unknown{"n"}
		}
		return n, err
	}
	for n := range 4 {
		v, err := try(n)
		s.Int(v)
		s.Bool(err != nil)
		if err == (unknown{"n"}) {
			s.Text(err.Error())
		}
	}
}

// Leaves leaves values of types that only this package knows. Code in another
// module asks them for their methods.
func Leaves(s *conform.State, b *web.Browser, e web.Event) {
	s.Any = []any{point{7, 8}, &point{9, 10}, num(4), &binary{'+', num(1), name("x")}, nil, knot{}, []point{{1, 2}}, &lid{5}, lid{6}}
}

// lid has methods that nothing in this package asks for.
type lid struct{ n int }

func (l *lid) Open() int   { l.n++; return l.n }
func (l lid) Close(by int) { l.n -= by }

// Types in functions can have the same name, and are not the same.
func local1(v any) (any, bool) {
	type thing struct{ N int }
	t, ok := v.(thing)
	return thing{t.N + 1}, ok
}

func local2(v any) (any, bool) {
	type thing struct{ N int }
	t, ok := v.(thing)
	return thing{t.N + 10}, ok
}

// tag has a method called mark, as conform.Tag has, but it is another one.
type tag string

func (t tag) mark() string { return "own " + string(t) }

type marked interface{ mark() string }

type screen interface{ SetText(id, text string) }

// Meanings compares types that look the same.
func Meanings(s *conform.State, b *web.Browser, e web.Event) {
	one, _ := local1(nil)
	two, _ := local2(nil)
	for _, v := range []any{one, two, struct{ N int }{1}, nil} {
		a, was1 := local1(v)
		c, was2 := local2(v)
		s.Bool(was1, was2, a == one, a == c, v == one)
	}
	for _, v := range []any{tag("a"), conform.Tag{Text: "b"}, &conform.Tag{Text: "c"}, "d"} {
		_, own := v.(marked)
		_, theirs := v.(conform.Marked)
		s.Bool(own, theirs)
		s.Text(conform.Mark(v))
	}

	// The same types, written in different ways.
	type same = map[string][]struct{ A, B int }
	var v any = map[string][]struct{ A, B int }{"x": {{1, 2}}}
	m, ok := v.(same)
	s.Bool(ok)
	s.Int(m["x"][0].B)
	_, ok = v.(map[string][]struct{ A, C int })
	_, ok2 := any([]interface{}{1}).([]any)
	_, ok3 := any([]byte("a")).([]uint8)
	_, ok4 := any('a').(int32)
	_, ok5 := any(func(a, b int) (c string) { return "" }).(func(int, int) string)
	_, ok6 := any(struct {
		A int `json:"a"`
	}{}).(struct{ A int })
	s.Bool(ok, ok2, ok3, ok4, ok5, ok6)

	// The browser itself, as a test would replace it.
	var to screen = b
	to.SetText("out", "through an interface")
	_, ok = to.(interface{ Fetch(string, string, int) })
	s.Bool(to == screen(b), ok)
	show := to.SetText
	show("out", "as a function")
}
