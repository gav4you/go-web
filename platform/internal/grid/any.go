package main

import (
	"fmt"
	"slices"
	"strings"
)

// kind is a type whose values the functions below put into interfaces.
type kind struct {
	name         string
	value, other string // two values
	change       string // changes the variable w, or what it leads to
	incomparable bool
	steps        int // how many things happen in a row, see changes
}

var kinds = []kind{
	{name: "bool", value: "true", other: "false", change: "w = !w"},
	{name: "int", value: "1", other: "1<<60", change: "w++"},
	{name: "int8", value: "1", other: "2", change: "w++"},
	{name: "Num", value: "1", other: "3", change: "w++"},
	{name: "int16", value: "1", other: "2", change: "w++"},
	{name: "int32", value: "1", other: "'a'", change: "w++"},
	{name: "int64", value: "1", other: "1<<60", change: "w++"},
	{name: "uint8", value: "1", other: "2", change: "w++"},
	{name: "uint16", value: "1", other: "2", change: "w++"},
	{name: "uint32", value: "1", other: "2", change: "w++"},
	{name: "Word", value: "1", other: "2", change: "w++"},
	{name: "uint64", value: "1", other: "1<<63", change: "w++"},
	{name: "uint", value: "1", other: "2", change: "w++"},
	{name: "Long", value: "1", other: "1<<63", change: "w++"},
	{name: "uintptr", value: "1", other: "1<<63", change: "w++"},
	{name: "float64", value: "1.5", other: "0", change: "w++"},
	{name: "float32", value: "0.1", other: "1", change: "w++"},
	{name: "Deg", value: "1", other: "2", change: "w++"},
	{name: "complex128", value: "1 + 2i", other: "0", change: "w++"},
	{name: "complex64", value: "0.1i", other: "1", change: "w *= 2i"},
	{name: "Wave", value: "1i", other: "2", change: "w += 1i"},
	{name: "string", steps: 2, value: `"a"`, other: `"1"`, change: `w += "x"`},
	{name: "Tag", value: `"a"`, other: `"b"`, change: `w += "x"`},
	{name: "Pair", steps: 3, value: `Pair{1, "a"}`, other: `Pair{Y: "b"}`, change: "w.X++"},
	{name: "*Pair", steps: 2, value: `&Pair{1, "a"}`, other: "nil", change: "w.X++"},
	{name: "struct{ X int; Y string }", steps: 2, value: `struct{ X int; Y string }{1, "a"}`, other: `struct{ X int; Y string }{}`, change: "w.X++"},
	{name: "Loose", steps: 3, value: "Loose{1, []int{1}}", other: "Loose{X: 2}", change: "w.X++\nw.L[0]++", incomparable: true},
	{name: "None", value: "None{}", other: "None{}"},
	{name: "[2]int", value: "[2]int{2, 3}", other: "[2]int{}", change: "w[0]++"},
	{name: "Few", steps: 3, value: "Few{2, 3}", other: "Few{}", change: "w[1]++"},
	{name: "[1]any", steps: 3, value: "[1]any{1}", other: `[1]any{[]int{1}}`, change: `w[0] = "x"`},
	{name: "[]int", steps: 2, value: "[]int{1}", other: "nil", change: "w[0]++", incomparable: true},
	{name: "Names", steps: 2, value: `Names{"a"}`, other: "nil", change: `w[0] += "x"`, incomparable: true},
	{name: "[]any", steps: 2, value: "[]any{1, nil}", other: "nil", change: `w[0] = "x"`, incomparable: true},
	{name: "[]byte", value: `[]byte("a")`, other: "nil", change: "w[0]++", incomparable: true},
	{name: "map[string]int", steps: 2, value: `map[string]int{"a": 1}`, other: "nil", change: `w["a"]++`, incomparable: true},
	{name: "Table", value: `Table{"a": 1}`, other: "nil", change: `w["a"]++`, incomparable: true},
	{name: "map[string]any", value: `map[string]any{"a": 1}`, other: `map[string]any{}`, change: `w["a"] = "x"`, incomparable: true},
	{name: "func()", value: "func() {}", other: "nil", incomparable: true},
	{name: "Make", value: "func(n int) int { return n + 1 }", other: "func(n int) int { return n }", incomparable: true},
	{name: "Boxed", steps: 3, value: `Boxed{In: 1, Two: [2]any{"a"}}`, other: "Boxed{In: []int{1}}", change: "w.In = 2\nw.Two[1] = 3"},
	{name: "Outer", steps: 3, value: `Outer{Pair{2, "b"}, 1.5}`, other: "Outer{}", change: "w.X++\nw.Z++"},
	{name: "Inner", steps: 2, value: `Inner{&Pair{3, "c"}}`, other: "Inner{}", change: "w.X++"},
	{name: "Shell", steps: 3, value: "Shell{Num(4)}", other: "Shell{}", change: "w.Shape = nil"},
	{name: "*strconv.NumError", value: `&strconv.NumError{Func: "F", Num: "n", Err: strconv.ErrSyntax}`, other: `&strconv.NumError{Func: "G", Num: "m", Err: Tag("a")}`, change: `w.Num += "x"`},
}

// Interfaces that values are asked for, from others.
var faces = []string{"Shape", "Sayer", "Both", "Mover", "Quiet", "error", "any", "interface{ Area() int }", "interface{ Move(int) int; error }", "interface{ String() string }", "interface{ quiet() int }", "interface{ Unwrap() error }", "interface{ Unwrap() []error }", "interface{ Area() }"}

func listAny() {
	add("eq", []string{"x", "Any", "y", "Any"}, `s.B(x == y)`)
	add("ne", []string{"x", "Any", "y", "Any"}, `s.B(x != y)`)
	add("nil", []string{"x", "Any"}, "s.B(x == nil)\ns.B(nil != x)\ns.A(x)")
	some := []string{"x", "Some", "y", "Some"}
	addEach("inside", some, []string{
		`s.B(Boxed{In: x, Two: [2]any{y}} == Boxed{In: y, Two: [2]any{x}})`,
		`s.B(Boxed{In: x, Two: [2]any{y, y}} != Boxed{In: x, Two: [2]any{y, x}})`,
		`s.B([2]any{x, y} == [2]any{y, x})`,
		`type pair struct {
			A any
			B int
			C any
			D string
		}
		s.B(pair{x, 1, y, "a"} == pair{x, 1, x, "a"})
		s.B(pair{x, 1, y, "a"} == pair{y, 2, x, "b"})`,
		`s.B(any([1]any{x}) == any([1]any{y}))`,
		`switch x {
		case y:
			s.I(1)
		case nil, 1:
			s.I(2)
		case "a", Tag("a"), Pair{1, "a"}, [1]any{1}:
			s.I(3)
		default:
			s.I(4)
		}`,
		`switch y := y; x {
		case nil:
			s.I(1)
		case y:
			if y != nil {
				break
			}
			s.I(2)
		case 1.0:
			s.I(3)
			fallthrough
		default:
			s.I(4)
		}`,
	})
	add("panic", []string{"x", "Any"}, `panic(x)`)

	var all, broken strings.Builder
	for i, k := range kinds {
		name := fmt.Sprintf("%02d", i)
		word := func(body string) string {
			return strings.NewReplacer("TYPE", k.name, "VALUE", k.value, "OTHER", k.other, "CHANGE", k.change).Replace(body)
		}
		add("is_"+name, []string{"x", "Any"}, word(`
			_, ok := x.(TYPE)
			s.B(ok)
			v, ok := x.(TYPE)
			s.B(ok)
			s.A(v)
			s.A(x.(TYPE))`))
		add("places_"+name, []string{"i", "2"}, word(places))
		if !k.incomparable {
			add("with_"+name, []string{"x", "Any"}, word(`
				var v TYPE = VALUE
				s.B(x == v)
				s.B(v != x)
				switch x {
				case v:
					s.I(1)
				default:
					s.I(2)
				}
				switch v {
				case x:
					s.I(1)
				default:
					s.I(2)
				}`))
		}
		steps := []string{"i", "18", "j", "18", "k", "18"}[:2*k.steps]
		body := strings.Replace(word(changes), "STEPS", strings.Join([]string{"i", "j", "k"}[:k.steps], ", "), 1)
		if k.steps > 0 {
			add("changes_"+name, steps, strings.Replace(body, "POINTERS", "", 1))
		}
		if strings.Contains(k.change, "w.") && k.name[0] != '*' {
			// Another way to a struct makes the translator keep it in one place.
			steps = slices.Clone(steps)
			for i := 1; i < len(steps); i += 2 {
				steps[i] = "22"
			}
			body = strings.Replace(body, "// POINTER", "p := &v\n", 1)
			add("changes_pointer_"+name, steps, strings.Replace(body, "POINTERS", word(pointers), 1))
		}
		fmt.Fprintf(&all, "case %s:\ns.I(%d)\ns.A(v)\n", k.name, i)
		fmt.Fprintf(&broken, "case %s:\nif i == 0 {\nbreak\n}\ns.I(%d)\ns.A(v)\n", k.name, i)
	}
	add("switch", []string{"x", "Any"}, "switch v := x.(type) {\n"+all.String()+"case nil:\ns.B(v == nil)\ndefault:\ns.I(-1)\ns.A(v)\n}")
	add("switch_break", []string{"x", "Any", "i", "2"}, "again:\nswitch v := x.(type) {\ndefault:\ns.I(-1)\ncase nil:\nif i == 1 {\nbreak again\n}\ns.I(-2)\n"+broken.String()+"}\ns.T(\"end\")")
	add("switch_lists", []string{"x", "Any"}, `
		switch v := x.(type) {
		case int, Num, string:
			s.A(v)
			s.I(1)
		case Pair, *Pair, nil:
			s.A(v)
			s.I(2)
		case Shape:
			s.I(v.Area())
			s.I(3)
		case error, interface{ String() string }:
			s.A(v)
			s.I(4)
		case []int, map[string]int, func():
			s.B(v == nil)
			s.I(5)
		}
		switch x.(type) {
		case any:
			s.I(6)
		}
		switch v := x; x := v.(type) {
		case bool, float64, chan int, *int:
			s.B(x == v)
		case complex128, <-chan int:
			s.T("never")
		}`)
	for i, to := range faces {
		name := fmt.Sprintf("%02d", i)
		add("face_"+name, []string{"x", "Any"}, strings.ReplaceAll(`
			_, ok := x.(TYPE)
			s.B(ok)
			v, ok := x.(TYPE)
			s.B(ok)
			s.B(v == nil)
			s.A(v)
			switch v := x.(type) {
			case TYPE:
				s.A(v)
			}
			s.A(x.(TYPE))`, "TYPE", to))
		add("face_shape_"+name, []string{"x", "Shapes"}, strings.ReplaceAll(`
			v, ok := x.(TYPE)
			s.B(ok)
			s.A(v)
			s.A(x.(TYPE))`, "TYPE", to))
	}
	addEach("methods", []string{"x", "Shapes"}, []string{
		`s.I(x.Area())`,
		`f := x.Area
		s.I(1)
		s.I(f())
		s.I(f())`,
		`s.I(Shape.Area(x))`,
		`f := Shape.Area
		s.I(f(x))`,
		`s.I(x.(Mover).Move(2))
		s.I(x.Area())
		s.I(x.(Mover).Move(3))
		s.A(x)`,
		`f := x.(Mover).Move
		s.I(f(1) + f(2))
		s.A(x)`,
		`s.T(Told(x.(Sayer).Say()))
		s.T(Told(x.(Both).Say(1, 2)))
		s.T(Told(x.(Both).Say([]int{1, 2, 3}...)))
		s.I(x.Area())
		s.A(x)`,
		`f := x.(Both).Say
		s.T(Told(f(4)))
		s.T(Told(Sayer.Say(x.(Sayer), 5)))
		s.A(x)`,
		`s.I(Shell{x}.Area())
		s.I((&Shell{Shell{x}}).Area())
		f := Shell{x}.Area
		s.I(f())
		s.I(Shell.Area(Shell{x}))
		s.I((*Shell).Area(&Shell{x}))`,
		`var d interface{ Area() int } = x
		s.I(d.Area())
		x = d
		s.B(x == d)`,
	})
	// Go looks at the arguments before it notices that nothing is there.
	addEach("nothing", []string{"i", "3"}, []string{
		`var x Mover
		if i == 1 {
			x = (*Pair)(nil)
		} else if i == 2 {
			x = &Pair{}
		}
		say := func(n int) int { s.I(n); return n }
		s.I(x.Move(say(5)))`,
		`var x Sayer
		say := func(n int) int { s.I(n); return n }
		if i == 1 {
			x = Pair{}
		}
		if i == 2 {
			x = Inner{}
		}
		s.T(Told(x.Say(say(5), say(6))))`,
		`var x error
		if i == 1 {
			x = (*Boxed)(nil)
		}
		if i == 2 {
			x = (*strconv.NumError)(nil)
		}
		s.T(x.Error())`,
	})

	mistakes := []string{"x", "Errors", "y", "Errors"}
	add("errors_is", mistakes, `
		s.B(errors.Is(x, y))
		s.B(x == y)`)
	add("errors_join", mistakes, `
		err := errors.Join(x, y)
		s.A(err)
		s.B(err == nil)
		s.B(errors.Is(err, x))
		s.B(errors.Is(err, y))
		s.B(errors.Is(err, io.EOF))
		if l, ok := err.(interface{ Unwrap() []error }); ok {
			s.I(len(l.Unwrap()))
		}`)
	add("errors_unwrap", []string{"x", "Errors"}, `
		for range 4 {
			x = errors.Unwrap(x)
			s.A(x)
		}`)
	add("errors_copies", []string{"x", "Errors"}, `
		a, _ := errors.AsType[Loose](x)
		a.X++
		s.A(a)
		var b Loose
		s.B(errors.As(x, &b))
		b.X += 2
		s.A(b)
		if c, ok := errors.AsType[Outer](x); ok {
			c.X++
			c.Pair.Y = "changed"
			s.A(c)
		}
		s.A(x)`)
	// Here nothing but errors.As gives the variable a value.
	add("errors_large", []string{"i", "7"}, `
		var x error = Long([]uint64{0, 2, 1<<53 - 1, 1 << 53, 1<<53 + 1, 1 << 63, 1<<64 - 1}[i])
		var to Long
		s.B(errors.As(x, &to))
		s.I(int(to + 1))
		s.I(int(to * 3))
		s.I(int(to - 5))
		s.B(to > 1)`)
	for i, to := range []string{"Tag", "Long", "Loose", "Outer", "Shell", "*Boxed", "*strconv.NumError", "error", "Shape", "interface{ Unwrap() []error }", "Mover", "interface{ Is(error) bool }"} {
		add(fmt.Sprintf("errors_as_%02d", i), []string{"x", "Errors"}, strings.ReplaceAll(`
			var to TYPE
			s.B(errors.As(x, &to))
			s.A(to)
			var box struct{ In struct{ A, To TYPE } }
			s.B(errors.As(x, &box.In.To))
			s.A(box.In.A)
			s.A(box.In.To)
			type wanted = TYPE
			if to, ok := errors.AsType[TYPEE](x); ok {
				s.A(to)
			}`, "TYPEE", "wantedE"), to)
		f := &fns[len(fns)-1]
		if strings.HasPrefix(to, "interface") || to == "Shape" || to == "Mover" { // they are no errors by themselves
			f.body = strings.Replace(f.body, "wantedE", "interface{ error; wanted }", 1)
		} else {
			f.body = strings.Replace(f.body, "wantedE", "wanted", 1)
		}
	}
}

// places puts a value into an interface in every way.
const places = `
	var v TYPE = VALUE
	if i == 1 {
		v = OTHER
	}
	var a, b any = v, nil
	s.A(a)
	s.A(b)
	b = v
	s.A(b)
	s.A(any(v))
	a, b = nil, any(v)
	s.All(a, b)
	a, b = v, a
	s.All(a, b)
	l := []any{v, nil, 5: v}
	l[1] = v
	l = append(l, v, nil)
	l = append(l, []any{v}...)
	s.All(l...)
	m := map[string]any{"a": v}
	m["b"] = v
	s.All(m["a"], m["b"], m["c"])
	c := Boxed{In: v, Two: [2]any{v, v}}
	s.A(c)
	c.In, c.Two[1] = nil, nil
	c.Two[0] = v
	s.A(c)
	d := &c
	d.In, d.Two[1] = v, v
	s.A(c)
	f := func() any { return v }
	s.A(f())
	g := func() (any, int) { return v, 1 }
	x, n := g()
	s.All(x, n)
	h := func() (TYPE, error) { return v, nil }
	x, a = h()
	s.All(x, a)
	var y, z any = h()
	s.All(y, z)
	s.All(h())
	s.All(f(), v, f())
	k := func() (r any) { r = v; return }
	s.A(k())
	o := func() (a, b any) { return h() }
	s.All(o())
	o = func() (a, b any) { a, b = h(); return }
	s.All(o())
	q := func(a any, more ...any) { s.A(a); s.All(more...) }
	q(v)
	q(v, v)
	q(h())
	for _, x := range [2]any{v} {
		s.A(x)
	}
	for x := v; n == 1; n++ {
		s.A(x)
	}
	func() { a = v }()
	s.A(a)
	if a := any(v); a != nil {
		s.A(a)
	}
	switch a := any(v).(type) {
	case TYPE:
		s.A(a)
	default:
		s.T("another type")
	}
	t, ok := map[string]TYPE{"a": v}["a"]
	s.All(t, ok)
	a, b = map[string]TYPE{"a": v}["a"]
	s.All(a, b)
	a, b = any(v).(TYPE)
	s.All(a, b)
	var u struct {
		any
		N int
	}
	u.any = v
	s.A(u.any)
	type own struct{ In any }
	s.A(own(struct{ In any }{v}).In)
	s.A(a.(TYPE))`

// changes has 18 things that can happen to a value, to its copies, and to the
// interfaces that hold it. Each case does some of them in a row.
const changes = `
	var v, w TYPE = VALUE, VALUE
	var a, b any = (TYPE)(OTHER), v
	l := []any{v, w}
	m := map[string]any{"a": w}
	h := struct{ In TYPE }{v}
	// POINTER
	f := func() TYPE { return v }
	change := func(w TYPE) any { CHANGE; return w }
	for _, n := range []int{STEPS} {
		switch n {
		case 0:
			a = v
		case 1:
			b = a
		case 2:
			if x, ok := a.(TYPE); ok {
				v = x
			}
		case 3:
			w, _ = b.(TYPE)
		case 4:
			CHANGE
		case 5:
			v, w = w, v
			a = w
		case 6:
			l[0] = w
			l = append(l, a)
		case 7:
			a, b = l[0], l[1]
		case 8:
			m["a"] = a
		case 9:
			w = m["a"].(TYPE)
			CHANGE
		case 10:
			h.In = a.(TYPE)
		case 11:
			switch w := a.(type) {
			case TYPE:
				CHANGE
				b = w
			}
		case 12:
			a = Boxed{In: a}.In
			b = [2]any{b, a}[1]
		case 13:
			a, b = b, a
		case 14:
			for _, x := range l {
				if w, ok := x.(TYPE); ok {
					CHANGE
					v = w
				}
			}
		case 15:
			w = f()
			CHANGE
			b = f()
		case 16:
			a = change(a.(TYPE))
		case 17:
			w := h.In
			CHANGE
			b = h.In
			h.In = w
		POINTERS
		}
	}
	s.Short(append(l, a, b, v, w, m["a"], h.In)...)`

const pointers = `
		case 18:
			w := p
			CHANGE
		case 19:
			*p = a.(TYPE)
		case 20:
			p = &w
		case 21:
			b = *p`
