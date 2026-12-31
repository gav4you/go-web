package main

import (
	"fmt"
	"slices"
	"strings"
)

// under says what is behind the named types.
var under = map[string]string{"Num": "int8", "Word": "uint32", "Long": "uint64", "Deg": "float32", "Wave": "complex64", "Tag": "string"}

// params lists the parameters of a generic function, one for each variable of f, and call
// calls it.
func (f fn) params() string {
	text := ""
	for i := 0; i < len(f.over); i += 2 {
		t := map[string]string{"X" + f.of: "T", "Shifts": "int", "Counts": "uint8", "Xuint64": "uint64", "Places": "int", "Large": "string"}[f.over[i+1]]
		if t == "" {
			t = "int" // a number instead of a list
		}
		text += ", " + f.over[i] + " " + t
	}
	return text
}

func (f fn) call(name string) string {
	list := []string{"s"}
	for i := 0; i < len(f.over); i += 2 {
		list = append(list, f.over[i])
	}
	return fmt.Sprintf("%s[%s](%s)", name, f.of, strings.Join(list, ", "))
}

// listGeneric lists generic functions.
func listGeneric() {
	// All operations with one type, where T stands for it.
	each := func(name string, list func()) {
		before := len(fns)
		list()
		for i := range fns[before:] {
			f := &fns[before+i]
			f.name = strings.TrimSuffix(f.name, "T") + name
			f.of, f.under = name, name
			if u := under[name]; u != "" {
				f.under = u
			}
			f.over = slices.Clone(f.over)
			for j := range f.over {
				if f.over[j] == "XT" {
					f.over[j] = "X" + name
				}
			}
		}
	}
	for _, t := range integers {
		each(t.name, func() {
			listInteger(integer{"T", t.bits, t.signed})
			constantIntegers(t)
		})
	}
	for _, t := range floats {
		each(t, func() {
			listFloat("T")
			constantFloats()
		})
	}
	for _, t := range complexes {
		each(t, func() {
			listComplex("T")
			constantComplexes()
		})
		add("turns_"+t, two(t), "Turns(s, x, y)")
	}
	for _, t := range []string{"string", "Tag"} {
		each(t, func() {
			listText("T")
			constantTexts()
		})
	}

	// The functions of package values, with every kind of type.
	for i, k := range kinds {
		name := fmt.Sprintf("%02d", i)
		next := kinds[(i+1)%len(kinds)]
		other := k.other
		if other == "nil" {
			other = k.value
		}
		change := k.change
		if change == "" {
			change = "s.I(1)"
		}
		word := strings.NewReplacer("TYPE", k.name, "VALUE", k.value, "OTHER", other, "LAST", k.other, "CHANGE", change, "NEXTTYPE", next.name, "NEXTVALUE", next.value).Replace
		simple := strings.HasPrefix(k.change, "w++") || strings.HasPrefix(k.change, "w +=")
		start := word("\nvar v, w TYPE = VALUE, OTHER\nif i == 1 {\nv, w = w, v\n}\n")
		add("keeps_"+name, []string{"i", "2"}, start+word("Keeps(s, v, w, func(w TYPE) TYPE {\nCHANGE\nreturn w\n})"))
		add("asks_"+name, []string{"x", "Any"}, word("Asks[TYPE](s, x)"))
		add("asks_own_"+name, []string{"i", "31"}, word("Asks[TYPE](s, Made[TYPE](VALUE)[i])"))
		add("asks_next_"+name, []string{"i", "31"}, word("Asks[TYPE](s, Made[NEXTTYPE](NEXTVALUE)[i])"))
		add("asks_int_"+name, []string{"i", "31"}, word("Asks[TYPE](s, Made(1)[i])"))
		if !k.incomparable {
			start := word("\nl := []TYPE{VALUE, OTHER, VALUE, LAST}\n")
			add("same_"+name, []string{"i", "4", "j", "4"}, start+"Same(s, l[i], l[j])")
			if (simple || k.name == "bool") && !slices.Contains(floats, k.name) {
				add("keyed_"+name, []string{"i", "4", "j", "4"}, start+"Keyed(s, l[i], l[j])")
			}
		}
		if simple && !slices.Contains(complexes, k.name) {
			add("sum_"+name, []string{"i", "2"}, start+"Sum(s, v, w)")
		}
		// Where nothing leads to a place in the memory, Go always prints the same.
		verbs := "%T|"
		if k.name[0] != '*' && !slices.Contains([]string{"func()", "Make", "Inner"}, k.name) {
			verbs = "%v|%+v%#v|%T|"
		}
		add("prints_"+name, []string{"i", "31"}, word(`
			x := Made[TYPE](VALUE)[i]
			verbs := "`+verbs+`"
			if i == 15 { // Whole, which has a pointer inside
				verbs = "%T|"
			}
			s.L(fmt.Sprintf(verbs, []any{x, x, x, x}[:len(verbs)/3]...))`))
	}
	for _, t := range integers {
		if t.name != "uint64" && t.name != "uint" && t.name != "Long" {
			add("numbers_"+t.name, one(t.name), "Numbers1(s, x)")
		}
	}
}

// Such as T(100) is no constant for Go, because T has no size yet. So T(100)*3 is 44 for an
// int8, where int8(100)*3 would be refused.
func constantIntegers(t integer) {
	var list []string
	for _, c := range []string{"0", "1", "3", "100", "127", "255", "46341", "1<<31 - 1", "1<<32 - 1", "1<<53 - 1", "1<<63 - 1", "1<<64 - 1", "-1", "-7", "-128", "-1 << 31", "-1 << 53", "-1 << 63"} {
		if !t.holds(c) {
			continue
		}
		if c == "1<<64 - 1" {
			c = "uint64(1<<64 - 1)" // it would be an int first
		}
		list = append(list, "T("+c+")")
	}
	for _, op := range []string{"+", "-", "*", "/", "%", "&", "|", "^", "&^", "<<", ">>"} {
		var bodies []string
		for _, x := range list {
			for _, y := range list {
				bodies = append(bodies, fmt.Sprintf("s.I(int(%s %s %s))", x, op, y))
			}
		}
		addEach("constants_"+words[op]+"_T", nil, bodies)
		bodies = nil
		for _, c := range list {
			bodies = append(bodies, fmt.Sprintf("s.I(int(x %s %s))\nx %s= %s\ns.I(int(x))", op, c, op, c), fmt.Sprintf("s.I(int(%s %s x))", c, op))
		}
		addEach("constant_"+words[op]+"_T", one("T"), bodies)
	}
	var bodies []string
	for i, c := range list {
		d := list[(i+1)%len(list)]
		bodies = append(bodies, strings.NewReplacer("ONE", c, "TWO", d).Replace(`
			s.I(int(-ONE))
			s.I(int(^ONE))
			s.I(int(+ONE + 1))
			s.I(int(min(ONE, TWO)))
			s.I(int(max(ONE, TWO, 1)))
			s.B(ONE < TWO)
			s.B(ONE == TWO)
			s.B(ONE != ONE)
			s.B(TWO >= ONE)
			s.I(int(int8(ONE)))
			s.I(int(uint16(ONE)))
			s.I(int(uint64(ONE)))
			s.F(float64(ONE))
			s.F(float64(float32(ONE)))
			s.T(string(rune(ONE)))
			x := ONE
			x++
			s.I(int(x))
			y := [...]T{ONE, ONE + TWO}
			s.I(int(y[1]))
			s.B(any(ONE) == any(T(1)))
			m := map[T]string{ONE: "one"}
			m[TWO] += "two"
			s.T(m[ONE] + m[TWO])
			switch ONE {
			case TWO:
				s.I(1)
			case ONE, ONE:
				s.I(2)
			}
			const c = 100
			s.I(int(ONE*c + c + T(c)))
			s.I([]int{1, 2}[ONE])`))
	}
	addEach("constant_T", nil, bodies)
}

func constantFloats() {
	list := []string{"T(0)", "T(0.1)", "T(0.5)", "T(3)", "T(-1)", "T(16777217)", "T(1e30)", "T(1e-30)", "T(1.0/3)", "T(1 + 1.0/(1<<24) + 1.0/(1<<60))", "T(c)"}
	var bodies []string
	for _, x := range list {
		for _, y := range list {
			bodies = append(bodies, strings.NewReplacer("ONE", x, "TWO", y).Replace(`
				const c = 1 << 31
				s.F(float64(ONE + TWO))
				s.F(float64(ONE - TWO))
				s.F(float64(ONE * TWO))
				s.F(float64(ONE / TWO))
				s.F(float64(1 / -ONE))
				s.F(float64(ONE*x + TWO))
				s.F(float64(min(ONE, TWO, x)))
				s.B(ONE < TWO)
				s.B(ONE == TWO)
				s.F(float64(ONE) - float64(TWO))
				s.F(float64(float32(ONE)))
				s.I(int(ONE * 0))
				m := map[string]T{"a": ONE}
				m["a"] -= TWO
				s.F(float64(m["a"]))`))
		}
	}
	addEach("constants_T", one("T"), bodies)
}

func constantComplexes() {
	list := []string{"T(0)", "T(0.1)", "T(1i)", "T(1.0/3 - 2i)", "T(16777217)", "T('a')", "T(c)", "T(c * 1i)"}
	var bodies []string
	for _, x := range list {
		for _, y := range list {
			if y == "T(0)" {
				continue // Go refuses a division by it
			}
			bodies = append(bodies, strings.NewReplacer("ONE", x, "TWO", y).Replace(`
				const c = 1 << 31
				s.C(complex128(ONE + TWO))
				s.C(complex128(ONE - TWO))
				s.C(complex128(ONE * TWO))
				s.C(complex128(ONE / TWO))
				s.C(complex128(1 / -TWO))
				s.C(complex128(ONE*x + TWO))
				s.B(ONE == TWO)
				s.B(ONE != x)
				s.C(complex128(ONE) - complex128(TWO))
				s.C(complex128(complex64(ONE)))
				s.C(complex128(ONE * 0))
				m := map[string]T{"a": ONE}
				m["a"] -= TWO
				s.C(complex128(m["a"]))`))
		}
	}
	addEach("constants_T", one("T"), bodies)
}

func constantTexts() {
	list := []string{`T("")`, `T("a")`, `T("aé日😀")`, `T('a')`, `T('é')`, `T('😀')`, `T(0xd800)`, `T(-1)`, `T(1 << 40)`, "T(c)"}
	var bodies []string
	for _, x := range list {
		bodies = append(bodies, strings.ReplaceAll(`
			const c = "a constant"
			s.T(string(ONE))
			s.T(string(ONE + x + "b"))
			s.I(len(ONE))
			s.I(len(ONE + x))
			s.B(ONE < x)
			s.B(ONE == T("a"))
			for i, r := range ONE {
				s.I(i)
				s.I(int(r))
			}
			s.I(len([]byte(ONE)))
			s.I(len([]rune(ONE)))
			s.T(string(min(ONE, x, "b")))
			m := map[T]int{ONE: 1}
			m[x]++
			s.I(m[ONE])
			switch ONE {
			case x:
				s.I(1)
			case T("a"), T('a'):
				s.I(2)
			}
			s.I(int(ONE[0]))
			s.T(string(ONE[1:]))
			s.T(string(ONE[:1]))
			s.I(int(ONE[len(x)]))`, "ONE", x))
	}
	addEach("constants_T", one("T"), bodies)
}
