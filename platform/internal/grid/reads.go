package main

import (
	"fmt"
	"go/parser"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// variables are those of start in order.go, with their types.
var variables = [][3]string{
	{"v", "[]int", "[]int{0, 1, 2, 3, 4}"}, {"z", "int", "one"}, {"x", "int", "0"}, {"n", "int", "0"},
	{"f", "float64", "0"}, {"b", "bool", "false"}, {"c", "any", "nil"}, {"none", "*Order", "nil"},
	{"none2", "*int", "nil"}, {"nomap", "map[int]int", "nil"}, {"nofunc", "func(int) int", "nil"},
	{"noshape", "Spelled", "nil"}, {"empty", "any", "nil"}, {"t", "string", `"abcde"`},
	{"bs", "[]byte", `[]byte("abcde")`}, {"l", "[]int", "[]int{3, 2, 1, 0}"}, {"a", "[4]int", "[4]int{3, 2, 1, 0}"},
	{"q", "Line", `Line{4, "q"}`}, {"k", "[]int", "l"}, {"m", "map[int]int", "map[int]int{1: 1, 2: 2}"}, {"box", "any", "5"},
	{"p", "*Order", "&Order{In: &In{[]int{6, 7, 8}}, X: 2, L: l, M: m}"}, {"ll", "[][]int", "[][]int{l, l, l}"},
	{"rows", "[]Line", `[]Line{{1, "a"}, {2, "b"}, {3, "c"}}`}, {"grid", "[][2]int", "[][2]int{{1, 2}, {3, 4}, {5, 6}}"},
	{"mm", "map[int]map[int]int", "map[int]map[int]int{1: {1: 1}, 2: {2: 2}}"}, {"ms", "map[string]int", `map[string]int{"1": 1}`},
	{"shape", "Spelled", "Alphabet{3}"}, {"lists", "map[int][]Num", "map[int][]Num{1: {1, 2, 3}, 2: {4, 5}}"},
}

// spoils are the ways in which a call changes them.
var spoils = strings.Split(strings.TrimSpace(`
v = []int{4, 3, 2, 1, 0}
v[1], v[2], v[3] = 2, 3, 1
z = 2
x = 3
n = 60
f = 7.5
b = !b
c = Line{8, "c"}
none = &Order{In: &In{[]int{3, 4, 5}}, X: 9, L: []int{8, 7, 6}, M: map[int]int{1: 50}}
none2 = &l[0]
nomap = map[int]int{1: 9}
nofunc = func(y int) int { return y + 7000 }
noshape = Alphabet{5}
empty = 8
empty = func(y int) int { return y + 8000 }
t = "zyxwvuts"
t = "z"
bs = []byte("zyxwv")
bs[1], bs[2] = 'Q', '1'
l = []int{2, 3, 1, 5, 7, 6}
l[0], l[1], l[2], l[3] = 2, 3, 1, 2
l = l[:1]
l = nil
a = [4]int{9, 8, 7, 6}
a[1], a[2] = 98, 97
q = Line{77, "qq"}
q.X = 78
m = map[int]int{1: 2, 2: 1, 3: 30}
m[1], m[2] = 2, 3
delete(m, 1)
m = nil
box = "text"
box = l
p = &Order{In: &In{[]int{16, 17, 18}}, X: 1, L: []int{5, 6, 7, 8}, M: map[int]int{1: 100}}
*p = Order{In: &In{[]int{26, 27, 28}}, X: 1, L: []int{15, 16, 17, 18}}
p.X = 0
p.L = []int{4, 4, 4, 4}
p.L[1], p.L[2] = 44, 43
p.A = [2]int{5, 6}
p.A[1] = 12
p.In = &In{[]int{36, 37, 38}}
p.Y[1], p.Y[2] = 55, 56
p = nil
ll = [][]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 9, 9, 9}}
ll[1] = []int{5, 5, 5, 5}
rows = []Line{{11, "x"}, {12, "y"}, {13, "z"}, {14, "0"}}
rows[1], rows[2] = Line{21, "x"}, Line{22, "y"}
rows[1].X, rows[2].Y = 9, "yy"
rows = rows[:1]
grid = [][2]int{{11, 12}, {13, 14}, {15, 16}}
grid[1], grid[2] = [2]int{8, 7}, [2]int{6, 5}
grid[1][0], grid[2][1] = 88, 87
mm = map[int]map[int]int{1: {1: 11}}
mm[1] = map[int]int{1: 12, 2: 13}
mm[1][1], mm[1][2] = 14, 15
ms = map[string]int{"1": 7, "bcde": 8}
ms["1"] = 5
shape = Alphabet{9}
shape = nil
lists = map[int][]Num{1: {7}, 3: {8, 9}}
lists[1] = []Num{7, 8}
lists[1][0], lists[1][2] = 9, 10
delete(lists, 1)
`), "\n")

// reader is a kind of place that a value is read from. ONE in its texts stands for the value and
// TWO for the other one of the type.
type reader struct {
	name, start, place string
	changes            []string // of what leads to the place, the place itself is changed, too
	has                string   // @ if it has an address, and : if something can be assigned to it
}

var readers = []reader{
	{name: "local", start: "var e TYPE = ONE", place: "e", has: "@:"},
	{name: "global", start: "e_NAME = ONE", place: "e_NAME", has: "@:"},
	{name: "field", start: "e := struct{ K int; F TYPE }{1, ONE}", place: "e.F", changes: []string{"e = struct{ K int; F TYPE }{2, TWO}"}, has: "@:"},
	{name: "behind", start: "e := &struct{ K int; F TYPE }{1, ONE}", place: "e.F", changes: []string{"e = &struct{ K int; F TYPE }{2, TWO}", "*e = struct{ K int; F TYPE }{3, TWO}", "e = nil"}, has: "@:"},
	{name: "array", start: "e := [3]TYPE{TWO, ONE, TWO}", place: "e[1]", changes: []string{"e = [3]TYPE{ONE, TWO, ONE}"}, has: "@:"},
	{name: "arrays", start: "e, i := [3]TYPE{TWO, ONE, TWO}, 1", place: "e[i]", changes: []string{"i = 0"}, has: "@:"},
	{name: "list", start: "e, i := []TYPE{TWO, ONE, TWO}, 1", place: "e[i]", changes: []string{"i = 0", "e = []TYPE{ONE, TWO}", "e = e[:1]"}, has: "@:"},
	{name: "table", start: `e := map[string]TYPE{"a": ONE}`, place: `e["a"]`, changes: []string{`delete(e, "a")`, "e = nil"}, has: ":"},
	{name: "tables", start: "e, i := map[int]TYPE{1: ONE, 2: TWO}, 1", place: "e[i]", changes: []string{"i = 2", "e = map[int]TYPE{1: TWO}"}, has: ":"},
	{name: "star", start: "var d TYPE = ONE\ne := &d", place: "(*e)", changes: []string{"d = TWO", "e = &w", "e = nil"}, has: "@:"},
	{name: "row", start: "e, i := []struct{ K int; F TYPE }{{1, TWO}, {2, ONE}}, 1", place: "e[i].F", changes: []string{"i = 0", "e = []struct{ K int; F TYPE }{{1, TWO}, {2, TWO}}", "e[i] = e[0]"}, has: "@:"},
	{name: "deep", start: "e, i := &struct{ R [2]struct{ F TYPE } }{}, 1\ne.R[1].F = ONE", place: "e.R[i].F", changes: []string{"i = 0", "e.R = [2]struct{ F TYPE }{{TWO}, {TWO}}", "e.R[1] = struct{ F TYPE }{TWO}"}, has: "@:"},
	{name: "entry", start: "e := map[int]struct{ F TYPE }{1: {ONE}}", place: "e[1].F", changes: []string{"e[1] = struct{ F TYPE }{TWO}"}},
	{name: "embedded", start: "type sub struct{ F TYPE }\ntype top struct{ *sub }\ne := top{&sub{ONE}}", place: "e.F", changes: []string{"e.sub = &sub{TWO}", "e = top{}"}, has: "@:"},
	{name: "held", start: "var e any = (TYPE)(ONE)", place: "e.(TYPE)", changes: []string{"e = (TYPE)(TWO)", "e = nil"}},
	{name: "called", start: "var d TYPE = ONE\ne := func() TYPE { return d }", place: "e()", changes: []string{"d = TWO"}},
}

// around are statements with a value E that a call reads, hit(k), or give(), which is a value
// of the same type. What is before a | says what the type has to have: = for a comparison, +
// for a sum, # for a length, [ for elements, . for a field X, @ for a place that has an address,
// : for one that something can be assigned to, and % if fmt always prints the same.
var around = strings.Split(strings.TrimSpace(`
s.All(E, hit(5))
s.All(hit(5), E)
s.All(E, hit(5), E, give(), E)
take(E, hit(5))
take(take(E, 1), hit(5))
take(E, func() int { return hit(5) }())
x, n = E, hit(5)
n, x = hit(5), E
o, p := E, hit(5); x, n = o, p
var o, p = E, hit(5); x, n = o, p
var o, p any = E, hit(5); s.All(o, p)
x, y = E, give()
x, y = give(), E
:|E, n = give(), hit(5)
:|E, x = give(), E
:|x, E = E, give()
:|E = give()
o := []TYPE{E, w, give()}; s.All(o[0], o[2])
o := [2]TYPE{E, give()}; s.All(o[0], o[1])
o := [...]TYPE{2: E, 0: give()}; s.All(o[0], o[2])
o := struct{ F TYPE; K int }{E, hit(5)}; s.All(o.F, o.K)
o := struct{ K int; F TYPE }{F: E, K: hit(5)}; s.All(o.F, o.K)
o := &struct{ F TYPE; K int }{E, hit(5)}; s.All(o.F, o.K)
o := struct{ F struct{ F TYPE }; K [2]int }{struct{ F TYPE }{E}, [2]int{1, hit(5)}}; s.All(o.F.F, o.K[1])
o := map[int]TYPE{hit(5): E}; s.All(o[5])
o := map[int]TYPE{1: E, hit(5): w}; s.All(o[1])
o := map[string]any{"a": E, "b": hit(5)}; s.All(o["a"])
s.All([]any{E, hit(5)}...)
s.B(any(E) == any(give()))
s.B(any(give()) == any(E))
=|s.B(E == give())
=|s.B(give() == E)
=|s.B(E == w && hit(5) > 0)
=|s.B(hit(5) > 0 && E == w)
=|s.B((E == w) == (hit(5) > 0))
=|s.B(any(E) == any(w) == (hit(5) > 0))
=|s.B([1]TYPE{E} == [1]TYPE{give()})
=|s.B(struct{ F TYPE; K int }{E, hit(5)} == struct{ F TYPE; K int }{w, 5})
=|switch E { case give(): n = 1; case w: n = 2; default: n = 3 }
=|switch give() { case E: n = 1; case w: n = 2; default: n = 3 }
=|switch w { case give(), E: n = 1; default: n = 3 }
=|o := map[TYPE]int{}; o[E] = hit(5); for k, v := range o { s.All(k, v) }
=|o := map[TYPE]int{}; o[E] += hit(5); for k, v := range o { s.All(k, v) }
=|o := map[TYPE]int{E: hit(5)}; for k, v := range o { s.All(k, v) }
=|o := map[TYPE]int{ONE: 1, TWO: 2}; n = o[E] + hit(5)
=|o := map[TYPE]int{ONE: 1, TWO: 2}; p := func() map[TYPE]int { hit(5); return o }; n = p()[E]
=|o := map[TYPE]int{ONE: 1, TWO: 2}; delete(o, E); delete(o, take(E, hit(5))); n = len(o)
=|o := map[TYPE][]int{}; o[E] = append(o[E], hit(5)); for k, v := range o { s.All(k, v) }
=|o := map[any][]int{}; o[E] = append(o[E], hit(5)); for k, v := range o { s.All(k, v) }
=|o := map[any]int{}; o[E] = hit(5); for k, v := range o { s.All(k, v) }
=|o := map[any]int{(TYPE)(ONE): 1, (TYPE)(TWO): 2}; n = o[E] + hit(5)
=|o := map[TYPE]int{ONE: 10, TWO: 25}; o[E] /= hit(5); s.All(o[ONE], o[TWO], len(o))
=|o := map[TYPE]int{ONE: 10, TWO: 23}; o[E] %= hit(5); s.All(o[ONE], o[TWO], len(o))
=|o := map[TYPE]int{ONE: 10, TWO: 25}; o[E], n = hit(5), 3; s.All(o[ONE], o[TWO], len(o))
=|o := map[TYPE]int{ONE: 10, TWO: 25}; n, o[E] = 3, hit(5); s.All(o[ONE], o[TWO], len(o))
=|o := map[TYPE]int{ONE: 10, TWO: 25}; n, ok := o[E]; s.All(n, ok, hit(5))
=|o := map[TYPE][20]int{ONE: {10}, TWO: {25}}; n = o[E][0] + hit(5)
=|o := map[TYPE]*[20]int{ONE: {10}}; o[E][0] = hit(5); s.All(o[ONE][0])
=|o := map[TYPE][2]int{ONE: {1, 2}}; o[E] = [2]int{hit(5), 6}; s.All(o[ONE], o[TWO])
o := append([]TYPE{E}, give()); s.All(o[0], o[1])
o := []TYPE{w}; o = append(o, E, give()); s.All(o[1], o[2])
o := append([]any{}, E, hit(5)); s.All(o...)
x, n = func() (TYPE, int) { return E, hit(5) }()
x, n = func() (r TYPE, k int) { return E, hit(5) }()
x, n = func() (r TYPE, k int) { r, k = E, hit(5); return }()
x, n = func() (r TYPE, k int) { defer func() { recover() }(); return E, hit(5) }()
o := map[int]TYPE{}; o[hit(5)] = E; s.All(o[5])
o := make([]TYPE, 6); o[hit(5)] = E; s.All(o[5])
o := [6]TYPE{}; o[hit(5)] = E; s.All(o[5])
o := map[int]TYPE{}; o[hit(5)], n = E, 3; s.All(o[5])
o := make([]TYPE, 6); o[hit(5)], n = E, hit(4); s.All(o[5])
o := make([]struct{ F TYPE }, 6); o[hit(5)].F = E; s.All(o[5].F)
func() { defer take(E, hit(5)) }()
func() { defer s.All(E, hit(5)) }()
func() { defer s.All((TYPE)(E), hit(5)); hit(6) }()
take((TYPE)(E), hit(5))
s.All((TYPE)(E), hit(5))
s.All((E), hit(5))
takes(E, give(), E)
takes([]TYPE{E, give()}...)
for i, o := range []TYPE{E, give()} { s.All(i, o) }
for i, o := range [2]TYPE{E, give()} { s.All(i, o) }
if o, p := E, hit(5); p > 0 { x = o }
for x, n = E, hit(5); n > 0; n = 0 {}
for k := 0; k < 1; k, x, n = k+1, E, hit(5) {}
s.All(struct{ F TYPE; K int }{E, 1}.F, hit(5))
s.All([]TYPE{E}[0], hit(5))
s.All([]TYPE{E}, hit(5))
s.All([1]TYPE{E}, hit(5))
s.All(struct{ F TYPE }{E}, hit(5))
s.All(any(E).(TYPE), hit(5))
o := func() TYPE { return E }; x, n = o(), hit(5)
@|s.All(*&E, hit(5))
@|o := &E; x, n = *o, hit(5)
@|o, p := &E, hit(5); s.All(*o, p)
+|x = E + give()
+|x = give() + E + w
+|x = w + E + give()
+|s.B(E < give())
+|x = min(E, give())
+|x = max(w, E, give(), E)
+|x += E + give()
+:|E += give()
+:|E += give() + E
#|s.All(len(E), hit(5))
#|n = len(E) + hit(5)
#|n = len(E)
[|s.All(E[0], hit(5))
[|s.All(E[hit(5)-5], 1)
[|s.All(E[0:1], hit(5))
[|o := E[hit(5)-5:]; s.All(len(o))
[|o := E[:]; s.All(o[0], hit(5))
[|s.All(append(E[:0:0], E...), hit(5))
[|for i, o := range E { s.All(i, o); if i == 0 { hit(5) } }
[|E[0], x = give()[0], E
[|E[hit(5)-5] = give()[0]
.|s.All(E.X, hit(5))
.|n = E.X + hit(5)
.|n = hit(5) + E.X
.@|E.X = hit(5) + E.X
.@|E.X += hit(5)
.@|E.X, x = hit(5), E
~|o := "abcdefgh"; s.T(o[E:hit(5)])
~|o := "abcdefgh"; s.T(o[E+1:hit(5)])
~|o := "abcdefgh"; s.T(o[hit(5)-5:E])
~|o := []int{1, 2, 3, 4, 5, 6, 7, 8}; s.All(len(o[E:hit(5)]), cap(o[E:hit(5):hit(6)]))
~|o := [8]int{1, 2, 3, 4, 5, 6, 7, 8}; s.All(len(o[E:hit(5)]), o[E] + hit(5))
~|o := []int{1, 2, 3, 4, 5, 6, 7, 8}; o[E] = hit(5); s.All(o)
~|o := []int{1, 2, 3, 4, 5, 6, 7, 8}; o[E] += hit(5); s.All(o)
~|o := []int{1, 2, 3, 4, 5, 6, 7, 8}; o[E], n = hit(5), 4; s.All(o)
~|o := []int{1, 2, 3, 4, 5, 6, 7, 8}; n, o[E], o[1] = o[E], hit(5), hit(6); s.All(o)
~|o := [8]int{1, 2, 3, 4, 5, 6, 7, 8}; o[E] = hit(5) + o[E]; s.All(o[1], o[2], o[3])
~|o := make([]int, E, hit(5)); s.All(len(o), cap(o))
~|n = 1000 >> E + hit(5)
~|n = hit(5) << E
~|n = hit(5) / (int(E) - 1)
~|n = (hit(5) + 7) % int(E)
~|for i := range E { if i == 0 { hit(5) }; n += int(i) + 1 }
~|s.T(string(rune(E)+64) + strconv.Itoa(hit(5)))
~|x = -E + TYPE(hit(5))
~|x = ^E + TYPE(hit(5))
'|s.T(string(E[1:] + TYPE(strconv.Itoa(hit(5)))))
'|s.T(string(E[hit(5)-5:]))
'|s.All(E[0], hit(5))
'|s.T(string(E)[hit(5)-5:1])
'|s.All([]byte(E), hit(5))
'|s.All([]rune(E), hit(5))
'|for i, c := range E { if i == 0 { hit(5) }; s.All(i, c) }
'|for i, c := range []byte(E) { if i == 0 { hit(5) }; s.All(i, c) }
'|n = strings.Count(string(E), "a") + hit(5)
'|n = strings.Index(string(E), strconv.Itoa(hit(5)))
'|x += E; x = E + "-" + TYPE(strconv.Itoa(hit(5))) + "-" + E
'|switch E + "" { case TYPE(strconv.Itoa(hit(5))): n = 1; case ONE: n = 2 }
;|s.T(string(E) + strconv.Itoa(hit(5)))
;|s.All(string(E), hit(5))
;|s.All(hit(5), string(E))
;|x, n = append(TYPE(nil), string(E)...), hit(5)
;|o := map[string]int{"ab": 1, "c": 2}; n = o[string(E)] + hit(5)
;|o := map[string]int{"ab": 1, "c": 2}; o[string(E)] = hit(5); s.All(o["ab"], o["c"])
;|o := map[string]int{"ab": 1, "c": 2}; o[string(E)] += hit(5); s.All(o["ab"], o["c"])
;|o := map[[1]string]int{{"ab"}: 1, {"c"}: 2}; n = o[[1]string{string(E)}] + hit(5)
;|s.B(string(E) == "ab" && hit(5) > 0)
;|s.B((string(E) == "ab") == (hit(5) > 0))
;|s.B(string(E) < string(give()))
;|switch string(E) { case strconv.Itoa(hit(5)): n = 1; case "ab": n = 2 }
;|o := [2]byte(E); s.All(o[0], o[1], hit(5))
;|s.All([1]byte(E) == [1]byte(give()))
;|n = copy(E, string(give())) + hit(5)
;|for i, c := range string(E) { if i == 0 { hit(5) }; s.All(i, c) }
%|s.T(fmt.Sprint(E, hit(5)))
%|s.T(fmt.Sprintf("%v|%d", E, hit(5)))
%|s.T(fmt.Sprintln((TYPE)(E), hit(5)))
%|s.T(fmt.Sprintf("%[2]d|%[1]v", E, hit(5)))
`), "\n")

// readKind is the type of such a value, with one, another one and a way to change it. What is
// in has is before the | in around.
type readKind struct{ name, value, other, change, has string }

// readKinds are types of all kinds, others behave like one of them.
var readKinds = []readKind{
	{"int", "1", "2", "w++", "=+%~"},
	{"uint8", "1", "2", "w++", "=+%~"},
	{"uint64", "1", "1 << 63", "w++", "=+%~"},
	{"float64", "1.5", "0.25", "w++", "=+%"},
	{"complex128", "1 + 2i", "3i", "w *= 2i", "=%"},
	{"string", `"ab"`, `"xyz"`, `w += "c"`, "=+#%'"},
	{"Tag", `"a"`, `"b"`, `w += "x"`, "=+#%'"},
	{"Pair", `Pair{1, "a"}`, `Pair{2, "b"}`, "w.X++", "=.%"},
	{"*Pair", `&Pair{1, "a"}`, `&Pair{2, "b"}`, "w.X++", "=."},
	{"struct{ X int; Y string }", `struct{ X int; Y string }{1, "a"}`, `struct{ X int; Y string }{2, "b"}`, "w.X++", "=.%"},
	{"Loose", "Loose{1, []int{1}}", "Loose{X: 2}", "w.X++", ".%"},
	{"None", "None{}", "None{}", "", "=%"},
	{"[2]int", "[2]int{2, 3}", "[2]int{4, 5}", "w[0]++", "=#%"},
	{"Few", "Few{2, 3}", "Few{4, 5}", "w[0]++", "=#%"},
	{"[1]any", "[1]any{1}", `[1]any{"b"}`, `w[0] = "x"`, "=#%"},
	{"[20]int", "[20]int{1}", "[20]int{2, 3}", "w[0]++", "=#%"},
	{"[2]Pair", `[2]Pair{{1, "a"}}`, `[2]Pair{{2, "b"}}`, "w[0].X++", "=#%"},
	{"[]int", "[]int{1, 2}", "[]int{3}", "w[0]++", "[#%"},
	{"Names", `Names{"a", "b"}`, `Names{"c"}`, `w[0] += "x"`, "[#%"},
	{"[]byte", `[]byte("ab")`, `[]byte("c")`, "w[0]++", "[#%;"},
	{"map[string]int", `map[string]int{"a": 1}`, `map[string]int{"a": 2, "b": 3}`, `w["a"]++`, "#%"},
	{"func(int) int", "func(n int) int { return n + 1 }", "func(n int) int { return n }", "", ""},
	{"any", "any(1)", `any("b")`, "w = Pair{}", "=%"},
	{"Shape", "Shape(Num(2))", `Shape(Pair{3, "ab"})`, "w = Few{4, 5}", "=%"},
	{"Outer", `Outer{Pair{2, "b"}, 1.5}`, `Outer{Pair{3, "c"}, 2.5}`, "w.X++", "=.%"},
	{"Inner", `Inner{&Pair{3, "c"}}`, `Inner{&Pair{4, "d"}}`, "w.X++", "=."},
	{"Boxed", `Boxed{In: 1, Two: [2]any{"a"}}`, "Boxed{In: 2}", "w.In = 3", "=%"},
	{"[0]int", "[0]int{}", "[0]int{}", "", "=#%"},
}

// listReads lists statements in which a call changes what another part of the statement reads.
// Go doesn't say whether this is read before or after the call. Its compiler reads most of
// it after all calls, and page code reads each value at the same moment.
//
// The first functions have the statements of the page order. In each of their places there is
// a call that changes one of the variables that they use, in every way in spoils. The
// variables belong to a function, to the package, or to a struct that a pointer leads to. The
// others have statements around values of every type, from every kind of place.
func listReads() {
	word := regexp.MustCompile("\"(?:[^\"\\\\]|\\\\.)*\"|'(?:[^'\\\\]|\\\\.)*'|\\.?\\b[a-z]\\w*\\b")
	renamed := func(code string, name func(string) string) string {
		return word.ReplaceAllStringFunc(code, func(w string) string {
			if slices.ContainsFunc(variables, func(v [3]string) bool { return v[0] == w }) {
				return name(w)
			}
			return w
		})
	}
	uses := func(code, name string) bool { return slices.Contains(word.FindAllString(code, -1), name) }
	for i, line := range statements {
		at := strings.LastIndex(line, " = ")
		code, notes := line[:at], line[at+3:]
		places := 0
		for strings.Contains(code, "#"+strconv.Itoa(places+1)) {
			places++
		}
		if places == 0 {
			continue
		}
		// First a call in all places, then only in one, next to others that something changes.
		put := func(where int) string {
			body := code
			for j := range places {
				word := fmt.Sprintf("hit(%d)", j+1)
				if where >= 0 && where != j {
					word = fmt.Sprintf("v[%d]", j+1)
				}
				body = strings.ReplaceAll(body, "#"+strconv.Itoa(j+1), word)
			}
			return body + "\ns.All(" + notes + ")\n"
		}
		bodies := fmt.Sprintf("switch which / %d {\ncase 0:\n%s", places, put(-1))
		for j := range places {
			bodies += fmt.Sprintf("}\nswitch which {\ncase %d:\n%s", places+j, put(j))
		}
		bodies += "}"
		var helpers []string
		for _, tool := range tools {
			if name, _, _ := strings.Cut(tool, " "); uses(code, name) {
				helpers = append(helpers, tool)
			}
		}
		var changes []string
		for _, change := range spoils {
			name := regexp.MustCompile(`^(delete\()?\*?`).ReplaceAllString(change, "")
			name = regexp.MustCompile(`^\w+`).FindString(name)
			if strings.Contains(code, "*none") {
				change = strings.Replace(change, "In: &In{[]int{3, 4, 5}}, ", "", 1) // fmt prints its address
			}
			if uses(code, name) || name == "v" && places > 1 || name == "l" && regexp.MustCompile(`\b(p|ll|k)\b`).MatchString(code) || name == "p" && uses(code, "orders") {
				changes = append(changes, fmt.Sprintf("case %d:\n%s", len(changes), change))
			}
		}
		over := []string{"one", "1", "which", strconv.Itoa(2 * places), "how", strconv.Itoa(max(len(changes), 1))}
		hit := fmt.Sprintf("hit := func(k int) int {\ns.I(k)\nif k == which%%%d+1 {\nswitch how {\n%s\n}\n}\nreturn k\n}\n_ = hit\n", places, strings.Join(changes, "\n"))
		all := "defer func() {\nif r := recover(); r != nil {\ns.T(fmt.Sprint(r))\n}\ns.T(fmt.Sprintf(\"%T\", c))\ns.L(fmt.Sprintln(x, n, f, b, t, string(bs), l, a, q, k, m, ll, rows, grid, mm, ms, lists))\nif p != nil {\ns.L(fmt.Sprintln(p.X, p.A, p.L, p.M))\nif p.In != nil {\ns.L(fmt.Sprintln(p.Y))\n}\n}\n}()\n"
		rest := all + hit + strings.Join(helpers, "\n") + "\n" + bodies
		number := fmt.Sprintf("%03d", i+1)

		var begin, fields strings.Builder
		for _, v := range variables {
			fmt.Fprintf(&begin, "var %s %s = %s\n_ = %s\n", v[0], v[1], v[2], v[0])
		}
		add("a"+number, over, "{\n"+begin.String()+rest+"\n}")

		begin.Reset()
		own := func(name string) string { return name + "_b" + number }
		for _, v := range variables {
			fmt.Fprintf(&begin, "%s = %s\n", own(v[0]), renamed(v[2], own))
			fmt.Fprintf(&fields, "%s %s\n", own(v[0]), v[1])
		}
		add("b"+number, over, "{\n"+begin.String()+renamed(rest, own)+"\n}")
		fns[len(fns)-1].code = "var (\n" + fields.String() + ")\n"

		// Not all statements still are some, for example not those that declare a variable.
		begin.Reset()
		fields.Reset()
		own = func(name string) string { return "e." + name }
		for _, v := range variables {
			fmt.Fprintf(&begin, "%s = %s\n", own(v[0]), renamed(v[2], own))
			fmt.Fprintf(&fields, "%s %s\n", v[0], v[1])
		}
		body := "{\ne := &struct {\n" + fields.String() + "}{}\n" + begin.String() + renamed(all+hit, own)
		for _, tool := range helpers {
			if strings.HasPrefix(tool, "orders") {
				tool = renamed(tool, own)
			}
			body += tool + "\n"
		}
		body += renamed(bodies, own) + "\n}"
		if _, err := parser.ParseExpr("func()" + body); err == nil {
			add("c"+number, over, body)
		}
	}

	firsts := make([]string, len(firstValues))
	for i, line := range firstValues {
		needs, value, ok := strings.Cut(line, "|")
		if !ok || strings.Trim(needs, "=+#[.@:%~';") != "" {
			needs, value = "", line
		}
		value, notes, ok := strings.Cut(value, " => ")
		if !ok {
			notes = "s.All(o)"
		}
		firsts[i] = needs + "|o := " + value + "; " + notes
	}
	for i, k := range readKinds {
		for _, r := range readers {
			if r.name == "held" && (k.name == "any" || k.name == "Shape") {
				continue
			}
			listAround(fmt.Sprintf("%s_%02d", r.name, i), k, r, around)
			if slices.Contains([]string{"local", "global", "behind", "tables"}, r.name) {
				listAround(fmt.Sprintf("first_%s_%02d", r.name, i), k, r, firsts)
			}
		}
	}
	listKnown()
	listWays()
	listStarts()
}

// listAround adds a function with these statements around a value of the kind k in a place of the
// kind r.
func listAround(name string, k readKind, r reader, lines []string) {
	changes := slices.Clone(r.changes)
	if strings.Contains(r.has, ":") {
		changes = append(changes, "E = TWO")
	}
	// A part of a value without an address can only be changed if it is elsewhere.
	elsewhere := regexp.MustCompile(`^(\*|\[\]|map|Names)`).MatchString(k.name)
	if k.change != "" && (elsewhere || strings.Contains(r.has, "@")) {
		changes = append(changes, regexp.MustCompile(`\bw\b`).ReplaceAllString(k.change, "E"))
	}
	var ways, bodies strings.Builder
	for j, c := range changes {
		fmt.Fprintf(&ways, "case %d:\n%s\n", j, c)
	}
	n := 0
	for _, line := range lines {
		needs, body, ok := strings.Cut(line, "|")
		if !ok || strings.Trim(needs, "=+#[.@:%~';") != "" {
			needs, body = "", line
		}
		if strings.Trim(needs, k.has+r.has) != "" {
			continue
		}
		fmt.Fprintf(&bodies, "case %d:\n%s\n", n, body)
		n++
	}
	text := "{\nvar x, y, w TYPE\nvar n int\nw = TWO\n" + r.start + "\n" + `defer func() {
if r := recover(); r != nil {
s.T(fmt.Sprint(r))
}
s.All(x, y, n)
}()
change := func() {
switch how {
` + ways.String() + `}
}
hit := func(k int) int { s.I(k); change(); return k }
give := func() TYPE { s.I(7); change(); return TWO }
take := func(v TYPE, k int) TYPE { s.All(v, k); return v }
takes := func(list ...TYPE) { for _, v := range list { s.A(v) } }
both := func(v TYPE, k int) Stored[TYPE] { return Stored[TYPE]{v, k} }
_, _, _, _, _ = hit, give, take, takes, both
switch which {
` + bodies.String() + "}\ns.All(E)\n}"
	// The words that stand for something are none of Go's, nor in the other texts.
	fill := func(text string) string {
		text = regexp.MustCompile(`\bE\b`).ReplaceAllString(text, strings.ReplaceAll(r.place, "$", "$$"))
		text = regexp.MustCompile(`\bONE\b`).ReplaceAllString(text, k.value)
		text = regexp.MustCompile(`\bTWO\b`).ReplaceAllString(text, k.other)
		return strings.NewReplacer("TYPE", k.name, "NAME", name).Replace(text)
	}
	add(name, []string{"which", strconv.Itoa(n), "how", strconv.Itoa(max(len(changes), 1))}, fill(text))
	if r.name == "global" {
		fns[len(fns)-1].code = fill("var e_NAME TYPE\n")
	}
}

// knowing are the ways in which g gets its value, with CALLS where it is used. In about half of
// them, Go's compiler finds out that g can hold nothing else than a TYPE.
var knowing = [][2]string{
	{"var", "var g Adder = first\nCALLS"},
	{"new", "g := Adder(first)\nCALLS"},
	{"later", "var g Adder\ng = first\nCALLS"},
	{"sometimes", "var g Adder\nif begin > 0 {\ng = first\n}\nCALLS"},
	{"never", "var g Adder\nCALLS"},
	{"nothing", "var g Adder = first\nif begin > 5 {\ng = nil\n}\nCALLS"},
	{"nobody", "var g Adder = first\nif begin > 5 {\ng = Adder(nil)\n}\nCALLS"},
	{"itself", "var g Adder = first\nif begin > 5 {\ng = g\n}\nCALLS"},
	{"copied", "h := Adder(first)\ng := h\nCALLS"},
	{"empty", "var g, h Adder = first, nil\nif begin > 5 {\ng = h\n}\nCALLS"},
	{"asserted", "var h any = first\ng := h.(Adder)\nCALLS"},
	{"asked", "var h any = first\ng, ok := h.(Adder)\ns.B(ok)\nCALLS"},
	{"typed", "var h any = first\nvar g Adder\nvar ok bool\ng, ok = h.(TYPE)\ns.B(ok)\nCALLS"},
	{"entry", "m := map[int]TYPE{1: first}\nvar g Adder = m[1]\nCALLS"},
	{"entries", "m := map[int]TYPE{1: first}\nvar g Adder\nvar ok bool\ng, ok = m[1]\ns.B(ok)\nCALLS"},
	{"faces", "m := map[int]Adder{1: first}\ng, ok := m[1]\ns.B(ok)\nCALLS"},
	{"element", "m := []Adder{first}\ng := m[0]\nCALLS"},
	{"list", "var g Adder\nfor _, g = range []TYPE{first} {\nCALLS\n}"},
	{"array", "var g Adder\nfor _, g = range &[1]TYPE{first} {\nCALLS\n}"},
	{"lists", "for _, g := range []Adder{first} {\nCALLS\n}"},
	{"values", "var g Adder\nfor _, g = range map[int]TYPE{1: first} {\nCALLS\n}"},
	{"keys", "var g Adder\nfor g = range map[TYPE]int{first: 1} {\nCALLS\n}"},
	{"yields", "var g Adder\nfor g = range func(yield func(TYPE) bool) { yield(first) } {\nCALLS\n}"},
	{"second", "var g Adder\nfor n, g = range func(yield func(int, TYPE) bool) { yield(3, first) } {\nCALLS\n}"},
	{"others", "var g Adder\nfor g = range func(yield func(Adder) bool) { yield(first) } {\nCALLS\n}"},
	{"other", "for g := range func(yield func(Adder) bool) { yield(first) } {\nCALLS\n}"},
	{"result", "one := func() TYPE { return first }\nvar g Adder = one()\nCALLS"},
	{"results", "two := func() (TYPE, int) { return first, 1 }\nvar g Adder\ng, n = two()\nCALLS"},
	{"given", "one := func() Adder { return first }\ng := one()\nCALLS"},
	{"gifts", "two := func() (Adder, int) { return first, 1 }\ng, m := two()\nn = m\nCALLS"},
	{"case", "switch g := any(first).(type) {\ncase Adder:\nCALLS\n}"},
	{"default", "h := Adder(first)\nswitch g := h.(type) {\ncase nil:\ndefault:\nCALLS\n}"},
	{"nil", "var h Adder\nswitch g := h.(type) {\ncase nil:\nCALLS\n}"},
	{"off", "const off = false\nvar g Adder = first\nif off || begin > 5 && off {\ng = &Tally{2}\n}\nCALLS"},
	{"on", "const on = true\nvar g Adder = first\nif begin > 5 || on {\n} else {\ng = &Tally{2}\n}\nCALLS"},
	{"unused", "var g Adder = first\nfor false {\ng = &Tally{2}\n}\nCALLS"},
	{"gone", "var g Adder = first\nif begin > 5 {\npanic(1)\ng = &Tally{2}\n}\nCALLS"},
	{"left", "var g Adder = first\nfunc() {\nif begin < 5 {\nreturn\n} else {\nreturn\n}\ng = &Tally{2}\n}()\nCALLS"},
	{"broken", "var g Adder = first\nfor {\nbreak\ng = &Tally{2}\n}\nCALLS"},
	{"labeled", "var g Adder = first\nfunc() {\nif begin < 5 {\nreturn\n}\ngoto end\nend:\ng = &Tally{2}\n}()\nCALLS"},
	{"chosen", "const one = 1\nvar g Adder = first\nswitch one {\ncase 2:\ng = &Tally{2}\ncase 1:\ndefault:\ng = &Tally{2}\n}\nCALLS"},
	{"through", "const one = 1\nvar g Adder = first\nswitch one {\ncase 1:\nif begin < 5 {\nbreak\n}\nfallthrough\ndefault:\ng = &Tally{2}\n}\nCALLS"},
	{"two", "var g Adder = first\nif begin > 5 {\ng = &Tally{2}\n}\nCALLS"},
	{"aimed", "var g Adder = first\nh := &g\n_ = h\nCALLS"},
	{"literal", "var g Adder = first\nfunc() {\nCALLS\n}()"},
	{"parameter", "func(g Adder) {\nCALLS\n}(first)"},
	{"named", "func() (g Adder) {\ng = first\nCALLS\nreturn\n}()"},
	{"loop", "for i, g := 0, Adder(first); i < 1; i++ {\nCALLS\n}"},
	{"condition", "if g := Adder(first); begin < 5 {\nCALLS\n}"},
	{"swapped", "var g, h Adder = first, TWO\ng, h = h, g\nCALLS\nn += h.Plus(3)"},
	{"generic", "|func gNAME[T any](s *State, first TYPE, begin, which, how int) (x, n int) {\nvar g Adder = first\nCALLS\nreturn\n}\n"},
	{"parametric", "|func gNAME[T Adder](s *State, first T, begin, which, how int) (x, n int) {\nvar g Adder = first\nCALLS\nreturn\n}\n"},
}

// known are statements with g, and holders are the types.
var known = strings.Split(strings.TrimSpace(`
n = g.Plus(hit(5))
n = g.Plus(few[k])
n = g.Plus(few[k] + hit(5))
n = g.Plus(few[hit(5)])
n = g.Plus(1) + hit(5)
n = hit(5) + g.Plus(1)
x, n = g.Plus(hit(5)), hit(6)
s.All(hit(5), g.Plus(1), hit(6))
n = g.Plus(g.Plus(hit(5)))
n = Adder(g).Plus(hit(5))
n = (g).Plus(hit(5))
n = g.(Adder).Plus(hit(5))
n = any(g).(Adder).Plus(hit(5))
n = g.(TYPE).Plus(hit(5))
n = Adder(first).Plus(func() int { first = TWO; return 5 }())
f := g.Plus; n = f(hit(5))
f := g.Plus; hit(5); n = f(few[k])
n = Adder.Plus(g, hit(5))
n = (Only{g}).Plus(hit(5))
func() { defer g.Plus(hit(5)) }()
func() { defer g.Plus(few[k]) }()
func() { defer func() { n = g.Plus(hit(5)) }() }()
func() { defer hit(6); defer g.Plus(hit(5)); s.I(8) }()
few[g.Plus(hit(5))-6] = hit(6); s.All(few)
few[hit(5)-5] = g.Plus(hit(6)); s.All(few)
few[0] += g.Plus(hit(6)); s.All(few)
o := []int{g.Plus(hit(5)), hit(6)}; s.All(o)
switch g.Plus(hit(5)) { case hit(6): n = 1; default: n = 2 }
s.B(g.Plus(hit(5)) > 3 || g.Plus(hit(6)) > 3)
s.B(g == nil); hit(5); s.B(g == nil); n = g.Plus(2)
hit(5); n = g.Plus(2)
s.T(fmt.Sprint(g.Plus(hit(5)), hit(6)))
`), "\n")

var holders = []struct{ name, one, two, three, behind string }{
	{"Coin", `Coin{1, "a"}`, `Coin{10, "bc"}`, "Coin{}", "first.X = 40"},
	{"*Coin", `&Coin{1, "a"}`, `&Coin{10, "bc"}`, "nil", "first.X = 40"},
	{"Dot", "1", "10", "0", "first = 40"},
	{"Lent", `Lent{&Coin{1, "a"}}`, `Lent{&Coin{10, "bc"}}`, "Lent{}", "first.X = 40"},
	{"Cover", "Cover{Dot(1), 2}", "Cover{Weight(10), 3}", "Cover{}", "first.Adder = Dot(40)"},
	{"*Tally", "&Tally{1}", "&Tally{10}", "nil", "first.X = 40"},
	{"*Dot", "new(Dot(1))", "new(Dot(10))", "nil", "*first = 40"},
	{"*Lent", `&Lent{&Coin{1, "a"}}`, `&Lent{&Coin{10, "bc"}}`, "&Lent{}", "first.X = 40"},
	{"Duo", `Duo{&Coin{1, "a"}, 2}`, `Duo{&Coin{10, "bc"}, 3}`, "Duo{}", "first.X = 40"},
	{"*Duo", `&Duo{&Coin{1, "a"}, 2}`, `&Duo{&Coin{10, "bc"}, 3}`, "nil", "first.X = 40"},
	{"*Cover", "&Cover{Dot(1), 2}", "&Cover{Weight(10), 3}", "&Cover{}", "first.Adder = Dot(40)"},
	{"Only", "Only{Dot(1)}", "Only{&Tally{10}}", "Only{}", "first.Adder = Dot(40)"},
	{"*Only", "&Only{Dot(1)}", "&Only{&Tally{10}}", "nil", "first.Adder = Dot(40)"},
	{"Trio", "Trio{1, 2, 3}", "Trio{10, 20, 30}", "Trio{}", "first[0] = 40"},
	{"*Trio", "&Trio{1, 2, 3}", "&Trio{10, 20, 30}", "nil", "first[0] = 40"},
	{"Rows", "Rows{1, 2}", "Rows{10}", "nil", "first[0] = 40"},
	{"*Rows", "&Rows{1, 2}", "&Rows{10}", "&Rows{}", "*first = Rows{40}"},
	{"Adds", "func(n int) int { return n + 1 }", "func(n int) int { return n + 10 }", "nil", "first = nil"},
	{"Weight", "1.5", "10.5", "0", "first = 40"},
	{"Sums", `Sums{"a": 1}`, `Sums{"a": 10}`, "nil", `first["a"] = 40`},
}

// listKnown asks when Go looks at what is in the interface in a call of its method, and when at
// the arguments. That depends on whether its compiler knows the type.
func listKnown() {
	for i, of := range holders {
		for j, way := range knowing {
			if i > 4 && j > 0 && way[0] != "sometimes" && way[0] != "parameter" {
				continue
			}
			var cases strings.Builder
			for n, line := range known {
				fmt.Fprintf(&cases, "case %d:\n%s\n", n, line)
			}
			calls := "hit := func(k int) int {\ns.I(k)\nswitch how {\ncase 0:\ng = TWO\ncase 1:\ng = nil\ncase 2:\ng = THREE\ncase 3:\nif begin == 0 {\n" + of.behind + "\n}\n}\nreturn k\n}\n" +
				"few, k := []int{1, 2, 3, 4, 5, 6, 7}, 9\nswitch which {\n" + cases.String() + "}\n"
			name := fmt.Sprintf("known_%s_%02d", way[0], i)
			code, beside, generic := way[1], "", false
			if text, ok := strings.CutPrefix(code, "|"); ok {
				beside, generic = text, true
				code = "x, n = gNAME(s, first, begin, which, how)"
				if way[0] == "generic" {
					code = "x, n = gNAME[string](s, first, begin, which, how)"
				}
			}
			put := func(text string) string {
				text = strings.NewReplacer("CALLS", calls, "NAME", name).Replace(text)
				if way[0] == "parametric" { // the function doesn't know which type it is
					text = strings.NewReplacer("g = TWO", "g = second", "g = THREE", "g = third", "first = TWO", "first = second", "g.(TYPE)", "g.(T)", of.behind, "first = second").Replace(text)
				}
				text = strings.NewReplacer("TWO", "(TYPE)("+of.two+")", "THREE", "(TYPE)("+of.three+")").Replace(text)
				return strings.ReplaceAll(text, "TYPE", of.name)
			}
			if generic && way[0] == "parametric" {
				beside = strings.Replace(beside, "first T,", "first, second, third T,", 1)
				code = "x, n = gNAME(s, first, TWO, THREE, begin, which, how)"
			}
			start := "{\nvar x, n int\nfirst := (TYPE)(" + of.one + ")\nif begin == 1 {\nfirst = THREE\n}\n" +
				"defer func() {\nif r := recover(); r != nil {\ns.T(fmt.Sprint(r))\n}\ns.All(x, n)\n}()\n"
			add(name, []string{"begin", "2", "which", strconv.Itoa(len(known)), "how", "5"}, put(start+code)+"\n}")
			if generic {
				fns[len(fns)-1].code = put(beside)
			}
		}
	}
}
