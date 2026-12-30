package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// firstValues are first values of package variables with a value E that a call changes, hit(k)
// or give(), which is a value of the same type. What is before a | says what the type has to
// have, as in around. What is behind the => shows what became of it.
var firstValues = strings.Split(strings.TrimSpace(`
E
struct{ F TYPE; K int }{E, hit(5)}
struct{ K int; F TYPE }{hit(5), E}
struct{ K int; F TYPE }{F: E, K: hit(5)}
struct{ F, G TYPE; K int }{K: hit(5), G: E, F: give()}
struct{ F any; K int }{E, hit(5)}
struct{ A Stored[TYPE]; B [2]TYPE }{Stored[TYPE]{E, hit(5)}, [2]TYPE{E, give()}}
struct{ A *Stored[TYPE]; B TYPE }{&Stored[TYPE]{E, hit(5)}, E} => s.All(o.A, o.B)
&Stored[TYPE]{E, hit(5)}
&Stored[TYPE]{K: hit(5), F: E}
Stored[TYPE](struct{ F TYPE; K int }{E, hit(5)})
any(Stored[TYPE]{E, hit(5)})
any(&Stored[TYPE]{E, hit(5)})
any(any((TYPE)(E)))
(Stored[TYPE]{(E), (hit(5))})
Stored[TYPE]{E, hit(5)}.F
both(E, hit(5))
[]TYPE{E, give(), E}
[]TYPE{give(), E, w}
[]TYPE{w, E, give(), w, E}
[]TYPE{3: E, 0: give(), 1: E}
[]TYPE{(TYPE)(E), (TYPE)(give()), (TYPE)(E)}
&[]TYPE{E, give(), E}
[2]TYPE{E, give()}
[...]TYPE{2: E, 0: give(), 1: E}
&[2]TYPE{E, give()}
any([]TYPE{E, give(), E})
([]TYPE)([]TYPE{E, give()})
[]TYPE{E, give(), w}[0:2]
[]TYPE{E, give(), w}[hit(5)-5]
[3]TYPE{E, give(), w}
[2]TYPE([]TYPE{E, give()})
append([]TYPE{E}, give(), E)
append([]TYPE{E, give()}, []TYPE{E, w}...)
[]TYPE{append([]TYPE{E, give()}, E)[0], E}
[]any{E, hit(5), E, w}
[]any{hit(5), struct{ F TYPE }{E}, hit(6), E}
[]any{[]TYPE{E, give()}, [1]TYPE{E}, hit(5)}
[]any{E, any(E), hit(5), any(E)}
[][2]TYPE{{E, give()}, {E, w}}
[][]TYPE{{E, give()}, {E, give()}}
[]*Stored[TYPE]{{E, hit(5)}, {E, hit(6)}} => s.All(o[0], o[1])
[]Stored[TYPE]{{E, hit(5)}, both(E, hit(6)), {E, 1}}
[]struct{ F any; K int }{{E, hit(5)}, {F: E}}
map[int]TYPE{1: E, hit(5): w}
map[int]TYPE{1: E, hit(5): give(), 3: E}
map[int]any{1: E, hit(5): w, 3: E}
map[int]Stored[TYPE]{1: {E, hit(5)}, 2: {E, 1}}
[]map[int]TYPE{{1: E, hit(5): w}, {1: E}}
&map[int]TYPE{1: E, hit(5): w}
[]func() TYPE{func() TYPE { return E }, func() TYPE { return w }} => s.All(o[0](), o[1]())
func() TYPE { return E }()
func() []TYPE { return []TYPE{E, give()} }()
func() (r []TYPE) { r = []TYPE{E, give()}; return append(r, E) }()
new([]TYPE{E, give()})
new(Stored[TYPE]{E, hit(5)})
len([]TYPE{E, give(), E}) + n
[]int{len([]TYPE{E, give()}), hit(5), n}
[]int{n, hit(5), n, n + hit(6), n}
Stored[int]{n, hit(5)}
Stored[int]{n + 0, hit(5)}
[2]int{n + hit(5), n}
=|[]bool{E == give(), E == w, hit(5) > 0 && E == w}
=|[]bool{E == w, any(E) == any(w), any(E) == any(give())}
=|[]any{E == give(), E}
=|map[TYPE]int{E: hit(5)}
=|[]map[TYPE]int{{E: hit(5)}, {E: hit(6)}}
=|map[any]int{E: hit(5)}
=|map[any]int{E: hit(5)}[ONE]
=|&map[any]int{E: hit(5)}
=|[]any{&map[TYPE]int{E: hit(5)}, E, map[any]int{E: hit(6)}, E}
=|[]map[any]int{{E: hit(5)}, {E: hit(6)}, {E: hit(7) + hit(8)}}
=|[]*map[TYPE]int{{E: hit(5)}, {E: hit(6)}} => s.All(*o[0], *o[1])
=|map[int]map[TYPE]int{1: {E: hit(5)}, 2: {E: hit(6)}}
=|[]Stored[map[TYPE]int]{{map[TYPE]int{E: hit(5)}, hit(6)}, {F: map[TYPE]int{E: hit(7)}}}
+|E + give()
+|[]TYPE{E + give(), E, give() + E}
+|Stored[TYPE]{E + give(), hit(5)}
+|[]TYPE{min(E, give()), E}
#|[]int{len(E), hit(5), len(E)}
#|len(E) + hit(5)
[|[]any{E[0], hit(5), E[0]}
[|[]any{E[0:1], hit(5), E[0:1]}
.|[]int{E.X, hit(5), E.X}
.|E.X + hit(5)
.|Stored[int]{E.X, hit(5) + E.X}
@|[]*TYPE{&E, &E} => s.All(*o[0], *o[1])
@|Stored[TYPE]{*&E, hit(5)}
~|[]int{1, 2, 3, 4, 5}[E:hit(3)]
~|[]TYPE{-E, TYPE(hit(5)), E << 1, TYPE(hit(5)) << E}
%|[]string{fmt.Sprint(E, hit(5)), fmt.Sprint(E)}
%|fmt.Sprintf("%v|%d|%v", E, hit(5), E)
%|fmt.Errorf("%v|%d|%v", E, hit(5), E) => s.T(o.Error())
'|[]string{string(E), strconv.Itoa(hit(5)), string(E)}
'|[]string{string(E) + strconv.Itoa(hit(5)), string(E)}
'|[]any{[]byte(E), hit(5), []rune(E), string(E)[0:1]}
;|[]string{string(E), strconv.Itoa(hit(5)), string(E)}
;|string(E) + strconv.Itoa(hit(5))
`), "\n")

// starters are kinds of places that such a value is read from, as in readers. All of them are
// there before the first call, and stay.
var starters = []reader{
	{name: "global", start: "var e_NAME TYPE = ONE", place: "e_NAME", has: "@:"},
	{name: "field", start: "var e_NAME = struct{ K int; F TYPE }{1, ONE}", place: "e_NAME.F", changes: []string{"e_NAME = struct{ K int; F TYPE }{2, TWO}"}, has: "@:"},
	{name: "behind", start: "var e_NAME = &struct{ K int; F TYPE }{1, ONE}", place: "e_NAME.F", changes: []string{"e_NAME = &struct{ K int; F TYPE }{2, TWO}"}, has: "@:"},
	{name: "list", start: "var e_NAME = []TYPE{TWO, ONE, TWO}", place: "e_NAME[1]", changes: []string{"e_NAME = []TYPE{ONE, TWO}"}, has: "@:"},
	{name: "array", start: "var e_NAME, i_NAME = [3]TYPE{TWO, ONE, TWO}, 1", place: "e_NAME[i_NAME]", changes: []string{"i_NAME = 2 - i_NAME"}, has: "@:"},
	{name: "table", start: `var e_NAME = map[string]TYPE{"a": ONE}`, place: `e_NAME["a"]`, changes: []string{`e_NAME = map[string]TYPE{"a": TWO}`}, has: ":"},
	{name: "star", start: "var d_NAME TYPE = ONE\nvar e_NAME = &d_NAME", place: "(*e_NAME)", changes: []string{"e_NAME = &w_NAME", "e_NAME = &d_NAME"}, has: "@:"},
	{name: "held", start: "var e_NAME any = (TYPE)(ONE)", place: "e_NAME.(TYPE)", changes: []string{"e_NAME = (TYPE)(TWO)", "e_NAME = (TYPE)(ONE)"}},
	{name: "called", start: "var d_NAME TYPE = ONE\nfunc e_NAME() TYPE { return d_NAME }", place: "e_NAME()", changes: []string{"d_NAME = TWO", "d_NAME = ONE"}},
}

// listStarts asks for the first values of package variables. Go works them out in another
// order than the same values in a function. All of them are there when the page has started.
func listStarts() {
	for i, k := range readKinds {
		for _, r := range starters {
			if r.name != "global" && !slices.Contains([]string{"int", "string", "Pair", "[2]int", "any", "[]int"}, k.name) || r.name == "held" && k.name == "any" {
				continue
			}
			name := fmt.Sprintf("start_%s_%02d", r.name, i)
			changes := slices.Clone(r.changes)
			if strings.Contains(r.has, ":") {
				changes = append(changes, "E = TWO", "E = ONE")
			}
			elsewhere := regexp.MustCompile(`^(\*|\[\]|map|Names)`).MatchString(k.name)
			if k.change != "" && (elsewhere || strings.Contains(r.has, "@")) {
				changes = append(changes, regexp.MustCompile(`\bw\b`).ReplaceAllString(k.change, "E"))
			}
			var code, ways, shown strings.Builder
			for j, c := range changes {
				fmt.Fprintf(&ways, "case %d:\n%s\n", j, c)
			}
			code.WriteString(r.start + `
var w_NAME TYPE = TWO
var n_NAME, turn_NAME int
func hit_NAME(k int) int {
n_NAME = n_NAME%1000*10 + k
turn_NAME++
if turn_NAME%2 == 0 {
w_NAME = ONE
} else {
w_NAME = TWO
}
switch turn_NAME % ` + strconv.Itoa(len(changes)) + ` {
` + ways.String() + `}
return k
}
func give_NAME() TYPE { hit_NAME(7); return TWO }
func both_NAME(a TYPE, b int) Stored[TYPE] { return Stored[TYPE]{a, b} }
`)
			n := 0
			for _, line := range firstValues {
				needs, value, ok := strings.Cut(line, "|")
				if !ok || strings.Trim(needs, "=+#[.@:%~';") != "" {
					needs, value = "", line
				}
				if strings.Trim(needs, k.has+r.has) != "" || k.name == "uint64" && strings.Contains(value, "[E:") {
					continue
				}
				value, notes, ok := strings.Cut(value, " => ")
				if !ok {
					notes = "s.All(o)"
				}
				value = regexp.MustCompile(`\b(hit|give|both|w|n)\b`).ReplaceAllString(value, "${1}_NAME")
				fmt.Fprintf(&code, "var o_NAME_%d = %s\n", n, value)
				fmt.Fprintf(&shown, "case %d:\no := o_NAME_%d\n%s\n", n, n, notes)
				n++
			}
			fill := func(text string) string {
				text = regexp.MustCompile(`\bE\b`).ReplaceAllString(text, strings.ReplaceAll(r.place, "$", "$$"))
				text = regexp.MustCompile(`\bONE\b`).ReplaceAllString(text, k.value)
				text = regexp.MustCompile(`\bTWO\b`).ReplaceAllString(text, k.other)
				return strings.NewReplacer("TYPE", k.name, "NAME", name).Replace(text)
			}
			add(name, []string{"which", strconv.Itoa(n)}, fill("switch which {\n"+shown.String()+"}\ns.I(n_NAME)"))
			fns[len(fns)-1].code = fill(code.String())
		}
	}
}
