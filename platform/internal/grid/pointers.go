package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// place is a way to get to something that a pointer can lead to. TYPE stands for its type,
// and VALUE and OTHER for two values of it.
type place struct {
	name string
	code string // makes the pointer p to a TYPE that is VALUE
	at   string // leads there without p
	top  string // code outside of the function
	end  string // what comes last
	only func(k kind) bool
}

// literal reports whether the value of k is written as TYPE{...}.
func literal(k kind) bool { return strings.HasPrefix(k.value, k.name+"{") }

// embeds reports whether a struct can embed values of k.
func embeds(k kind) bool { return regexp.MustCompile(`^\*?[A-Za-z0-9]+$`).MatchString(k.name) }

var spots = []place{
	{name: "variable", code: "var v1 TYPE = VALUE\np := &v1", at: "v1"},
	{name: "field", code: "var h1 struct { A int; F TYPE; B string }\nh1.F = VALUE\np := &h1.F", at: "h1.F"},
	{name: "field_behind", code: "h1 := &struct { A int; F TYPE }{F: VALUE}\np := &h1.F", at: "h1.F"},
	{name: "field_inside", code: "var h1 struct { In struct { F TYPE }; L [2]struct { F TYPE } }\nh1.L[1].F = VALUE\nh1.In = h1.L[1]\nh2 := h1\np := &h1.L[1].F", at: "h1.L[1].F", end: "s.All(h1.In.F, h2.L[1].F)"},
	{name: "field_of_copy", code: "var h1 struct { A int; F TYPE }\nh1.F = OTHER\no1 := &h1.F\nh2 := h1\nh2.F = VALUE\np := &h2.F", at: "h2.F", end: "s.All(*o1, h1.F)"},
	{name: "field_inside_copy", code: "var h1 struct { In struct { F TYPE }; L [2]struct { F TYPE } }\nh1.L[1].F = OTHER\no1, o2 := &h1.L[1].F, &h1.In.F\nh2 := h1\nh2.L[1].F = VALUE\np := &h2.L[1].F", at: "h2.L[1].F", end: "s.All(*o1, *o2, h1.L[1].F, h2.In.F)"},
	{name: "field_of_element", code: "l1 := []struct { F TYPE }{{}, {VALUE}}\np := &l1[1].F", at: "l1[1].F"},
	{name: "element", code: "l1 := []TYPE{OTHER, VALUE, OTHER}\np := &l1[1]", at: "l1[1]"},
	{name: "element_of_part", code: "l1 := []TYPE{OTHER, OTHER, VALUE}\nl2, j1 := l1[1:], 1\np := &l2[j1]", at: "l1[j1+1]"},
	{name: "array", code: "a1 := [3]TYPE{OTHER, VALUE}\np := &a1[1]", at: "a1[1]"},
	{name: "array_at", code: "a1, j1 := [3]TYPE{OTHER, VALUE}, 1\na2 := a1\np := &a1[j1]", at: "a1[1]", end: "s.A(a2[1])"},
	{name: "array_behind", code: "a1, j1 := &[2]TYPE{1: VALUE}, 1\np := &a1[j1]", at: "a1[j1]"},
	{name: "array_inside", code: "a1 := [2][2]TYPE{1: {VALUE}}\np := &a1[1][0]", at: "a1[1][0]"},
	{name: "array_in_slice", code: "l1 := [][2]TYPE{{}, {1: VALUE}}\np := &l1[1][1]", at: "l1[1][1]"},
	{name: "array_sliced", code: "a1 := [3]TYPE{1: VALUE}\nl1 := a1[:]\np := &l1[1]", at: "a1[1]"},
	{name: "array_sliced_behind", code: "a1 := &[3]TYPE{1: VALUE}\nl1 := a1[1:2]\np := &a1[1]", at: "l1[0]"},
	{name: "slice_in_slice", code: "l1 := [][]TYPE{{VALUE}}\np := &l1[0][0]", at: "l1[0][0]"},
	{name: "slice_in_map", code: "m1 := map[string][]TYPE{\"a\": {VALUE}}\np := &m1[\"a\"][0]", at: "m1[\"a\"][0]"},
	{name: "pointer_in_map", code: "m1 := map[int]*struct { F TYPE }{1: {VALUE}}\np := &m1[1].F", at: "m1[1].F"},
	{name: "new", code: "p := new(TYPE)\ns.A(*p)\n*p = VALUE\nq1 := p", at: "(*q1)"},
	{name: "new_value", code: "var v1 TYPE = VALUE\np := new(v1)\nq1 := p", at: "(*q1)", end: "s.A(v1)"},
	{name: "literal", code: "p := &VALUE\nq1 := p", at: "(*q1)", only: literal},
	{name: "literal_in_list", code: "l1 := []*TYPE{nil, VALUE_ALONE}\np := l1[1]", at: "(*l1[1])", only: literal},
	{name: "loop", code: "var ps []*TYPE\nfor _, v := range []TYPE{VALUE, OTHER} {\nps = append(ps, &v)\n}\np := ps[0]", at: "(*ps[0])", end: "s.A(*ps[1])"},
	{name: "loop_for", code: "var ps []*TYPE\nvar start TYPE = VALUE\nfor i, v := 0, start; i < 3; i++ {\nps = append(ps, &v)\nif i == 1 {\nv = OTHER\n}\n}\np := ps[0]", at: "(*ps[0])", end: "s.All(*ps[1], *ps[2])"},
	{name: "loop_over", code: "var ps []*TYPE\nfor v := range func(yield func(TYPE) bool) { _ = yield(VALUE) && yield(OTHER) } {\nps = append(ps, &v)\n}\np := ps[0]", at: "(*ps[0])", end: "s.A(*ps[1])"},
	{name: "loop_set", code: "var v1 TYPE\np := &v1\nfor _, v1 = range []TYPE{OTHER, VALUE} {\ns.A(*p)\n}", at: "v1"},
	{name: "parameter", code: "p, q1 := func(v TYPE) (*TYPE, **TYPE) {\np := &v\nreturn &v, &p\n}(VALUE)", at: "(**q1)"},
	{name: "result", code: "x1, p := func() (v TYPE, p *TYPE) {\np = &v\nv = OTHER\nreturn VALUE, p\n}()\nq1 := p", at: "(*q1)", end: "s.A(x1)"},
	{name: "package", top: "var top_NAME TYPE = VALUE\n", code: "top_NAME = VALUE\np := &top_NAME", at: "top_NAME"},
	{name: "package_field", top: "var top_NAME struct { F TYPE; L []TYPE }\n", code: "top_NAME.F = VALUE\np := &top_NAME.F", at: "top_NAME.F"},
	{name: "package_start", top: "var top_NAME, to_NAME = start_NAME()\n\nfunc start_NAME() (TYPE, **TYPE) {\nvar v TYPE = VALUE\np := &v\nreturn v, &p\n}\n", code: "p := *to_NAME\n*p = VALUE", at: "(**to_NAME)", end: "s.A(top_NAME)"},
	{name: "caught", code: "var v1 TYPE = VALUE\nget1 := func() *TYPE { return &v1 }\np := get1()", at: "(*get1())"},
	{name: "pointer", code: "var v1 TYPE = VALUE\nq1 := &v1\npp1 := &q1\np := *pp1", at: "(**pp1)"},
	{name: "asked", code: "var p *TYPE\nvar x1 TYPE = VALUE\nswitch v := any(x1).(type) {\ncase TYPE:\np = &v\n}\nq1 := p", at: "(*q1)", end: "s.A(x1)"},
	{name: "asked_ok", code: "var x1 TYPE = VALUE\nv1, ok1 := any(x1).(TYPE)\np := &v1", at: "v1", end: "s.All(x1, ok1)"},
	{name: "from_map", code: "m1 := map[int]TYPE{1: VALUE}\nv1, ok1 := m1[1]\np := &v1", at: "v1", end: "s.All(m1[1], ok1)"},
	{name: "results", code: "v1, n1 := func() (TYPE, int) { return VALUE, 1 }()\np := &v1", at: "v1"},
	{name: "embedded", code: "type base struct { F TYPE }\ntype top struct { base; N int }\nh1 := top{base{VALUE}, 1}\nh2 := h1\np := &h1.F", at: "h1.base.F", end: "s.A(h2.F)"},
	{name: "embedded_pointer", code: "type base struct { F TYPE }\ntype top struct { N int; *base }\nh1 := top{1, &base{VALUE}}\nh2 := h1\np := &h1.F", at: "h1.F", end: "s.A(h2.F)"},
	{name: "embedded_itself", code: "h1 := struct { TYPE; N int }{VALUE, 1}\nh2 := h1\np := &h1.SHORT", at: "h1.SHORT", end: "s.A(h2.SHORT)", only: embeds},
	{name: "converted", code: "type twin TYPE\nvar v1 twin = twin(VALUE)\np := (*TYPE)(&v1)", at: "(*(*TYPE)(&v1))", end: "s.A((TYPE)(v1))"},
	{name: "converted_there", code: "type twin TYPE\nvar v1 TYPE = VALUE\nq1 := (*twin)(&v1)\np := (*TYPE)(q1)", at: "v1", end: "s.A((TYPE)(*q1))"},
	{name: "converted_field", code: "type twin struct { A int; F TYPE }\nvar h1 struct { A int `json:\"x\"`; F TYPE `json:\"y\"` }\nq1 := (*twin)(&h1)\nh2 := *q1\nh1.F = VALUE\np := &q1.F", at: "h1.F", end: "s.All(q1.F, h2.F)"},
	{name: "converted_list", code: "type twin struct { F TYPE }\nl1 := []struct { F TYPE `json:\"y\"` }{{OTHER}, {VALUE}}\nl2 := ([]struct { F TYPE })(l1)\nq1 := (*twin)(&l2[1])\np := &q1.F", at: "l1[1].F", end: "s.All(l2[1].F, q1.F)"},
	{name: "generic", code: "var v1 TYPE = VALUE\np := Addr(v1)\nq1 := p", at: "(*q1)", end: "s.A(v1)"},
	{name: "generic_field", code: "var v1 TYPE = VALUE\nh1 := Two[int, TYPE]{1, v1}\np := h1.Seconds()", at: "h1.Second", end: "s.A(v1)"},
}

// What can be done with a pointer to something that is reached as AT, too. CHANGE(x)
// changes x, and OTHERS(x) stands for s.B(x), where x compares pointers to different
// variables. Go doesn't say what comes out if these have no size.
var withPointer = []string{
	"s.A(*p)\n*p = OTHER\ns.A(AT)\nAT = VALUE\ns.A(*p)",
	"CHANGE(*p)\ns.All(AT, *p)\nCHANGE(AT)\ns.All(AT, *p)",
	"c := *p\nCHANGE(c)\ns.All(c, AT)\nd := AT\nAT = OTHER\ns.All(d, *p)",
	"q := &AT\ns.B(p == q)\ns.B(p != q)\ns.B(any(p) == any(q))\nm := map[*TYPE]int{p: 1}\nm[q] += 2\ns.I(m[p])\ns.I(len(m))\n_, ok := any(q).(*TYPE)\ns.B(ok)",
	"o := new(TYPE)\n*o = OTHER\n*o, *p = *p, *o\ns.All(*o, AT)\no, p = p, o\ns.All(*o, *p, AT)\nOTHERS(o == p)\ns.B(o == &AT)",
	"func(p *TYPE) {\nCHANGE(*p)\n}(p)\nfunc(p *TYPE) {\np = new(TYPE)\n*p = OTHER\n}(p)\ns.A(AT)",
	"type pair struct { P *TYPE; N int }\nx := pair{p, 1}\ny := x\n*y.P = OTHER\ns.A(AT)\ns.B(x == y)\ny.P = nil\ns.B(x == y)\ns.B(y.P == nil)\ns.A(*x.P)",
	"get, set := func() TYPE { return *p }, func(v TYPE) { *p = v }\nset(OTHER)\ns.A(AT)\nAT = VALUE\ns.A(get())",
	"l := []*TYPE{p, nil, p}\nfor _, q := range l {\nif q != nil {\nCHANGE(*q)\n}\n}\ns.A(AT)\nclear(l)\ns.B(l[0] == nil)\ns.A(*p)",
	"pp := &p\n**pp = OTHER\ns.A(AT)\n*pp = new(TYPE)\ns.A(*p)\nOTHERS(*pp == &AT)\nAT = VALUE\nCHANGE(AT)\ns.A(*p)",
	"x := any(p)\nif q, ok := x.(*TYPE); ok {\n*q = OTHER\n}\ns.A(AT)\nswitch q := x.(type) {\ncase nil:\ns.I(0)\ncase *TYPE:\n*q = VALUE\nCHANGE(*q)\n}\ns.A(AT)",
	"s.T(fmt.Sprintf(\"%T\", p))\ns.B(fmt.Sprintf(\"%p\", p) == fmt.Sprintf(\"%p\", &AT))\ns.T(fmt.Sprintf(\"%p\", p)[:2])",
	"t := AT\n*p = t\nAT = *p\nAT, *p = *p, AT\nCHANGE(t)\ns.All(AT, t)\nvar n *TYPE\ns.B(n == p)\nn = p\ns.B(n == p)\ns.A(*n)",
	"for _, q := range []*TYPE{p} {\n*q = OTHER\nq = nil\n}\ns.A(AT)\nfor i := range 2 {\nif i == 0 {\n*p = VALUE\ncontinue\n}\nCHANGE(*p)\n}\ns.A(AT)",
	"b := struct { P *TYPE; Q **TYPE }{P: p}\nb.Q = &b.P\n**b.Q = OTHER\n*b.Q = nil\ns.B(b.P == nil)\ns.A(AT)\nb.P = &AT\nCHANGE(**b.Q)\ns.A(*p)",
}

// JSON for a pointer, of the kinds of values that can have JSON.
const withJSON = "var o TYPE = OTHER\ndata, err := json.Marshal(p)\ns.All(string(data), err == nil)\ndata, err = json.Marshal(&o)\ns.All(string(data), err == nil)\nerr = json.Unmarshal(data, p)\ns.All(err == nil, AT)\nerr = json.Unmarshal([]byte(\"null\"), p)\ns.All(err == nil, AT)\nAT = VALUE\npp := &p\nerr = json.Unmarshal(data, pp)\ns.All(err == nil, AT)\nerr = json.Unmarshal([]byte(\"null\"), pp)\ns.All(err == nil, p == nil, AT)\nerr = json.Unmarshal(data, pp)\ns.All(err == nil, *p, AT)\nCHANGE(*p)\ns.A(AT)\nb := struct { P *TYPE; Q **TYPE; L []*TYPE }{P: &AT}\nerr = json.Unmarshal([]byte(`{\"P\": `+string(data)+`, \"Q\": `+string(data)+`, \"L\": [`+string(data)+`, null]}`), &b)\ns.All(err == nil, AT, **b.Q, *b.L[0], b.L[1] == nil)\ndata, err = json.Marshal(b)\ns.All(string(data), err == nil)\nfor _, wrong := range []string{`[]`, `{}`, `5`, `\"a\"`, `true`, `[5, \"a\"]`, `-1`, `300`, `1.5`, `{\"a\": 1, \"X\": 2}`, ``, `nul`} {\nerr = json.Unmarshal([]byte(wrong), &AT)\ns.All(err == nil, AT)\n}"

var haveJSON = strings.Fields("bool int int8 Num int16 int32 int64 uint8 uint16 uint32 Word uint64 uint Long float64 complex64 string Tag Pair *Pair Loose None [2]int Few []int Names map[string]int Table")

// Arrays of three TYPE that are {VALUE, OTHER, VALUE}.
var arrays = []place{
	{name: "variable", code: "a1 := [3]TYPE{VALUE, OTHER, VALUE}", at: "a1"},
	{name: "behind", code: "a1 := &[3]TYPE{VALUE, OTHER, VALUE}", at: "(*a1)"},
	{name: "field", code: "h1 := struct { N int; A [3]TYPE }{A: [3]TYPE{VALUE, OTHER, VALUE}}", at: "h1.A"},
	{name: "inside", code: "a1 := [2][3]TYPE{1: {VALUE, OTHER, VALUE}}", at: "a1[1]"},
	{name: "in_slice", code: "l1 := [][3]TYPE{{}, {VALUE, OTHER, VALUE}}", at: "l1[1]"},
	{name: "package", top: "var top_NAME [3]TYPE\n", code: "top_NAME = [3]TYPE{VALUE, OTHER, VALUE}", at: "top_NAME"},
}

var withArray = []string{
	"l := AT[:]\nl[1] = VALUE\nCHANGE(AT[0])\ns.All(len(l), l[0], AT[0], AT[1])\nCHANGE(l[2])\ns.All(l[2], AT[2])",
	"p := &AT\np[1] = VALUE\n(*p)[0] = OTHER\ns.All(AT[0], AT[1], p[2], len(p), cap(p), len(*p))\nCHANGE(p[2])\ns.A(AT[2])",
	"p := &AT\nfor i, x := range p {\np[2] = OTHER\ns.All(i, x)\n}\nfor i := range p {\ns.I(i)\n}\nfor range p {\ns.I(5)\n}",
	"for i, x := range AT {\nAT[2] = OTHER\ns.All(i, x)\n}\nfor i, x := range AT[:] {\nAT[2] = VALUE\nCHANGE(x)\ns.All(i, x, AT[i])\n}",
	"l := AT[1:]\nl = append(l[:1], VALUE)\ns.All(AT[2], len(l))\nl = append(l[:0], VALUE, OTHER)\ns.All(AT[1], AT[2])\nl = append(l, VALUE)\nl[0] = OTHER\ns.All(AT[1], l[0], l[2], len(l))",
	"s.I(copy(AT[:], []TYPE{OTHER, VALUE}))\ns.All(AT[0], AT[1], AT[2])\ns.I(copy(AT[1:], AT[:]))\ns.All(AT[0], AT[1], AT[2])\ns.I(copy(AT[:2], AT[1:]))\ns.All(AT[0], AT[1], AT[2])",
	"b, p := AT, &AT\n*p = [3]TYPE{}\ns.All(b[0], AT[0])\n*p, b = b, *p\ns.All(b[0], AT[0], p[0])\nb = *p\nCHANGE(b[0])\ns.All(b[0], AT[0])",
	"p, l := &AT, AT[1:]\ns.B(p == &AT)\ns.B(&p[1] == &l[0])\ns.B(&AT[0] == &p[:][0])\nOTHERS(&p[1] == &AT[2])\nm := map[*[3]TYPE]int{p: 1}\nm[&AT]++\ns.I(m[p])",
	"l := AT[:]\nc := ([3]TYPE)(l)\nc[0] = OTHER\ns.All(AT[0], c[0], c[1])\nd := ([2]TYPE)(l[1:])\nl[1] = VALUE\nCHANGE(d[1])\ns.All(d[0], d[1], AT[1], AT[2])\ns.I(len(([0]TYPE)(l)))",
	"clear(AT[1:])\ns.All(AT[0], AT[1], AT[2])\np := &AT\nclear(p[:1])\ns.A(AT[0])",
	"x := [2][3]TYPE{AT}\np := &x[1]\n*p = x[0]\np[0] = OTHER\nCHANGE(p[2])\ns.All(x[0][0], x[1][0], x[0][2], x[1][2], AT[0], AT[2])\nfor i := range x {\nq := &x[i]\nq[1] = VALUE\n}\nfor _, r := range x {\nr[1] = OTHER\n}\ns.All(x[0][1], x[1][1], AT[1])",
	"func(p *[3]TYPE, l []TYPE) {\np[0], p[1] = p[1], p[0]\nl[1], l[2] = l[2], l[1]\n}(&AT, AT[:])\ns.All(AT[0], AT[1], AT[2])",
	"x := any(&AT)\nif p, ok := x.(*[3]TYPE); ok {\np[0] = OTHER\n}\n_, ok := x.(*[2]TYPE)\ns.B(ok)\ns.All(AT[0], x == any(&AT))\ns.T(fmt.Sprintf(\"%T\", x))",
	"l := AT[:1]\nm := l[1:3]\nm[0] = VALUE\ns.All(AT[1], len(m), len(l))\nn := append(l, VALUE)\nn[0] = OTHER\ns.All(AT[0], AT[1])",
	"ps := []*TYPE{&AT[0], &AT[1], &AT[2]}\n*ps[1], *ps[0] = *ps[0], *ps[1]\ns.All(AT[0], AT[1])\nl := AT[:]\nCHANGE(l[1])\ns.All(*ps[1], *ps[2])\nAT = [3]TYPE{}\ns.All(*ps[0], *ps[1])",
	"type box struct { A [3]TYPE; N int }\nx := box{A: AT}\ny := x\np := &y\np.A[0] = OTHER\nl := p.A[:]\nl[1] = VALUE\nx.N++\ns.All(x.A[0], y.A[0], x.A[1], y.A[1], AT[0], y.N)\n*p = x\ns.All(l[0], l[1])",
}

// Slices that go on behind their length, and slices with a capacity.
var withRoom = []string{
	"l := make([]TYPE, 1, 4)\nl[0] = VALUE\nm := l[:3]\ns.All(cap(l), cap(m[2:]), cap(m[1:1:2]), m[0], m[1], m[2])\nm[1] = OTHER\nCHANGE(m[2])\nn := l[1:3]\ns.All(n[0], n[1])\np := &n[1]\n*p = VALUE\ns.All(m[2], *p)\no := append(l, VALUE)\ns.All(m[1], len(o))\nCHANGE(o[1])\ns.All(n[0], m[1])",
	"l := []TYPE{VALUE, OTHER, VALUE}\nm := append(l[:1:1], OTHER)\nCHANGE(m[0])\ns.All(l[0], l[1], m[0], m[1])\nm = append(l[:1], VALUE)\nCHANGE(m[1])\ns.All(l[1], l[2])\nm = append(l[1:2:3], OTHER)\ns.All(l[2], len(m))\nm = append(m, VALUE)\nm[0] = OTHER\ns.All(l[1], m[0], m[2])",
	"l := append(([]TYPE)(nil), VALUE, OTHER)\nl = l[:0]\nm := l[:2]\ns.All(m[0], m[1])\nl = append(l, OTHER)\ns.A(m[0])\nCHANGE(l[:2][1])\ns.A(m[1])",
	"l := make([]TYPE, 0, 3)\nfor range 3 {\nl = l[:len(l)+1]\nCHANGE(l[len(l)-1])\n}\ns.All(l[0], l[1], l[2])\nl[1] = VALUE\nl = l[2:]\ns.A(l[0])",
	"l := make([]TYPE, 2, 5)\ns.I(copy(l[:5], []TYPE{VALUE, OTHER, VALUE}))\ns.All(l[0], l[1], l[:3][2], l[3:4][0])\nm := l[4:5:5]\nl[:5][4] = OTHER\ns.A(m[0])\nclear(l[1:4])\ns.All(l[0], l[1], l[:4][2])\nl = append(l[4:4], VALUE)\ns.A(m[0])",
	"a := [4]TYPE{VALUE, OTHER, VALUE, OTHER}\nl := append(a[:1:2], VALUE)\nl = append(l, VALUE)\nCHANGE(l[0])\ns.All(a[0], a[1], a[2], l[0], l[2])\nm := (&a)[1:2:3]\nm = append(m, OTHER)\nCHANGE(m[:2][1])\ns.All(a[2], m[1], len(m[:1:1]))",
	"j := 3\nl := make([]TYPE, 1, j)\nfor i, x := range l[1:j] {\nl[:j][i] = VALUE\ns.All(i, x)\n}\ns.All(l[0], l[:j][1], l[:2:2][1])\nf := func(l ...TYPE) int { return len(l) }\ns.I(f(l[:j]...))\nl = append(l, l[1:j]...)\ns.All(len(l), l[1], l[2])",
}

// own is a type with methods, of which put needs a pointer and changes the value.
type own struct{ name, value, other, put, get, putSig, getSig string }

var owns = []own{
	{"Counter", "5", "7", "Add(2)", "Text()", "Add(int) string", "Text() string"},
	{"Stack", `Stack{"a", "b"}`, "nil", `Push("c")`, "Text()", "Push(string) int", "Text() string"},
	{"Set", `Set{"a": 1}`, `Set{"b": 2, "c": 3}`, `Put("d")`, "Text()", "Put(string) int", "Text() string"},
	{"Flag", "true", "false", "Flip()", "Text()", "Flip() bool", "Text() string"},
	{"Word2", `"ab"`, `"c"`, `Append("d", "e")`, "Text()", "Append(...string) (string, int)", "Text() string"},
	{"Hook", "func(n int) int { return n + 1 }", "func(n int) int { return n * 3 }", "Twice()", "Text()", "Twice()", "Text() string"},
	{"Board", "Board{{1, 2}, {3, 4}}", "Board{}", "Turn(1)", "Text()", "Turn(int) *Board", "Text() string"},
	{"Level", "0.1", "16777216", "Raise()", "Text()", "Raise() float32", "Text() string"},
	{"Card", `Card{"a", []int{1}}`, `Card{}`, "Next()", "Text()", "Next() *Card", "Text() string"},
}

var withMethods = []string{
	"var v TYPE = VALUE\nTAKE(v.PUT)\ns.T(v.GET)\np := &v\nTAKE(p.PUT)\nTAKE((*p).PUT)\ns.T(p.GET)\ns.T((*p).GET)\nTAKE((&v).PUT)\ns.T((&v).GET)",
	"var v TYPE = VALUE\nput, get := v.PUTS, v.GETS\nTAKE(put(ARGS))\ns.T(get())\ns.T(v.GET)\nv = OTHER\nTAKE(put(ARGS))\ns.T(v.GET)\ns.T(get())",
	"var v TYPE = VALUE\np := &v\nput, get := p.PUTS, p.GETS\nTAKE(put(ARGS))\np = new(TYPE)\nTAKE(put(ARGS))\ns.T(get())\ns.All(v.GET, p.GET)",
	"var v TYPE = VALUE\nput, get, get2 := (*TYPE).PUTS, TYPE.GETS, (*TYPE).GETS\nTAKE(put(&vCOMMA ARGS))\ns.All(get(v), get2(&v))",
	"var v TYPE = VALUE\nvar x interface { PUTSIG } = &v\nTAKE(x.PUT)\ns.T(v.GET)\nput := x.PUTS\nTAKE(put(ARGS))\ns.T(v.GET)\n_, ok := any(v).(interface { PUTSIG })\ns.B(ok)\n_, ok = any(v).(interface { GETSIG })\ns.B(ok)\ny, ok := any(&v).(interface { PUTSIG; GETSIG })\ns.B(ok)\nTAKE(y.PUT)\ns.T(y.GET)",
	// Embedded, as a value and as a pointer, and one level further in.
	"type top struct { TYPE; N int }\nt := top{VALUE, 1}\nTAKE(t.PUT)\ns.T(t.GET)\nu := t\nTAKE(u.PUT)\ns.All(t.GET, u.GET)\nput, get := t.PUTS, t.GETS\nTAKE(put(ARGS))\ns.All(t.GET, get())\np := &t\nTAKE(p.PUT)\nTAKE(p.TYPE.PUT)\ns.T(p.GET)",
	"type top struct { TYPE; N int }\nt := top{VALUE, 1}\nTAKE((*top).PUTS(&tCOMMA ARGS))\ns.All(top.GETS(t), (*top).GETS(&t))\nvar x any = t\n_, ok := x.(interface { PUTSIG })\ns.B(ok)\n_, ok = x.(interface { GETSIG })\ns.B(ok)\nx = &t\ny, ok := x.(interface { PUTSIG })\ns.B(ok)\nTAKE(y.PUT)\ns.T(t.GET)",
	"type top struct { N int; *TYPE }\nvar v TYPE = VALUE\nt := top{1, &v}\nTAKE(t.PUT)\ns.T(v.GET)\nu := t\nTAKE(u.PUT)\ns.All(t.GET, u.GET)\nput, get := t.PUTS, t.GETS\nt.TYPE = new(TYPE)\nTAKE(put(ARGS))\ns.All(v.GET, get(), t.GET)\nvar x any = u\ny, ok := x.(interface { PUTSIG; GETSIG })\ns.B(ok)\nTAKE(y.PUT)\ns.T(v.GET)",
	"type top struct { TYPE; N int }\ntype outer struct { *top }\ntype most struct { L []int; outer }\nm := most{nil, outer{&top{VALUE, 1}}}\nTAKE(m.PUT)\ns.T(m.GET)\nn := m\nTAKE(n.PUT)\ns.All(m.GET, n.top.GET)\nvar x interface { PUTSIG } = m\nTAKE(x.PUT)\nput := m.PUTS\nm.top = &top{OTHER, 2}\nTAKE(put(ARGS))\ns.All(m.GET, n.GET)",
	// In lists and maps, and what a function gives.
	"var v TYPE = VALUE\nl, j := []TYPE{VALUE, OTHER}, 1\nTAKE(l[0].PUT)\nTAKE(l[j].PUT)\nfor i := range l {\nTAKE(l[i].PUT)\n}\nfor _, x := range l {\nTAKE(x.PUT)\n}\ns.All(l[0].GET, l[1].GET)\nm := map[string]*TYPE{\"a\": &v, \"b\": &l[1]}\nTAKE(m[\"a\"].PUT)\nTAKE(m[\"b\"].PUT)\ns.All(v.GET, l[1].GET)\nn := map[string]TYPE{\"a\": VALUE}\ns.T(n[\"a\"].GET)",
	"j := 1\na := [2]TYPE{1: VALUE}\nTAKE(a[0].PUT)\nTAKE(a[j].PUT)\npa := &a\nTAKE(pa[j].PUT)\nb := a\nTAKE(b[1].PUT)\ns.All(a[0].GET, a[1].GET, b[1].GET)\nx := a[:]\nTAKE(x[j].PUT)\ns.T(a[1].GET)",
	"var v TYPE = VALUE\nget := func() *TYPE { s.T(\"get\"); return &v }\nTAKE(get().PUT)\ns.T(get().GET)\nput := get().PUTS\nTAKE(put(ARGS))\nTAKE(put(ARGS))\ns.T(v.GET)\ns.T(func() TYPE { return v }().GET)\nTAKE(Addr(v).PUT)\ns.T(v.GET)",
	// Nil pointers.
	"var n *TYPE\nput := n.PUTS\ns.B(put == nil)\nTAKE(put(ARGS))",
	"var n *TYPE\ns.I(1)\nTAKE(n.PUT)\ns.I(2)",
	"var n *TYPE\ns.I(1)\nget := n.GETS\ns.I(2)\ns.T(get())",
	// If Go's compiler could see which type is in x, the words of the failure would be others.
	"var n *TYPE\nx := []interface { GETSIG }{n}\ns.B(x[0] == nil)\ns.T(x[0].GET)",
	"type top struct { *TYPE }\nvar t top\nput := t.PUTS\ns.I(1)\nTAKE(put(ARGS))",
	"type top struct { *TYPE }\nvar t top\ns.I(1)\nget := t.GETS\ns.I(2)\ns.T(get())",
	"type top struct { TYPE }\nvar t *top\ns.I(1)\nput := t.PUTS\ns.I(2)\nTAKE(put(ARGS))",
	"type top struct { N int; TYPE }\nvar t *top\ns.I(1)\ns.T(t.GET)",
}

// Statements that do more than one thing with pointers. f, g and h note that they are called,
// and lead to x, y and z.
var inOrder = []string{
	"*p, *q = *q, *p",
	"p, *p = q, 5\ns.I(*p)",
	"*p, p = 7, q\ns.I(*p)",
	"p, q = q, p\n*p, *q = 5, 6",
	"*p, *p = 5, 6",
	"x, *p = *p+1, x+5",
	"*p, x = 5, 6",
	"y, *p = *p, y",
	"*f() += 5",
	"*f() += *g()",
	"*f()++\n*g()--",
	"*f(), *g() = *h(), 9",
	"*f(), *f() = 8, 9",
	"*f() = *f() + *g()",
	"a[*f()] = *g()",
	"pa[*f()], *g() = *h(), pa[0]",
	"i := 0\ni, pa[i] = 2, 5\npa[i], i = 6, 1\ns.I(i)",
	"i := 0\ni, *(&a[i]) = 2, 5\ns.I(i)",
	"l := a[1:]\nl, l[0] = l[1:], 9\ns.I(len(l))",
	"l := a[:]\nl[0], l = 9, nil\ns.I(len(l))",
	"b := struct { P *int; N int }{p, 1}\nb.P, *b.P = q, 9\n*b.P, b.N = b.N, *b.P\ns.I(b.N)",
	"b := &struct { P *int; N int }{p, 1}\nc := b\nb, *b.P, b.N = nil, 5, 6\ns.B(b == nil)\ns.I(c.N)",
	"m := map[string]*int{\"a\": p}\n*m[\"a\"]++\nm[\"a\"], *m[\"a\"] = q, 9\n*m[\"a\"] <<= 2",
	"m := map[string]*int{\"a\": p}\n*m[\"b\"]++",
	"m := map[int]int{}\nm[*f()], *g() = *h(), 7\nm[*p]++\ns.All(len(m), m[*p])",
	"m := map[*int]int{p: 1, q: 2}\nm[p], m[q] = m[q], m[p]\np, m[p] = q, 9\ndelete(m, q)\ns.All(len(m), m[p], m[&x])",
	"for *p = range 3 {\ns.I(x)\n}",
	"for *p, *q = range []int{4, 5} {\ns.All(x, y)\n}",
	"for *p, a[*p] = range []int{4, 5} {\n}",
	"for _, *f() = range []int{4, 5} {\ns.I(x)\n}",
	"for i, x := range pa {\npa[2] = 9\ns.All(i, x)\n}",
	"for i, x := range *pa {\npa[2] = 9\ns.All(i, x)\n}",
	"for i := range *pa {\ns.I(i)\npa = nil\n}",
	"switch *p {\ncase *q:\ns.I(1)\ncase x:\ns.I(2)\n}",
	"switch p {\ncase q:\ns.I(1)\ncase &x:\ns.I(2)\n}",
	"if p := &y; *p == 2 && p != q {\ns.I(1)\n} else if *p > 1 {\ns.I(2)\n}",
	"*new(int) = 5\n*new([]int) = nil\ns.I(*new(int))",
	"pp, r := &p, &x\n**pp = 5\n*pp = q\n**pp++\ns.All(*r, p == q)",
	"pp := &p\n*pp, **pp = q, 9",
	"pp := &p\n**pp, *pp = 9, q",
	"func() { *p = 5; p = q }()\n*p = 6",
	"x := 10\nx, y := *p, x\ns.All(x, y)",
	"p := &z\n*p, y = y, *p\ns.I(*p)",
	"*(&x) = *&y\n*&*p = 3",
	"t := struct { N int; L [2]int }{1, a2}\npt := &t\npt.L, pt.N = [2]int{pt.N, 5}, pt.L[1]\ns.All(t.N, t.L[0], t.L[1])",
	"t := struct { N int; L [2]int }{1, a2}\npt := &t\nu := *pt\npt.L[0], *pt = 9, u\ns.All(t.N, t.L[0], u.L[0])",
	"a2, *(&a2) = [2]int{a2[1], a2[0]}, [2]int{7, 8}\ns.I(a2[0])",
	"pb := &a2\n*pb, pb[0] = [2]int{5, 6}, 7\npb[1], *pb = 8, [2]int{9, pb[1]}",
	"x |= *p << 3\n*p &^= 1\n*p %= 5\ny = -*p\nz = ^*q",
	"n := *p\nn++\nr := p\n*r++\ns.All(n, *p)",
	"var e error\npe := &e\n*pe = strconv.ErrSyntax\ns.A(e)\n*pe, e = nil, *pe\ns.A(e)",
	"s1, s2 := \"a\", \"b\"\nt := &s1\n*t += s2 + *t\nt, *t = &s2, *t+\"c\"\n*t += (*t)[:1]\ns.All(s1, s2, len(*t))",
	"f1 := func(n int) int { return n + 1 }\npf := &f1\ng1 := *pf\n*pf = func(n int) int { return g1(n) * 2 }\ns.All(f1(1), (*pf)(2), g1(3))",
	"l1 := []int{1, 2}\npl := &l1\n*pl = append(*pl, 3)\n(*pl)[0] = 9\nl2 := *pl\n*pl = (*pl)[1:]\ns.All(l1, l2, len(*pl))",
	"m1 := map[string]int{}\npm := &m1\n(*pm)[\"a\"] = 5\n*pm = map[string]int{\"b\": 1}\nm1[\"c\"]++\ns.All(len(*pm), (*pm)[\"a\"], (*pm)[\"c\"])",
}

// What fails, with IT for a TYPE that a nil pointer or a missing thing should lead to.
var missing = []string{
	"var n *TYPE\ns.A(*n)",
	"var n *TYPE\n*n = VALUE",
	"var n *TYPE\nCHANGE(*n)",
	"var n *TYPE\n_ = *n\ns.I(1)",
	"var n *TYPE\np := &*n\ns.B(p == nil)",
	"var n *TYPE\nvar x TYPE = VALUE\n*n, x = x, *n\ns.A(x)",
	"var n *TYPE\nvar x TYPE = VALUE\nx, *n = OTHER, x\ns.A(x)",
	"var n *TYPE\nx := any(*n)\ns.B(x == nil)",
	"var n *TYPE\nl := []TYPE{VALUE}\nl = append(l, *n)\ns.I(len(l))",
	"var n *TYPE\nfor range 2 {\ns.I(1)\n*n = VALUE\n}",
	"var n **TYPE\ns.A(**n)",
	"n := new(*TYPE)\ns.B(*n == nil)\n**n = VALUE",
	"var n *struct { A int; F TYPE }\ns.I(1)\np := &n.F\ns.I(2)\ns.A(*p)",
	"var n *struct { A int; F TYPE }\nn.F = VALUE",
	"var n *struct { A int; F struct { G TYPE } }\ns.I(1)\np := &n.F.G\ns.B(p == nil)",
	"var n *[2]TYPE\ns.I(len(n))\np := &n[1]\ns.B(p == nil)",
	"var n *[2]TYPE\ns.I(cap(n))\nn[1] = VALUE",
	"var n *[2]TYPE\nfor i := range n {\ns.I(i)\n}\nfor range n {\ns.I(5)\n}\nfor i, x := range n {\ns.All(i, x)\n}",
	"var n *[2]TYPE\ns.I(1)\nl := n[:]\ns.I(len(l))",
	"var n *[2]TYPE\ns.I(1)\nl := n[1:1]\ns.I(len(l))",
	"var n *[2]TYPE\nj := 5\ns.I(1)\ns.A(n[j])",
	"var n *[2]TYPE\nx := *n\ns.A(x[0])",
	"var n *[2]TYPE\n*n = [2]TYPE{}",
	"var n *[0]TYPE\nl := n[:]\ns.I(len(l))",
	"l, j := []TYPE{VALUE}, 1\np := &l[j]\ns.A(*p)",
	"l, j := []TYPE{VALUE}, -1\np := &l[j]\ns.A(*p)",
	"var l []TYPE\np := &l[0]\ns.A(*p)",
	"a, j := [2]TYPE{VALUE}, 2\np := &a[j]\ns.A(*p)",
	"a, j := &[2]TYPE{VALUE}, -1\np := &a[j]\ns.A(*p)",
	"a, j := [2]TYPE{VALUE}, 3\nl := a[:j]\ns.I(len(l))",
	"a, j := [2]TYPE{VALUE}, 3\nl := a[j:]\ns.I(len(l))",
	"m := map[int]*TYPE{}\n*m[1] = VALUE",
	"m := map[int]*[2]TYPE{}\nm[1][0] = VALUE",
	"l := []TYPE{VALUE}\na := ([2]TYPE)(l)\ns.A(a[0])",
	"var l []TYPE\na := ([1]TYPE)(l)\ns.A(a[0])",
	"var l []TYPE\na := ([0]TYPE)(l)\ns.I(len(a))",
}

// What uses *n without a look into the value. Go looks at what n leads to all the same. The
// ones in unlike are for types whose values can be compared.
var (
	unread = []string{
		"_ = *n",
		"_ = any(*n)",
		"var _ any = *n",
		"_, _ = *n, 1",
		"x, _ := 1, *n\ns.I(x)",
		"s.T(fmt.Sprintf(\"%T\", *n))",
		"s.T(fmt.Sprintf(\"%T\", (TYPE)(*n)))",
		"s.T(fmt.Sprintf(\"%[2]v\", *n, 5))",
		"s.B(fmt.Sprint(*n) == \"\")",
		"s.B(fmt.Sprintf(\"%v\", *n) == \"\")",
		"s.B(fmt.Sprintln(5, *n) == \"\")",
		"s.T(Kind(n))",
		"s.I(len([]any{*n}))",
		"s.I(len([]TYPE{1: *n}))",
		"s.I(len(append([]any{}, *n)))",
		"s.I(len(map[int]TYPE{1: *n}))",
		"_ = struct { F TYPE }{*n}",
		"_ = struct { F any }{*n}",
		"func(TYPE) {}(*n)",
		"func(any) {}(*n)",
		"func(...any) {}(*n)",
		"s.B(func() any { return *n }() == nil)",
		"_, x := func() (TYPE, int) { return *n, 1 }()\ns.I(x)",
		"defer func(TYPE) {}(*n)",
		"defer func(any) {}(*n)",
		"switch any(*n).(type) {\ncase nil:\ns.I(2)\n}",
		"_, ok := any(*n).(error)\ns.B(ok)",
	}
	unlike = []string{
		"s.B(any(\"5\") == *n)",
		"s.B(*n != any(\"5\"))",
		"s.B(any(\"5\") == (TYPE)(*n))",
		"s.B(*n == *new(TYPE))",
		"s.B(*new(TYPE) == *n)",
		"s.B(any(*n) == any(*n))",
		"switch any(\"5\") {\ncase *n:\ns.I(2)\n}",
		"switch any(\"5\") {\ncase *n, \"5\":\ns.I(2)\n}",
		"switch any(\"5\") {\ncase \"5\", *n:\ns.I(2)\n}",
		"switch *n {\ncase *new(TYPE):\ns.I(2)\n}",
		"switch *new(TYPE) {\ncase *n:\ns.I(2)\n}",
	}
	// Types that have nothing to look at.
	bare = []kind{
		{name: "[0]int", value: "[0]int{}"},
		{name: "[2]None", value: "[2]None{}"},
		{name: "struct{ _ int }", value: "struct{ _ int }{}"},
		{name: "struct{ A [0]string; B None }", value: "struct{ A [0]string; B None }{}"},
	}
)

// listPointers lists functions with pointers to every type of value, in every place.
func listPointers() {
	for i, k := range kinds {
		number := fmt.Sprintf("%02d", i)
		for j, at := range spots {
			if at.only != nil && !at.only(k) {
				continue
			}
			list := withPointer
			if (i+j)%4 == 0 && slices.Contains(haveJSON, k.name) {
				list = append(slices.Clone(list), withJSON)
			}
			addPlace(at.name+"_"+number, k, at, list)
		}
		for _, at := range arrays {
			addPlace("of_"+at.name+"_"+number, k, at, withArray)
		}
		var bodies []string
		for _, do := range missing {
			bodies = append(bodies, k.fill(do, "", ""))
		}
		addEach("missing_"+number, nil, bodies)
		bodies = nil
		for _, do := range withRoom {
			bodies = append(bodies, k.fill(do, "", ""))
		}
		addEach("room_"+number, nil, bodies)
		if k.name == "None" {
			// Go doesn't say whether pointers to variables without size are the same.
			continue
		}
		add("points_"+number, []string{"i", "2"}, k.fill("var v, w TYPE = VALUE, OTHER\nif i == 1 {\nv, w = w, v\n}\nPoints(s, v, w, func(w TYPE) TYPE {\nCHANGE(w)\nreturn w\n})", "", ""))
	}
	for i, k := range slices.Concat(kinds, bare) {
		list := unread
		if !k.incomparable {
			list = slices.Concat(list, unlike)
		}
		if slices.Contains(haveJSON, k.name) || i >= len(kinds) {
			list = append(slices.Clip(list), "data, err := json.Marshal(*n)\ns.All(string(data), err == nil)")
		}
		var bodies []string
		for _, do := range list {
			bodies = append(bodies, k.fill("var v TYPE = VALUE\nfor _, n := range []*TYPE{&v, nil} {\ns.I(1)\n"+do+"\n}", "", ""))
		}
		addEach(fmt.Sprintf("unread_%02d", i), nil, bodies)
	}
	addEach("unread_as", nil, []string{
		"var n *Pair\ns.B(any(5) == struct { X int; Y string }(*n))",
		"var n *Pair\ns.T(fmt.Sprintf(\"%T\", struct { X int; Y string }(*n)))",
		"var n *Few\ns.B(any(5) == [2]int(*n))",
		"var n *struct { *Pair }\ns.B(any(5) == *n.Pair)",
		"n := &struct { *Pair }{}\ns.B(any(5) == *n.Pair)",
		"n := map[int]*Pair{}\ns.B(any(5) == *n[1])",
		"n := func() *Pair { s.I(1); return nil }\ns.B(any(5) == *n())",
		"var n **Pair\ns.B(any(5) == **n)",
		"n := new(*Pair)\ns.B(any(5) == **n)",
	})
	for _, o := range owns {
		var bodies []string
		puts, args, _ := strings.Cut(strings.TrimSuffix(o.put, ")"), "(")
		comma := ", "
		if args == "" {
			comma = ""
		}
		take := "s.All($1)"
		if strings.HasSuffix(o.putSig, ")") && strings.Count(o.putSig, "(") == 1 {
			take = "$1"
		}
		words := strings.NewReplacer("COMMA ", comma, "PUTSIG", o.putSig, "GETSIG", o.getSig, "PUTS", puts, "GETS", strings.TrimSuffix(o.get, "()"), "PUT", o.put, "GET", o.get, "ARGS", args, "TYPE", o.name, "VALUE", o.value, "OTHER", o.other)
		for _, do := range withMethods {
			bodies = append(bodies, words.Replace(regexp.MustCompile(`TAKE\((.*)\)(\n|$)`).ReplaceAllString(do, take+"$2")))
		}
		addEach("methods_"+o.name, nil, bodies)
	}
	var bodies []string
	for _, do := range inOrder {
		bodies = append(bodies, `
			x, y, z := 1, 2, 3
			p, q := &x, &y
			a, a2 := [3]int{4, 5, 6}, [2]int{7, 8}
			pa := &a
			f := func() *int { s.T("f"); return &x }
			g := func() *int { s.T("g"); return &y }
			h := func() *int { s.T("h"); return &z }
			_, _, _, _, _, _ = f, g, h, a2, pa, q
			func() {
				`+do+`
			}()
			s.All(x, y, z, a[0], a[1], a[2], a2[0], a2[1])
			s.All(p == &x, p == &y, q == &x, q == &y)`)
	}
	addEach("order", nil, bodies)
	// Bounds, also of slices that go on behind their length.
	add("part", []string{"i", "Places", "j", "Places"}, "a := [5]int{1, 2, 3, 4, 5}\nl := a[i:j]\ns.All(l)")
	add("part_from", []string{"i", "Places"}, "a := [5]int{1, 2, 3, 4, 5}\nl := a[i:]\ns.All(l)")
	add("part_to", []string{"i", "Places"}, "a := &[5]int{1, 2, 3, 4, 5}\nl := a[:i]\ns.All(l)")
	add("part_of_part", []string{"i", "Places", "j", "Places", "k", "3"}, "a := [5]int{1, 2, 3, 4, 5}\nl := a[k:3][i:j]\ns.All(l)")
	add("part_of_none", []string{"i", "Places", "j", "Places"}, "var a *[5]int\nl := a[i:j]\ns.All(l)")
	add("place", []string{"i", "Places"}, "a := &[5]int{1, 2, 3, 4, 5}\np := &a[i]\ns.I(*p)")
	add("place_in_slice", []string{"i", "Places"}, "a := []int{1, 2, 3, 4, 5}[1:4]\np := &a[i]\ns.I(*p)")
	three := []string{"i", "Places", "j", "Places", "k", "Places"}
	for i, from := range []string{
		"a := [5]int{1, 2, 3, 4, 5}\nall := a[:]",
		"a := &[5]int{1, 2, 3, 4, 5}\nall := a[:]",
		"var a *[5]int\nvar all []int",
		"all := []int{0, 1, 2, 3, 4}\na := all[1:4]",
		"a := make([]int, 2, 5)\na[0], a[1] = 1, 2\nall := a[:5]\nall[3] = 4",
		"a := make([]int, 2, 5)\na[0], a[1] = 1, 2\nall := a",
		"a := []int{}\nall := a",
		"var a, all []int",
		"a := append([]int(nil), 1, 2, 3)[:1]\nall := a[:3]",
		"a := []int32(\"abc\")[:2]\nall := a[:3]",
		"a := make([]string, 1, 4)\na[0] = \"a\"\nall := a[:3]",
		"a := make([][2]bool, 1, 4)\na[0][1] = true\nall := a",
	} {
		rest := "\ns.B(l == nil)\nOf(s, l)\ns.I(cap(l))\nl = append(l, 9)\nOf(s, l)\nOf(s, all)\ns.I(cap(l))"
		switch {
		case strings.Contains(from, "string"):
			rest = strings.Replace(rest, "9", `"b"`, 1)
		case strings.Contains(from, "bool"):
			rest = strings.Replace(rest, "9", "[2]bool{true, true}", 1)
		}
		add(fmt.Sprintf("part3_%02d", i), three, from+"\nl := a[i:j:k]"+rest)
		add(fmt.Sprintf("part2_%02d", i), three[:4], from+"\nl := a[i:j]"+rest)
		add(fmt.Sprintf("part1_%02d", i), three[:2], from+"\nl := a[:i]"+rest)
		add(fmt.Sprintf("part0_%02d", i), three[:2], from+"\nl := a[i:]"+rest)
		add(fmt.Sprintf("part_to_%02d", i), three[:4], from+"\nl := a[:i:j]"+rest)
		// Bounds that are known when the page is built.
		var bodies []string
		for _, bounds := range []string{":0", "0:0", "0:0:0", ":0:0", ":1:1", "0:1", "0:2:3", "1:1", "1:1:1", "2:3:4", "3:5", ":5", "4:4:5"} {
			if !strings.Contains(from, "[]int{}\n") || strings.Count(bounds, "0") > 0 {
				bodies = append(bodies, from+"\nl := a["+bounds+"]"+rest)
			}
		}
		addEach(fmt.Sprintf("part_known_%02d", i), nil, bodies)
	}
	add("array_of", []string{"i", "6"}, "l := []int{1, 2, 3, 4, 5}[:i]\na := [3]int(l)\nl[0] = 9\ns.I(a[0])\ns.I(a[2])")
}

// addPlace adds a function that does each of the things in list with what is at a place.
func addPlace(name string, k kind, at place, list []string) {
	code := k.fill(at.code, name, at.at)
	var body strings.Builder
	body.WriteString("\n" + code + "switch i {\n")
	for i, do := range list {
		fmt.Fprintf(&body, "case %d:\n%s", i, k.fill(do, name, at.at))
	}
	body.WriteString("}\n" + k.fill(at.end, name, at.at))
	// Go wants every variable to be used.
	for _, m := range regexp.MustCompile(`(?m)^([a-z0-9_]+(, [a-z0-9_]+)*) := `).FindAllStringSubmatch(code, -1) {
		body.WriteString("_" + strings.Repeat(", _", strings.Count(m[1], ",")) + " = " + m[1] + "\n")
	}
	add(name, []string{"i", fmt.Sprint(len(list))}, body.String())
	fns[len(fns)-1].code = k.fill(at.top, name, at.at)
}

// fill puts the type and the values of k into the text of a function. at is the way to a
// place, and name that of the function.
func (k kind) fill(text, name, at string) string {
	text = strings.ReplaceAll(text+"\n", "AT", at)
	for {
		before, after, ok := strings.Cut(text, "CHANGE(")
		if !ok {
			break
		}
		x, after, _ := strings.Cut(after, ")\n")
		code := "s.I(1)"
		if k.change != "" {
			code = regexp.MustCompile(`\bw\b`).ReplaceAllLiteralString(k.change, "("+x+")")
		}
		if k.change == "" { // Go wants every variable to be used
			code += "\n_ = " + x
		}
		text = before + code + "\n" + after
	}
	others := "s.B($1)"
	if k.name == "None" {
		others = "_ = $1"
	}
	text = regexp.MustCompile(`OTHERS\((.*)\)\n`).ReplaceAllString(text, others+"\n")
	return strings.NewReplacer("VALUE_ALONE", strings.TrimPrefix(k.value, k.name), "NAME", name, "SHORT", strings.TrimPrefix(k.name, "*"),
		"TYPE", k.name, "VALUE", k.value, "OTHER", k.other).Replace(text)
}
