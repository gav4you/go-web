package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"slices"
	"strings"
)

// A place is something that can be read, such as v.A[1].B.
type place struct {
	text   string
	t      *typ
	guards []string // reading it can't stop the page if these are true
	set    bool     // it can stand on the left of =
	addr   bool     // & works, and so does setting what is inside
	calls  bool     // reading it calls a function, which has to happen once
}

// places calls f with everything that can be reached from p.
func (g *gen) places(p place, depth int, f func(place)) {
	f(p)
	if depth == 0 {
		return
	}
	inside := func(text string, t *typ, addr bool, guards ...string) place {
		all := append(append([]string{}, p.guards...), guards...)
		return place{text, t, all, addr, addr, p.calls}
	}
	// at returns the element at an index or a key. Now and then the page shows how often it looks there.
	at := func(t *typ, i string, addr bool, guards ...string) place {
		x := inside("", p.t.elem, addr, guards...)
		if g.chance(4) && !g.risk {
			calls := g.calls
			i, x.calls = g.hearing(t, i), true
			g.calls = calls
		}
		x.text = p.text + "[" + i + "]"
		return x
	}
	switch p.t.kind {
	case structure:
		for _, x := range p.t.visible() {
			g.places(inside(p.text+"."+x.name, x.t, p.addr), depth-1, f)
			// What is inside an embedded struct can be reached without its name.
			if x.embedded && x.t.kind == structure {
				for _, y := range x.t.visible() {
					g.places(inside(p.text+"."+y.name, y.t, p.addr), depth-1, f)
				}
			} else if x.embedded {
				ok := p.text + "." + x.name + " != nil"
				g.fixable(inside(p.text+"."+x.name, x.t, p.addr), ok)
				for _, y := range x.t.elem.visible() {
					g.places(inside(p.text+"."+y.name, y.t, true, ok), depth-1, f)
				}
			}
		}
	case pointer:
		ok := p.text + " != nil"
		g.fixable(p, ok)
		f(inside("(*"+p.text+")", p.t.elem, true, ok))
		for _, x := range p.t.elem.visible() {
			g.places(inside(p.text+"."+x.name, x.t, true, ok), depth-1, f)
		}
	case array:
		if p.t.size == 0 {
			return
		}
		if i := g.index(p.t.size); strings.Contains(i, "&") {
			g.places(inside(p.text+"["+i+"]", p.t.elem, p.addr), depth-1, f)
		} else {
			g.places(at(g.int, i, p.addr), depth-1, f)
		}
		if i := g.counter(); i != "" {
			g.places(at(g.int, i, p.addr, i+" >= 0", fmt.Sprintf("%s < %d", i, p.t.size)), depth-1, f)
		}
	case slice:
		if i := g.counter(); i != "" {
			g.places(at(g.int, i, true, i+" >= 0", i+" < len("+p.text+")"), depth-1, f)
		}
		i := []int{0, 0, 0, 1, 1, 2}[g.n(6)]
		long := fmt.Sprintf("len(%s) > %d", p.text, i)
		g.fixable(p, long)
		g.places(at(g.int, fmt.Sprint(i), true, long), depth-1, f)
		if i := g.index(2); strings.Contains(i, "&") {
			long = "len(" + p.text + ") > 1"
			g.fixable(p, long)
			g.places(inside(p.text+"["+i+"]", p.t.elem, true, long), depth-1, f)
		}
	case table:
		x := at(p.t.key, g.keyOf(p.t.key), false)
		x.set = true
		g.places(x, depth-1, f)
	}
}

// fixable notes that a statement can make a condition for p true.
func (g *gen) fixable(p place, cond string) {
	if p.set && !p.calls {
		g.fixes[cond] = p
	}
}

// fix returns statements that make the conditions true, one after the other. Most code would never run without
// them, because so much is nil or empty.
func (g *gen) fix(conds []string) string {
	if g.safe || g.chance(20) {
		return ""
	}
	s, before := "", ""
	for i, cond := range conds {
		p, ok := g.fixes[cond]
		list, size, long := strings.Cut(cond, ") > ")
		if long && slices.ContainsFunc(conds[:i], func(x string) bool { return strings.HasPrefix(x, list+") > ") }) {
			ok = false // the first of them made it long enough for all
		}
		if ok {
			value := g.rich(p.t, 1)
			if long {
				for _, x := range conds[i:] {
					if rest, same := strings.CutPrefix(x, list+") > "); same {
						size = max(size, rest)
					}
				}
				value = g.filled(p, 1+int(size[0]-'0'))
			}
			exists := ""
			if !p.addr {
				exists = p.text[:strings.LastIndex(p.text, "[")] + " != nil && " // a map
			}
			s += "if " + before + exists + "!(" + cond + ") {\n" + p.text + " = " + value + "\n}\n"
		}
		before += cond + " && "
	}
	return s
}

// filled is a list or a text with at least n parts.
func (g *gen) filled(p place, n int) string {
	if p.t.kind == text {
		return g.one(`"abc"`, `"漢b"`, `" x-"`)
	}
	var list []string
	for range n + g.n(2) {
		list = append(list, g.rich(p.t.elem, 0))
	}
	if g.chance(30) {
		return "append(" + p.text + ", " + strings.Join(list, ", ") + ")"
	}
	return p.t.name + "{" + strings.Join(list, ", ") + "}"
}

// rich is a value of the type t with something in it.
func (g *gen) rich(t *typ, depth int) string {
	var list []string
	if depth < -1 { // a type can be made of itself
		return t.zero()
	}
	switch t.kind {
	case pointer:
		return "&" + g.rich(t.elem, depth)
	case structure:
		for _, f := range t.fields {
			if !f.blank() && (depth > 0 || f.t.basic()) && g.chance(90) {
				list = append(list, f.name+": "+g.rich(f.t, depth-1))
			}
		}
	case array:
		for range min(t.size, 3) {
			list = append(list, g.rich(t.elem, depth-1))
		}
	case slice:
		for range 1 + g.n(3) {
			list = append(list, g.rich(t.elem, depth-1))
		}
	case table:
		for _, k := range keysOf(t.key)[:2] {
			list = append(list, k+": "+g.rich(t.elem, depth-1))
		}
	case function:
		if g.nested > 1 || depth < 0 {
			return g.plain(t, depth-1)
		}
		return "func" + g.body(t.in, t.out, false, 1+g.n(2))
	default:
		return g.sure(t, 1)
	}
	return t.name + "{" + strings.Join(list, ", ") + "}"
}

// plain is a function that only returns something, so that functions inside of functions come to an end.
func (g *gen) plain(t *typ, depth int) string {
	var params, values []string
	for i, in := range t.in {
		params = append(params, fmt.Sprintf("a%d %s", i, in.name))
	}
	for _, out := range t.out {
		if i := slices.Index(t.in, out); i >= 0 {
			values = append(values, fmt.Sprint("a", i))
		} else {
			values = append(values, g.rich(out, depth))
		}
	}
	return "func(" + strings.Join(params, ", ") + ") " + outs(t.out) + " { return " + strings.Join(values, ", ") + " }"
}

// counter returns a variable of type int, such as that of a loop, or "".
func (g *gen) counter() string {
	if v := g.scope[g.n(len(g.scope))]; v.t == g.int {
		return v.name
	}
	return ""
}

// index is below n.
func (g *gen) index(n int) string {
	if n > 1 && g.chance(40) {
		for range 5 {
			if v := g.scope[g.n(len(g.scope))]; v.t.kind == integer {
				return v.name + "&1"
			}
		}
	}
	return fmt.Sprint(g.n(n))
}

// keyOf returns one of the few keys that all maps have.
func (g *gen) keyOf(t *typ) string {
	keys := keysOf(t)
	return keys[g.n(len(keys))]
}

func keysOf(t *typ) []string {
	switch t.kind {
	case boolean:
		return []string{"true", "false"}
	case text:
		return []string{`"a"`, `"b"`, `""`, `"é"`, `"constructor"`, `"__proto__"`}
	}
	if t.signed {
		return []string{"0", "1", "2", "-1", "127"}
	}
	return []string{"0", "1", "2", "255"}
}

// find returns a random place that good accepts, or false.
func (g *gen) find(good func(place) bool) (place, bool) {
	var list []place
	for i, v := range g.scope {
		hidden := false // by a later variable with the same name
		for _, w := range g.scope[i+1:] {
			hidden = hidden || w.name == v.name
		}
		if !hidden {
			g.places(place{text: v.name, t: v.t, set: !v.fixed, addr: !v.fixed}, 3, func(p place) {
				if good(p) && !(p.calls && g.risk) {
					list = append(list, p)
				}
			})
		}
	}
	if len(list) == 0 {
		return place{}, false
	}
	p := list[g.n(len(list))]
	g.guards = append(g.guards, p.guards...)
	g.calls = g.calls || p.calls
	return p, true
}

func (g *gen) read(t *typ) string {
	if p, ok := g.find(func(p place) bool { return p.t == t }); ok {
		return p.text
	}
	return ""
}

// expr returns an expression of type t.
func (g *gen) expr(t *typ, depth int) string {
	if depth > 0 && g.chance(60) {
		for range 4 {
			if e := g.compound(t, depth-1); e != "" {
				return e
			}
		}
	}
	if depth > 0 && g.chance(6) {
		if e := g.part(t, depth-1); e != "" {
			return e
		}
	}
	if g.chance(75) {
		if e := g.read(t); e != "" {
			return e
		}
	}
	return g.literal(t, depth)
}

// part reads something out of a value that has no name, such as f().A[1].
func (g *gen) part(t *typ, depth int) string {
	if g.chance(20) {
		var list []string
		for range 1 + g.n(3) {
			list = append(list, g.element(t, depth))
		}
		i := fmt.Sprint(g.n(len(list)))
		if g.chance(50) && !g.risk {
			i = g.hearing(g.int, i)
		}
		return "([]" + t.name + "{" + strings.Join(list, ", ") + "}[" + i + "])"
	}
	var whole *typ
	for whole == nil || whole.kind != structure && whole.kind != array && whole.kind != table {
		whole = g.anyType()
	}
	e := ""
	if g.chance(60) {
		e = g.callAny(func(out []*typ) bool { return len(out) == 1 && out[0] == whole }, depth)
	}
	if e == "" {
		e = "(" + g.certain(whole, depth) + ")"
	}
	var list []place
	g.places(place{text: e, t: whole}, 2, func(p place) {
		if p.t == t && len(p.guards) == 0 {
			list = append(list, p)
		}
	})
	if len(list) == 0 {
		return ""
	}
	p := list[g.n(len(list))]
	g.calls = g.calls || p.calls
	return p.text
}

// long is a piece of 10 bytes, for texts that are longer than 64.
const long = "aé漢👍"

// shifts are the numbers around which something changes.
var shifts = []string{"1", "3", "7", "8", "15", "16", "20", "31", "32", "33", "40", "63", "64", "70"}

var texts = []string{`""`, `"a"`, `"b"`, `"ab"`, `"é"`, `"漢"`, `"👍"`, `"a,b"`, `" x "`, `"A\x00"`, `"<&>"`, `"\u2028"`, `"\r\n"`, `"7"`, `"-3"`, `"ﬁ"`, `"\U0010ffff"`, `"ß"`, `"İ"`, `"ΑΣ"`, `"ǆ"`, `"\ufeffa\u00a0"`, `"\u0085x\u2003"`}

// literal returns a value that is written down.
func (g *gen) literal(t *typ, depth int) string {
	switch t.kind {
	case boolean:
		return g.one("true", "false")
	case integer:
		if c := g.constFor(t); c != "" && g.chance(10) {
			return c
		}
		list := []string{"0", "1", "2", "3", "5", "7", "10", "100"}
		if t.signed {
			list = append(list, "-1", "-2", "-7", fmt.Sprint(-1<<(min(t.bits, 40)-1)), fmt.Sprint(1<<(min(t.bits, 40)-1)-1))
		} else {
			list = append(list, fmt.Sprint(1<<min(t.bits, 40)-1), fmt.Sprint(1<<(min(t.bits, 40)-1)))
		}
		if g.wide && t.bits == 64 && t.signed {
			list = append(list, "(1<<53)", "(1<<53 + 1)", "(1<<62)", "(1<<63 - 1)", "(-1 << 63)", "(-1 << 53)", "(1 - 1<<53)")
		} else if g.wide && t.bits == 64 {
			list = append(list, "(1<<53)", "(1<<53 + 1)", "(1<<63)", "(1<<64 - 1)")
		}
		return g.one(list...)
	case float:
		if c := g.constFor(t); c != "" && g.chance(20) {
			return c
		}
		if t.bits == 64 && g.chance(10) {
			return g.one("math.Pi", "math.MaxFloat64", "math.SmallestNonzeroFloat64", "math.MaxInt64")
		}
		return g.one("0", "1", "0.5", "-1.5", "0.1", "3", "1e10", "1e-7", "16777217", "3e38", "-2")
	case text:
		return g.one(texts...)
	case failure:
		return g.one("nil", `errors.New("x")`, `errors.New("")`)
	case structure:
		if depth <= 0 || g.chance(15) {
			return t.name + "{}"
		}
		var list []string
		all := g.chance(50)
		for _, f := range t.fields {
			if all && f.blank() {
				list = append(list, g.literal(f.t, 0)) // Go Web refuses anything else
			} else if all {
				list = append(list, g.expr(f.t, depth-1))
			} else if !f.blank() && g.chance(60) {
				list = append(list, f.name+": "+g.expr(f.t, depth-1))
			}
		}
		if !all && len(list) > 1 && g.chance(30) {
			slices.Reverse(list)
		}
		return t.name + "{" + strings.Join(list, ", ") + "}"
	case array, slice:
		if t.kind == slice && g.chance(10) {
			return "nil"
		}
		n := []int{0, 1, 1, 2, 2, 2, 3, 3}[g.n(8)]
		if t.kind == array {
			n = g.n(min(t.size, 3) + 1)
		}
		switch {
		case depth < -2:
			n = 0 // a type can be made of itself
		case depth <= 0 && t.elem.basic():
			n = min(n, 2)
		case depth <= 0:
			n = min(n, 1)
		}
		var list []string
		for range n {
			list = append(list, g.element(t.elem, depth-1))
		}
		if g.chance(15) {
			// Each says where it belongs.
			size := t.size
			if t.kind == slice {
				size = 5
			}
			for i, at := range g.shuffled(size)[:n] {
				if g.chance(50) && !g.risk {
					list[i] = g.hearing(t.elem, g.whole(t.elem, list[i])) // they are calculated in the order in which they stand
				}
				list[i] = fmt.Sprintf("%d: %s", at, list[i])
				if i == 0 && t.kind == array && at == size-1 && t.base == nil && t.name[0] == '[' {
					// The compiler can count.
					return "[...]" + t.elem.name + "{" + list[0] + "}"
				}
			}
		} else if t.kind == array && n == t.size && t.base == nil && g.chance(20) {
			return "[...]" + t.elem.name + "{" + strings.Join(list, ", ") + "}"
		}
		return t.name + "{" + strings.Join(list, ", ") + "}"
	case table:
		if g.chance(10) {
			return "nil"
		}
		var list []string
		for _, k := range keysOf(t.key) {
			if depth > 0 && g.chance(40) {
				list = append(list, k+": "+g.element(t.elem, depth-1))
			}
		}
		if depth > 0 && g.chance(8) {
			// A key that Go only knows when the page runs. It can be one that is there already.
			k := map[kind]string{boolean: t.key.name + "(start > 0)", integer: t.key.name + "(start)", text: t.key.name + "(clip(" + g.one(texts...) + "))"}[t.key.kind]
			list = slices.Insert(list, g.n(len(list)+1), k+": "+g.element(t.elem, depth-1))
		}
		return t.name + "{" + strings.Join(list, ", ") + "}"
	case pointer:
		if depth <= 0 && g.chance(50) || g.chance(10) {
			return "nil"
		}
		return "&" + g.literal(t.elem, depth-1)
	}
	if depth <= 0 || g.chance(5) {
		return "nil"
	}
	if g.nested > 2 {
		return g.plain(t, 0)
	}
	return "func" + g.body(t.in, t.out, false, 1+g.n(3))
}

// shuffled returns the numbers from 0 to n-1 in a random order.
func (g *gen) shuffled(n int) []int {
	list := make([]int, n)
	for i := range list {
		j := g.n(i + 1)
		list[i], list[j] = list[j], i
	}
	return list
}

// element is a value inside a list, where Go lets us leave out the type.
func (g *gen) element(t *typ, depth int) string {
	e := g.expr(t, depth)
	name := t.name
	if t.kind == pointer {
		name = "&" + t.elem.name
	}
	if strings.HasPrefix(e, name+"{") && g.chance(50) {
		if x, err := parser.ParseExpr(strings.TrimPrefix(e, "&")); err == nil {
			if _, whole := x.(*ast.CompositeLit); whole {
				return strings.TrimPrefix(e, name)
			}
		}
	}
	return e
}

// whole gives e, which stands inside a list, its type back.
func (g *gen) whole(t *typ, e string) string {
	if !strings.HasPrefix(e, "{") {
		return e
	}
	if t.kind == pointer {
		return "&" + t.elem.name + e
	}
	return t.name + e
}

// typed returns an expression whose type is t also where nothing else says so.
func (g *gen) typed(t *typ, depth int) string {
	e := g.expr(t, depth)
	if t.basic() {
		return t.name + "(" + e + ")"
	}
	if e == "nil" || t.kind == function && t.base != nil {
		return "(" + t.name + ")(" + e + ")"
	}
	return e
}

// varied returns a number that isn't a constant, because Go doesn't accept constants that get too large.
func (g *gen) varied(t *typ, depth int) string {
	if g.chance(60) {
		if p, ok := g.find(func(p place) bool { return p.t == t && (p.set || p.addr) }); ok {
			return p.text
		}
	}
	if g.chance(30) {
		return t.name + "(start)"
	}
	return "(" + g.expr(t, depth) + " " + g.one("+", "-") + " " + t.name + "(start))"
}

// short returns a text that isn't long.
func (g *gen) short(t *typ, depth int) string {
	if g.chance(60) {
		if p, ok := g.find(func(p place) bool { return p.t == t }); ok {
			g.limits = append(g.limits, "len("+p.text+") < 50")
			return p.text
		}
	}
	if g.chance(50) {
		return t.name + "(" + g.one(texts...) + ")"
	}
	return t.name + "(clip(string(" + g.expr(t, depth) + ")))"
}

// other returns a type of the same kind.
func (g *gen) other(k kind) *typ {
	for {
		if t := g.types[g.n(len(g.types))]; t.kind == k {
			return t
		}
	}
}

// small keeps numbers with 64 bits in the range that a JavaScript number can hold.
func (g *gen) small(t *typ, e string) string {
	if t.kind == integer && t.bits == 64 && !g.wide && g.chance(95) {
		return "(" + e + ") % 1000003"
	}
	return "(" + e + ")"
}

// compound returns an expression that is made of others, or "" if there is none.
func (g *gen) compound(t *typ, depth int) string {
	if g.chance(12) {
		if e := g.call(t, depth); e != "" {
			return e
		}
	}
	if !t.basic() && g.chance(8) {
		if p, ok := g.find(func(p place) bool { return p.t != t && p.t.under() == t.under() }); ok {
			return "(" + t.name + ")(" + p.text + ")"
		}
	}
	if g.chance(5) && !g.risk {
		return g.hear(t, depth)
	}
	x := func() string { return g.expr(t, depth) }
	switch t.kind {
	case boolean:
		return g.condition(t, depth)
	case integer:
		n := g.other(integer)
		switch g.n(16) {
		case 0, 1, 2:
			return g.small(t, g.varied(t, depth)+" "+g.one("+", "-", "*")+" "+x())
		case 3:
			return "(" + x() + " " + g.one("/", "%") + " (" + x() + " | 1))"
		case 4:
			if g.risky() {
				return "(" + x() + " " + g.one("/", "%") + " " + x() + ")"
			}
			return "(" + x() + " " + g.one("&", "|", "^", "&^") + " " + x() + ")"
		case 5:
			return "(" + x() + " " + g.one("&", "|", "^", "&^") + " " + x() + ")"
		case 6:
			if g.chance(30) {
				return g.small(t, g.varied(t, depth)+" << "+g.one(shifts...))
			}
			return g.small(t, g.varied(t, depth)+" << ("+g.typed(n, depth)+" & "+g.one("1", "7", "15", "63")+")")
		case 7:
			if g.chance(30) {
				return "(" + g.varied(t, depth) + " >> " + g.one(shifts...) + ")"
			}
			if p, ok := g.find(func(p place) bool { return p.t.kind == integer && p.t.signed }); ok && g.chance(20) {
				g.guards = append(g.guards, p.text+" >= 0") // it can be very large
				return "(" + g.varied(t, depth) + g.one(" << ", " >> ") + p.text + ")"
			}
			return "(" + x() + " >> (" + g.typed(n, depth) + " & " + g.one("1", "7", "63") + "))"
		case 8:
			if t.signed || t.bits < 64 {
				return "(" + g.one("-", "^", "+") + t.name + "(" + g.varied(t, depth) + "))"
			}
		case 9, 10:
			return t.name + "(" + g.varied(n, depth) + ")"
		case 11:
			return g.one("min", "max") + "(" + g.typed(t, depth) + ", " + x() + ")"
		case 12:
			long := func(k kind) bool { return k == text || k == slice || k == table || k == array }
			if u := g.anyType(); long(u.kind) && g.chance(50) && (u.kind != table || g.chance(5)) {
				return t.name + "(len(" + g.typed(u, depth) + "))"
			}
			guards := len(g.guards)
			if p, ok := g.find(func(p place) bool { return long(p.t.kind) }); ok {
				if p.t.kind == array && !p.calls && g.chance(50) {
					g.guards = g.guards[:guards] // Go knows the length, and doesn't look at it
				}
				return t.name + "(len(" + p.text + "))"
			}
		case 13:
			return t.name + "(" + g.one("strings.Index("+g.text(depth)+", "+g.text(depth)+")", "utf8.RuneCountInString("+g.text(depth)+")", "len("+g.text(depth)+")") + ")"
		case 14:
			if p, ok := g.find(func(p place) bool { return p.t.kind == text }); ok {
				g.fixable(p, "len("+p.text+") > 1")
				g.guards = append(g.guards, "len("+p.text+") > 1")
				return t.name + "(" + p.text + "[" + g.index(2) + "])"
			}
		case 15:
			f := g.other(float)
			e := g.read(f)
			if e != "" {
				g.limits = append(g.limits, e+" > -100", e+" < 100")
				if t.signed {
					return t.name + "(" + e + ")"
				}
			}
		}
	case float:
		switch g.n(7) {
		case 0, 1, 2:
			return "(" + g.varied(t, depth) + " " + g.one("+", "-", "*", "/") + " " + x() + ")"
		case 3:
			return t.name + "(" + g.expr(g.other(g.kindOfNumber()), depth) + ")"
		case 4:
			return t.name + "(math." + g.one("Abs", "Ceil", "Floor", "Sqrt", "Trunc") + "(float64(" + x() + ")))"
		case 5:
			return g.one("min", "max") + "(" + g.typed(t, depth) + ", " + x() + ")"
		case 6:
			return "(-" + g.typed(t, depth) + ")"
		}
	case text:
		s := func() string { return "clip(" + g.text(depth) + ")" }
		switch g.n(10) {
		case 0, 1:
			return "(" + g.short(t, depth) + " + " + g.short(t, depth) + ")"
		case 2:
			return t.name + "(strconv.Itoa(int(" + g.varied(g.other(integer), depth) + ")))"
		case 3:
			return t.name + "(" + g.one("strings.ToLower("+s()+")", "strings.ToUpper("+s()+")", "strings.TrimSpace("+s()+")", "strings.ReplaceAll("+s()+", "+s()+", "+s()+")") + ")"
		case 4:
			return t.name + "(strings.Repeat(" + s() + ", int(" + g.expr(g.other(integer), depth) + " & 3)))"
		case 5:
			if p, ok := g.find(func(p place) bool { return p.t.name == "[]string" }); ok {
				return t.name + "(clip(strings.Join(" + p.text + ", " + s() + ")))"
			}
		case 6:
			if p, ok := g.find(func(p place) bool { return p.t.kind == text }); ok {
				g.fixable(p, "len("+p.text+") > 1")
				g.guards = append(g.guards, "len("+p.text+") > 1")
				return t.name + "(" + p.text + "[" + g.one("1:", ":1", "1:2", ":", "0:2") + "])"
			}
		case 7:
			return t.name + "(" + g.one("rune("+g.typed(g.other(integer), depth)+")", "[]byte("+s()+")", "[]rune("+s()+")") + ")"
		case 8:
			if e := g.read(g.byName["error"]); e != "" {
				g.guards = append(g.guards, e+" != nil")
				return t.name + "(" + e + ".Error())"
			}
		case 9:
			return g.one("min", "max") + "(" + g.typed(t, depth) + ", " + x() + ")"
		}
	case structure:
		return g.literal(t, depth+1)
	case array:
		return g.literal(t, depth+1)
	case slice:
		switch g.n(6) {
		case 5:
			i := g.counter()
			p, ok := g.find(func(p place) bool { return p.t == t })
			if !ok || i == "" {
				return ""
			}
			g.guards = append(g.guards, i+" >= 0", i+" <= len("+p.text+")")
			return p.text + "[" + g.one(i+":", ":"+i, i+":"+i) + "]"
		case 0, 1:
			var list []string
			for range 1 + g.n(2) {
				list = append(list, g.expr(t.elem, depth))
			}
			if g.chance(20) {
				p, ok := g.find(func(p place) bool { return p.t == t })
				q, _ := g.find(func(p place) bool { return p.t == t })
				if !ok {
					return ""
				}
				g.limits = append(g.limits, "len("+p.text+") < 12", "len("+q.text+") < 12")
				return "append(" + p.text + ", " + q.text + "...)"
			}
			if t.elem == g.byName["uint8"] && g.chance(30) {
				return "append(" + g.typed(t, depth) + ", " + g.short(g.string, depth) + "...)"
			}
			return "append(" + g.typed(t, depth) + ", " + strings.Join(list, ", ") + ")"
		case 2:
			if p, ok := g.find(func(p place) bool { return p.t == t }); ok {
				g.fixable(p, "len("+p.text+") > 1")
				g.guards = append(g.guards, "len("+p.text+") > 1")
				return p.text + "[" + g.one("1:", ":1", "1:2", ":", "0:2") + "]"
			}
		case 3:
			return "make(" + t.name + ", " + g.typed(g.other(integer), depth) + "&3" + g.one("", "", ", 5") + ")"
		case 4:
			if t.name == "[]string" {
				return g.one("strings.Split("+g.text(depth)+", "+g.text(depth)+")", "strings.Fields("+g.text(depth)+")")
			}
			if t.name == "[]uint8" {
				return "bytes(" + g.text(depth) + ")"
			}
			if t.name == "[]int32" {
				return "runes(" + g.text(depth) + ")"
			}
		}
	case table:
		if g.chance(30) {
			return "make(" + t.name + ")"
		}
	case pointer:
		if p, ok := g.find(func(p place) bool { return p.t == t.elem && p.addr }); ok {
			return "&" + p.text
		}
		return g.one("new("+t.elem.name+")", "&"+g.literal(t.elem, depth), "new("+g.expr(t.elem, depth)+")")
	case function:
		return g.functionValue(t)
	}
	return ""
}

// hear returns a value of type t that is also written down, so that the page shows when it's needed.
func (g *gen) hear(t *typ, depth int) string {
	e := g.expr(t, depth)
	if g.risk {
		return e
	}
	return g.hearing(t, e)
}

func (g *gen) hearing(t *typ, e string) string {
	g.calls = true
	if g.heard[t] == "" {
		name := fmt.Sprint("hear", len(g.heard))
		g.heard[t] = name
		fmt.Fprintf(&g.top, "func %s(v %s) %s {\n%s\nreturn v\n}\n\n", name, t.name, t.name, g.show(t, "v", "0"))
	}
	return g.heard[t] + "(" + e + ")"
}

func (g *gen) kindOfNumber() kind {
	if g.chance(50) {
		return float
	}
	return integer
}

// text returns an expression of the type string itself.
func (g *gen) text(depth int) string { return g.typed(g.string, depth) }

// condition returns something that is true or false.
func (g *gen) condition(t *typ, depth int) string {
	e := ""
	switch g.n(10) {
	case 0, 1, 2, 3:
		var u *typ
		for u == nil || !u.comparable() {
			u = g.anyType()
		}
		op := g.one("==", "!=")
		if u.kind == integer || u.kind == float || u.kind == text {
			op = g.one("==", "!=", "<", "<=", ">", ">=")
		}
		left := g.typed(u, depth)
		if u.kind == structure || u.kind == array {
			left = "(" + left + ")"
			e = left + " " + op + " (" + g.typed(u, depth) + ")"
		} else {
			e = left + " " + op + " " + g.expr(u, depth)
		}
	case 4:
		e = g.expr(g.bool, depth) + " " + g.one("&&", "||") + " " + g.expr(g.bool, depth)
	case 5:
		e = "!" + "(" + g.expr(g.bool, depth) + ")"
	case 6:
		e = g.one("strings.Contains", "strings.HasPrefix", "strings.HasSuffix") + "(" + g.text(depth) + ", " + g.text(depth) + ")"
	case 7:
		p, ok := g.find(func(p place) bool { return p.t.nilable() })
		if !ok {
			return ""
		}
		e = p.text + " " + g.one("==", "!=") + " nil"
		if g.chance(20) {
			e = "nil " + g.one("==", "!=") + " " + p.text
		}
	case 8:
		e = "math.IsNaN(float64(" + g.typed(g.other(float), depth) + "))"
	case 9:
		p, ok := g.find(func(p place) bool { return p.t.kind == text || p.t.kind == slice || p.t.kind == table })
		if !ok {
			return ""
		}
		e = "len(" + p.text + ") " + g.one("== 0", "!= 0", "> 0", "== 1", "< 2")
	}
	if t != g.bool {
		return t.name + "(" + e + ")"
	}
	return "(" + e + ")"
}

// call calls a function that returns t, or returns "".
func (g *gen) call(t *typ, depth int) string {
	if g.chance(10) && !g.risk {
		// One that is written for this call.
		var in []*typ
		for range g.n(3) {
			in = append(in, g.anyType())
		}
		f := "func" + g.body(in, []*typ{t}, false, 1+g.n(2))
		g.calls = true
		return f + "(" + g.arguments(in, false, depth) + ")"
	}
	return g.callAny(func(out []*typ) bool { return len(out) == 1 && out[0] == t }, depth)
}

// callAny calls something whose results are good, or returns "".
func (g *gen) callAny(good func(out []*typ) bool, depth int) string {
	if g.risk {
		return ""
	}
	guards := len(g.guards)
	name, in, variadic := g.callee(good)
	if name == "" {
		return ""
	}
	if g.risky() {
		g.guards = g.guards[:guards] // it can be nil, or what it is called on
	}
	g.calls = true
	return name + "(" + g.arguments(in, variadic, depth) + ")"
}

// callee returns a function, a method or a function value whose results are good, and what it takes.
func (g *gen) callee(good func(out []*typ) bool) (name string, in []*typ, variadic bool) {
	for range 4 {
		if len(g.funcs) > 0 && g.chance(75) {
			f := g.funcs[g.n(len(g.funcs))]
			if !good(f.out) {
				continue
			}
			if f.recv == nil {
				return f.name, f.in, f.variadic
			}
			if g.chance(10) {
				return "(" + f.recv.name + ")." + f.name, append([]*typ{f.recv}, f.in...), f.variadic
			}
			if p, ok := g.receiver(f); ok {
				return p + "." + f.name, f.in, f.variadic
			}
		} else if p, ok := g.find(func(p place) bool { return p.t.kind == function && good(p.t.out) }); ok {
			g.fixable(p, p.text+" != nil")
			g.guards = append(g.guards, p.text+" != nil")
			return p.text, p.t.in, false
		}
	}
	return "", nil, false
}

// receiver returns something that has the method f. An embedded struct gives its methods to the one around it.
func (g *gen) receiver(f *fun) (string, bool) {
	p, ok := g.owner(f)
	if t := f.recv; g.chance(70) {
		if t.kind == pointer {
			t = t.elem
		}
		p = strings.TrimSuffix(p, "."+t.name)
	}
	return p, ok
}

func (g *gen) owner(f *fun) (string, bool) {
	t := f.recv
	if t.kind != pointer {
		if g.chance(15) {
			return "(" + g.certain(t, 1) + ")", true
		}
		if g.chance(30) {
			if p, ok := g.find(func(p place) bool { return p.t.kind == pointer && p.t.elem == t }); ok {
				g.guards = append(g.guards, p.text+" != nil")
				return p.text, true
			}
		}
		p, ok := g.find(func(p place) bool { return p.t == t })
		return p.text, ok
	}
	p, ok := g.find(func(p place) bool { return p.t == t || p.t == t.elem && p.addr })
	return p.text, ok
}

func (g *gen) arguments(in []*typ, variadic bool, depth int) string {
	if len(in) > 1 && !variadic && g.chance(30) {
		// The results of one function can be the arguments of another.
		if e := g.callAny(func(out []*typ) bool { return slices.Equal(out, in) }, depth-1); e != "" {
			return e
		}
	}
	var list []string
	for i, t := range in {
		if variadic && i == len(in)-1 {
			if g.chance(40) {
				list = append(list, g.typed(t, depth)+"...")
			} else {
				for range g.n(3) {
					list = append(list, g.expr(t.elem, depth))
				}
			}
			continue
		}
		list = append(list, g.expr(t, depth))
	}
	return strings.Join(list, ", ")
}

// functionValue returns a function that exists already, as a value.
func (g *gen) functionValue(t *typ) string {
	for _, f := range g.funcs {
		if f.variadic || g.chance(40) {
			continue
		}
		if g.funcOf(f.in, f.out) == t.under() {
			if f.recv == nil {
				return f.name
			}
			if p, ok := g.receiver(f); ok {
				return p + "." + f.name
			}
		}
		if f.recv != nil && g.funcOf(append([]*typ{f.recv}, f.in...), f.out) == t.under() {
			return "(" + f.recv.name + ")." + f.name
		}
	}
	if list := library[t.under().name]; len(list) > 0 {
		return g.one(list...)
	}
	return ""
}

// library has the functions of Go's library that a page can keep in a variable.
var library = map[string][]string{
	"func(string) string":       {"strings.ToLower", "strings.ToUpper", "strings.TrimSpace"},
	"func(string, string) bool": {"strings.Contains", "strings.HasPrefix", "strings.HasSuffix"},
	"func(int) string":          {"strconv.Itoa"},
	"func(float64) float64":     {"math.Abs", "math.Ceil", "math.Floor", "math.Sqrt", "math.Trunc"},
}
