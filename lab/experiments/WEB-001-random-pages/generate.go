package main

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
)

// gen writes the Go code of one random page.
type gen struct {
	state   uint64 // of the random numbers
	top     strings.Builder
	byName  map[string]*typ
	types   []*typ // what anyType picks from
	structs []*typ
	named   []*typ // those that can have methods
	int     *typ
	string  *typ
	bool    *typ
	funcs   []*fun
	values  []*typ // the types of functions that are in variables
	scope   []variable
	global  int      // how many of them belong to the package
	here    int      // where the current block begins in scope
	params  int      // and that of a function, with what it's given, or -1
	guards  []string // what has to be true so that the current statement can't stop the page
	limits  []string // and so that values can't grow without an end
	calls   bool     // the current statement calls a function of the page
	risk    bool     // the current statement may stop the page
	loops   []*loop
	results []variable              // of the current function
	names   bool                    // they have names
	depth   int                     // of statements inside statements
	last    int                     // for new names
	consts  []number                // without a type
	used    map[string]bool         // names of functions that mean something in JavaScript
	fixes   map[string]place        // which condition can be made true, and for what
	stops   bool                    // the page may stop
	main    bool                    // this is the page itself or an action, and not a function
	nested  int                     // how many functions are around this
	shown   map[*typ]string         // the functions that write down a value
	heard   map[*typ]string         // the functions that write down a value and return it
	keep    func([]variable) string // what the next loop does first, with the variables of its first line
	weighed map[*typ]string         // the functions that say how large a value is
	safe    bool                    // no statement may stop the page
	wide    bool                    // numbers use all of their 64 bits
}

// A number is a constant without a type.
type number struct {
	name  string
	value float64
}

type variable struct {
	name  string
	t     *typ
	fixed bool // it can't be set
}

// A fun is a function or method of the page.
type fun struct {
	name     string
	recv     *typ // T or *T of a method
	in, out  []*typ
	variadic bool // the last of in is a slice
}

type loop struct {
	label  string
	used   bool
	breaks bool // a switch, in which continue means the loop around it
}

// n returns a random number from 0 to n-1. The same page always gets the same numbers.
func (g *gen) n(n int) int {
	g.state += 0x9e3779b97f4a7c15
	z := g.state
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return int((z ^ z>>31) >> 1 % uint64(n))
}

func (g *gen) chance(percent int) bool { return g.n(100) < percent }

func (g *gen) one(list ...string) string { return list[g.n(len(list))] }

func (g *gen) one2(list ...int) int { return list[g.n(len(list))] }

// generate returns the Go code of page number seed, in the package page.
func generate(seed uint64) string {
	g := &gen{state: seed * 0x2545f4914f6cdd1d, params: -1, byName: map[string]*typ{}, fixes: map[string]place{}, used: map[string]bool{}, shown: map[*typ]string{}, heard: map[*typ]string{}, weighed: map[*typ]string{}}
	g.wide = g.chance(50)
	g.stops = g.chance(30)
	g.makeTypes()
	g.scope = []variable{{name: "start", t: g.int}}

	g.safe = true
	var globals []string
	for range g.n(4) {
		globals = append(globals, g.constant()+"\n\n")
	}
	for i := range 1 + g.n(4) {
		v := variable{name: fmt.Sprint("g", i), t: g.anyType()}
		globals = append(globals, fmt.Sprintf("var %s %s = %s\n\n", v.name, v.t.name, g.sure(v.t, 3)))
		g.scope = append(g.scope, v)
	}
	if g.chance(30) {
		globals = append(globals, g.pair()+"\n\n")
	}
	for range g.n(5) / 3 {
		globals = append(globals, "func init() {\n"+g.block(1+g.n(4))+"}\n\n")
	}
	g.safe = false
	g.global = len(g.scope)
	// Go sorts variables by what they need, wherever they stand.
	for len(globals) > 0 {
		i := g.n(len(globals))
		g.top.WriteString(globals[i])
		globals = slices.Delete(globals, i, i+1)
	}

	for i := range 2 + g.n(4) {
		name := fmt.Sprint("f", i)
		if x := g.one("toString", "valueOf", "constructor", "then", "call", "apply", "length", "name", "prototype", "class", "eval", "await", "let", "parseInt", "String", "Number", "Object", "Set"); g.chance(10) && !g.used[x] {
			g.used[x], name = true, x
		}
		g.function(name)
	}
	g.main = true
	body := g.block(12+g.n(10)) + g.useAll(g.funcs)
	g.main = false
	for _, v := range g.scope {
		body += g.show(v.t, v.name, "0") + "\n"
	}
	for i := range g.n(4) {
		g.action(fmt.Sprint("act", i))
	}
	code := needed(g.top.String() + "func body() {\n\tfuel, room = 300, 3000\n" + body + "}\n")
	head := ""
	if g.chance(50) {
		head = "// Readable: the JavaScript keeps the names.\n\n"
	}
	if g.chance(60) {
		head += fmt.Sprintf("// Divided %d: some of it is in other packages.\n\n", g.n(1000))
	}

	if g.chance(5) {
		head += "//go:build go1.21\n\n" // all rounds of a loop share its variables
	}
	return imports(head + "package page\n\nimport (\n\t\"" + strings.Join(append(packages, notePath), "\"\n\t\"") + `"
)

var fuel, room, start = 300, 3000, 1

// spent and enough end functions and loops that would go on for ever, and full ends what they show.
func spent() bool  { fuel--; return fuel < 0 }
func enough() bool { return spent() || fuel%40 == 0 }
func full() bool   { room--; return room < 0 }

// clip keeps texts from growing without an end.
func clip(s string) string {
	if len(s) > 100 {
		return ""
	}
	return s
}

// How much room a slice has that was a string is up to Go. These have none.
func bytes(s string) []uint8 { b := make([]uint8, len(s)); copy(b, []uint8(s)); return b }
func runes(s string) []int32 { b := make([]int32, len([]int32(s))); copy(b, []int32(s)); return b }

` + code)
}

var helper = regexp.MustCompile(`(?m)^func ((?:show|weigh|hear)\d+)\(`)

// needed takes out the functions for showing values that nothing needs. They come from tries that were given up.
func needed(code string) string {
	for {
		again := false
		for _, m := range helper.FindAllStringSubmatch(code, -1) {
			if head := "func " + m[1] + "("; strings.Count(code, m[1]+"(") == 1 {
				from := strings.Index(code, head)
				code = code[:from] + code[from+strings.Index(code[from:], "\n}\n\n")+4:]
				again = true
			}
		}
		if !again {
			return code
		}
	}
}

// action writes a function that is an action of its own. It has a few things that nothing else needs, and sees
// only some of the others, so that it can be in another package.
func (g *gen) action(name string) {
	scope, funcs, global := g.scope, g.funcs, g.global
	g.scope, g.funcs = scope[:1:1], nil // start is always there
	for _, v := range scope[1:global] {
		if g.chance(30) {
			g.scope = append(g.scope, v)
		}
	}
	for _, f := range funcs {
		if g.chance(30) {
			g.funcs = append(g.funcs, f)
		}
	}
	g.global = len(g.scope)
	others := len(g.funcs)
	g.safe = true
	for range g.n(3) {
		g.last++
		v := variable{name: fmt.Sprint("own", g.last), t: g.anyType()}
		fmt.Fprintf(&g.top, "var %s %s = %s\n\n", v.name, v.t.name, g.sure(v.t, 2))
		g.scope = append(g.scope, v)
		g.global++
	}
	g.safe = false
	for range g.n(3) {
		g.last++
		g.function(fmt.Sprint("m", g.last))
	}
	g.main = true
	body := g.block(4+g.n(8)) + g.useAll(g.funcs[others:])
	g.main = false
	for _, v := range g.scope {
		body += g.show(v.t, v.name, "0") + "\n"
	}
	g.top.WriteString("func " + name + "() {\n\tfuel, room = 300, 3000\n" + body + "}\n\n")
	g.scope, g.funcs, g.global = scope, funcs, global
}

// useAll calls most of these functions with values that let them do something.
func (g *gen) useAll(funcs []*fun) string {
	s := ""
	for _, f := range funcs {
		if g.chance(15) {
			continue
		}
		g.begin()
		g.last++
		s += "{\nfuel = 100\n"
		name := f.name
		if f.recv != nil {
			name = fmt.Sprint("on", g.last)
			s += fmt.Sprintf("var %s %s = %s\n", name, f.recv.name, g.rich(f.recv, 1))
			name += "." + f.name
		}
		var in, out []string
		for i, t := range f.in {
			v := fmt.Sprintf("in%d_%d", g.last, i)
			s += fmt.Sprintf("var %s %s = %s\n", v, t.name, g.rich(t, 1))
			in = append(in, v)
		}
		if f.variadic {
			in[len(in)-1] += "..."
		}
		for i := range f.out {
			out = append(out, fmt.Sprintf("out%d_%d", g.last, i))
		}
		if len(out) > 0 {
			s += strings.Join(out, ", ") + " := "
		}
		s += name + "(" + strings.Join(in, ", ") + ")\n"
		for i, t := range f.out {
			s += g.show(t, out[i], "0") + "\n"
		}
		if f.recv != nil {
			s += g.show(f.recv, strings.TrimSuffix(name, "."+f.name), "0") + "\n"
		}
		s += "}\n"
	}
	return s
}

// pair declares two variables that get their values from one map, or from one function.
func (g *gen) pair() string {
	t, u := g.anyType(), g.anyType()
	value := "func" + g.body(nil, []*typ{t, u}, false, 1+g.n(2)) + "()"
	if g.chance(50) {
		m := g.mapOf(g.keyType(), t)
		value, u = "("+g.certain(m, 2)+")["+g.keyOf(m.key)+"]", g.bool
	}
	scope := len(g.scope)
	a, b := g.add(t), g.add(u)
	if a == b {
		g.scope = g.scope[:scope]
		return ""
	}
	s := fmt.Sprintf("var %s, %s = %s", a, b, value)
	if g.depth > 0 {
		s += fmt.Sprintf("\n_, _ = %s, %s", a, b)
	}
	return s
}

// constant declares constants. Go calculates with them exactly, however large they get on the way.
func (g *gen) constant() string {
	name := func() string {
		g.last++
		return fmt.Sprint("c", g.last)
	}
	fixed := func(t *typ) string {
		v := variable{name: name(), t: t, fixed: true}
		g.scope = append(g.scope, v)
		return v.name
	}
	switch g.n(4) {
	case 0:
		if t := g.types[g.n(len(g.types))]; t.basic() {
			e := g.literal(t, 0)
			return fmt.Sprintf("const %s %s = %s", fixed(t), t.name, e)
		}
	case 1:
		t := g.other(integer)
		rule := g.one("iota", "iota + 1", "1 << iota", "10 * iota", "2 - iota")
		return fmt.Sprintf("const (\n%s %s = %s\n%s\n%s\n)", fixed(t), t.name, rule, fixed(t), fixed(t))
	}
	n := numbers[g.n(len(numbers))]
	text := n.name
	n.name = name()
	g.consts = append(g.consts, n)
	return fmt.Sprintf("const %s = %s", n.name, text)
}

// numbers are constants without a type, and their values.
var numbers = []number{
	{"1<<70>>68", 4}, {"7/2", 3}, {"7/2.0", 3.5}, {"1/3.0*3", 1}, {"'a'+1", 98}, {"len(\"é\")", 2}, {"1e3", 1000}, {"(1<<62-1)/(1<<40)", 1<<22 - 1},
	{"-7%3", -1}, {"0.1+0.2", 0.3}, {"^5", -6}, {"1<<3|1", 9}, {"6.0/4", 1.5}, {"5.0", 5},
}

// constFor returns the name of a constant that can be a value of the type t, or "".
func (g *gen) constFor(t *typ) string {
	if len(g.consts) == 0 {
		return ""
	}
	c := g.consts[g.n(len(g.consts))]
	if t.kind == integer {
		least, most := 0.0, math.Pow(2, float64(t.bits))
		if t.signed {
			least, most = -most/2, most/2
		}
		if c.value != math.Trunc(c.value) || c.value < least || c.value >= most {
			return ""
		}
	}
	return c.name
}

// signature returns a function without a name.
func (g *gen) signature() *fun {
	f := &fun{}
	if len(g.values) > 0 && g.chance(40) {
		// One that can be in a variable.
		t := g.values[g.n(len(g.values))]
		f.in, f.out = t.in, t.out
		if len(f.in) > 0 && (f.in[0].kind == pointer || slices.Contains(g.named, f.in[0])) && g.chance(50) {
			f.recv, f.in = f.in[0], f.in[1:] // T.f is such a function
		} else if g.chance(50) {
			f.recv = g.receives() // and so is x.f
		}
		return f
	}
	for range g.n(4) {
		f.in = append(f.in, g.anyType())
	}
	for range g.n(3) {
		f.out = append(f.out, g.anyType())
	}
	if len(g.funcs) > 0 && g.chance(20) {
		// One whose results can be the arguments of another.
		if h := g.funcs[g.n(len(g.funcs))]; !h.variadic {
			f.out = h.in
		}
	}
	if g.chance(20) {
		f.in = append(f.in, g.sliceOf(g.types[g.n(len(g.types))]))
		f.variadic = true
	}
	if g.chance(45) {
		f.recv = g.receives()
	}
	return f
}

// receives returns a type that can have methods.
func (g *gen) receives() *typ {
	t := g.named[g.n(len(g.named))]
	if t.kind == structure && !t.empty() && g.chance(50) {
		return g.pointerTo(t)
	}
	return t
}

// function writes a function or a method.
func (g *gen) function(name string) {
	f := g.signature()
	if t := f.recv; t != nil {
		if t.kind == pointer {
			t = t.elem
		}
		if t.has(name) {
			f.recv = nil // a method can't be called like a field
		}
	}
	f.name = name
	head, scope := "func ", len(g.scope)
	if f.recv != nil {
		g.last++
		v := variable{name: fmt.Sprint("r", g.last), t: f.recv}
		head += "(" + v.name + " " + v.t.name + ") "
		g.scope = append(g.scope, v)
	}
	before := g.funcs
	if g.chance(30) {
		g.funcs = append(g.funcs, f) // so it can call itself
	}
	g.top.WriteString(head + name + g.body(f.in, f.out, f.variadic, 3+g.n(5)) + "\n\n")
	g.scope = g.scope[:scope]
	g.funcs = append(before[:len(before):len(before)], f)
}

// body returns the parameters, results and statements of a function.
func (g *gen) body(in, out []*typ, variadic bool, size int) string {
	guards, limits, calls, risk, results, names, loops, main, scope := g.guards, g.limits, g.calls, g.risk, g.results, g.names, g.loops, g.main, len(g.scope)
	defer func() {
		g.guards, g.limits, g.calls, g.risk, g.results, g.names, g.loops, g.main, g.scope = guards, limits, calls, risk, results, names, loops, main, g.scope[:scope]
		g.nested--
	}()
	g.results, g.names, g.loops, g.main = nil, g.chance(30), nil, false
	g.nested++

	var params, zeros []string
	taken := map[string]bool{}
	name := func() string {
		for {
			if n := g.name(); !taken[n] {
				taken[n] = true
				return n
			}
		}
	}
	for i, t := range in {
		v := variable{name: name(), t: t}
		g.scope = append(g.scope, v)
		if variadic && i == len(in)-1 {
			params = append(params, v.name+" ..."+t.elem.name)
		} else {
			params = append(params, v.name+" "+t.name)
		}
	}
	for _, t := range out {
		g.results = append(g.results, variable{name: name(), t: t})
		zeros = append(zeros, t.zero())
	}
	text := "(" + strings.Join(params, ", ") + ") "
	if g.names && len(out) > 0 {
		var list []string
		for _, v := range g.results {
			list = append(list, v.name+" "+v.t.name)
		}
		g.scope = append(g.scope, g.results...)
		text += "(" + strings.Join(list, ", ") + ") "
	} else if len(out) > 0 {
		g.names = false
		text += outs(out) + " "
	}
	text += "{\nif spent() {\nreturn " + strings.Join(zeros, ", ") + "\n}\n"
	g.params = scope
	text += g.block(size)
	if len(out) > 0 {
		text += g.leave() + "\n"
	}
	return text + "}"
}

// leave returns a return statement.
func (g *gen) leave() string {
	g.begin()
	if g.names && g.chance(50) || len(g.results) == 0 {
		return "return"
	}
	if len(g.results) > 1 && g.chance(40) {
		same := func(out []*typ) bool {
			return slices.EqualFunc(out, g.results, func(t *typ, v variable) bool { return t == v.t })
		}
		if e := g.callAny(same, 2); e != "" && g.free() {
			return "return " + e
		}
	}
	var values []string
	for _, v := range g.results {
		values = append(values, g.sure(v.t, 2))
	}
	return "return " + strings.Join(values, ", ")
}

// sure returns an expression that can't stop the page, where no condition can stand around it.
func (g *gen) sure(t *typ, depth int) string {
	guards, limits := g.guards, g.limits
	defer func() { g.guards, g.limits = guards, limits }()
	for range 5 {
		g.guards, g.limits = nil, nil
		if e := g.expr(t, depth); len(g.limits) == 0 && (len(g.guards) == 0 || g.risky()) {
			return e
		}
	}
	return t.zero()
}

// certain is like sure, and its type is t also where nothing else says so.
func (g *gen) certain(t *typ, depth int) string {
	e := g.sure(t, depth)
	if t.basic() || t.nilable() {
		return "(" + t.name + ")(" + e + ")"
	}
	return e
}

// begin begins a statement.
func (g *gen) begin() { g.guards, g.limits, g.calls, g.risk = nil, nil, false, false }

// free says whether the current statement needs no condition so far.
func (g *gen) free() bool { return len(g.guards)+len(g.limits) == 0 }

// risky says whether the current statement may stop the page here. A statement that does may not call
// anything else, because Go doesn't say which of the two comes first.
func (g *gen) risky() bool {
	if g.safe || g.calls || !g.stops || !g.chance(3) {
		return false
	}
	g.risk = true
	return true
}

// name returns a name for a variable, now and then one that is used already, or one that means
// something in JavaScript.
func (g *gen) name() string {
	fresh := func(name string) bool {
		return !slices.ContainsFunc(g.scope[min(g.here, len(g.scope)):], func(v variable) bool { return v.name == name })
	}
	if n := min(g.here, len(g.scope)); n > 1 && g.chance(3) {
		if name := g.scope[1+g.n(n-1)].name; fresh(name) { // the first is start, which has to stay a number
			return name
		}
	}
	if g.chance(8) {
		if name := g.one("a", "b", "let", "class", "this", "arguments", "eval", "await", "undefined", "NaN", "Object", "Array", "Map", "Math", "Error", "new", "é", "constructor", "state", "page", "max", "copy", "o", "x", "v2"); fresh(name) {
			return name
		}
	}
	g.last++
	return fmt.Sprint("v", g.last)
}
