package main

import (
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// fn is one function of the page. It gets the number of a case, picks a value
// from each list, and takes notes of what comes out.
type fn struct {
	name string
	over []string // the names of variables, each followed by a list in package values or a number
	body string
	// of is the type that T stands for in a generic function, and under what is behind it.
	of, under string
	code      string // of a function that body calls
	old       bool   // whether it has to be in a file for Go 1.21, see old.go
}

var fns []fn

// add adds a function. TYPE, OP and CONST in its body stand for the words in
// with, in this order.
func add(name string, over []string, body string, with ...string) {
	for i, word := range with {
		body = strings.ReplaceAll(body, []string{"TYPE", "OP", "CONST"}[i], word)
	}
	fns = append(fns, fn{name: name, over: over, body: body})
}

// addEach adds a function that has one more case for each body.
func addEach(name string, over []string, bodies []string) {
	var b strings.Builder
	b.WriteString("switch which {\n")
	for i, body := range bodies {
		fmt.Fprintf(&b, "case %d:\n%s\n", i, body)
	}
	b.WriteString("}")
	add(name, append(over, "which", strconv.Itoa(len(bodies))), b.String())
}

type integer struct {
	name   string
	bits   int
	signed bool
}

var integers = []integer{
	{"int8", 8, true}, {"Num", 8, true}, {"int16", 16, true}, {"int32", 32, true}, {"int64", 64, true}, {"int", 64, true},
	{"uint8", 8, false}, {"uint16", 16, false}, {"uint32", 32, false}, {"Word", 32, false}, {"uint64", 64, false}, {"uint", 64, false}, {"Long", 64, false}, {"uintptr", 64, false},
}
var floats = []string{"float64", "float32", "Deg"}
var complexes = []string{"complex128", "complex64", "Wave"}

// holds says whether a constant fits the type.
func (t integer) holds(text string) bool {
	v, err := types.Eval(token.NewFileSet(), nil, token.NoPos, text)
	if err != nil {
		panic(err)
	}
	low, bits := int64(0), t.bits
	if t.signed {
		low, bits = -1<<(t.bits-1), t.bits-1
	}
	n := constant.ToInt(v.Value)
	high := constant.Shift(constant.MakeInt64(1), token.SHL, uint(bits))
	return constant.Compare(n, token.GEQ, constant.MakeInt64(low)) && constant.Compare(n, token.LSS, high)
}

// The names of the operators in the names of the functions.
var words = map[string]string{"+": "add", "-": "sub", "*": "mul", "/": "div", "%": "mod", "&": "and", "|": "or", "^": "xor", "&^": "clear", "<<": "shl", ">>": "shr", "==": "eq", "!=": "ne", "<": "lt", "<=": "le", ">": "gt", ">=": "ge"}
var comparisons = []string{"==", "!=", "<", "<=", ">", ">="}

func list() {
	for _, t := range integers {
		listInteger(t)
	}
	for _, t := range floats {
		listFloat(t)
	}
	for _, t := range complexes {
		listComplex(t)
	}
	add("parts", []string{"x", "Reals", "y", "FewReals"}, `
		z := complex(x, y)
		s.C(z)
		s.C(complex(imag(z), real(z)))
		w := complex(float32(x), float32(y))
		s.C(complex128(w))
		s.F(float64(real(w)))
		s.F(float64(imag(w)))
		s.F(float64(imag(Wave(z))))
		s.C(complex(x, 2) * complex(-1, y))`)
	add("waves_random", []string{"seed", "400"}, `
		roll := Dice(seed)
		for range 20 {
			x, y := complex(Real(roll), Real(roll)), complex(Real(roll), Real(roll))
			for _, z := range []complex128{x * y, x / y, y / x, x/y - y, x*x + y*y, 1 / x, x / 1i, x / complex(real(y), 0), x / complex(0, imag(y))} {
				s.C(z)
			}
			v, w := complex64(x), complex64(y)
			for _, z := range []complex64{v * w, v / w, w / v, v/w - w, v*v + w*w, 1 / v, v / 1i, v * w * v, (v + w) * (v - w)} {
				s.C(complex128(z))
			}
		}`)
	for _, t := range []string{"string", "Tag"} {
		listText(t)
	}
	listBounds()
	listLibrary()
	listMemory()
}

// listBounds lists loops whose numbers page code knows before it runs: how large they get, and
// that they never need more than JavaScript's operators.
func listBounds() {
	add("bounds_together", []string{"top", "60"}, `
		a, b := 0, 1
		for range top {
			a, b = a+1, b*3
		}
		s.I(a)
		s.I(b)
		c, d := top, uint32(1)
		for i := 0; i < top; i++ {
			d, c = d*5+uint32(c), c-1
			c, d = c+3, d^uint32(i)
		}
		s.I(c)
		s.I(int(d))
		for i, j, k := 0, top, 1; i < j; i, j = i+1, j-1 {
			k, a = k-2, a*k
			s.I(i*1000 + j)
			s.I(a)
		}`)
	add("bounds_zeros", []string{"top", "3"}, `
		for i := -2; i <= 2; i++ {
			for j := 0; j <= top; j++ {
				for _, x := range []int{i * j, j * i, i * 0, i % 2, i / 3, -j, -(i * j), j * -1, i &^ i, i >> 9 * 0} {
					s.I(x)
					s.B(math.Signbit(float64(x)))
				}
				i32, u8 := int32(i), uint8(j)
				for _, x := range []float64{float64(i32 * int32(j)), float64(i32 % 2), float64(-int32(j)), float64(u8 * uint8(i)), float64(-u8)} {
					s.B(math.Signbit(x))
				}
			}
		}`)
	add("bounds_down", []string{"top", "40"}, `
		sum := 0
		for i := top; i >= 0; i -= 3 {
			sum = sum*7 + i
		}
		for i := uint8(top); i > 2; i -= 2 {
			sum += int(i * 11)
		}
		for i := int8(top); i >= -100; i -= 9 {
			sum = sum<<1 ^ int(i*3)
		}
		for i := uint32(top) + 5; i < 1<<31 && i > 0; i *= 3 {
			sum += int(i*i) >> 3
		}
		for i := 1 << 40; i > top; i /= 7 {
			sum ^= i * i
		}
		s.I(sum)`)
}

func one(t string) []string { return []string{"x", "X" + t} }
func two(t string) []string { return []string{"x", "X" + t, "y", "X" + t} }

func listInteger(t integer) {
	name := t.name
	small := []string{"0", "1", "2", "3", "7", "8", "10", "100", "127", "128", "255", "256", "65535", "65536", "1<<31 - 1", "1 << 31", "1<<32 - 1", "1 << 32", "1<<53 - 1", "1 << 53", "1<<60 + 1", "1<<63 - 1", "1 << 63", "1<<64 - 1", "-1", "-2", "-7", "-128", "-1 << 31", "-(1 << 32)", "-1 << 53", "-1 << 63"}
	for _, op := range []string{"+", "-", "*", "/", "%", "&", "|", "^", "&^"} {
		add(words[op]+"_"+name, two(name), `s.I(int(x OP y))`, name, op)
		add(words[op]+"_set_"+name, two(name), `
			x OP= y
			s.I(int(x))`, name, op)
		add(words[op]+"_places_"+name, two(name), `
			var o struct{ A TYPE }
			o.A = x
			o.A OP= y
			s.I(int(o.A))
			l := []TYPE{x, x}
			l[1] OP= y
			s.I(int(l[0]))
			s.I(int(l[1]))
			m := map[string]TYPE{"a": x}
			m["a"] OP= y
			s.I(int(m["a"]))
			a := [2]TYPE{x}
			a[0] OP= y
			s.I(int(a[0]))
			p := &o
			p.A = x
			p.A OP= y
			s.I(int(p.A))`, name, op)
		// The translator may write constants in a shorter way.
		var by, from []string
		for _, c := range small {
			if !t.holds(c) {
				continue
			}
			from = append(from, fmt.Sprintf("s.I(int((%s) %s x))", c, op))
			if c != "0" || (op != "/" && op != "%") { // Go refuses that
				by = append(by, fmt.Sprintf("s.I(int(x %s (%s)))\nx %s= %s\ns.I(int(x))", op, c, op, c))
			}
		}
		addEach(words[op]+"_by_"+name, one(name), by)
		addEach(words[op]+"_from_"+name, one(name), from)
	}
	for _, op := range comparisons {
		add(words[op]+"_"+name, two(name), `s.B(x OP y)`, name, op)
	}
	add("minmax_"+name, two(name), `
		s.I(int(min(x, y)))
		s.I(int(max(x, y)))
		s.I(int(min(x, y, 1)))
		s.I(int(max(1, x, y)))`)
	add("switch_"+name, two(name), `
		switch x {
		case y:
			s.I(1)
		case 1, 2:
			s.I(2)
		case 7:
			s.I(3)
		default:
			s.I(4)
		}`)
	for word, op := range map[string]string{"plus_": "+", "minus_": "-", "not_": "^"} {
		add(word+name, one(name), `s.I(int(OPx))`, name, op)
	}
	// Several operations in one line. Page code only goes back into the type where the next one
	// needs that.
	for _, op := range []string{"+", "-", "*"} {
		add(words[op]+"_and_"+name, two(name), `
			l := []int{5, 6, 7, 8}
			s.I(int((x OP y) >> 1))
			s.I(int((x OP y) >> (y & 7)))
			s.I(int((x OP y) << 1))
			s.I(int((x OP y) / 3))
			s.I(int((x OP y) % 3))
			s.I(int((x OP y) & 100 | y))
			s.I(int((x OP y) ^ x &^ y))
			s.I(int((x OP y) OP x))
			s.I(int(-(x OP y)))
			s.I(int(^(x OP y)))
			s.B(x OP y < x)
			s.B(x OP y == y OP x)
			s.I(int(min(x OP y, y)))
			s.I(int(max(x OP y, x OP 1)))
			s.I(int(uint8(x OP y)))
			s.I(int(int16(x OP y)))
			s.I(int(uint32(x OP y)))
			s.I(int(int64(x OP y)))
			s.F(float64(x OP y))
			s.B(math.Signbit(float64(x OP y)))
			s.T(strconv.Itoa(int(x OP y)))
			s.I(l[x OP y & 3])
			switch x OP y {
			case y:
				s.I(1)
			case 1, 100:
				s.I(2)
			}`, name, op)
	}
	for _, op := range []string{"++", "--"} {
		add(map[string]string{"++": "inc_", "--": "dec_"}[op]+name, one(name), `
			y := x
			yOP
			s.I(int(y))
			l := []TYPE{x}
			l[0]OP
			s.I(int(l[0]))
			m := map[int]TYPE{1: x}
			m[1]OP
			s.I(int(m[1]))
			m[2]OP
			s.I(int(m[2]))`, name, op)
	}
	for _, op := range []string{"<<", ">>"} {
		for _, by := range []string{"Shifts", "Counts", "Xuint64"} {
			add(words[op]+"_"+by+"_"+name, []string{"x", "X" + name, "y", by}, `
				s.I(int(x OP y))
				x OP= y
				s.I(int(x))`, name, op)
		}
		var by []string
		for _, c := range []int{0, 1, 2, 7, 8, 15, 16, 21, 31, 32, 33, 52, 53, 63, 64, 100} {
			by = append(by, fmt.Sprintf("s.I(int(x %s %d))\nx %s= %d\ns.I(int(x))", op, c, op, c))
		}
		addEach(words[op]+"_by_"+name, one(name), by)
		var from []string
		for _, c := range []int{1, 3, 100} {
			from = append(from, fmt.Sprintf("var x %s = %d %s y\ns.I(int(x))", name, c, op))
		}
		addEach(words[op]+"_from_"+name, []string{"y", "Shifts"}, from)
	}
	for _, to := range integers {
		add("to_"+to.name+"_"+name, one(name), `s.I(int(TYPE(x)))`, to.name)
	}
	for _, to := range floats {
		add("to_"+to+"_"+name, one(name), `s.F(float64(TYPE(x)))`, to)
	}
	add("texts_"+name, one(name), `
		s.T(string(rune(x)))
		s.T(strconv.Itoa(int(x)))`)
	add("index_"+name, one(name), `
		l := []int{5, 6, 7}
		s.I(l[x])`)
	add("index_set_"+name, one(name), `
		l := []int{5, 6, 7}
		l[x] = 1
		s.I(l[0]*100 + l[1]*10 + l[2])`)
	add("index_array_"+name, one(name), `
		a := [3]int{5, 6, 7}
		s.I(a[x])`)
	add("index_array_set_"+name, one(name), `
		a := [3]int{5, 6, 7}
		a[x] = 1
		s.I(a[0]*100 + a[1]*10 + a[2])`)
	add("index_text_"+name, one(name), `s.I(int("aé"[x]))`)
	add("key_"+name, two(name), keys, name)
	add("range_"+name, []string{"i", "8"}, `
		for i := range TYPE(i) {
			s.I(int(i))
		}`, name)
	add("marshal_"+name, one(name), toJSON, name)
	body := strings.NewReplacer("NOTE", "s.I(int", "END", ")").Replace(unmarshal)
	if t.bits == 8 && !t.signed {
		body = strings.Replace(body, "B []TYPE", "B []int", 1) // page code can't use []byte in JSON
	}
	add("unmarshal_"+name, []string{"x", "Large"}, body, name)
}

const keys = `
	m := map[TYPE]int{x: 1}
	m[y] += 2
	s.I(len(m))
	s.I(m[x])
	s.I(m[y])
	delete(m, x)
	_, ok := m[y]
	s.B(ok)`

const toJSON = `
	data, err := json.Marshal(struct {
		A TYPE
		B *struct{ C TYPE } ` + "`json:\",omitempty\"`" + `
		D TYPE ` + "`json:\"d,omitempty\"`" + `
	}{A: x, D: x})
	s.T(string(data))
	s.B(err == nil)`

// Each text comes at every place where a value of the type can be.
const unmarshal = `
	var v struct {
		A TYPE
		B []TYPE
		C map[string]TYPE
		D *struct{ E TYPE }
		F [2]TYPE
	}
	for _, name := range []string{"A", "B", "C", "D", "F"} {
		err := json.Unmarshal([]byte("{\"" + name + "\":" + x + "}"), &v)
		s.B(err == nil)
	}
	NOTE(v.AEND)
	s.B(v.B == nil)
	for _, x := range v.B {
		NOTE(xEND)
	}
	s.B(v.C == nil)
	s.I(len(v.C))
	NOTE(v.C["a"]END)
	if v.D != nil {
		NOTE(v.D.EEND)
	}
	NOTE(v.F[0]END)
	NOTE(v.F[1]END)`

func listFloat(t string) {
	for _, op := range []string{"+", "-", "*", "/"} {
		add(words[op]+"_"+t, two(t), `
			s.F(float64(x OP y))
			x OP= y
			s.F(float64(x))`, t, op)
		var by, from []string
		for _, c := range []string{"0", "1", "2", "0.1", "-3", "1e10", "0.5"} {
			from = append(from, fmt.Sprintf("s.F(float64((%s) %s x))", c, op))
			if c != "0" || op != "/" {
				by = append(by, fmt.Sprintf("s.F(float64(x %s (%s)))", op, c))
			}
		}
		addEach(words[op]+"_by_"+t, one(t), by)
		addEach(words[op]+"_from_"+t, one(t), from)
	}
	for _, op := range comparisons {
		add(words[op]+"_"+t, two(t), `
			s.B(x OP y)
			s.B(!(x OP y))`, t, op)
	}
	add("minmax_"+t, two(t), `
		s.F(float64(min(x, y)))
		s.F(float64(max(x, y)))
		s.F(float64(min(x, y, 1)))
		s.F(float64(max(1, x, y)))`)
	add("signs_"+t, one(t), `
		s.F(float64(-x))
		s.F(float64(+x))
		x++
		s.F(float64(x))
		x--
		s.F(float64(x))`)
	for _, to := range integers {
		add("to_"+to.name+"_"+t, one(t), `s.I(int(TYPE(x)))`, to.name)
	}
	for _, to := range floats {
		add("to_"+to+"_"+t, one(t), `s.F(float64(TYPE(x)))`, to)
	}
	add("math_"+t, one(t), `
		y := float64(x)
		s.F(math.Abs(y))
		s.F(math.Ceil(y))
		s.F(math.Floor(y))
		s.F(math.Sqrt(y))
		s.F(math.Trunc(y))
		s.B(math.IsNaN(y))
		s.B(x == x)
		round := math.Round
		s.F(round(y))
		s.F(math.RoundToEven(y))
		whole, part := math.Modf(y)
		s.F(whole)
		s.F(part)
		s.B(math.IsInf(y, 1))
		s.B(math.IsInf(y, 0))
		s.B(math.IsInf(y, -1))`)
	add("math_two_"+t, two(t), `
		a, b := float64(x), float64(y)
		s.F(math.Max(a, b))
		s.F(math.Min(a, b))
		s.F(math.Mod(a, b))
		s.F(math.Dim(a, b))
		s.F(math.Copysign(a, b))`)
	add("bits_"+t, one(t), `
		y := float64(x)
		s.B(math.Signbit(y))
		long := math.Float64bits(y)
		s.I(int(long>>32))
		s.I(int(long&0xffffffff))
		s.F(math.Float64frombits(long))
		short := math.Float32bits(float32(x))
		s.I(int(short))
		s.F(float64(math.Float32frombits(short)))`)
	if t == "float64" {
		add("marshal_"+t, one(t), toJSON, t)
		add("unmarshal_"+t, []string{"x", "Large"}, strings.NewReplacer("NOTE", "s.F", "END", "").Replace(unmarshal), t)
	}
}

func listComplex(t string) {
	constants := []string{"0", "1", "2", "0.1", "-3", "1i", "0.5 - 2i", "1e30i"}
	for _, op := range []string{"+", "-", "*", "/"} {
		add(words[op]+"_"+t, two(t), `
			s.C(complex128(x OP y))
			x OP= y
			s.C(complex128(x))`, t, op)
		var by, from []string
		for _, c := range constants {
			from = append(from, fmt.Sprintf("s.C(complex128((%s) %s x))", c, op))
			if c != "0" || op != "/" {
				by = append(by, fmt.Sprintf("s.C(complex128(x %s (%s)))", op, c))
			}
		}
		addEach(words[op]+"_by_"+t, one(t), by)
		addEach(words[op]+"_from_"+t, one(t), from)
	}
	for _, op := range []string{"==", "!="} {
		add(words[op]+"_"+t, two(t), `
			s.B(x OP y)
			s.B(!(x OP y))
			s.B(x OP 1)
			s.B(0 OP y)`, t, op)
	}
	add("signs_"+t, one(t), `
		s.C(complex128(-x))
		s.C(complex128(+x))
		s.C(complex128(-(-x + 1)))
		y := x
		x++
		s.C(complex128(x))
		s.C(complex128(y))
		x--
		s.C(complex128(x))`)
	add("places_"+t, two(t), `
		var o struct{ A, B TYPE }
		o.A = x
		o.B += y
		p := o
		p.A *= y
		p.B++
		l := []TYPE{x, x, 5: y}
		l[1] -= y
		m := map[string]TYPE{"a": x}
		m["a"] *= y
		m["b"]--
		a := [2]TYPE{x}
		b := a
		b[1] += 1i
		q := &p.A
		*q /= 2
		var none TYPE
		func() { none -= x }()
		for _, z := range append(l, o.A, o.B, p.A, p.B, m["a"], m["b"], m["c"], a[0], a[1], b[0], b[1], none) {
			s.C(complex128(z))
		}
		s.B(o == p)
		s.B(a == b)
		s.B(a != [2]TYPE{x})`, t)
	add("switch_"+t, two(t), `
		switch x {
		case y:
			s.I(1)
		case 1, 0.1i:
			s.I(2)
		case 0:
			s.I(3)
		default:
			s.I(4)
		}`)
	for _, to := range complexes {
		add("to_"+to+"_"+t, one(t), `s.C(complex128(TYPE(x)))`, to)
	}
}

func listText(t string) {
	add("concat_"+t, two(t), `
		s.T(string(x + y))
		x += y
		s.T(string(x))
		s.T(string(x + "é"))
		s.I(len(x))`)
	for _, op := range comparisons {
		add(words[op]+"_"+t, two(t), `s.B(x OP y)`, t, op)
	}
	add("minmax_"+t, two(t), `
		s.T(string(min(x, y)))
		s.T(string(max(x, y)))
		s.T(string(min(x, y, "b")))
		s.T(string(max("b", x, y)))`)
	add("switch_"+t, two(t), `
		switch x {
		case y:
			s.I(1)
		case "a", "b":
			s.I(2)
		default:
			s.I(4)
		}`)
	add("key_"+t, two(t), keys, t)
	add("characters_"+t, one(t), `
		s.I(len(x))
		s.I(utf8.RuneCountInString(string(x)))
		for i, r := range x {
			s.I(i)
			s.I(int(r))
		}
		for i := range x {
			s.I(i)
		}
		for range x {
			s.I(1)
		}
		l := []rune(x)
		s.I(len(l))
		for _, r := range l {
			s.I(int(r))
		}
		s.T(string(l))
		k := []byte(x)
		s.I(len(k))
		for _, c := range k {
			s.I(int(c))
		}
		s.T(string(k))`)
	for name, body := range map[string]string{
		"at":         `s.I(int(x[i]))`,
		"from":       `s.T(string(x[i:]))`,
		"until":      `s.T(string(x[:i]))`,
		"byte_at":    `s.I(int([]byte(x)[i]))`,
		"rune_at":    `s.I(int([]rune(x)[i]))`,
		"byte_until": `s.T(string([]byte(x)[:i]))`,
		"rune_from":  `s.T(string([]rune(x)[i:]))`,
	} {
		add(name+"_"+t, []string{"x", "X" + t, "i", "Places"}, body)
	}
	add("part_"+t, []string{"x", "X" + t, "i", "Places", "j", "Places"}, `s.T(string(x[i:j]))`)
	add("marshal_"+t, one(t), toJSON, t)
	add("unmarshal_"+t, []string{"x", "Large"}, strings.NewReplacer("NOTE", "s.T(string", "END", ")").Replace(unmarshal), t)
}

func listLibrary() {
	add("frombits_uint64", one("uint64"), `s.F(math.Float64frombits(x))`)
	add("frombits_uint32", one("uint32"), `s.F(float64(math.Float32frombits(x)))`)
	add("strings", two("string"), `
		s.B(strings.Contains(x, y))
		s.B(strings.HasPrefix(x, y))
		s.B(strings.HasSuffix(x, y))
		s.I(strings.Index(x, y))
		l := strings.Split(x, y)
		s.I(len(l))
		for _, part := range l {
			s.T(part)
		}
		s.T(strings.Join(l, y))
		s.T(strings.Join(l, "$&"))
		for _, by := range []string{"", "$&", "é", x} {
			s.T(strings.ReplaceAll(x, y, by))
		}`)
	add("trim", one("string"), `
		for _, part := range strings.Fields(x) {
			s.T(part)
		}
		s.T(strings.TrimSpace(x))
		s.T(strings.TrimSpace(" " + x + "\n"))`)
	add("case", one("string"), `
		s.T(strings.ToLower(x))
		s.T(strings.ToUpper(x))`)
	// Every character there is, 4,096 in each case.
	add("unicode", []string{"i", "272"}, `
		for c := i << 12; c < (i+1)<<12; c++ {
			x := string(rune(c))
			if y := strings.ToLower(x) + strings.ToUpper(x); y != x+x {
				s.T(x + y)
			}
			if strings.TrimSpace(x) == "" {
				s.T(x + " is trimmed")
			}
			if len(strings.Fields("a"+x+"b")) == 2 {
				s.T(x + " divides")
			}
		}`)
	add("repeat", []string{"x", "Xstring", "i", "5"}, `s.T(strings.Repeat(x, i-1))`)
	add("atoi", []string{"x", "Numbers", "after", `[]string{"", "x", " ", ".5", "_0", "-", "é", "\n", "\x00"}`}, `
		x += after
		n, err := strconv.Atoi(x)
		s.I(n)
		if err != nil {
			s.T(err.Error())
		}`)
	add("runes", []string{"x", "Runes"}, `
		s.T(string(x))
		s.T(string([]rune{'a', x, 'b'}))
		s.I(utf8.RuneCountInString(string(x)))`)
	add("bytes", []string{"i", "256", "j", "3"}, `s.T(string([]byte{[]byte{65, 195, 240}[j], byte(i)}))`)
	add("marshal_map", one("string"), `
		data, err := json.Marshal(map[string][]string{x: {x, "a"}, "a": nil, "b": {}})
		s.T(string(data))
		s.B(err == nil)
		var v struct{ A map[string][]string }
		s.B(json.Unmarshal([]byte("{\"A\":"+string(data)+"}"), &v) == nil)
		s.I(len(v.A))
		s.B(v.A["a"] == nil)
		s.I(len(v.A[x]))`)
	add("unmarshal_bool", []string{"x", "Large"}, strings.NewReplacer("NOTE", "s.B", "END", "").Replace(unmarshal), "bool")
	number := strings.NewReplacer("NOTE", "s.T(string", "END", ")", "TYPE", "json.Number").Replace(unmarshal)
	add("unmarshal_number", []string{"x", "Large"}, number)
	add("unmarshal_digits", []string{"x", "Digits", "quoted", "2"}, `
		if quoted == 1 {
			data, _ := json.Marshal(x)
			x = string(data)
		}`+number)
	add("marshal_number", []string{"x", "Digits"}, `
		d := json.Number(x)
		data, err := json.Marshal(struct {
			A json.Number
			B json.Number `+"`json:\",omitempty\"`"+`
			C *struct{ D json.Number }
			D map[json.Number]string
			E string
		}{d, d, &struct{ D json.Number }{d}, map[json.Number]string{d: "a"}, d.String()})
		s.T(string(data))
		s.B(err == nil)
		data, err = json.Marshal([]json.Number{"1", d, "2"})
		s.T(string(data))
		s.B(err == nil)
		data, err = json.Marshal(map[string]json.Number{"n": d})
		s.T(string(data))
		s.B(err == nil)
		s.All(d.Float64())
		s.All(d.Int64())`)
	add("unmarshal_keys", []string{"x", "Large"}, `
		var v struct {
			A map[int]int
			B map[int8]string
			C map[uint16]bool
			D map[Tag]int
		}
		for _, name := range []string{"A", "B", "C", "D"} {
			err := json.Unmarshal([]byte("{\""+name+"\":"+x+"}"), &v)
			s.B(err == nil)
		}
		s.I(len(v.A))
		s.I(len(v.B))
		s.I(len(v.C))
		s.I(len(v.D))
		s.I(v.A[1])
		s.T(v.B[1])
		s.I(v.D["a"])`)
	// The fields have values already.
	add("unmarshal_over", []string{"x", "JSON", "i", "6"}, `
		v := struct {
			A int
			B []int
			C map[string]int
			D *struct{ E int }
			F [2]int
			G string
		}{1, []int{2, 3, 4}, map[string]int{"a": 5, "b": 6}, &struct{ E int }{7}, [2]int{8, 9}, "g"}
		before := v.C
		err := json.Unmarshal([]byte("{\""+string("ABCDFG"[i])+"\":"+x+"}"), &v)
		s.B(err == nil)
		s.I(v.A)
		s.B(v.B == nil)
		for _, x := range v.B {
			s.I(x)
		}
		s.I(len(v.C))
		s.I(v.C["a"])
		s.I(v.C["b"])
		s.I(len(before))
		if v.D != nil {
			s.I(v.D.E)
		}
		s.I(v.F[0])
		s.I(v.F[1])
		s.T(v.G)`)
	add("unmarshal_object", []string{"x", "Objects"}, `
		var v struct {
			A  int
			b  int
			C  struct{ D int } `+"`json:\"c\"`"+`
			E  int `+"`json:\"-\"`"+`
			F  int `+"`json:\"-,\"`"+`
			Gh int
		}
		err := json.Unmarshal([]byte(x), &v)
		s.B(err == nil)
		s.I(v.A)
		s.I(v.b)
		s.I(v.C.D)
		s.I(v.E)
		s.I(v.F)
		s.I(v.Gh)`)
	add("errors", two("error"), `
		s.B(x == y)
		s.B(x != y)
		s.B(x == nil)
		s.T(x.Error())`)
	add("bools", two("bool"), `
		s.B(x && y)
		s.B(x || y)
		s.B(!x)
		s.B(x == y)
		s.B(x != y)
		m := map[bool]int{x: 1}
		m[y]++
		s.I(m[true])
		s.I(m[false])
		delete(m, true)
		s.I(len(m))`)
}

// listMemory lists what depends on where a value is.
func listMemory() {
	places := []string{"i", "Places", "j", "Places"}
	slice := "\nl := append(make([]int, 0, 6), 1, 2, 3)\n"
	show := "\ns.I(len(k))\nfor _, x := range k {\n\ts.I(x)\n}\n"
	add("slice_both", places, slice+"k := l[i:j]"+show)
	add("slice_from", places[:2], slice+"k := l[i:]"+show)
	add("slice_until", places[:2], slice+"k := l[:i]"+show)
	add("slice_again", places, slice+"k := l[1:][:i][j:]"+show)
	add("slice_nil", places, "var l []int\nk := l[i:j]"+show+"s.B(k == nil)")
	add("append", places, slice+"k := append(l[:i], 9)"+show+"k = append(l[j:], 8, 7)"+show+"k = l"+show)
	add("copy_over", places, slice+"s.I(copy(l[i:], l[j:]))\nk := l"+show)
	add("copy_back", places, slice+"s.I(copy(l[:i], l[j:]))\nk := l"+show)
	add("wipe", places, slice+"k := l\nclear(l[i:j])"+show+"clear(k[1:])"+show+"clear(k[:0])\nclear([]int(nil))"+show)
	add("make", []string{"i", "Sizes", "j", "Sizes"}, "k := make([]int, i)"+show+"k = make([]int, i, j)"+show+"k = append(k, 1)"+show)
	add("make_map", []string{"i", "Sizes"}, `
		m := make(map[int]int, i)
		m[1]++
		s.I(len(m))`)
	add("structs", places, `
		type pair struct{ X, Y int }
		l := []pair{{1, 2}, {3, 4}}
		p := &l[i]
		q := l[j]
		p.X = 9
		s.I(q.X)
		s.I(l[j].X)
		s.B(l[i] == l[j])
		l[j] = pair{Y: 5}
		s.I(p.X)
		s.I(p.Y)`)
	add("arrays", places, `
		a := [2][2]int{{1, 2}, {3, 4}}
		b := a
		a[i][j] = 7
		s.I(b[i][j])
		s.I(a[i][j])
		s.B(a == b)
		b[i] = a[i]
		s.B(a == b)`)
	add("nil_map", []string{"i", "4"}, `
		var m map[string]int
		s.I(len(m))
		s.I(m["a"])
		delete(m, "a")
		for range m {
			s.I(1)
		}
		_, ok := m["a"]
		s.B(ok)
		s.B(m == nil)
		switch i {
		case 1:
			m["a"] = 1
		case 2:
			m["a"]++
		case 3:
			clear(m)
		}`)
	add("nil_pointer", []string{"i", "8"}, `
		type inner struct{ Y [2]int }
		type outer struct {
			X int
			N *inner
		}
		var p *outer
		q := &outer{}
		switch i {
		case 0:
			s.I(p.X)
		case 1:
			p.X = 1
		case 2:
			p.X++
		case 3:
			s.I(q.N.Y[0])
		case 4:
			q.N.Y[1] = 2
		case 5:
			r := *p
			s.I(r.X)
		case 6:
			*p = outer{}
		case 7:
			r := *q.N
			s.I(r.Y[0])
		}`)
	add("nil_others", []string{"i", "4"}, `
		var f func(int) int
		var l []int
		s.B(f == nil)
		s.B(l == nil)
		switch i {
		case 0:
			s.I(f(1))
		case 1:
			s.I(l[0])
		case 2:
			l = append(l, l...)
		case 3:
			l = l[:0]
		}
		s.B(l == nil)`)
}
