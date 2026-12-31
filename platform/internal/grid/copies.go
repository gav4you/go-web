package main

import (
	"fmt"
	"regexp"
	"strings"
)

// In Go, a struct that comes to a second place is a copy there. Page code only makes one where
// somebody could tell. So each case here has a way to a second place and a way to change one of
// the two, and shows both. The type One and the others that it needs belong to one case alone,
// because it counts what the whole program does with a type.

// secondPlaces are the ways from v to w. CHANGE stands for the change, and SHOW for both of them.
var secondPlaces = [][2]string{
	{"define", "w := v\nCHANGE\nSHOW"},
	{"assign", "var w One\nw = v\nCHANGE\nSHOW"},
	{"param", "func(w One) {\nCHANGE\nSHOW\n}(v)"},
	{"func", "w := give(v)\nCHANGE\nSHOW"},
	{"result", "get := func() One { return v }\nw := get()\nCHANGE\nSHOW"},
	{"named", "get := func() (r One) { r = v; return }\nw := get()\nCHANGE\nSHOW"},
	{"tuple", "get := func() (One, int) { return v, 1 }\nw, n := get()\ns.I(n)\nCHANGE\nSHOW"},
	{"both", "var w, o One\nw, o = v, v\nCHANGE\nSHOW\ns.T(o.show())"},
	{"slice", "list := []One{v}\nw := list[0]\nCHANGE\nSHOW\ns.T(list[0].show())"},
	{"append", "var list []One\nlist = append(list, v, v)\nw := list[1]\nCHANGE\nSHOW\ns.T(list[0].show() + list[1].show())"},
	{"element", "list := make([]One, 2)\nlist[1] = v\nw := list[1]\nCHANGE\nSHOW\ns.T(list[0].show() + list[1].show())"},
	{"map", "m := map[string]One{}\nm[\"a\"] = v\nw := m[\"a\"]\nCHANGE\nSHOW\ns.T(m[\"a\"].show())"},
	{"array", "a := [2]One{v, v}\nw := a[1]\nCHANGE\nSHOW\ns.T(a[0].show() + a[1].show())"},
	{"arrays", "a := [2]One{v, v}\nb := a\nw := b[1]\nCHANGE\nSHOW\ns.T(a[0].show() + a[1].show() + b[0].show() + b[1].show())"},
	{"field", "o := outer{F: v}\nw := o.F\nCHANGE\nSHOW\ns.T(o.F.show())"},
	{"fields", "o := deep{G: outer{F: v}}\nq := o.G\nw := q.F\nCHANGE\nSHOW\ns.T(o.G.F.show() + q.F.show())"},
	{"nameless", "w := struct{ F One }{v}.F\nCHANGE\nSHOW"},
	{"any", "var i any = v\nw := i.(One)\nCHANGE\nSHOW\ns.T(i.(One).show())"},
	{"any_ok", "var i any = v\nw, ok := i.(One)\ns.B(ok)\nCHANGE\nSHOW\ns.T(i.(One).show())"},
	{"any_switch", "var i any = v\nswitch w := i.(type) {\ncase One:\nCHANGE\nSHOW\ns.T(i.(One).show())\n}"},
	{"interface", "var i interface{ show() string } = v\nw := v\nCHANGE\nSHOW\ns.T(i.show())"},
	{"range", "list := []One{v, v}\nfor _, w := range list {\nCHANGE\nSHOW\n}\ns.T(list[0].show() + list[1].show())"},
	{"range_array", "list := [2]One{v, v}\nfor _, w := range list {\nCHANGE\nSHOW\n}\ns.T(list[0].show() + list[1].show())"},
	{"range_set", "list := []One{v, v}\nvar w One\nfor _, w = range list {\nCHANGE\nSHOW\n}\ns.T(list[0].show() + list[1].show())"},
	{"range_map", "m := map[int]One{1: v}\nfor _, w := range m {\nCHANGE\nSHOW\n}\ns.T(m[1].show())"},
	{"range_function", "for w := range func(yield func(One) bool) { yield(v) } {\nCHANGE\nSHOW\n}"},
	{"receiver", "w := v.itself()\nCHANGE\nSHOW"},
	{"bound", "f := v.show\nw := v\nCHANGE\nSHOW\ns.T(f())"},
	{"defer", "func() {\nw := v\ndefer func(a, b One) { s.T(a.show() + b.show()) }(v, w)\nCHANGE\nSHOW\n}()"},
	{"copy", "a, b := []One{v}, make([]One, 1)\ncopy(b, a)\nw := b[0]\nCHANGE\nSHOW\ns.T(a[0].show() + b[0].show())"},
	{"variadic", "func(all ...One) {\nw := all[0]\nCHANGE\nSHOW\ns.T(all[0].show() + all[1].show())\n}(v, v)"},
	{"converted", "w := One(other(v))\nCHANGE\nSHOW"},
	{"behind", "q := new(One)\n*q = v\nw := *q\nCHANGE\nSHOW\ns.T(q.show())"},
	{"generic", "w := Larger(v, v, func(a, b One) bool { return a.A > b.A })\nCHANGE\nSHOW"},
	{"boxed", "b := Two[One, int]{v, 1}\nw := b.Get()\nCHANGE\nSHOW\ns.T(b.First.show())"},
	{"cloned", "a := []One{v}\nb := slices.Clone(a)\nw := b[0]\nCHANGE\nSHOW\ns.T(a[0].show() + b[0].show())"},
	{"inserted", "a := slices.Insert([]One{v}, 0, v)\nw := a[0]\nCHANGE\nSHOW\ns.T(a[0].show() + a[1].show())"},
	{"map_cloned", "a := map[int]One{1: v}\nb := maps.Clone(a)\nw := b[1]\nCHANGE\nSHOW\ns.T(a[1].show() + b[1].show())"},
	{"sorted", "a := []One{v, {A: 1}}\nslices.SortFunc(a, func(x, y One) int { return x.A - y.A })\nw := a[1]\nCHANGE\nSHOW\ns.T(a[0].show() + a[1].show())"},
	{"closure", "w := v\nf := func() string { return v.show() + w.show() }\nCHANGE\nSHOW\ns.T(f())"},
	{"package", "global = v\nw := global\nCHANGE\nSHOW\ns.T(global.show())"},
	{"embedded", "o := embeds{One: v}\nw := o.One\nCHANGE\nSHOW\ns.T(o.show())"},
	{"if", "if w := v; w.A > 0 {\nCHANGE\nSHOW\n}"},
	{"loop", "for w, i := v, 0; i < 2; i++ {\nCHANGE\nSHOW\n}"},
	{"loop_kept", "var list []func() string\nfor w, i := v, 0; i < 2; i++ {\nlist = append(list, func() string { return w.show() })\nCHANGE\nSHOW\n}\ns.T(list[0]() + list[1]())"},
	{"swapped", "w := One{A: 3}\nv, w = w, v\nCHANGE\nSHOW\nv, w = w, v\nSHOW"},
	{"array_behind", "a := &[2]One{v, v}\nw := a[0]\nCHANGE\nSHOW\ns.T(a[0].show() + a[1].show())\nfor _, w := range a {\nCHANGE\nSHOW\n}"},
}

// behindPointers are the ways from *q to w, where the only pointers to a One are those that a literal
// gives, so nothing takes the address of a variable.
var behindPointers = [][2]string{
	{"literal", "q := &One{A: 5}\nw := *q\nCHANGE\ns.T(w.show() + q.show())"},
	{"new", "q := new(One)\nw := *q\nCHANGE\ns.T(w.show() + q.show())"},
	{"pointer_in_list", "list := []*One{{A: 5}}\nq := list[0]\nw := *q\nCHANGE\ns.T(w.show() + q.show() + list[0].show())"},
	{"pointer_in_map", "m := map[int]*One{1: {A: 5}}\nq := m[1]\nw := *q\nCHANGE\ns.T(w.show() + m[1].show())"},
	{"pointer_in_field", "o := struct{ P *One }{&One{A: 5}}\nq := o.P\nw := *q\nCHANGE\ns.T(w.show() + q.show())"},
	{"made", "get := func() *One { return &One{A: 5} }\nq := get()\nw := *q\nCHANGE\ns.T(w.show() + q.show())"},
	{"in_list", "q := &One{A: 5}\nlist := []One{*q, *q}\nw := list[0]\nCHANGE\ns.T(w.show() + q.show() + list[0].show() + list[1].show())"},
	{"passed", "q := &One{A: 5}\nw := give(*q)\nCHANGE\ns.T(w.show() + q.show())"},
	{"range_pointers", "for _, q := range []*One{{A: 5}, {A: 6}} {\nw := *q\nCHANGE\ns.T(w.show() + q.show())\n}"},
	{"any_behind", "q := &One{A: 5}\nvar i any = *q\nCHANGE\ns.T(q.show() + i.(One).show())"},
	{"any_ok_behind", "q := &One{A: 5}\nw, ok := any(*q).(One)\nCHANGE\ns.B(ok)\ns.T(w.show() + q.show())"},
	{"receiver_behind", "q := &One{A: 5}\nw := q.itself()\nCHANGE\ns.T(w.show() + q.show())"},
	{"bound_behind", "q := &One{A: 5}\nf := q.show\nCHANGE\ns.T(f() + q.show())"},
	{"defer_behind", "func() {\nq := &One{A: 5}\ndefer func(a One, b *One) { s.T(a.show() + b.show()) }(*q, q)\nCHANGE\n}()"},
	{"field_behind", "o := &outer{F: One{A: 5}}\nq := &o.F\nw := o.F\nCHANGE\ns.T(w.show() + o.F.show())"},
	{"set_behind", "q := &One{A: 5}\nw := One{A: 6}\n*q = w\nCHANGE\ns.T(w.show() + q.show())"},
	{"set_later", "q := &One{A: 5}\nw := *q\n*q = One{A: 6}\ns.T(w.show() + q.show())\nCHANGE\ns.T(w.show() + q.show())"},
	{"generic_behind", "q := &One{A: 5}\nw := Larger(*q, *q, func(a, b One) bool { return a.A > b.A })\nCHANGE\ns.T(w.show() + q.show())"},
	{"append_behind", "q := &One{A: 5}\nlist := append([]One(nil), *q)\nCHANGE\ns.T(list[0].show() + q.show())"},
}

// otherTypes are the ways from a One to a place of another type that has the same fields, and back.
// Only the One that is named first here changes, so nothing says that a struct of the other type can.
var otherTypes = [][3]string{
	{"other", "v", "w := other(v)\nCHANGE\ns.T(v.show() + One(w).show())"},
	{"other_param", "v", "func(w other) {\nCHANGE\ns.T(v.show() + One(w).show())\n}(other(v))"},
	{"other_result", "v", "get := func() other { return other(v) }\nw := get()\nCHANGE\ns.T(v.show() + One(w).show())"},
	{"other_list", "v", "list := []other{other(v)}\nCHANGE\ns.T(v.show() + One(list[0]).show())"},
	{"other_field", "v", "o := struct{ F other }{other(v)}\nCHANGE\ns.T(v.show() + One(o.F).show())"},
	{"other_any", "v", "var i any = other(v)\nCHANGE\ns.T(v.show() + One(i.(other)).show())"},
	{"other_back", "w", "o := other(v)\nw := One(o)\nCHANGE\ns.T(v.show() + w.show() + One(o).show())"},
	{"other_from_list", "list[0]", "list := []One{v}\nw := other(list[0])\nCHANGE\ns.T(list[0].show() + One(w).show())"},
	{"unnamed", "v", "var w nameless = v\nCHANGE\ns.T(v.show() + One(w).show())"},
	{"unnamed_param", "v", "func(w nameless) {\nCHANGE\ns.T(v.show() + One(w).show())\n}(v)"},
	{"unnamed_back", "w", "o := nameless(v)\nvar w One = o\nCHANGE\ns.T(v.show() + w.show() + One(o).show())"},
	{"unnamed_set", "v", "var o nameless = v\nw := One(o)\no = nameless{A: 7}\nCHANGE\ns.T(v.show() + w.show() + One(o).show())"},
	{"unnamed_list", "v", "list := []nameless{v, v}\nw := One(list[0])\nlist[0], list[1].A = nameless{A: 7}, 8\nCHANGE\ns.T(v.show() + w.show() + One(list[0]).show() + One(list[1]).show())"},
}

// withoutPlace are the ways to copy what a nil pointer q leads to. All of them have to fail.
var withoutPlace = strings.Split(`w := *q; s.I(w.A)
s.T(q.show())
w := give(*q); s.I(w.A)
var i any = *q; s.B(i != nil)
list := append([]One(nil), *q); s.I(len(list))
w := other(*q); s.I(w.A)
w := One(other(*q)); s.I(w.A)
w := *q; _ = w; s.I(1)
w := other(*q); _ = w; s.I(1)
w := give(One(*q)); _ = w; s.I(1)
s.B(any(other(*q)) != nil)
_ = *q; s.I(1)
a := [2]One{}; a[1] = *q; s.I(a[1].A)
a := []One{*q}; s.I(len(a))
m := map[int]One{}; m[1] = *q; s.I(len(m))
o := outer{F: *q}; s.I(o.F.A)
func(list ...One) { s.I(len(list)) }(*q, *q)
w := Larger(*q, *q, func(a, b One) bool { s.I(1); return a.A > b.A }); s.I(w.A)
f := func() One { return *q }; w := f(); s.I(w.A)
f := q.show; s.I(1); s.T(f())
defer s.I((*q).A)
w := q.itself(); s.I(w.A)
var w One; w = *q; s.I(w.A)
var w, x One; w, x = v, *q; s.I(w.A + x.A)
for _, w := range []One{v, *q} { s.I(w.A) }
b := Two[One, int]{*q, 1}; s.I(b.First.A)
switch w := any(*q).(type) { case One: s.I(w.A) }
o := struct{ P *outer }{}; w := o.P.F; s.I(w.A)
o := struct{ P *outer }{}; w := give(o.P.F); s.I(w.A)
list := []*One{q}; w := *list[0]; s.I(w.A)
global = *q; s.I(global.A)
p := &One{A: 5}; *p = *q; s.I(p.A)
p := q; *p = v; s.I(p.A)
b := embeds{One: *q}; s.I(b.A)
w := *(q); s.I(w.A)
w := *func() *One { s.I(1); return q }(); s.I(w.A)`, "\n")

// twoPlaces are the ways to a pointer p that leads to another place than q does, although nothing
// changes a One.
var twoPlaces = strings.Split(`p := new(*q)
w := *q; p := new(w)
p := new(v); q = new(v)
p := new(give(*q))
p := new(give(v)); q = new(give(v))
p := new(q.itself())
p := new(One(*q))
p := (*One)(new(other(*q)))
p := new(any(*q).(One))
p := new([]One{*q}[0])
p := new(map[int]One{1: *q}[1])
p := new(outer{F: *q}.F)
p := new(*new(*q))
p := new((*q))
w := *q; p := &w
p := func(w One) *One { return &w }(*q)
list := []One{*q, *q}; p := &list[0]; q = &list[1]
a := [2]One{*q, *q}; p := &a[0]; q = &a[1]
a := [2]One{*q, *q}; b := a; p := &a[0]; q = &b[0]
a := [2]One{*q, *q}; p := &new(a)[1]; q = &a[1]
a := [2]One{*q, *q}; l := a[:]; l = append(l, *q); p := &l[1]; q = &a[1]
o := struct{ X, Y One }{*q, *q}; p := &o.X; q = &o.Y
o := outer{F: *q}; p := &o.F
o := outer{F: *q}; u := new(o); p := &u.F; q = &o.F
o := &outer{F: *q}; u := new(*o); p := &u.F; q = &o.F
o := &deep{G: outer{F: *q}}; u := new(*o); s.B(u == o); s.B(&u.G == &o.G); p := &u.G.F; q = &o.G.F
h := embeds{One: *q}; p := &h.One
h := new(embeds{*q}); u := new(*h); p := &u.One; q = &h.One
var p *One; for _, w := range []One{*q} { p = &w }
var l []*One; for range 2 { w := *q; l = append(l, &w) }; p := l[0]; q = l[1]
var l []*One; for range 2 { l = append(l, new(*q)) }; p := l[0]; q = l[1]
c := make(chan One, 1); c <- *q; w := <-c; p := &w
c := make(chan One, 1); c <- *q; p := new(<-c)
p := PointerTo(*q)
p := NewOf(*q)
p := NewOf(v); q = NewOf(v)
p := func() *One { w := *q; return w.me() }()
w := *q; f := w.me; p := f()
w := *q; var i interface{ me() *One } = &w; p := i.me()
w := *q; f := func() *One { return &w }; p := f()
f := func() (w One, p *One) { w = *q; p = &w; return }; w, p := f(); s.T(w.show())
f := func() (w One) { defer func() { q = &w }(); w = *q; return }; w := f(); p := &w`, "\n")

// waysToChange are what can happen to one of the two, X.
var waysToChange = [][2]string{
	{"set", "X.A = 9"},
	{"add", "X.A += 2"},
	{"next", "X.A++"},
	{"bits", "X.A |= 16\nX.A &^= 1"},
	{"element", "X.L[1] = 9"},
	{"element_next", "X.N.K[1]--"},
	{"inner", "X.N.U = 9"},
	{"inner_element", "X.N.K[1] = 9"},
	{"inner_whole", "X.N = inner{U: 9}"},
	{"list", "X.L = [3]num{9, 9, 9}"},
	{"pointer", "p := &X.A\n*p = 9"},
	{"pointer_element", "p := &X.L[2]\n*p = 9"},
	{"pointer_list", "p := &X.L\np[0] = 9"},
	{"pointer_inner", "p := &X.N\np.U = 9"},
	{"pointer_inner_whole", "p := &X.N\n*p = inner{U: 9}"},
	{"pointer_struct", "p := &X\np.A = 9"},
	{"pointer_whole", "p := &X\n*p = One{A: 9}"},
	{"pointers", "p, q := &X.L[2], &X.L[0]\n*p, *q = *q, *p"},
	{"method", "X.set()"},
	{"method_value", "f := X.set\nf()"},
	{"method_expression", "(*One).set(&X)"},
	{"method_inner", "X.N.setInner()"},
	{"interface", "var i interface{ set() } = &X\ni.set()"},
	{"any", "var i any = &X\ni.(interface{ set() }).set()"},
	{"interfaces", "list := []interface{ set() }{&X}\nfor _, i := range list {\ni.set()\n}"}, // which Go's compiler can't see through
	{"anys", "list := []any{&X}\nfor _, i := range list {\ni.(interface{ set() }).set()\n}"},
	{"part", "l := X.L[:]\nl[0] = 9"},
	{"range", "for X.A = range 4 {\n}"},
	{"range_value", "for _, X.A = range []int{7, 8} {\n}"},
	{"two", "X.A, X.B = 9, \"z\""},
	{"elements", "X.L[0], X.L[2] = X.L[2], X.L[0]"},
	{"whole", "X = One{A: 9}"},
	{"whole_pointed", "p := &X\nX = One{A: 9}\ns.T(p.show())"},
	{"swapped_pointed", "o := One{A: 9}\np, q := &X, &o\nX, o = o, X\ns.T(p.show() + q.show())"},
	{"generic", "PutAt(&X, One{A: 9})"},
	{"generic_field", "PutAt(&X.A, 9)"},
	{"generic_inner", "PutAt(&X.N, inner{U: 9})"},
	{"closure", "func() { X.A = 9 }()"},
	{"converted", "o := other(X)\no.A = 9\ns.I(o.A)"},
	{"tags", "o := tagged(X)\no.L[0] = 9\ns.T(One(o).show())"},
	{"converted_later", "o := other(X)\nx := One(o)\no.A = 9\ns.T(x.show())"},
	{"tags_later", "o := tagged(X)\nx := One(o)\no.L[0] = 9\ns.T(x.show())"},
	{"embedding", "b := embeds{One: X}\nb.A = 9\ns.I(b.A)"},
	{"json", "s.B(json.Unmarshal([]byte(`{\"A\": 9, \"L\": [1, 2, 3], \"N\": {\"U\": 8}}`), &X) == nil)"},
	{"json_inner", "s.B(json.Unmarshal([]byte(`{\"U\": 8}`), &X.N) == nil)"},
	{"clear", "clear(X.L[:])"},
	{"copy", "copy(X.L[:], []num{7, 7})"},
	{"nothing", "_ = X"},
	{"base", "X.Z = 9"},
	{"base_whole", "X.base = base{Z: 9}"},
	{"base_pointer", "p := &X.base\np.Z = 9"},
	{"base_method", "X.bump()"},
	{"base_method_value", "f := X.bump\nf()"},
	{"base_method_expression", "(*One).bump(&X)"},
	{"base_interface", "var i interface{ bump() } = &X\ni.bump()"},
	{"base_interfaces", "list := []interface{ bump() }{&X}\nfor _, i := range list {\ni.bump()\n}"},
	{"base_bound", "list := []interface{ bump() }{&X}\nfor _, i := range list {\nf := i.bump\nf()\n}"},
	{"number_method", "X.next()"},
	{"number_interface", "var i interface{ next() } = &X\ni.next()"},
	{"number_interfaces", "list := []interface{ next() }{&X}\nfor _, i := range list {\ni.next()\n}"},
	{"list_method", "X.fill()"},
	{"twin", "p := (*other)(&X)\np.A = 9"},
	{"twin_tags", "p := (*tagged)(&X)\np.L[0], p.N.U = 9, 9"},
	{"twin_whole", "p := (*other)(&X)\n*p = other{A: 9}"},
	{"twin_part", "p := &(*tagged)(&X).N.K[1]\n*p = 9"},
	{"twin_back", "p := (*One)((*other)(&X))\np.A = 9"},
	{"twin_json", "s.B(json.Unmarshal([]byte(`{\"a\": 9, \"b\": \"c\"}`), (*tagged)(&X)) == nil)"},
	{"twin_method", "(*twin)(&X).put()"},
	{"twin_method_value", "f := (*twin)(&X).put\nf()"},
	{"twin_method_expression", "f := (*twin).put\nf((*twin)(&X))"},
	{"twin_embedded", "o := struct{ *twin }{(*twin)(&X)}\no.put()\no.B = \"c\""},
	{"twin_interface", "var i interface{ put() } = (*twin)(&X)\ni.put()"},
	{"twin_interfaces", "list := []interface{ put() }{(*twin)(&X)}\nfor _, i := range list {\ni.put()\n}"},
	{"twin_generic", "PutAt((*other)(&X), other{A: 9})"},
	{"twin_inner", "p := (*within)(&X.N)\np.U = 9"},
	{"twin_inner_tags", "p := (*marked)(&X.N)\np.K[1] = 9"},
	{"twin_list", "p := (*three)(&X.L)\np[0] = 9"},
	{"twin_list_part", "p := (*three)(&X.L)[1:]\np[0] = 9"},
	{"twin_number", "p := (*tally)(&X.A)\n*p = 9"},
	{"twin_number_method", "(*tally)(&X.A).up()"},
	{"list_interface", "var i interface{ fill() } = &X\ni.fill()"},
	{"list_interfaces", "list := []interface{ fill() }{&X}\nfor _, i := range list {\ni.fill()\n}"},
	{"as", "s.B(errors.As(mistake(9), &X))"},
	{"as_any", "s.B(func(to any) bool { return errors.As(mistake(9), to) }(&X))"},
	{"decoder", "s.B(json.NewDecoder(strings.NewReader(`{\"A\": 9}`)).Decode(&X) == nil)"},
	{"decoder_interface", "var d interface{ Decode(any) error } = json.NewDecoder(strings.NewReader(`{\"A\": 9}`))\ns.B(d.Decode(&X) == nil)"},
	{"decoder_interfaces", "list := []interface{ Decode(any) error }{json.NewDecoder(strings.NewReader(`{\"A\": 9}`))}\nfor _, d := range list {\ns.B(d.Decode(&X) == nil)\n}"},
}

// copyTypes are what a case declares if its code has the word, in this order. One has a line
// for each embedded type.
var copyTypes = [][2]string{
	{"", "type num int"},
	{"base", "type base struct{ Z int }"},
	{"bump", "func (b *base) bump() { b.Z = 9 }"},
	{"next", "type number int\n\nfunc (n *number) next() { *n += 9 }"},
	{"fill", "type numbers [2]num\n\nfunc (n *numbers) fill() { n[1] = 9 }"},
	{"", "type inner struct {\n\tU int\n\tK [2]num\n}"},
	{"setInner", "func (i *inner) setInner() { i.U, i.K[0] = 9, 9 }"},
	{"", "type One struct {\n\tA int\n\tB string\n\tL [3]num\n\tN inner\nEMBEDDED}"},
	{"", "func (t One) show() string { return fmt.Sprint(t.A, t.B, t.L, t.N.U, t.N.KSHOWN) }"},
	{"set", "func (t *One) set() { t.A, t.L[2] = 9, 9 }"},
	{"mistake", "func (t One) Error() string { return \"one\" }\n\nfunc mistake(n int) error { return One{A: n} }"},
	{"itself", "func (t One) itself() One { return t }"},
	{"me", "func (t *One) me() *One { return t }"},
	{"give", "func give(t One) One { return t }"},
	{"other", "type other One"},
	{"nameless", "type nameless = struct {\n\tA int\n\tB string\n\tL [3]num\n\tN inner\nEMBEDDED}"},
	{"tagged", "type tagged struct {\n\tA int `json:\"a\"`\n\tB string `json:\"b\"`\n\tL [3]num\n\tN inner `x:\"n\"`\n}"},
	{"twin", "type twin One"},
	{"put", "func (t *twin) put() { t.A, t.L[2] = 9, 9 }"},
	{"within", "type within inner"},
	{"marked", "type marked struct {\n\tU int `json:\"u\"`\n\tK [2]num `json:\"k\"`\n}"},
	{"three", "type three [3]num"},
	{"tally", "type tally int"},
	{"up", "func (t *tally) up() { *t += 9 }"},
	{"outer", "type outer struct{ F One }"},
	{"deep", "type deep struct{ G outer }"},
	{"embeds", "type embeds struct{ One }"},
	{"global", "var global One"},
}

func listCopies() {
	start := "v := One{A: 5, B: \"b\", L: [3]num{1, 2, 3}, N: inner{U: 4}}\n"
	changed := func(place, change, x string) string {
		return strings.NewReplacer("CHANGE", "{\n"+regexp.MustCompile(`\bX\b`).ReplaceAllString(change, x)+"\n}", "SHOW", "s.T(v.show() + w.show())").Replace(place)
	}
	for j, change := range waysToChange {
		for i, place := range secondPlaces {
			if (i*8+j)%5 == 0 { // all of them take a minute
				addCopy(place[0]+"_and_"+change[0], start+"if back == 0 {\n"+changed(place[1], change[1], "v")+"\n} else {\n"+changed(place[1], change[1], "w")+"\n}\ns.T(v.show())", "back", "2")
			}
		}
		for i, place := range otherTypes {
			if (i*8+j)%2 == 0 {
				addCopy(place[0]+"_and_"+change[0], start+changed(place[2], change[1], place[1]), "once", "1")
			}
		}
		// q stands for &X, and *q for X.
		behind := strings.NewReplacer("&X.", "&q.", "&X", "q", "X.", "q.", "X", "*q").Replace(change[1])
		for i, place := range behindPointers {
			if (i*8+j)%3 == 0 {
				addCopy(place[0]+"_and_"+change[0], changed(place[1], behind, ""), "once", "1")
			}
		}
	}
	for i, body := range withoutPlace {
		body = "defer func() { s.Found(recover()) }()\nvar q *One\n_, _ = v, q\n" + strings.ReplaceAll(body, "; ", "\n")
		addCopy(fmt.Sprintf("nil_%02d", i), start+body, "once", "1")
		addCopy(fmt.Sprintf("nil_%02d_changed", i), start+"v.A++\n"+body, "once", "1")
	}
	for i, body := range twoPlaces {
		body = "q := &v\n_ = v\n" + strings.ReplaceAll(body, "; ", "\n") + "\ns.B(p == q)\ns.I(len(map[*One]int{p: 1, q: 2}))\ns.T(p.show() + q.show())"
		addCopy(fmt.Sprintf("place_%02d", i), start+strings.Replace(body, "&v", "&One{A: 5}", 1), "once", "1")
		addCopy(fmt.Sprintf("place_%02d_shared", i), start+body, "once", "1")
	}
}

// addCopy adds a case with the types that its code needs.
func addCopy(name, body, over, size string) {
	body = "_ = " + over + "\n" + body
	uses := map[string]bool{"": true}
	for _, t := range copyTypes {
		uses[t[0]] = uses[t[0]] || regexp.MustCompile(`\b`+t[0]+`\b`).MatchString(body)
	}
	uses["base"] = uses["base"] || uses["bump"] || strings.Contains(body, ".Z")
	uses["outer"] = uses["outer"] || uses["deep"]
	embedded, shown := "", ""
	for _, e := range [][3]string{{"base", "base", "t.Z"}, {"next", "number", "t.number"}, {"fill", "numbers", "t.numbers"}} {
		if uses[e[0]] {
			embedded += "\t" + e[1] + "\n"
			shown += ", " + e[2]
		}
	}
	code := ""
	for _, t := range copyTypes {
		if uses[t[0]] {
			code += strings.NewReplacer("EMBEDDED", embedded, "SHOWN", shown).Replace(t[1]) + "\n\n"
		}
	}
	// All these names belong to this case alone, also those of the fields, because a type also
	// counts as changed when that happens to another one with the same fields, and that of the
	// elements, because an array counts together with all others of its type.
	own := regexp.MustCompile(`\b(One|inner|other|nameless|tagged|twin|within|marked|three|tally|outer|deep|embeds|global|give|mistake|base|num|number|numbers|(s\.)?[ABFGKLNUZ])\b`)
	mine := func(code string) string {
		return own.ReplaceAllStringFunc(code, func(word string) string {
			if strings.HasPrefix(word, "s.") {
				return word // the recorder
			}
			return word + "_" + name
		})
	}
	fns = append(fns, fn{name: name, over: []string{over, size}, body: mine(body), code: mine(code)})
}
