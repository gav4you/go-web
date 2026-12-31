package emit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"slices"
	"unicode"
)

// Most integers in a program are small, and often its source shows that: a length, an
// index, a loop up to 64, what is left of a division. This file finds out between which
// bounds the values of an integer lie. Then page code leaves out what runtime.go does for
// numbers that can be too large: i+1 is right as it stands where i can't be a BigInt, and
// x&15 + 1 needs no &255 for a uint8.
//
// It looks at one function after the other. A variable lies within the bounds of all values
// that the function gives it, in whatever order that happens. The bounds of parameters, of
// fields, and of everything that something points to are those of their type.

// A span has the bounds of an integer. Up to safe they are exact. Behind that, a span only
// ends where its type does.
type span struct{ lo, hi float64 }

const (
	// Up to safe, a number in JavaScript has every digit, see $add.
	safe = 1<<53 - 1
	// Nothing counts further than that, one step after the other: it would take days.
	ages = 1 << 50
	// The largest step for which that is so.
	largest = 4
	// Neither a list nor a text of a browser is longer than that. cap can say more.
	longest, roomiest = 1 << 33, 1 << 48
)

// never is the span of something that didn't happen yet, and anything has every number.
var never, anything = span{math.Inf(1), math.Inf(-1)}, span{math.Inf(-1), math.Inf(1)}

func (s span) empty() bool                { return s.lo > s.hi }
func (s span) within(lo, hi float64) bool { return lo <= s.lo && s.hi <= hi }
func (s span) in(t span) bool             { return s.within(t.lo, t.hi) }
func (s span) has(n float64) bool         { return s.lo <= n && n <= s.hi }
func (s span) join(t span) span           { return span{min(s.lo, t.lo), max(s.hi, t.hi)} }

// exact reports whether all of s are numbers in JavaScript, and none is a BigInt.
func (s span) exact() bool { return s.within(-safe, safe) }

// all returns the bounds of the type k. The upper ones for 64 bits are rounded up.
func (k intKind) all() span {
	if k.signed {
		n := math.Ldexp(1, k.bits-1)
		return span{-n, n - 1}
	}
	return span{0, math.Ldexp(1, k.bits) - 1}
}

// fit returns the span of a result of the type k that would lie in s if the type had more
// bits.
func (k intKind) fit(s span) span {
	all := k.all()
	if s.empty() {
		return s
	}
	if !s.in(all) || k.wide() && s.hi == all.hi {
		return all
	}
	if s.lo < -safe {
		s.lo = all.lo
	}
	if s.hi > safe {
		s.hi = all.hi
	}
	// And one that lies behind safe on the other side isn't exact.
	return span{min(s.lo, safe), max(s.hi, -safe)}
}

// exactly returns the span of an operation on operands in a and b, if types had as many
// bits as it takes.
func exactly(op token.Token, a, b span) span {
	if a.empty() || b.empty() {
		return never
	}
	around := func(list ...float64) span {
		s := never
		for _, x := range list {
			s = s.join(span{x, x})
		}
		return s
	}
	// Where a float64 has no place for a number, a lower end has to be the next one below. The
	// next one above could be the lowest number of int64, and this one is less, so it goes around.
	below := func(x, tooMuch float64) float64 {
		if tooMuch > 0 {
			return math.Nextafter(x, math.Inf(-1))
		}
		return x
	}
	least := func(a, b float64) float64 {
		x := a + b
		y := x - a
		return below(x, (x-y-a)+(y-b))
	}
	power := func(n float64) float64 { return math.Ldexp(1, int(n)) }
	// The bits of negative numbers go on to the left, so nothing gets longer.
	bits := func() span {
		n := max(size(a), size(b))
		if a.lo >= 0 && b.lo >= 0 {
			return span{0, power(n) - 1}
		}
		return span{-power(n), power(n) - 1}
	}
	switch op {
	case token.ADD:
		return span{least(a.lo, b.lo), a.hi + b.hi}
	case token.SUB:
		return span{least(a.lo, -b.hi), a.hi - b.lo}
	case token.MUL:
		s := never
		for _, x := range []float64{a.lo, a.hi} {
			for _, y := range []float64{b.lo, b.hi} {
				s = s.join(span{below(x*y, math.FMA(-x, y, x*y)), x * y})
			}
		}
		return s
	case token.QUO:
		if b.lo == 0 { // which ends the program
			b.lo = min(1, b.hi)
		}
		if b.lo > 0 || b.hi < 0 {
			s := around(a.lo/b.lo, a.lo/b.hi, a.hi/b.lo, a.hi/b.hi)
			return span{math.Trunc(s.lo), math.Trunc(s.hi)}
		}
		n := max(-a.lo, a.hi)
		return span{-n, n}
	case token.REM:
		n := min(max(-b.lo, b.hi)-1, max(-a.lo, a.hi))
		return span{max(-n, min(a.lo, 0)), min(n, max(a.hi, 0))}.join(span{0, 0})
	case token.AND:
		switch {
		case a.lo >= 0 && b.lo >= 0:
			return span{0, min(a.hi, b.hi)}
		case a.lo >= 0:
			return span{0, a.hi}
		case b.lo >= 0:
			return span{0, b.hi}
		}
		return bits()
	case token.AND_NOT:
		if a.lo >= 0 {
			return span{0, a.hi}
		}
		return bits()
	case token.OR, token.XOR:
		return bits()
	case token.SHL:
		if b.hi > 64 {
			break
		}
		b.lo = max(b.lo, 0)
		return around(a.lo*power(b.lo), a.lo*power(b.hi), a.hi*power(b.lo), a.hi*power(b.hi))
	case token.SHR:
		b = span{min(max(b.lo, 0), 64), min(max(b.hi, 0), 64)}
		s := around(a.lo/power(b.lo), a.lo/power(b.hi), a.hi/power(b.lo), a.hi/power(b.hi))
		return span{math.Floor(s.lo), math.Floor(s.hi)}
	}
	return anything
}

// size returns how many bits s needs without the one for the sign.
func size(s span) float64 {
	_, n := math.Frexp(max(-s.lo-1, s.hi, 0))
	return float64(n)
}

// A counted is an integer variable of a function, and what its code does to it.
type counted struct {
	v    *types.Var
	k    intKind
	is   span          // its bounds, as far as they are known
	from []func() span // the values that it gets
	hops []hop         // and those that it gets from another variable
	// The largest steps down and up. They are constants, and only time limits them.
	down, up float64
	with     []*counted // the variables that count together with it, and itself
	changes  int        // how many places give it a value
	made     bool       // its declaration is one of them
	loop     *counter   // the loop that counts with it
}

// A hop is an assignment such as j = i+1.
type hop struct {
	from *counted
	by   float64
	is   func() span // the bounds of what stands on the right
}

// A counter is a loop such as
//
//	for i := 0; i < n; i++
//
// that counts with a variable of its own, and whose body doesn't change it.
type counter struct {
	post     ast.Stmt    // the step
	from, to token.Pos   // the step and the body, where the variable is what it was when the condition was true
	is       span        // its bounds there
	step     float64     // by how much it goes on
	op       token.Token // how the condition compares it with limit, if it does
	limit    ast.Expr
}

// ranges has what is known about the variables of a package.
type ranges struct {
	b     *builder
	p     *pkg
	vars  map[*types.Var]*counted
	list  []*counted // those of the declaration that is looked at
	again bool       // something has changed
	held  map[*types.Var]*ast.FuncLit
	often map[token.Pos]bool // where functions in the code begin that run again and again, see calls
	small map[string]span    // bounds that some expressions have for a moment, see limited
	signs map[*types.Var]*sign
}

// ranges returns what is known about the variables of f's package.
func (f *fn) ranges() *ranges {
	r := f.b.ranges[f.p]
	if r == nil {
		r = &ranges{b: f.b, p: f.p, vars: map[*types.Var]*counted{}, held: map[*types.Var]*ast.FuncLit{}, often: map[token.Pos]bool{}, signs: map[*types.Var]*sign{}}
		f.b.ranges[f.p] = r
		for _, file := range f.p.files {
			for _, d := range file.Decls {
				r.look(d)
			}
		}
		for _, d := range f.p.instances {
			r.look(d)
		}
	}
	return r
}

// look finds the bounds of the variables in one declaration.
func (r *ranges) look(d ast.Decl) {
	r.list = nil
	ast.Inspect(d, func(n ast.Node) bool {
		r.note(n)
		return true
	})
	list := r.list
	r.list = nil
	for _, c := range list {
		if !c.made || r.b.prog.boxed(c.v) {
			delete(r.vars, c.v) // others can change it, too
			continue
		}
		if o := c.loop; o != nil && c.changes != 2 { // the body changes it, too
			c.loop = nil
			c.goes(token.ADD, o.step)
		}
		r.list = append(r.list, c)
	}
	r.together()
	r.solve()
	r.bits(d)
}

// together finds the variables that count together, such as i and j in
//
//	for i < n {
//		j := i + 1
//		i = j
//	}
//
// Each can get the value of each other one with small steps in between, and only time limits
// how many. All other values that a variable gets from another one are nothing special.
func (r *ranges) together() {
	reach := map[*counted]map[*counted]bool{} // what each gets something from, on whatever way
	for _, c := range r.list {
		seen := map[*counted]bool{}
		var look func(c *counted)
		look = func(c *counted) {
			for _, h := range c.hops {
				if !seen[h.from] && r.vars[h.from.v] == h.from {
					seen[h.from] = true
					look(h.from)
				}
			}
		}
		look(c)
		reach[c] = seen
	}
	for _, c := range r.list {
		for _, o := range r.list {
			if reach[c][o] && reach[o][c] {
				c.with = append(c.with, o)
			}
		}
		for _, h := range c.hops {
			if !slices.Contains(c.with, h.from) {
				c.from = append(c.from, h.is)
			}
		}
	}
}

// solve finds out between which bounds each variable stays, whatever the code does. It
// begins with nothing, and adds what the code can give the variables, until nothing is new.
// After a few rounds, it goes on in large steps. So bounds can be too wide at the end, and
// two more rounds take them back as far as they go.
func (r *ranges) solve() {
	for n := 0; n == 0 || r.again; n++ {
		r.again = false
		for _, c := range r.list {
			is := c.is.join(r.next(c, false))
			if is == c.is {
				continue
			}
			if n > 3 {
				is = c.k.further(is, c.is)
			}
			c.is, r.again = is, true
		}
	}
	for range 2 {
		for _, c := range r.list {
			c.is = r.next(c, true)
		}
	}
	for _, c := range r.list {
		if c.is.empty() { // nothing should be so, but a wrong guess here would be a wrong page
			c.is, c.loop = c.k.all(), nil
		}
	}
}

// further returns bounds that are at least as wide as those of s, and lie behind those of
// before by a large step.
func (k intKind) further(s, before span) span {
	steps := []float64{1 << 8, 1 << 16, 1<<31 - 1, longest, 1 << 40, 1 << 46, ages, safe, math.Inf(1)}
	if s.hi > before.hi {
		for _, n := range steps {
			if n >= s.hi {
				s.hi = min(n, k.all().hi)
				break
			}
		}
	}
	if s.lo < before.lo {
		for _, n := range steps {
			if -n <= s.lo {
				s.lo = max(-n, k.all().lo)
				break
			}
		}
	}
	return s
}

// next returns the bounds of what the code gives c, by what is known now. last says that
// nothing is new any more.
func (r *ranges) next(c *counted, last bool) span {
	s, down, up := never, c.down, c.up
	for _, from := range c.from {
		s = s.join(from())
	}
	for _, m := range c.with {
		for _, from := range m.from {
			s = s.join(from())
		}
		down, up = max(down, m.down), max(up, m.up)
		for _, h := range m.hops {
			if slices.Contains(c.with, h.from) {
				down, up = max(down, -h.by), max(up, h.by)
			}
		}
		if m.loop != nil {
			down, up = max(down, -m.loop.step), max(up, m.loop.step)
		}
	}
	o := c.loop
	if !s.empty() && (down > 0 || up > 0) {
		s = c.k.fit(span{s.lo - down*ages, s.hi + up*ages})
	}
	if s.empty() || o == nil {
		return s
	}
	limit, all := anything, c.k.all()
	if o.limit != nil {
		limit = r.of(o.limit)
	}
	is := s
	if o.step > 0 {
		is.hi = all.hi
		if o.step <= largest {
			is.hi = min(is.hi, s.hi+o.step*ages)
		}
		switch o.op {
		case token.LSS:
			is.hi = min(is.hi, limit.hi-1)
		case token.LEQ:
			is.hi = min(is.hi, limit.hi)
		}
		is.hi = max(is.hi, s.lo)
	} else {
		is.lo = all.lo
		if o.step >= -largest {
			is.lo = max(is.lo, s.lo+o.step*ages)
		}
		switch o.op {
		case token.GTR:
			is.lo = max(is.lo, limit.lo+1)
		case token.GEQ:
			is.lo = max(is.lo, limit.lo)
		}
		is.lo = min(is.lo, s.hi)
	}
	after := c.k.fit(exactly(token.ADD, is, span{o.step, o.step}))
	if after == all { // it can go around
		is = all
	}
	is = c.k.fit(is)
	if !last {
		is = is.join(o.is)
	}
	if is != o.is {
		o.is, r.again = is, true
	}
	return s.join(after)
}

// variable returns what is known about the variable that e names, or nil if that isn't an
// integer of a function.
func (r *ranges) variable(e ast.Expr) *counted {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, made := r.p.info.Defs[id].(*types.Var)
	if !made {
		v, _ = r.p.info.Uses[id].(*types.Var)
	}
	if v == nil || v.IsField() || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() || classOf(v.Type()) != integer {
		return nil
	}
	c := r.vars[v]
	if c == nil {
		c = &counted{v: v, k: kindOf(v.Type()), is: never}
		r.vars[v] = c
		r.list = append(r.list, c)
	}
	c.made = c.made || made
	return c
}

// gets notes that e gets a value that lies in the span of from.
func (r *ranges) gets(e ast.Expr, from func() span) {
	if e == nil {
		return
	}
	if c := r.variable(e); c != nil {
		c.changes++
		c.from = append(c.from, func() span { return c.k.fit(from()) })
	}
}

// follows notes that the variable l gets the value of e, which can be that of another one, or
// lie a small step from it.
func (r *ranges) follows(l, e ast.Expr) {
	is := func() span { return r.of(e) }
	c, from, by := r.variable(l), e, 0.0
	if x, ok := ast.Unparen(e).(*ast.BinaryExpr); ok && (x.Op == token.ADD || x.Op == token.SUB) {
		n, known := r.constant(x.Y)
		if from, by = x.X, n; x.Op == token.SUB {
			by = -n
		}
		if !known || math.Abs(n) > largest {
			c = nil
		}
	}
	if o := r.variable(from); c != nil && o != nil && o != c {
		c.changes++
		c.hops = append(c.hops, hop{o, by, func() span { return c.k.fit(is()) }})
		return
	}
	r.gets(l, is)
}

// goes notes that a constant is added to c, or taken away.
func (c *counted) goes(op token.Token, n float64) {
	if op == token.SUB {
		n = -n
	}
	if math.Abs(n) <= largest {
		c.up, c.down = max(c.up, n), max(c.down, -n)
	} else {
		c.from = append(c.from, func() span { return c.k.fit(exactly(token.ADD, c.is, span{n, n})) })
	}
}

// note takes down what n does to variables.
func (r *ranges) note(n ast.Node) {
	just := func(lo, hi float64) func() span { return func() span { return span{lo, hi} } }
	unknown := func() span { return anything }
	switch n := n.(type) {
	case *ast.AssignStmt:
		if op, ok := assignOps[n.Tok]; ok {
			r.changes(n, n.Lhs[0], op, n.Rhs[0])
			return
		}
		for i, l := range n.Lhs {
			if len(n.Lhs) != len(n.Rhs) {
				r.gets(l, unknown)
				continue
			}
			r.holds(l, n.Rhs[i])
			// i = i + 1
			if x, ok := ast.Unparen(n.Rhs[i]).(*ast.BinaryExpr); ok && n.Tok == token.ASSIGN && (x.Op == token.ADD || x.Op == token.SUB) {
				if _, known := r.constant(x.Y); known && r.variable(l) != nil && r.variable(l) == r.variable(x.X) {
					r.changes(n, l, x.Op, x.Y)
					continue
				}
			}
			r.follows(l, n.Rhs[i])
		}
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			r.gets(n.X, unknown) // errors.As changes it without a pointer, see simpleAs
		}
	case *ast.IncDecStmt:
		op := token.ADD
		if n.Tok == token.DEC {
			op = token.SUB
		}
		r.changes(n, n.X, op, nil)
	case *ast.ValueSpec:
		for i, name := range n.Names {
			switch len(n.Values) {
			case 0:
				r.gets(name, just(0, 0))
			case len(n.Names):
				r.holds(name, n.Values[i])
				r.follows(name, n.Values[i])
			default:
				r.gets(name, unknown)
			}
		}
	case *ast.RangeStmt:
		key, value := unknown, unknown
		switch t := r.p.info.TypeOf(n.X); classOf(t) {
		case integer:
			key = func() span {
				if s := r.of(n.X); !s.empty() {
					return span{0, min(max(s.hi-1, 0), ages)}
				}
				return never
			}
		case slice:
			key = just(0, longest)
		case text:
			key, value = just(0, longest), just(0, unicode.MaxRune)
		case array, pointer:
			key = just(0, max(float64(arrayIn(t).Len())-1, 0))
		}
		r.gets(n.Key, key)
		r.gets(n.Value, value)
	case *ast.ForStmt:
		r.counts(n)
	case *ast.CallExpr:
		r.calls(n)
	}
}

// holds notes that the variable l gets the function e, if that stands there in the code.
func (r *ranges) holds(l, e ast.Expr) {
	if id, ok := ast.Unparen(l).(*ast.Ident); ok {
		if fn, ok := ast.Unparen(e).(*ast.FuncLit); ok {
			if v, ok := r.p.info.ObjectOf(id).(*types.Var); ok {
				r.held[v] = fn
			}
		}
	}
}

// calls notes which functions in the code are there to be called again and again: they call
// themselves through a variable, or go to another function.
func (r *ranges) calls(n *ast.CallExpr) {
	if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
		v, _ := r.p.info.Uses[id].(*types.Var)
		if at := r.held[v]; at != nil && at.Pos() < n.Pos() && n.Pos() < at.End() {
			r.often[at.Pos()] = true
		}
	}
	if fn := r.b.prog.callee(r.p, n.Fun); fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == WebPath {
		return // for what happens later
	}
	for _, a := range n.Args {
		if at, ok := ast.Unparen(a).(*ast.FuncLit); ok {
			r.often[at.Pos()] = true
		}
	}
}

// changes notes the statement n, which does l op= e, or a step by one if e is nil.
func (r *ranges) changes(n ast.Stmt, l ast.Expr, op token.Token, e ast.Expr) {
	c := r.variable(l)
	if c == nil {
		return
	}
	c.changes++
	by, known := 1.0, true
	if e != nil {
		by, known = r.constant(e)
	}
	switch add := op == token.ADD || op == token.SUB; {
	case c.loop != nil && c.loop.post == n:
		c.loop.step = by
		if op == token.SUB {
			c.loop.step = -by
		}
	case known && add:
		c.goes(op, by)
	default:
		c.from = append(c.from, func() span { return c.k.fit(exactly(op, c.is, r.of(e))) })
	}
}

// counts notes that the loop n counts with a variable, if it does. Its parts come later.
func (r *ranges) counts(n *ast.ForStmt) {
	init, ok := n.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || n.Cond == nil {
		return
	}
	var l ast.Expr
	switch post := n.Post.(type) {
	case *ast.IncDecStmt:
		l = post.X
	case *ast.AssignStmt:
		by, known := r.constant(post.Rhs[0])
		if !known || by == 0 || post.Tok != token.ADD_ASSIGN && post.Tok != token.SUB_ASSIGN {
			return
		}
		l = post.Lhs[0]
	default:
		return
	}
	c := r.variable(l)
	if c == nil || !slices.ContainsFunc(init.Lhs, func(x ast.Expr) bool { return r.variable(x) == c }) {
		return
	}
	o := &counter{post: n.Post, from: n.Post.Pos(), to: n.Body.End(), is: never}
	c.loop = o
	turned := map[token.Token]token.Token{token.LSS: token.GTR, token.LEQ: token.GEQ, token.GTR: token.LSS, token.GEQ: token.LEQ}
	var look func(e ast.Expr)
	look = func(e ast.Expr) {
		x, ok := ast.Unparen(e).(*ast.BinaryExpr)
		switch {
		case !ok:
		case x.Op == token.LAND: // both have to be true for another round
			look(x.X)
			look(x.Y)
		case turned[x.Op] == token.ILLEGAL:
		case r.variable(x.X) == c:
			o.op, o.limit = x.Op, x.Y
		case r.variable(x.Y) == c:
			o.op, o.limit = turned[x.Op], x.X
		}
	}
	look(n.Cond)
}

// constant returns the value of e if it is known and a number in JavaScript.
func (r *ranges) constant(e ast.Expr) (float64, bool) {
	v := r.p.info.Types[e].Value
	if id, ok := ast.Unparen(e).(*ast.Ident); ok && v == nil {
		v = r.b.prog.values[r.p.info.Uses[id]]
	}
	if v == nil {
		return 0, false
	}
	n, ok := constant.Int64Val(constant.ToInt(v))
	return float64(n), ok && n >= -safe && n <= safe
}

// of returns the bounds of the integer e.
func (r *ranges) of(e ast.Expr) span {
	t := r.p.info.TypeOf(e)
	if t == nil || classOf(t) != integer {
		return anything
	}
	if n, ok := r.constant(e); ok {
		return span{n, n}
	}
	if r.small != nil {
		if s, ok := r.small[types.ExprString(ast.Unparen(e))]; ok {
			return s
		}
	}
	k := kindOf(t)
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		if v, ok := r.p.info.Uses[x].(*types.Var); ok && r.vars[v] != nil {
			c := r.vars[v]
			if o := c.loop; o != nil && o.from <= x.Pos() && x.Pos() < o.to {
				return o.is
			}
			return c.is
		}
	case *ast.UnaryExpr:
		switch x.Op {
		case token.ADD:
			return r.of(x.X)
		case token.SUB, token.XOR:
			return k.fit(exactly(token.SUB, before(x.Op), r.of(x.X)))
		}
	case *ast.BinaryExpr:
		return k.fit(exactly(x.Op, r.of(x.X), r.of(x.Y)))
	case *ast.CallExpr:
		return r.called(x, k)
	}
	return k.all()
}

// before returns what stands in front of the minus sign when -x is 0-x and ^x is -1-x.
func before(op token.Token) span {
	if op == token.XOR {
		return span{-1, -1}
	}
	return span{0, 0}
}

// called returns the bounds of a conversion or a call that gives an integer of the type k.
func (r *ranges) called(x *ast.CallExpr, k intKind) span {
	fun := r.p.info.Types[x.Fun]
	if fun.IsType() && len(x.Args) == 1 {
		return k.fit(r.of(x.Args[0]))
	}
	if !fun.IsBuiltin() {
		// What these packages count are letters, bytes and elements.
		if fn := named(r.p, x.Fun); fn != nil && fn.Signature().Recv() == nil && k.wide() {
			switch fn.Pkg().Path() {
			case "strings", "bytes", "unicode/utf8":
				return span{-1, longest}
			}
		}
		return k.all()
	}
	switch id, _ := ast.Unparen(x.Fun).(*ast.Ident); {
	case id == nil:
	case id.Name == "len":
		if a := arrayIn(r.p.info.TypeOf(x.Args[0])); a != nil {
			return span{float64(a.Len()), float64(a.Len())}
		}
		return span{0, longest}
	case id.Name == "copy":
		return span{0, longest}
	case id.Name == "cap":
		if t, ok := types.Unalias(r.p.info.TypeOf(x.Args[0])).Underlying().(*types.Chan); ok && r.b.prog.sizes.Sizeof(t.Elem()) == 0 {
			break // see make
		}
		return span{0, roomiest}
	case id.Name == "min", id.Name == "max":
		s := r.of(x.Args[0])
		for _, e := range x.Args[1:] {
			t := r.of(e)
			switch {
			case s.empty() || t.empty():
				return never
			case id.Name == "min":
				s = span{min(s.lo, t.lo), min(s.hi, t.hi)}
			default:
				s = span{max(s.lo, t.lo), max(s.hi, t.hi)}
			}
		}
		return s
	}
	return k.all()
}
