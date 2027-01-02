package main

import (
	"fmt"
	"strings"
)

// Loops that go over the numbers below 3, where V is the variable. Those with the letter F
// go over a function.
var loops = map[rune]string{
	'F': "for V := range Upto(s, 3)",
	'C': "for V := 0; V < 3; V++",
	'S': "for _, V := range []int{0, 1, 2}",
	'N': "for V := range 3",
}

// What a function can give back, and the statements that do it.
var results = []struct{ types, end, leave string }{
	{"", "", "return"},
	{"int", "return -1", "return at*100 + v1"},
	{"(int, string)", `return -1, "end"`, `return count, "text"`},
	{"(int, string)", `return -1, "end"`, "return Split(Pair{at, \"pair\"})"},
	{"(r int)", "return r", "r += 5\nreturn"},
	{"(r int)", "return", "return r + at"},
	{"(r int, t string)", "return -1, t", "t += \"x\"\nreturn r, t + \"y\""},
	{"(r int, t string)", "return", "return Split(Pair{r, \"pair\"})"},
	{"Pair", `return Pair{-1, ""}`, "p := Pair{at, \"own\"}\np.X++\nreturn p"},
	{"(p Pair, err error)", "return", "p.X += count\nreturn p, Tag(\"left\")"},
	{"[2]int", "return [2]int{}", "list := [2]int{at, v1}\nreturn list"},
	{"any", "return nil", "return count"},
	{"(x any)", "return", "return Pair{at, \"any\"}"},
}

// listLoops lists functions that have loops inside of each other, with all ways to leave
// them, and loops with all kinds of values.
func listLoops() {
	var mixes []string // the loops from the outside to the inside
	for _, a := range "FCSN" {
		mixes = append(mixes, string(a))
		for _, b := range "FCSN" {
			mixes = append(mixes, string(a)+string(b))
			for _, c := range "FCSN" {
				mixes = append(mixes, string(a)+string(b)+string(c))
			}
		}
	}
	for _, mix := range mixes {
		if !strings.Contains(mix, "F") {
			continue
		}
		// One way to leave each, with if and with switch.
		ways := []string{"continue", "break"}
		for i := range mix {
			ways = append(ways, fmt.Sprintf("continue L%d", i+1), fmt.Sprintf("break L%d", i+1))
		}
		for i, way := range ways {
			leave := fmt.Sprintf("if count == at {\n%s\n}", way)
			addLoops(fmt.Sprintf("leaves_%s_%d", mix, i), "28", mix, leave, "", "")
			if way != "break" { // it would only leave the switch
				leave = fmt.Sprintf("switch {\ncase count == at:\ns.T(\"now\")\n%s\ncase count == at+5:\nbreak\ndefault:\ns.I(-9)\n}", way)
				addLoops(fmt.Sprintf("switches_%s_%d", mix, i), "28", mix, leave, "", "")
			}
		}
		for i, r := range results {
			if len(mix) == 3 && (i > 5 || strings.ContainsAny(mix, "SN")) {
				continue
			}
			leave := fmt.Sprintf("if count == at {\n%s\n}", r.leave)
			addLoops(fmt.Sprintf("returns_%s_%d", mix, i), "28", mix, leave, r.types, r.end)
		}
		// All of them in one function, one after the other. The number of the case says which.
		var all strings.Builder
		for i, way := range append(ways, "return r + count") {
			fmt.Fprintf(&all, "case %d:\n%s\n", i, way)
		}
		addLoops("storm_"+mix, "400", mix, "if count > 40 {\nreturn count\n}\nswitch (at*count*count + at/7*count + at) % 13 {\n"+all.String()+"}", "(r int)", "return -1")
	}

	// Functions that don't do what a loop expects from them.
	for i, way := range []string{"continue", "break", "return 1", "s.I(1)", "continue L1", "break L1"} {
		label := ""
		if strings.HasSuffix(way, "L1") {
			label = "L1:\n"
		}
		body := label + "for a := range OUTER {\nfor b := range INNER {\ns.I(a*10 + b)\nif a*2+b == at {\n" + way + "\n}\n}\ns.I(-1)\n}\nreturn 0"
		for j, mix := range [][2]string{{"Careless(s, 3)", "Upto(s, 2)"}, {"Upto(s, 3)", "Careless(s, 2)"}, {"Careless(s, 2)", "Careless(s, 3)"}} {
			name := fmt.Sprintf("careless_%d_%d", i, j)
			add(name, []string{"at", "8"}, "s.I(run_"+name+"(s, at))")
			fns[len(fns)-1].code = "func run_" + name + "(s *State, at int) int {\n" + strings.NewReplacer("OUTER", mix[0], "INNER", mix[1]).Replace(body) + "\n}\n"
		}
	}
	add("kept", []string{"at", "3"}, `
		var next struct{ F func(int) bool }
		for x := range Kept(&next) {
			s.I(x)
			if at == 1 {
				break
			}
			if at == 2 {
				next.F(5)
			}
		}
		s.I(-1)
		next.F(2)`)
	add("missing", []string{"at", "1"}, "var f func(func(int) bool)\ns.I(at)\nfor x := range f {\ns.I(x)\n}")
	add("late_result", []string{"at", "3"}, `
		value := func() (r int) {
			for x := range func(yield func(int) bool) { yield(at); r += 10 } {
				if x == 1 {
					return x
				}
				r = 5
			}
			return r + 1
		}
		s.I(value())`)

	for i, k := range kinds {
		other := k.other
		if other == "nil" {
			other = k.value
		}
		change := k.change
		if change == "" {
			change = "s.I(1)"
		}
		body := "\nvar v, w TYPE = VALUE, OTHER\nif i == 1 {\nv, w = w, v\n}\nRounds(s, v, w, func(w TYPE) TYPE {\nCHANGE\nreturn w\n})"
		add(fmt.Sprintf("rounds_%02d", i), []string{"i", "2"}, strings.NewReplacer("TYPE", k.name, "VALUE", k.value, "OTHER", other, "CHANGE", change).Replace(body))
	}
	listExisting()
	listJumps()
	listOld(olds...)
	listOldKinds()
}

// addLoops adds a function with these loops. leave is what its innermost loop does.
func addLoops(name, cases, mix, leave, types, end string) {
	var b strings.Builder
	fmt.Fprintf(&b, "func run_%s(s *State, at int) %s {\ncount := 0\n", name, types)
	for i, c := range mix {
		v := fmt.Sprintf("v%d", i+1)
		if strings.Contains(leave, fmt.Sprintf(" L%d", i+1)) {
			fmt.Fprintf(&b, "L%d:\n", i+1)
		}
		fmt.Fprintf(&b, "%s {\ns.I(%d + %s)\n", strings.ReplaceAll(loops[c], "V", v), (i+1)*10, v)
		if strings.HasPrefix(types, "(r int") {
			fmt.Fprintf(&b, "r += %s\n", v)
		}
	}
	fmt.Fprintf(&b, "count++\n%s\n", leave)
	for i := range mix {
		fmt.Fprintf(&b, "s.I(%d)\n}\n", i-3)
	}
	b.WriteString("s.I(-5)\n" + end + "\n}\n")
	call := fmt.Sprintf("run_%s(s, at)", name)
	switch {
	case types == "":
	case strings.HasPrefix(types, "(") && strings.Contains(types, ","):
		call = "a, b := " + call + "\ns.A(a)\ns.A(b)"
	default:
		call = "s.A(" + call + ")"
	}
	add(name, []string{"at", cases}, call)
	fns[len(fns)-1].code = b.String()
}

// listExisting lists loops over numbers and texts with variables that exist already.
func listExisting() {
	for _, t := range integers {
		add("numbers_"+t.name, []string{"x", "[]" + t.name + "{0, 1, 5, 127}"}, `
			var i TYPE = 77
			for i = range x {
				s.I(int(i))
				if i == 3 {
					i = 100
				}
			}
			s.I(int(i))
			for i = range 4 {
				i++
			}
			s.I(int(i))
			var a any
			for a = range x {
			}
			s.A(a)
			for a = range 3 {
			}
			s.A(a)
			list := [2]TYPE{}
			for list[1] = range x {
				list[0] += list[1]
			}
			s.I(int(list[0]))
			s.I(int(list[1]))`, t.name)
	}
	add("texts", []string{"x", "Xstring"}, `
		i, r := -1, 'z'
		for i, r = range x {
			s.I(i)
			s.I(int(r))
			i, r = 100, 'y'
		}
		s.I(i)
		s.I(int(r))
		var a, b any
		for a, b = range x {
		}
		s.A(a)
		s.A(b)
		for i = range x {
		}
		s.I(i)
		for _, r = range x {
		}
		s.I(int(r))
		at := []int{0, 0}
		for at[1] = range x {
			at[0]++
		}
		s.I(at[0])
		s.I(at[1])`)
}
