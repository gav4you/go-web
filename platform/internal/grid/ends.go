package main

import (
	"fmt"
	"strconv"
	"strings"
)

// What a function with deferred calls does with values of every type.
var endings = []string{
	// The result of a function that has recovered is the zero value, or what return gave.
	"f := func() TYPE {\ndefer func() { s.B(recover() != nil) }()\npanic(1)\n}\nx := f()\ns.A(x)",
	"f := func(v TYPE) TYPE {\ndefer func() { recover() }()\ndefer func() {\nCHANGE(v)\npanic(1)\n}()\nreturn v\n}\nx := f(VALUE)\ns.A(x)",
	"f := func(v TYPE) (TYPE, int) {\ndefer func() { s.B(recover() == nil) }()\ndefer func() {\nCHANGE(v)\n}()\nreturn v, 1\n}\nx, n := f(VALUE)\ns.All(x, n)",
	"f := func(v TYPE) (TYPE, TYPE) {\ndefer func() { recover() }()\nvar p *Pair\nreturn v, map[int]TYPE{p.X: v}[0]\n}\nx, y := f(VALUE)\ns.All(x, y)",
	// With a name, it is what is in there after all deferred calls.
	"f := func() (r TYPE) {\ndefer func() { s.A(r); r = OTHER }()\nreturn VALUE\n}\nx := f()\ns.A(x)",
	"f := func() (r TYPE, n int) {\ndefer func() { if recover() != nil { n++ } }()\nr, n = VALUE, 1\nCHANGE(r)\npanic(1)\n}\nx, n := f()\ns.All(x, n)",
	"f := func() (r, q TYPE) {\ndefer func() {\nCHANGE(r)\nr, q = q, r\n}()\nr = VALUE\nreturn r, r\n}\nx, y := f()\ns.All(x, y)",
	"f := func() (r TYPE) {\np := &r\ndefer func() { s.A(r); *p = OTHER }()\nr = VALUE\nreturn *p\n}\nx := f()\ns.A(x)",
	"f := func() (r TYPE) {\ndefer func(p *TYPE) {\nCHANGE(*p)\n}(&r)\nvar v TYPE = VALUE\nreturn v\n}\nx := f()\ns.A(x)",
	"f := func() TYPE {\nvar v TYPE = VALUE\ndefer func() { v = OTHER }()\ndefer func() {\nCHANGE(v)\n}()\nreturn v\n}\nx := f()\ns.A(x)",
	// The arguments have the values that they had at the statement.
	"var v TYPE = VALUE\nfunc() {\ndefer func(x TYPE) { s.All(x, v) }(v)\ndefer func(x *TYPE) { s.A(*x) }(&v)\nCHANGE(v)\ns.A(v)\nv = OTHER\n}()\ns.A(v)",
	"var v TYPE = VALUE\nfunc() {\ndefer s.All(v, 1)\ndefer func(list ...TYPE) { s.All(len(list), list[0], list[1]) }(v, OTHER)\ndefer func(x any, list []TYPE) { s.All(x, list[0]) }(v, []TYPE{v})\nCHANGE(v)\n}()",
	"var h struct { F TYPE; G []TYPE }\nh.F, h.G = VALUE, []TYPE{OTHER, VALUE}\nfunc() {\ndefer s.All(h.F, h.G[1])\ndefer clear(h.G)\ndefer copy(h.G, []TYPE{h.F})\nh.F, h.G[1] = OTHER, OTHER\n}()\ns.All(h.F, h.G[0], h.G[1])",
	// Loops.
	"func() (r TYPE) {\nvar v TYPE = VALUE\nfor i := range 3 {\ndefer func() { s.All(i, v) }()\nCHANGE(v)\ndefer func(x TYPE) { s.All(i, x) }(v)\n}\nv = OTHER\nreturn v\n}()",
	"f := func() (r TYPE) {\nfor i := range Upto(s, 3) {\ndefer func() { s.All(i, r) }()\nif i == 1 {\nreturn VALUE\n}\n}\nreturn OTHER\n}\nx := f()\ns.A(x)",
	"f := func() (TYPE, int) {\nfor i := range Upto(s, 3) {\ndefer func() { s.All(i, recover() != nil) }()\nif i == 1 {\nreturn VALUE, i\n}\n}\nreturn OTHER, 5\n}\nx, n := f()\ns.All(x, n)",
	"f := func() (TYPE, int) {\nfor i := range Upto(s, 3) {\ndefer func() { s.All(i, recover() != nil) }()\nif i == 1 {\npanic(i)\n}\n}\nreturn VALUE, 5\n}\nx, n := f()\ns.All(x, n)",
	// Panics with such a value.
	"var v TYPE = VALUE\nfunc() {\ndefer func() {\nr := recover()\nx, ok := r.(TYPE)\ns.All(ok, x)\ns.Found(r)\n}()\ndefer func() {\nCHANGE(v)\n}()\npanic(v)\n}()",
	"func() {\ndefer func() { s.Found(recover()) }()\ndefer func() {\nx := recover().(TYPE)\nCHANGE(x)\npanic(x)\n}()\nvar v TYPE = VALUE\npanic(v)\n}()",
	"var v TYPE = OTHER\nfunc() {\ndefer func() { s.Found(recover()) }()\ndefer panic(v)\nv = VALUE\npanic(v)\n}()",
	// Functions and methods of generic types.
	"for i := range 6 {\nx, err := Ends[TYPE](s, VALUE, OTHER, i)\ns.All(x, err)\n}",
	"h := &Keeper[TYPE]{V: OTHER}\nfunc() {\nvar v TYPE = VALUE\ndefer h.Show(s)\ndefer Keeper[TYPE]{V: v}.Show(s)\ndefer h.Keep(s, v)\nkeep := h.Keep\ndefer keep(s, h.V)\ndefer (*Keeper[TYPE]).Keep(h, s, v)\nCHANGE(v)\ndefer h.Keep(s, v)\ndefer Shower.Show(h, s)\n}()\ns.A(h.V)",
}

// Ways to defer a function that calls recover, or one that calls such a function.
var catching = []string{
	"defer func() { s.Found(recover()) }()",
	"defer Catch(s)",
	"defer func() { Catch(s) }()",
	"defer func() { defer Catch(s) }()",
	"defer func() { func() { s.Found(recover()) }() }()",
	"defer func() { for range Upto(s, 2) {\ns.Found(recover())\n} }()",
	"defer func() { for range 2 {\ns.Found(recover())\n} }()",
	"for i := range Upto(s, 2) {\ndefer func() { s.I(i); s.Found(recover()) }()\n}",
	"defer recover()",
	"defer func() { defer recover() }()",
	"defer func() { defer recover(); panic(\"inner\") }()",
	"defer CatchList(s)",
	"defer CatchList(s, 1, 2)",
	"defer CatchList(s, []int{5}...)",
	"defer CatchList(Twice(s))",
	"defer CatchOf(s, \"a\")",
	"f := CatchOf[int]\ndefer f(s, 5)",
	"f := Catch\ndefer f(s)",
	"defer func(f func(*State)) { f(s) }(Catch)",
	"h := struct { F func(*State) }{Catch}\ndefer h.F(s)",
	"m := map[string]func(*State){\"a\": Catch}\ndefer m[\"a\"](s)",
	"m := map[string]func(*State){\"a\": Catch}\ndefer m[\"b\"](s)",
	"defer Direct{1}.Catch(s, 2)",
	"defer (&Direct{1}).Catch(s, 2)",
	"d := Direct{1}\nf := d.Catch\nd.N = 5\ndefer f(s, 2)",
	"d := &Behind{1}\ndefer d.Catch(s, 2)\nd.N = 5",
	"var d *Behind\ndefer d.Catch(s, 2)",
	"var d *Direct\ndefer d.Catch(s, 2)",
	"d := Behind{1}\nf := d.Catch\ndefer f(s, 2)\nd.N = 5",
	"defer Direct.Catch(Direct{1}, s, 2)",
	"defer (*Direct).Catch(&Direct{1}, s, 2)",
	"defer (*Behind).Catch(&Behind{1}, s, 2)",
	"defer Catcher.Catch(Direct{1}, s, 2)",
	"f := Catcher.Catch\ndefer f(&Behind{1}, s, 2)",
	"var c Catcher = Direct{1}\ndefer c.Catch(s, 2)\nc = nil",
	"var c Catcher = &Direct{1}\ndefer c.Catch(s, 2)",
	"var c Catcher = &Behind{1}\ndefer c.Catch(s, 2)",
	"var c Catcher = Direct{1}\nf := c.Catch\nc = nil\ndefer f(s, 2)",
	"var c Catcher\ndefer c.Catch(s, 2)",
	"var c Catcher\ndefer c.Catch(s, s.Call(3))",
	"var c Catcher = Direct{1}\ndefer c.Catch(s, s.Call(3))",
	"defer Inside{Direct{1}, 2}.Catch(s, 2)",
	"defer (&Inside{Direct{1}, 2}).Catch(s, 2)",
	"defer Around{&Behind{1}}.Catch(s, 2)",
	"defer Around{}.Catch(s, 2)",
	"defer Holding{Direct{1}}.Catch(s, 2)",
	"defer Holding{}.Catch(s, 2)",
	"var c Catcher = Inside{Direct{1}, 2}\ndefer c.Catch(s, 2)",
	"var c Catcher = &Inside{Direct{1}, 2}\ndefer c.Catch(s, 2)",
	"var c Catcher = Around{&Behind{1}}\ndefer c.Catch(s, 2)",
	"var c Catcher = Holding{Inside{Direct{1}, 2}}\ndefer c.Catch(s, 2)",
	"var c Catcher = Holding{Holding{&Behind{1}}}\nf := c.Catch\ndefer f(s, 2)",
	"defer Holding{Around{&Behind{1}}}.Catcher.Catch(s, 2)",
	"defer Catching(Catch).Catch(s, 2)",
	"var c Catcher = Catching(Catch)\ndefer c.Catch(s, 2)",
	"defer func() { Direct{1}.Catch(s, 2) }()",
	"defer func(c Catcher) { c.Catch(s, 2) }(&Behind{1})",
	"var f func()\ndefer f()",
	"f := func() { s.Found(recover()) }\ndefer f()\nf = nil",
	"f := func() func() { s.I(1); return func() { s.Found(recover()) } }\ndefer f()()",
	"f := func(x int) func(int) { s.I(x); return func(y int) { s.I(y); s.Found(recover()) } }\ndefer f(s.Call(1))(s.Call(2))",
	"defer func() { r := recover(); s.Found(r); s.Found(recover()); panic(r) }()",
	"defer func() { if r := recover(); r != nil {\ns.Found(r)\ndefer Catch(s)\npanic(\"new\")\n} }()",
	"defer func() { s.Left(func() { panic(\"inside\") }); s.Found(recover()) }()",
	"defer func() { s.Left(func() { s.Found(recover()) }) }()",
	"defer func() { defer func() { s.Left(func() { Catch(s) }); s.Found(recover()) }(); panic(\"second\") }()",
	"defer func() (x int) { defer func() { recover(); x = 5 }(); panic(\"second\") }()",
	"defer s.B(recover() == nil)",
	"defer panic(recover())",
	"defer panic(\"deferred\")",
	"defer Tag(\"a\").Error()",
}

// Ways to leave a function.
var leaving = []string{
	"return",
	"s.I(1)",
	"panic(\"text\")",
	"panic(5)",
	"panic(1.5)",
	"panic(Tag(\"a\"))",
	"panic(errors.New(\"new\"))",
	"panic(Telling{s, one})",
	"panic(fmt.Errorf(\"behind %w\", Tag(\"b\")))",
	"panic(nil)",
	"var x any\npanic(x)",
	"panic(Pair{one, \"a\"})",
	"panic(&Pair{one, \"a\"})",
	"panic([]int{one})",
	"panic(Shell{Num(4)})",
	"var m map[int]int\nm[one] = 1",
	"l := []int{1}\ns.I(l[one])",
	"l := []int{1}\ns.I(l[one-2])",
	"l := []int{1}\ns.I(len(l[one:0]))",
	"l := []int{1}\ns.I(len(l[2*one:]))",
	"t := \"abc\"\ns.I(int(t[one*3]))",
	"t := \"abc\"\ns.T(t[one*4:])",
	"l := make([]int, one-2)\ns.I(len(l))",
	"l := make([]int, one, one-1)\ns.I(len(l))",
	"a := [2]int([]int{one})\ns.I(a[0])",
	"s.I(5 / (one - 1))",
	"s.I(5 % (one - 1))",
	"s.I(1 << (one - 2))",
	"var p *Pair\ns.I(p.X)",
	"var p *Pair\np.X = one",
	"var p *[2]int\ns.I(p[one])",
	"var f func()\nf()",
	"var c Catcher\nc.Catch(s, 1)",
	"x := any(\"a\")\ns.I(x.(int))",
	"var x any\ns.I(x.(int))",
	"x := any(5)\ns.I(x.(Shape).Area())",
	"var x any\ns.I(x.(Shape).Area())",
	"x := any(Direct{1})\ns.I(x.(Shape).Area())",
	"x := Shape(Pair{1, \"a\"})\ns.I(int(x.(Num)))",
	"x := any([]int{1})\ns.B(x == x)",
	"x := any(Boxed{In: []int{1}})\ns.B(x == any(Boxed{In: []int{1}}))",
	"s.T(strings.Repeat(\"a\", one-2))",
	"var b strings.Builder\nb.Grow(one - 2)",
	"s.T(strconv.FormatInt(5, one))",
	"for range Upto(s, 2) {\npanic(\"in the body\")\n}",
	"for range Upto(s, 2) {\nreturn\n}",
	"for range Careless(s, 2) {\nbreak\n}",
	"for i := range Upto(s, 2) {\ndefer s.I(i)\n}\npanic(\"behind\")",
	"for i := range Guarded(s, 3) {\nif i == 1 {\npanic(\"guarded\")\n}\n}",
	"for i := range Guarded(s, 3) {\nif i == 1 {\nbreak\n}\n}",
	"for i := range Guarded(s, 3) {\nif i == 1 {\nreturn\n}\n}",
	"for i := range Swallowing(s, 3) {\nif i == 1 {\npanic(\"swallowed\")\n}\n}",
	"s.Left(func() { panic(\"inside\") })\npanic(\"after\")",
	"func() { defer func() { panic(recover()) }(); var l []int; s.I(l[one]) }()",
	"func() { defer func() { panic(\"other\") }(); panic(\"one\") }()",
	"slices.SortFunc([]int{3, 1, 2}, func(a, b int) int { panic(\"compared\") })",
}

// What deferred functions do together. The number i says which of them it is.
var doing = []string{
	"",
	"defer s.I(10 + i)",
	"defer func() { recover() }()",
	"defer func() { s.Found(recover()) }()",
	"defer func() { panic(i) }()",
	"defer func() { s.Found(recover()); panic(Tag(\"again\")) }()",
	"defer func() { TURN }()",
	"defer func() { defer Catch(s); panic(\"inner\") }()",
	"defer func() { Catch(s) }()",
	"defer func() { defer Catch(s) }()",
	"defer func() { var l []int; s.I(l[i]) }()",
	"defer func() { for range Upto(s, 1) {\ns.Found(recover())\n} }()",
	"defer recover()",
	"defer func() { defer recover(); panic(\"inner\") }()",
	"defer func() { s.Left(func() { panic(\"inside\") }); s.I(i) }()",
	"defer func() { panic(recover()) }()",
	"defer func() { if x := recover(); x != nil {\ndefer Catch(s)\npanic(x)\n} }()",
	"defer func() { if recover() != nil {\nTURN\n} }()",
}

// Functions that do it, each with its results, what TURN changes, and the ways to leave.
var whole = []struct {
	results, begin, turn, note string
	leave                      []string
}{
	{"", "r := 1", "r = r*2 + i; s.I(r)", "f()", []string{"s.I(1)", "return", "panic(\"end\")", "var q *Pair\ns.I(q.X)", "for j := range Upto(s, 2) {\nif j == 1 {\nreturn\n}\n}\npanic(\"behind\")"}},
	{"int", "r := 1", "r = r*2 + i; s.I(r)", "s.I(f())", []string{"return r", "r = 5\npanic(\"end\")", "var q *Pair\nreturn q.X", "for j := range Upto(s, 2) {\nif j == 1 {\nreturn j + r\n}\n}\nreturn 7"}},
	{"(r int)", "r = 1", "r = r*2 + i", "s.I(f())", []string{"return", "return 5", "panic(\"end\")", "var q *Pair\nreturn q.X", "for j := range Upto(s, 2) {\nif j == 1 {\nreturn j + r\n}\n}\nreturn 7"}},
	{"(Pair, error)", "r := Pair{1, \"a\"}", "r.X = r.X*2 + i", "p, err := f()\ns.All(p, err)", []string{"return r, Tag(\"err\")", "r.X = 5\npanic(\"end\")", "var q *Pair\nreturn r, Long(q.X)", "for j := range Upto(s, 2) {\nif j == 1 {\nreturn r, nil\n}\n}\nreturn Pair{}, nil", "return Pair{[]int{4}[a&1], \"b\"}, Long(a)", "return Pair{4, []string{\"b\"}[a&1]}, nil", "for range Upto(s, 1) {\nif a > 99 {\nreturn Pair{a, \"c\"}, nil\n}\n}\nreturn Pair{4, []string{\"b\"}[a&1]}, nil"}},
	{"(r Pair, err error)", "r = Pair{1, \"a\"}", "r.X, err = r.X*2 + i, Tag(\"turned\")", "p, err := f()\ns.All(p, err)", []string{"return", "return r, Tag(\"err\")", "r.X = 5\npanic(\"end\")", "var q *Pair\nreturn Pair{9, \"b\"}, Long(q.X)", "for j := range Upto(s, 2) {\nif j == 1 {\nreturn Pair{j, \"c\"}, nil\n}\n}\nreturn Pair{}, nil", "return Pair{[]int{4}[a&1], \"b\"}, Long(a)", "return Pair{4, []string{\"b\"}[a&1]}, nil", "for range Upto(s, 1) {\nif a > 99 {\nreturn Pair{a, \"c\"}, nil\n}\n}\nreturn Pair{4, []string{\"b\"}[a&1]}, nil"}},
	{"(Pair, any, int)", "r, l := Pair{1, \"a\"}, []int{1, 2}", "r.X, l[0] = r.X*2 + i, i", "p, x, n := f()\ns.All(p, x, n)", []string{"return Pair{[]int{4}[a&1], \"b\"}, Pair{l[0], r.Y}, func() int { l[0], r.Y = 9, \"z\"; return 3 }()", "return r, Pair{l[0], \"c\"}, func() int { l[0] = 9; return 3 }()", "return Pair{4, []string{\"b\"}[a&1]}, []any{l[0]}, func() int { l[0] = 9; return 3 }()"}},
}

// listEnds lists functions with deferred calls and with recover.
func listEnds() {
	for i, k := range kinds {
		var bodies []string
		for _, do := range endings {
			bodies = append(bodies, k.fill(do, "", ""))
		}
		addEach(fmt.Sprintf("values_%02d", i), nil, bodies)
	}
	for i, way := range catching {
		var bodies []string
		for _, leave := range leaving {
			bodies = append(bodies, "s.Left(func() {\n"+way+"\n{\n"+leave+"\n}\n})")
		}
		addEach(fmt.Sprintf("catches_%02d", i), []string{"one", "2"}, bodies)
	}
	// The same without anybody who recovers at the end, so the page stops.
	for i, way := range []string{
		"defer s.I(10)",
		"defer func() { defer Catch(s); panic(\"inner\") }()",
		"defer func() { panic(Telling{s, 5}) }()",
		"defer func() { if r := recover(); r != nil {\npanic(r)\n} }()",
		"defer func() { r := recover()\nif t, ok := r.(Telling); ok {\nt.N++\nr = t\n}\npanic(r) }()",
		"defer func() { s.Left(func() { panic(\"inside\") }) }()",
	} {
		var bodies []string
		for _, leave := range leaving {
			bodies = append(bodies, way+"\n{\n"+leave+"\n}")
		}
		addEach(fmt.Sprintf("stops_%02d", i), []string{"one", "2"}, bodies)
	}
	for i, w := range whole {
		for j, leave := range w.leave {
			var cases strings.Builder
			for k, do := range doing {
				fmt.Fprintf(&cases, "case %d:\n%s\n", k, strings.ReplaceAll(do, "TURN", w.turn))
			}
			n := strconv.Itoa(len(doing))
			add(fmt.Sprintf("whole_%d_%d", i, j), []string{"a", n, "b", n, "c", "7"},
				"f := func() "+w.results+" {\n"+w.begin+"\nfor i, k := range []int{a, b, c} {\nswitch k {\n"+cases.String()+"}\n}\n"+leave+"\n}\ns.Left(func() {\n"+w.note+"\n})")
		}
	}
}
