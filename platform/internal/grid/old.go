package main

import (
	"fmt"
	"strings"
)

// Before Go 1.22, all rounds of a loop had the same variables, and modules that ask for an older Go
// still have such loops. The functions here are in files for Go 1.21, with every kind of loop and
// everything that can keep one of its variables for longer than a round.

// olds are the loops, where V is the variable. It is 0, 1 and 2, if nothing changes it.
var olds = [][2]string{
	{"counter", "for V := 0; V < 3; V++ {"},
	{"counters", "for V, w := 0, 9; V < 3 && w > 0; V, w = V+1, w-1 {"},
	{"open", "for V := 0; ; V++ {\nif V > 2 {\nbreak\n}"},
	{"list", "for _, V := range []int{0, 1, 2} {"},
	{"both", "for w, V := range []int{0, 1, 2} {\ns.I(w)"},
	{"keys", "for V := range []string{\"a\", \"b\", \"c\"} {"},
	{"array", "for _, V := range [3]int{0, 1, 2} {"},
	{"array_behind", "for V, w := range &[3]int{5, 6, 7} {\ns.I(w)"},
	{"text", "for V := range \"abc\" {"},
	{"map", "for V := range map[int]bool{1: true} {"},
	{"map_values", "for _, V := range map[string]int{\"a\": 1} {"},
}

// oldChannel is one more, for the page turns.
var oldChannel = [2]string{"channel", "for V := range Filled(0, 1, 2) {"}

// keepers are the ways to keep V. All that is in fs, ps and first is used after the loop.
var keepers = strings.Split(strings.TrimSpace(`
fs = append(fs, func() int { return V })
fs = append(fs, func() int { V++; return V })
fs = append(fs, func() int { return V }); V++
fs = append(fs, func() int { return V }, func() int { V += 10; return V })
ps = append(ps, &V)
p := &V; *p += 2; ps = append(ps, p)
func() { V++ }(); s.I(V)
if first == nil { first = &V }; s.I(*first)
if first == nil { first = &V }; *first += 1; s.I(V)
V := V; fs = append(fs, func() int { V++; return V })
defer func() { s.I(V) }()
defer func(n int) { s.I(n); s.I(V) }(V)
if V == 1 { continue }; ps = append(ps, &V)
if V == 1 { break }; ps = append(ps, &V)
if V == 1 { continue L }; ps = append(ps, &V)
for { if V == 1 { continue L }; break }; fs = append(fs, func() int { return V })
for { if V == 1 { break L }; break }; fs = append(fs, func() int { return V })
fs = append(fs, func() int { return V }); if V == 1 && again == 0 { again++; goto L }
if V == 1 && again == 0 { again++; goto L }; for { if V == 1 { continue L }; break }; ps = append(ps, &V)
for V := V; V < 2; V++ { fs = append(fs, func() int { return V }) }
for _, x := range []int{5, 6} { fs = append(fs, func() int { return V*10 + x }) }
for x := 5; x < 7; x++ { fs = append(fs, func() int { return V*10 + x }); if x == 5 && V == 1 { continue L } }
switch { case V == 1: fs = append(fs, func() int { return V }); default: ps = append(ps, &V) }
fs = append(fs, func() int { defer func() { V += 3 }(); return V })
fs = append(fs, func() int { return func() int { V += 2; return V }() })
fs = append(fs, (*Count)(&V).Next)
var n interface{ Next() int } = (*Count)(&V); fs = append(fs, n.Next); s.I(V)
x := [2]int{V, V + 1}; fs = append(fs, func() int { return x[0] + V }); ps = append(ps, &x[1])
p, q := &V, V; ps = append(ps, p); *p = q + 1; s.I(V)
fs = append(fs, twice(func() int { return V }))
`), "\n")

// oldRounds has the same for every type of value: v goes over VALUE, OTHER and VALUE.
const oldRounds = `
list := []TYPE{VALUE, OTHER, VALUE}
var get []func() TYPE
var set []func(TYPE)
var ps []*TYPE
LOOP
	CHANGE(v)
	get = append(get, func() TYPE { return v })
	set = append(set, func(x TYPE) { v = x })
	ps = append(ps, &v)
	if i == at {
		continue
	}
	if i == at+1 {
		v = list[1]
	}
	s.A(v)
}
for i := range get {
	s.A(get[i]())
}
set[0](OTHER)
s.All(get[2](), *ps[1])
*ps[2] = VALUE
s.All(get[0](), ps[0] == ps[2])
CHANGE(*ps[1])
s.A(get[1]())`

// listOld lists these functions for each of the loops.
func listOld(loops ...[2]string) {
	for _, loop := range loops {
		name := "old_" + loop[0]
		var body strings.Builder
		body.WriteString("var fs []func() int\nvar ps []*int\nvar first *int\nagain := 0\ntwice := func(f func() int) func() int { return func() int { return f() + f() } }\n_, _, _, _, _ = fs, ps, first, again, twice\nswitch which {\n")
		for i, keep := range keepers {
			label := ""
			if strings.Contains(keep, " L") {
				label = fmt.Sprintf("L%d", i)
				keep = strings.ReplaceAll(keep, " L", " "+label)
				label += ":\n"
			}
			fmt.Fprintf(&body, "case %d:\n%s%s\n%s\n}\n", i, label, loop[1], keep)
		}
		body.WriteString("}\nfor range []int{1, 2} {\nfor _, f := range fs {\ns.I(f())\n}\nfor _, p := range ps {\ns.I(*p)\n*p++\n}\n}\nif len(ps) > 1 {\ns.B(ps[0] == ps[1])\n}\nif first != nil {\ns.I(*first)\n}")
		addOld(name, []string{"which", fmt.Sprint(len(keepers))}, strings.NewReplacer("V", "v", "Count", "count_"+name).Replace(body.String()))
		fns[len(fns)-1].code = strings.ReplaceAll("type COUNT int\n\nfunc (c *COUNT) Next() int { *c++; return int(*c) }\n", "COUNT", "count_"+name)
	}
}

// addOld adds a function to a file for Go 1.21.
func addOld(name string, over []string, body string, with ...string) {
	add(name, over, body, with...)
	fns[len(fns)-1].old = true
}

// listOldKinds does so for variables of every type.
func listOldKinds() {
	for i, k := range kinds {
		other := k.other
		if other == "nil" {
			other = k.value
		}
		for name, loop := range map[string]string{
			"list":    "for i, v := range list {",
			"array":   "for i, v := range [3]TYPE{list[0], list[1], list[2]} {",
			"counter": "for i, v := 0, list[0]; i < 3; i++ {",
		} {
			k.other = other
			addOld(fmt.Sprintf("old_%s_%02d", name, i), []string{"at", "4"}, "\n"+k.fill(strings.Replace(oldRounds, "LOOP", loop, 1), name, ""))
		}
		name := fmt.Sprintf("old_generic_%02d", i)
		addOld(name, []string{"at", "2"}, k.fill("run_NAME(s, at, []TYPE{VALUE, OTHER, VALUE}, func(w TYPE) TYPE {\nCHANGE(w)\nreturn w\n})", name, ""))
		fns[len(fns)-1].code = strings.ReplaceAll(oldGeneric, "NAME", name)
	}
	addOld("old_package", []string{"which", "3"}, "s.I(fs_old_package[which]())\nfor _, f := range fs_old_package {\ns.I(f())\n}")
	fns[len(fns)-1].code = oldPackage
}

const oldGeneric = `
func run_NAME[T any](s *State, at int, list []T, change func(T) T) {
	var get []func() T
	var ps []*T
	for i, v := range list {
		get = append(get, func() T { v = change(v); return v })
		if i == at {
			ps = append(ps, &v)
		}
		s.A(v)
	}
	for i, v := 0, list[at]; i < len(list); i, v = i+1, list[i] {
		get = append(get, func() T { return v })
		ps = append(ps, &v)
	}
	for _, f := range get {
		s.A(f())
	}
	*ps[0], *ps[1] = *ps[1], *ps[0]
	s.All(get[2](), get[4](), ps[1] == ps[3])
}
`

const oldPackage = `
var fs_old_package = func() (fs []func() int) {
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { i++; return i })
	}
	return fs
}()
`
