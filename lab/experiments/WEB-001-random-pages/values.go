package main

import (
	"fmt"
	"slices"
	"strings"
)

// A numeric is a type of numbers, with a few values and many.
type numeric struct {
	kind, show string
	few, many  []string
	float      bool
}

func numerics() (list []numeric) {
	for _, row := range readTable("values/numbers.txt") {
		list = append(list, numeric{row[0], row[1], strings.Fields(row[2]), strings.Fields(row[3]), strings.HasPrefix(row[0], "float")})
	}
	return list
}

var (
	arithmetic  = strings.Fields("+ - * / % & | ^ &^ << >>")
	comparisons = strings.Fields("== != < <= > >=")
)

func (n numeric) operators() []string {
	if n.float {
		return arithmetic[:4]
	}
	return arithmetic
}

// constants returns those of the values that Go takes as constants.
func (n numeric) constants(values []string) []string {
	return slices.DeleteFunc(slices.Clone(values), func(v string) bool { return strings.Contains(v, "/") || strings.HasPrefix(v, "inf") })
}

// loop goes through some values.
func (n numeric) loop(name string, values []string) string {
	return fmt.Sprintf("for _, %s := range []%s{%s} {\n", name, n.kind, strings.Join(values, ", "))
}

// can puts a condition around code if Go stops for some values of r in l op r. It returns nothing if it always does,
// or if Go doesn't compile it.
func (n numeric) can(op, r, code string) string {
	switch {
	case n.float || code == "":
	case op == "/" || op == "%":
		if r == "0" {
			return ""
		}
		return "if " + r + " != 0 { " + code + " }"
	case op == "<<" || op == ">>":
		if strings.HasPrefix(r, "-") {
			return ""
		}
		return "if " + r + " >= 0 { " + code + " }"
	}
	return code
}

const numberPage = `
type N int16

var ten = 10

var zero, inf = 0.0, 1e308 * float64(ten)

var zero32, inf32 = float32(zero), float32(inf)

type holder struct{ v KIND }

type outer struct{ holder }

func show(v KIND) { SHOW }
`

// two returns what can be done with two numbers a and b.
func (n numeric) two() (list []string) {
	for _, op := range n.operators() {
		for _, v := range []string{"show(a OP b)", "x := a; x OP= b; show(x)", "x := outer{holder{a}}; x.v OP= b; show(x.v)", "x := &holder{a}; x.v OP= b; show(x.v)",
			"x := []KIND{a, b}; x[0] OP= x[1]; show(x[0])", "x := [2]KIND{a, b}; x[0] OP= x[1]; show(x[0])", `x := map[string]KIND{"": a}; x[""] OP= b; x["b"] OP= b; show(x[""]); show(x["b"])`,
			"x := a; f := func(v KIND) { x OP= v }; f(b); f(b); show(x)", "show(-a OP b)", "show(-(a OP b))"} {
			list = append(list, n.can(op, "b", "{ "+strings.NewReplacer("OP", op, "KIND", n.kind).Replace(v)+" }"))
		}
		list = append(list, n.can(op, "-b", "show(a "+op+" -b)"))
	}
	for _, op := range comparisons {
		for _, v := range []string{"note.Bool(a OP b)", "note.Bool(!(a OP b))", "if a OP b { note.Int(1) } else { note.Int(2) }", "note.Bool(a OP b == (b OP a))", "note.Bool(a OP b && b != a || a > b)"} {
			list = append(list, strings.ReplaceAll(v, "OP", op))
		}
	}
	list = append(list, "show(min(a, b))", "show(max(a, b))", "show(min(a, b, "+n.few[2]+"))", "show(max("+n.few[2]+", b, a))", "{ x, y := a, b; x, y = y, x+y; show(x); show(y) }")
	if !n.float {
		list = append(list, "show(a &^ -b)", "show(a - -b)", "show(a + -b)", "show(a ^ ^b)", "show(^a & ^b)", "show(^(a | b))", "show(- -a - -b)")
	}
	return list
}

// one returns what can be done with one number a and with constants.
func (n numeric) one() []string {
	list := []string{"show(-a)", "show(+a)", "show(- -a)", "show(-(-a))", "{ x := a; x++; show(x); x++; show(x) }", "{ x := a; x--; show(x); x--; show(x) }"}
	if !n.float {
		list = append(list, "show(^a)", "show(^ ^a)", "show(-^a)", "show(^-a)")
	}
	for _, op := range n.operators() {
		for _, v := range n.constants(n.many) {
			list = append(list, n.can(op, v, "show(a "+op+" "+v+")"), n.can(op, "a", "show("+v+" "+op+" a)"), n.can(op, v, "{ x := a; x "+op+"= "+v+"; show(x) }"))
		}
		for _, op2 := range n.operators() {
			for _, v := range n.constants(n.few) {
				for _, w := range n.constants(n.few) {
					list = append(list, n.can(op, v, n.can(op2, w, "show((a "+op+" "+v+") "+op2+" "+w+")")))
				}
			}
		}
	}
	for _, op := range comparisons {
		for _, v := range n.constants(n.many) {
			list = append(list, "note.Bool(a "+op+" "+v+")", "note.Bool("+v+" "+op+" a)")
		}
	}
	return list
}

// three returns two calculations, one with the result of the other.
func (n numeric) three() (list []string) {
	for _, op := range n.operators() {
		inner := "(a " + op + " b)"
		for _, op2 := range n.operators() {
			list = append(list, n.can(op, "b", n.can(op2, "c", "show("+inner+" "+op2+" c)")), n.can(op, "b", n.can(op2, inner, "show(c "+op2+" "+inner+")")))
		}
		for _, op2 := range comparisons {
			list = append(list, n.can(op, "b", "note.Bool("+inner+" "+op2+" c)"), n.can(op, "b", "note.Bool(c "+op2+" "+inner+")"))
		}
	}
	return list
}

// folded shows one number for many results of l op r. first says where a and b come from.
func (n numeric) folded(first, op, r string) string {
	if slices.Contains(comparisons, op) {
		return "{ h := 0; for k := range 256 { " + first + "if a " + op + " " + r + " { h = (h*31 + k) % 1000003 } }; note.Int(h) }"
	}
	return "{ h := 0; for k := range 256 { " + first + n.can(op, r, "h = (h*31 + k + int(a "+op+" "+r+")) % 1000003") + " }; note.Int(h) }"
}

// all returns calculations with all numbers of 8 bits, or with all of 16 bits and a constant.
func (n numeric) all() (list []string) {
	for _, op := range slices.Concat(n.operators(), comparisons) {
		if strings.HasSuffix(n.kind, "t8") {
			list = append(list, n.folded("a, b := "+n.kind+"(i), "+n.kind+"(k); ", op, "b"))
			continue
		}
		for _, v := range n.few {
			if n.can(op, v, "x") != "" {
				list = append(list, n.folded("a := "+n.kind+"(i*256 + k); ", op, v))
			}
		}
	}
	return list
}

// random returns calculations with pairs of random numbers, which come from the bits of r. Half of them are small.
func (n numeric) random() (list []string) {
	next := "r ^= r << 13; r ^= r >> 7; r ^= r << 17; "
	for _, op := range slices.Concat(n.operators(), comparisons) {
		if !n.float {
			list = append(list, n.folded(next+"a, b := "+n.kind+"(r>>3), "+n.kind+"(r>>(r&63)); ", op, "b"), n.folded(next+"a, b := "+n.kind+"(r>>(r&63)), "+n.kind+"(r>>7); ", op, "b"))
			continue
		}
		show := "show(a " + op + " b)"
		if slices.Contains(comparisons, op) {
			show = "note.Bool(a " + op + " b)"
		}
		list = append(list, "{ "+next+"a := "+n.kind+"(int64(r)) / 1048576; "+next+"b := "+n.kind+"(int64(r>>(r&63))) * 1.1e-9; "+show+" }")
	}
	return list
}

// converted returns an expression of type m made from one of type n, with a condition where Go doesn't say what
// comes out: a floating number that is too large.
func (n numeric) converted(m numeric, e, code string) string {
	if !n.float || m.float {
		return code
	}
	low, high := m.few[0], m.few[len(m.few)-1]
	return fmt.Sprintf("if float64(%s) > %s-1 && float64(%s) < %s { %s }", e, low, e, high, code)
}

// values writes pages that calculate with the numbers and the texts of the tables, in all ways.
func (c *checker) values() (pages []sample, err error) {
	// add spreads statements over pages, with loops around them. Each statement gives about so many notes.
	add := func(name, declared, loops string, notes int, lines []string) {
		lines = slices.DeleteFunc(lines, func(l string) bool { return l == "" })
		for part := 1; len(lines) > 0; part++ {
			n := min(max(1, 10000/notes), 300, len(lines))
			code := declared + "\nfunc body() {\n" + loops + strings.Join(lines[:n], "\n") + "\n" + strings.Repeat("}\n", strings.Count(loops, "range")) + "}\n"
			lines = lines[n:]
			s := sample{fmt.Sprintf("%s: part %d", name, part), withImports(code)}
			if errs := c.check(s.code).errs; len(errs) > 0 && err == nil {
				err = fmt.Errorf("%s: Go doesn't accept this page: %v\n%s", s.name, errs[0], s.code)
			}
			pages = append(pages, s)
		}
	}
	all := numerics()
	for _, n := range all {
		declared := strings.NewReplacer("KIND", n.kind, "SHOW", n.show).Replace(numberPage)
		add("one "+n.kind, declared, n.loop("a", n.many), len(n.many), n.one())
		add("two of "+n.kind, declared, n.loop("a", n.many)+n.loop("b", n.many), len(n.many)*len(n.many)*2, n.two())
		add("three of "+n.kind, declared, n.loop("a", n.few)+n.loop("b", n.few)+n.loop("c", n.few), len(n.few)*len(n.few)*len(n.few), n.three())

		if strings.HasSuffix(n.kind, "t8") || strings.HasSuffix(n.kind, "t16") {
			add("all of "+n.kind, declared, "for i := range 256 {\n", 256, n.all())
		}
		rounds := 100 // of 256 pairs, and only one for floating numbers
		if n.float {
			rounds = 2000
		}
		add("random "+n.kind, declared, fmt.Sprintf("r := uint64(88172645463325252)\nfor range %d {\n", rounds), rounds, n.random())

		// Conversions of one number, and of a result, which another calculation goes on with.
		var lines []string
		for _, m := range all {
			show := strings.ReplaceAll(m.show, "v", "x")
			lines = append(lines, n.converted(m, "a", "{ x := "+m.kind+"(a); "+show+" }"))
			for _, k := range all {
				lines = append(lines, n.converted(m, "a", m.converted(k, m.kind+"(a)", "{ x := "+k.kind+"("+m.kind+"(a)); "+strings.ReplaceAll(k.show, "v", "x")+" }")))
			}
		}
		add(n.kind+" into others", declared, n.loop("a", n.many), len(n.many), lines)
		for _, m := range all {
			lines = nil
			show := strings.ReplaceAll(m.show, "v", "x")
			for _, op := range n.operators() {
				e := "(a " + op + " b)"
				result := m.kind + e
				lines = append(lines, n.can(op, "b", n.converted(m, e, "{ x := "+result+"; "+show+" }")))
				for _, op2 := range m.operators() {
					lines = append(lines, n.can(op, "b", n.converted(m, e, m.can(op2, "c", "{ x := "+result+" "+op2+" c; "+show+" }"))),
						n.can(op, "b", n.converted(m, e, m.can(op2, result, "{ x := c "+op2+" "+result+"; "+show+" }"))))
				}
			}
			add(n.kind+" into "+m.kind, declared, n.loop("a", n.few)+n.loop("b", n.few)+m.loop("c", m.few), len(n.few)*len(n.few)*len(m.few), lines)
		}
	}

	// Texts.
	var some, texts []string
	for i, t := range readLines("values/texts.txt") {
		texts = append(texts, t)
		if i < 10 {
			some = append(some, t)
		}
	}
	loop := func(name string, values []string) string {
		return "for _, " + name + " := range []string{" + strings.Join(values, ", ") + "} {\n"
	}
	for _, line := range readLines("values/statements.txt") {
		loops, notes := loop("s", texts), 20*len(texts)
		if word("u").MatchString(line) {
			loops, notes = loops+loop("u", texts), 8*len(texts)*len(texts)
		}
		if word("w").MatchString(line) && !strings.Contains(line, "w :") && !strings.Contains(line, ", w string") {
			loops, notes = loops+loop("w", some), 4*len(texts)*len(texts)*len(some)
		}
		add("texts", "", loops, notes, []string{"{ " + line + " }"})
	}

	// Functions of package math.
	table := readLines("values/math.txt")
	float, whole := numeric{kind: "float64", many: strings.Fields(table[0])}, numeric{kind: "uint64", many: strings.Fields(table[1])}
	declared := strings.NewReplacer("KIND", "float64", "SHOW", "note.Float(v)").Replace(numberPage)
	calls := map[string][]string{}
	for _, line := range table[2:] {
		name := "a"
		for _, other := range []string{"b", "n"} {
			if word(other).MatchString(line) {
				name = other
			}
		}
		calls[name] = append(calls[name], "{ "+line+" }")
	}
	count := len(float.many)
	add("math with one number", declared, float.loop("a", float.many), 10*count, calls["a"])
	add("math with two numbers", declared, float.loop("a", float.many)+float.loop("b", float.many), 5*count*count, calls["b"])
	add("math with bits", declared, whole.loop("n", whole.many), 5*len(whole.many), calls["n"])
	pages = append(pages, sample{"every letter", withImports(letterPage)}, sample{"numbers in texts", withImports(digitPage)},
		sample{"long texts", withImports(longPage)})
	return pages, err
}

// letterPage has each letter of Unicode, alone and with 255 others.
const letterPage = `
func body() {
	for block := 0; block < 0x110000; block += 256 {
		all, lower, upper, spaces, less, places := "", "", "", 0, 0, 0
		for r := block; r < block+256; r++ {
			c := string(rune(r))
			all += c
			lower += strings.ToLower(c)
			upper += strings.ToUpper(c)
			spaces = spaces*3%1000003 + len(strings.Fields("a"+c+"b")) + len(strings.TrimSpace(c))
			if c < "é" || c+"a" < c+"é" && c > "\ue000" {
				less = (less*31 + r) % 1000003
			}
		}
		note.Text(all)
		note.Text(lower)
		note.Text(upper)
		note.Text(strings.ToLower(all))
		note.Text(strings.ToUpper(all))
		for i, r := range all {
			places = (places*31 + i + int(r)) % 1000003
		}
		note.Int(places)
		note.Int(spaces)
		note.Int(less)
		note.Int(len(all))
		note.Int(utf8.RuneCountInString(all))
	}
}
`

// longPage cuts long texts, and then what came out.
const longPage = `
func body() {
	for _, part := range []string{"a", "é", "€", "😀", "aé€😀", "0123456789é"} {
		all := ""
		for len(all) < 300 {
			all += part
		}
		var ends []int
		for i := range all {
			ends = append(ends, i)
		}
		ends = append(ends, len(all))
		for a := 0; a < len(ends); a += 7 {
			for b := len(ends) - 1; b >= a; b -= 11 {
				s := all[ends[a]:ends[b]]
				note.Int(len(s))
				note.Int(utf8.RuneCountInString(s))
				for c := a; c <= b; c += 5 {
					first, rest := s[:ends[c]-ends[a]], s[ends[c]-ends[a]:]
					note.Text(first)
					note.Text(rest)
					if first != "" && rest != "" {
						note.Int(int(first[len(first)-1]))
						note.Int(int(rest[0]))
						note.Int(strings.Index(s, rest))
						note.Bool(first+rest == s)
					}
				}
			}
		}
	}
}
`

// digitPage reads the numbers around 2⁵³, 2⁶³ and 2⁶⁴ from texts, with and without something before and after them.
// The message for a wrong one writes each letter in its own way.
const digitPage = `
func body() {
	numbers := strings.Fields("0 7 00 999999999999999999 9999999999999999999 99999999999999999999 123456789012345678901234567890 " +
		"9007199254740991 9007199254740992 9007199254740993 9223372036854775806 9223372036854775807 9223372036854775808 " +
		"9223372036854775809 18446744073709551614 18446744073709551615 18446744073709551616 18446744073709551617 18446744073709551620 " +
		"0000000000000000000000000000012 00000000000018446744073709551615 00000000000018446744073709551616")
	for _, before := range []string{"", "+", "-", "--", "+-", " ", "x"} {
		for _, number := range append(numbers, "") {
			for _, after := range []string{"", "x", " ", ".5", "_0", "-", "é", "\x00", "e3", "１", "\n"} {
				n, err := strconv.Atoi(before + number + after)
				note.Int(n)
				if err != nil {
					note.Text(err.Error())
				}
			}
		}
	}
	letters := []rune{-1, 0x2028, 0xD7FF, 0xD800, 0xDFFF, 0xE000, 0xFEFF, 0xFFFD, 0xFFFF, 0x10000, 0x1F600, 0xE0001, 0x10FFFF, 0x110000}
	for r := rune(0); r < 0x180; r++ {
		letters = append(letters, r)
	}
	for _, r := range letters {
		_, err := strconv.Atoi("1" + string(r) + "2")
		note.Bool(err == nil)
		if err != nil {
			note.Text(err.Error())
		}
	}
}
`
