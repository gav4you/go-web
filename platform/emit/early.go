package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
)

// Go finds the order in which package variables get their first values from the names in
// these values and in the functions that they use. It can't find what a method needs that
// is called through an interface:
//
//	var title = fmt.Sprint(Red)
//
//	func (c Color) String() string { return names[c] }
//
//	var names = map[Color]string{Red: "red"}
//
// Here String looks at names before its turn, and title is empty. What it sees there
// depends on Go's compiler, which has some values ready from the beginning, see readiness.
// Page code has others ready, see plain. That makes no difference as long as nobody looks.
// So early looks for the variables that start-up code can come to before their turn, and
// gives them their first values when Go does.
//
// Of some values Go has only a part ready, such as the length of a list whose elements it
// still has to compute. Page code refuses such a variable there. A program that needs it
// so early has a mistake anyway.

// moment says when page code gives a package variable its first value, if that isn't as
// plain says.
type moment int

const (
	beforeStart moment = 1 + iota // when it is declared
	whileStart                    // when start-up code comes to it
)

// early changes the moments of the variables that start-up code can come to before Go gives
// them their values. needs has what the code of a first value, or of the init functions of
// a package, refers to. renew translates a first value for start-up code.
func (l *layout) early(order []*pkg, needs map[any][]*decl, renew func(p *pkg, i *types.Initializer)) {
	b := l.b
	there := map[*decl]bool{}              // what start-up code has come to until now
	again := map[*types.Initializer]bool{} // the first values whose start-up code changes
	for _, p := range order {
		turns := map[*decl]int{}
		if b.prog.lib[p.path] != p {
			for n, i := range p.info.InitOrder {
				for _, v := range i.Lhs {
					if d := b.byObj[v]; d != nil {
						turns[d] = n
					}
				}
			}
		}
		for n, i := range p.info.InitOrder {
			// The variable itself is only set there, which is no reason to look at it.
			sets := func(d *decl) bool { return d.v != nil && slices.Contains(i.Lhs, d.v) }
			roots := slices.DeleteFunc(slices.Clone(needs[i]), sets)
			more := reach(roots, there)
			// What a variable leads to changes with its moment.
			for changes := true; changes; {
				changes = slices.ContainsFunc(b.decls, func(d *decl) bool {
					at, ok := turns[d]
					return ok && more[d] && at >= n && b.first(p, d, p.info.InitOrder[at], needs, again)
				})
				if changes {
					more = reach(roots, there)
				}
			}
			for _, d := range b.decls {
				if at, ok := turns[d]; ok && more[d] && at >= n {
					if how := b.ready(p, d, p.info.InitOrder[at]); how == halfReady || how == inSteps && at == n {
						b.tooEarly(p, d, i)
					}
				}
			}
			maps.Copy(there, more)
			for _, d := range needs[i] {
				there[d] = true
			}
		}
		maps.Copy(there, reach(needs[p], there))
	}
	for _, p := range order {
		for _, i := range p.info.InitOrder {
			if again[i] {
				renew(p, i)
			}
		}
	}
	b.drain()
}

// ready returns how much Go has ready of w, the first value of d.
func (b *builder) ready(p *pkg, d *decl, w *types.Initializer) readiness {
	if len(w.Lhs) > 1 {
		return unready
	}
	return b.readiness(p, w.Rhs, d.v.Type(), nil)
}

// first decides when d, a variable of p, gets its first value w, which start-up code can
// come to before its turn. It reports whether d has another value now. needs is as in
// early, and again gets the first values whose start-up code changes.
func (b *builder) first(p *pkg, d *decl, w *types.Initializer, needs map[any][]*decl, again map[*types.Initializer]bool) bool {
	how := b.ready(p, d, w)
	switch {
	case how == halfReady || b.moments[w] != 0:
		return false
	case how == ready && d.init == nil:
		b.moments[w] = beforeStart
	case how != ready && d.init != nil:
		b.moments[w], needs[w] = whileStart, d.refs // from now on, d leads to them after its turn
	case d.init != nil || b.placed[d.v] || !b.pointed(d.v.Type()):
		return false
	}
	if how != ready { // somebody can point to it already
		b.placed[d.v] = true
	}
	b.value(d)
	if again[w] = true; how != ready {
		return true
	}
	// So does d now, if its value has an address, also one of a variable in another package.
	ast.Inspect(w.Rhs, func(n ast.Node) bool {
		if x, ok := n.(*ast.UnaryExpr); ok && x.Op == token.AND {
			if v := root(p, x.X); v != nil && b.prog.of[v.Pkg()] != nil && !b.placed[v] {
				b.placed[v] = true
				again[b.prog.of[v.Pkg()].initializer(v)] = true
			}
		}
		return true
	})
	return true
}

// tooEarly refuses the variable of d, because the first value i can come to it when Go has
// only a part of it ready.
func (b *builder) tooEarly(p *pkg, d *decl, i *types.Initializer) {
	b.now = d.pos
	name, other := d.v.Name(), i.Lhs[0].Name()
	if slices.Contains(i.Lhs, d.v) {
		b.fail(d.pos, "page code can't use %s while it computes its first value, as a method can do here that is called through an interface: Go already has a part of it then", name)
		return
	}
	if other == "_" {
		other = "the value at " + b.prog.where(i.Rhs.Pos())
	}
	b.fail(d.pos, "page code can't use %s before it has its first value, as a method can do here that is called through an interface for %s: Go already has a part of it then. Declare %s before %s", name, other, name, other)
}

// readiness says how much of a first value Go has ready before any start-up code runs.
type readiness int

const (
	unready   readiness = iota // it is zero, and at its turn all of it is set
	inSteps                    // it is zero, and at its turn one part after the other is set
	halfReady                  // a part is there, or only an optimized program has it
	ready
)

// inlined is a function whose result Go may have ready, with how much of its arguments is.
type inlined struct {
	body *ast.BlockStmt
	args map[*types.Var]readiness
	in   *inlined // the function that returns what this one returns, or nil
}

// readiness returns how much Go has ready of e, the first value of something of type to.
// It follows StaticAssign in cmd/compile/internal/staticinit. in is the function that has
// e as its result, or nil.
func (b *builder) readiness(p *pkg, e ast.Expr, to types.Type, in *inlined) readiness {
	e = ast.Unparen(e)
	tv := p.info.Types[e]
	if tv.IsNil() {
		return ready
	}
	switch {
	case !types.IsInterface(to):
	case !types.IsInterface(tv.Type):
		if tv.Value == nil && b.readiness(p, e, tv.Type, in) != ready {
			return halfReady // its type is there
		}
		return ready
	case !types.Identical(to, tv.Type) && empty(p, e):
		return unready // Go converts even this at its turn
	}
	if tv.Value != nil {
		return ready
	}
	switch x := e.(type) {
	case *ast.FuncLit:
		if in == nil || !captures(p, x) {
			return ready
		}
	case *ast.Ident, *ast.SelectorExpr:
		s := p.info.Selections[selector(e)]
		if named(p, e) != nil {
			if s == nil || s.Kind() == types.MethodExpr {
				return ready
			}
			return unready
		}
		v := root(p, e)
		if v == nil || s != nil {
			return unready
		}
		if v.Parent() != v.Pkg().Scope() {
			return in.args[v]
		}
		// Before anything is called, it also copies what is ready itself.
		if i := p.initializer(v); i != nil && len(i.Lhs) == 1 && classOf(v.Type()) != text && b.readiness(p, i.Rhs, v.Type(), in) != unready {
			return halfReady
		}
	case *ast.UnaryExpr:
		if x.Op != token.AND {
			return unready
		}
		if lit, ok := ast.Unparen(x.X).(*ast.CompositeLit); ok {
			if b.readiness(p, lit, p.info.TypeOf(lit), in) != ready {
				return halfReady // the pointer is there
			}
			return ready
		}
		if stands(p, x.X) {
			return ready
		}
	case *ast.BinaryExpr:
		if in != nil && classOf(tv.Type) == text {
			return min(b.readiness(p, x.X, tv.Type, in), b.readiness(p, x.Y, tv.Type, in))
		}
	case *ast.CompositeLit:
		set, rest := b.parts(p, x, in)
		switch {
		case set == 0 && rest != halfReady:
			return ready
		case classOf(tv.Type) == pointer || classOf(tv.Type) == slice:
			return halfReady // the pointer or the length is there
		case rest != unready:
			return halfReady
		case set > 1:
			return inSteps
		}
		return unready
	case *ast.CallExpr:
		if p.info.Types[x.Fun].IsType() {
			return b.converted(p, x, tv.Type, in)
		}
		return b.returned(p, x, in)
	}
	return unready
}

// parts returns how many parts of the literal x Go sets at x's turn, and how much of the
// other ones it has ready. A struct or an array in a struct or an array has no turn of its
// own. A part that x doesn't name is zero, and ready.
func (b *builder) parts(p *pkg, x *ast.CompositeLit, in *inlined) (set int, rest readiness) {
	add := func(e ast.Expr, to types.Type) {
		n, how := 0, unready
		if lit, ok := ast.Unparen(e).(*ast.CompositeLit); ok && owned(to) {
			n, how = b.parts(p, lit, in)
		} else if how = b.readiness(p, e, to, in); how == unready {
			n = 1
		} else if how == inSteps {
			n, how = 2, unready
		}
		if set += n; how != unready && rest != halfReady {
			rest = how
		}
	}
	all := 0
	switch t := p.literal(x).(type) {
	case *types.Struct:
		all = t.NumFields()
		for i, e := range x.Elts {
			f := t.Field(min(i, all-1))
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				f = p.info.Uses[kv.Key.(*ast.Ident)].(*types.Var)
			}
			if add(valueIn(e), f.Type()); !slices.Contains(slices.Collect(t.Fields()), f) {
				all++ // it is only a part of an embedded one
			}
		}
	case *types.Array:
		all = int(t.Len())
		for _, e := range x.Elts {
			add(valueIn(e), t.Elem())
		}
	case *types.Slice:
		for _, e := range x.Elts {
			add(valueIn(e), t.Elem())
		}
	case *types.Map:
		return 1, unready
	}
	if len(x.Elts) < all && rest == unready {
		rest = ready
	}
	return set, rest
}

// valueIn returns the value of an element, which can have its index before it.
func valueIn(e ast.Expr) ast.Expr {
	if kv, ok := e.(*ast.KeyValueExpr); ok {
		return kv.Value
	}
	return e
}

// converted returns the readiness of a conversion to type to. One that makes another value
// is computed.
func (b *builder) converted(p *pkg, x *ast.CallExpr, to types.Type, in *inlined) readiness {
	arg := x.Args[0]
	from := p.info.TypeOf(arg)
	if types.IsInterface(to) {
		return b.readiness(p, arg, to, in)
	}
	switch {
	case classOf(from) == text && classOf(to) == slice:
		return b.readiness(p, arg, from, in)
	case basic(to):
		if in != nil && classOf(from) == classOf(to) {
			return b.readiness(p, arg, from, in)
		}
		return unready
	case classOf(from) == slice && classOf(to) != slice:
		return unready // it can fail
	}
	return b.readiness(p, arg, from, in)
}

// returned returns the readiness of what a call returns. If Go optimizes, it has the result
// of a function ready that has nothing but a return.
func (b *builder) returned(p *pkg, x *ast.CallExpr, in *inlined) readiness {
	if p.plain(x) {
		return ready // errors.New
	}
	calls := false
	ast.Inspect(x, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && c != x && !p.info.Types[c.Fun].IsType() {
			calls = true
		}
		_, inner := n.(*ast.FuncLit)
		return !calls && !inner
	})
	if calls || p.info.Types[x.Fun].IsBuiltin() || through(p, x.Fun) != nil {
		return unready
	}
	now := &inlined{args: map[*types.Var]readiness{}, in: in}
	sig, q := p.info.TypeOf(x.Fun).(*types.Signature), p
	if lit, ok := ast.Unparen(x.Fun).(*ast.FuncLit); ok {
		now.body = lit.Body
	} else {
		fn := b.prog.callee(p, x.Fun)
		if fn == nil {
			return unready
		}
		q = b.prog.of[fn.Pkg()]
		src := q.funcs[fn]
		if src == nil || src.Body == nil {
			return unready
		}
		if b.prog.embedded(src.Pos()) {
			// Go has another body. What makes a pointer, such as strings.NewReader, is short.
			if classOf(p.info.TypeOf(x)) == pointer {
				return halfReady
			}
			return unready
		}
		sig, now.body = fn.Signature(), src.Body
		if s := p.info.Selections[selector(x.Fun)]; s != nil && s.Kind() == types.MethodVal && len(s.Index()) == 1 {
			of := selector(x.Fun).X
			now.args[sig.Recv()] = b.readiness(p, of, p.info.TypeOf(of), in)
			if stands(p, of) && classOf(sig.Recv().Type()) == pointer && classOf(p.info.TypeOf(of)) != pointer {
				now.args[sig.Recv()] = ready
			}
		}
	}
	last := sig.Params().Len() - 1
	if sig.Variadic() && len(x.Args) == last {
		now.args[sig.Params().At(last)] = ready // it is nil
	}
	for i, a := range x.Args {
		v := sig.Params().At(min(i, last))
		t := v.Type()
		if sig.Variadic() && i >= last && !x.Ellipsis.IsValid() {
			t = elemIn(t)
		}
		how := b.readiness(p, a, t, in)
		if was, ok := now.args[v]; ok && was != how {
			how = halfReady
		}
		now.args[v] = how
	}
	if len(now.body.List) != 1 {
		return unready
	}
	r, ok := now.body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return unready
	}
	for g := in; g != nil; g = g.in {
		if g.body == now.body {
			return halfReady
		}
	}
	if b.readiness(q, r.Results[0], p.info.TypeOf(x), now) == unready {
		return unready
	}
	return halfReady
}

// stands reports whether e is a package variable or a part of one that no pointer, no slice
// and no computed index leads to.
func stands(p *pkg, e ast.Expr) bool {
	v := root(p, e)
	if v == nil || v.Parent() != v.Pkg().Scope() {
		return false
	}
	fixed := true
	ast.Inspect(e, func(n ast.Node) bool {
		if x, ok := n.(*ast.IndexExpr); ok && p.info.Types[x.Index].Value == nil {
			fixed = false
		}
		return fixed
	})
	return fixed
}

// empty reports whether e is nil as an interface, such as error(nil).
func empty(p *pkg, e ast.Expr) bool {
	x, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return p.info.Types[ast.Unparen(e)].IsNil()
	}
	return p.info.Types[x.Fun].IsType() && types.IsInterface(p.info.TypeOf(x)) && empty(p, x.Args[0])
}

// captures reports whether the function x uses a variable of the one that it is in.
func captures(p *pkg, x *ast.FuncLit) bool {
	found := false
	ast.Inspect(x, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			v, ok := p.info.Uses[id].(*types.Var)
			found = found || ok && !v.IsField() && v.Parent() != v.Pkg().Scope() && (v.Pos() < x.Pos() || v.Pos() >= x.End())
		}
		return !found
	})
	return found
}

// selector returns e if it is x.y, or nil.
func selector(e ast.Expr) *ast.SelectorExpr {
	x, _ := ast.Unparen(e).(*ast.SelectorExpr)
	return x
}
