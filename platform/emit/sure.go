package emit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

// What is in an interface is only known when a page runs. But often it can be nothing else
// than a T, and Go's compiler finds that out. With
//
//	var s Shape = Pair{1, 2}
//	s.Area(next())
//
// it calls the method of Pair, as if this were s.(Pair).Area(next()). One can tell the
// difference if next changes s: Go looks for the method of an interface when all calls of the
// statement are done, but it copies a Pair before them. And a pointer in there that leads to
// nothing stops the program with other words. So page code writes s.(Pair).Area(next()), too,
// wherever Go's compiler does. For its rules, see the package devirtualize in it.

// holdings says what the interfaces in the local variables of a function can hold.
type holdings struct {
	p       *pkg
	generic bool // the function is
	of      map[*types.Var][]holding
	aimed   map[*types.Var]bool // those that something points to
}

// holding is what a variable gets somewhere: the value of e, or something of type t. That is
// nil if nobody knows it.
type holding struct {
	e ast.Expr
	t types.Type
}

// settle writes x.(T).m() for every call x.m() of which Go's compiler knows the T.
func (prog *Program) settle() {
	name, err := types.Eval(prog.fset, nil, token.NoPos, "int") // any type will do
	if err != nil {
		panic("emit: " + err.Error())
	}
	for _, p := range prog.pkgs {
		for _, n := range p.code() {
			from, generic := n, false
			if d, ok := n.(*ast.FuncDecl); ok {
				// The types in generic code can be known only if they are always the same.
				if i := prog.made[p.info.Defs[d.Name].(*types.Func)]; i != nil {
					from, generic = p.funcs[i.of], true
					prog.vary(p, from, n)
				}
			}
			known := p.known(from, generic)
			if len(known) == 0 {
				continue
			}
			var later *ast.CallExpr
			ast.Inspect(n, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.DeferStmt:
					later = n.Call
				case *ast.CallExpr:
					sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
					if !ok || known[sel.Sel.Pos()] == nil {
						break
					}
					if t := known[sel.Sel.Pos()]; n != later {
						prog.assert(p, n, sel, t, name)
					} else if m := through(p, sel); classOf(t) == pointer {
						// Go looks for the method at once, but whether the pointer leads to
						// something only when it calls it.
						s := types.NewMethodSet(t).Lookup(m.Pkg(), m.Name())
						if len(s.Index()) == 1 && classOf(s.Obj().(*types.Func).Signature().Recv().Type()) != pointer {
							prog.leads[sel] = true
						}
					}
				}
				return true
			})
		}
	}
}

// vary notes the places in n, the function from for certain types, that Go's compiler treats
// in another way because they depend on a type parameter: x.(T), and m[k] with a k of type T.
func (prog *Program) vary(p *pkg, from, n ast.Node) {
	places := map[token.Pos]bool{}
	ast.Inspect(from, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.TypeAssertExpr:
			if n.Type != nil && open(p.info.TypeOf(n.Type)) {
				places[n.Lparen] = true
			}
		case *ast.IndexExpr:
			if tv := p.info.Types[n.Index]; !tv.IsType() && tv.Type != nil && open(tv.Type) {
				places[n.Lbrack] = true
			}
		}
		return true
	})
	if len(places) == 0 {
		return
	}
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.TypeAssertExpr:
			if places[n.Lparen] {
				prog.vague[n] = true
			}
		case *ast.IndexExpr:
			if places[n.Lbrack] {
				prog.vague[n] = true
			}
		}
		return true
	})
}

// assert makes x.(t).m of the selector x.m in this call. name is what Go's type checker says
// about the name of a type.
func (prog *Program) assert(p *pkg, x *ast.CallExpr, sel *ast.SelectorExpr, t types.Type, name types.TypeAndValue) {
	m := through(p, sel)
	s := types.NewMethodSet(t).Lookup(m.Pkg(), m.Name())
	if fn := s.Obj().(*types.Func); !types.IsInterface(fn.Signature().Recv().Type()) && prog.function(fn, nil) == nil {
		return // page code can't have it, and says so where the value goes into the interface
	}
	end := sel.X.End()
	of := &ast.TypeAssertExpr{X: sel.X, Lparen: end, Type: &ast.Ident{NamePos: end, Name: typeName(t)}, Rparen: end - 1}
	to := &ast.SelectorExpr{X: of, Sel: &ast.Ident{NamePos: sel.Sel.NamePos, Name: sel.Sel.Name}}
	name.Type = t
	p.info.Types[of.Type] = name
	value := p.info.Types[sel.X]
	value.Type = t
	p.info.Types[of] = value
	p.info.Types[to] = p.info.Types[sel]
	p.info.Selections[to] = s
	p.info.Uses[to.Sel] = s.Obj()
	prog.sure[of] = true
	x.Fun = to
}

// known returns the types that Go's compiler knows in the function or the declaration n, by the
// places of the names of the methods.
func (p *pkg) known(n ast.Node, generic bool) map[token.Pos]types.Type {
	h := &holdings{p: p, generic: generic, of: map[*types.Var][]holding{}, aimed: map[*types.Var]bool{}}
	var calls []*ast.SelectorExpr
	ast.Inspect(n, func(n ast.Node) bool {
		if x, ok := n.(*ast.CallExpr); ok {
			if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && through(p, sel) != nil && len(p.info.Selections[sel].Index()) == 1 {
				calls = append(calls, sel)
			}
		}
		return true
	})
	if len(calls) == 0 {
		return nil
	}
	h.look(n)
	known := map[token.Pos]types.Type{}
	for _, sel := range calls {
		of := p.info.TypeOf(sel.X)
		if s := p.info.Selections[sel]; s.Kind() != types.MethodVal || !types.IsInterface(of) || open(of) {
			continue
		}
		t, _ := h.find(sel.X, map[*types.Var]bool{})
		if t != nil && !h.varies(t) && types.Implements(t, types.Unalias(of).Underlying().(*types.Interface)) {
			known[sel.Sel.Pos()] = t
		}
	}
	return known
}

// varies reports whether t is another type for each instance of the generic function.
func (h *holdings) varies(t types.Type) bool {
	return h.generic && contains(t, func(t types.Type) bool {
		switch t := t.(type) {
		case *types.TypeParam:
			return true
		case *types.Named:
			o := t.Obj()
			return o.Pkg() != nil && o.Parent() != o.Pkg().Scope()
		}
		return false
	})
}

// find returns the type of what is in the interface e if that is always the same one, or nil.
// If e never gets anything, never is true.
func (h *holdings) find(e ast.Expr, seen map[*types.Var]bool) (t types.Type, never bool) {
	info := h.p.info
	for {
		e = ast.Unparen(e)
		if info.Types[e].IsNil() {
			return nil, false
		} else if t := info.TypeOf(e); !types.IsInterface(t) {
			return t, false
		}
		switch x := e.(type) {
		case *ast.CallExpr:
			if !info.Types[x.Fun].IsType() {
				return nil, false
			}
			e = x.Args[0]
			continue
		case *ast.TypeAssertExpr:
			e = x.X
			continue
		case *ast.Ident:
			if v, ok := info.ObjectOf(x).(*types.Var); ok {
				return h.variable(v, seen)
			}
		}
		return nil, false
	}
}

// variable does so for a variable.
func (h *holdings) variable(v *types.Var, seen map[*types.Var]bool) (t types.Type, never bool) {
	if v.Kind() != types.LocalVar || h.aimed[v] {
		return nil, false
	} else if seen[v] {
		return nil, true
	}
	seen[v] = true
	for _, o := range h.of[v] {
		one := o.t
		if o.e != nil {
			if h.p.info.Types[ast.Unparen(o.e)].IsNil() {
				continue
			}
			var never bool
			if one, never = h.find(o.e, seen); never {
				continue
			}
		}
		if one == nil || types.IsInterface(one) || t != nil && !sameName(t, one) {
			return nil, false
		}
		t = one
	}
	return t, t == nil
}

// sameName reports whether Go's compiler takes two types for one here. If a struct type without a
// name stands at two places in the source, it doesn't.
func sameName(a, b types.Type) bool {
	for {
		p, ok := types.Unalias(a).(*types.Pointer)
		q, both := types.Unalias(b).(*types.Pointer)
		if !ok || !both {
			break
		}
		a, b = p.Elem(), q.Elem()
	}
	if _, ok := types.Unalias(a).(*types.Named); ok {
		return types.Identical(a, b)
	}
	return types.Unalias(a) == types.Unalias(b)
}

// put notes that the variable l gets this.
func (h *holdings) put(l ast.Expr, o holding) {
	if l == nil {
		return
	}
	if id, ok := ast.Unparen(l).(*ast.Ident); ok {
		if v, ok := h.p.info.ObjectOf(id).(*types.Var); ok && types.IsInterface(v.Type()) {
			h.of[v] = append(h.of[v], o)
		}
	}
}

// putAll does so for an assignment, or for new variables.
func (h *holdings) putAll(lhs, rhs []ast.Expr) {
	switch {
	case len(lhs) == len(rhs):
		for i, l := range lhs {
			h.put(l, holding{e: rhs[i]})
		}
	case len(rhs) == 1:
		if x, ok := ast.Unparen(rhs[0]).(*ast.TypeAssertExpr); ok {
			o := holding{t: h.p.info.TypeOf(x.Type)}
			if types.IsInterface(o.t) {
				o = holding{e: x.X}
			}
			h.put(lhs[0], o)
			h.put(lhs[1], holding{})
			return
		}
		all, _ := h.p.info.TypeOf(rhs[0]).(*types.Tuple) // of a call, or of m[k] with ok
		for i, l := range lhs {
			h.put(l, holding{t: all.At(i).Type()})
		}
	}
}

// look goes through a function and notes what its variables get.
func (h *holdings) look(n ast.Node) {
	if n == nil {
		return
	}
	info := h.p.info
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.UnaryExpr:
			if id, ok := ast.Unparen(n.X).(*ast.Ident); ok && n.Op == token.AND {
				if v, ok := info.ObjectOf(id).(*types.Var); ok {
					h.aimed[v] = true
				}
			}
		case *ast.AssignStmt:
			h.putAll(n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			names := make([]ast.Expr, len(n.Names))
			for i, id := range n.Names {
				names[i] = id
			}
			h.putAll(names, n.Values)
		case *ast.RangeStmt:
			h.loop(n)
		case *ast.TypeSwitchStmt:
			if a, ok := n.Assign.(*ast.AssignStmt); ok {
				from := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr).X
				for _, c := range n.Body.List {
					if v, ok := info.Implicits[c].(*types.Var); ok {
						h.of[v] = append(h.of[v], holding{e: from})
					}
				}
			}
		// The compiler has left out what never runs by then, as far as it sees that at once.
		case *ast.BlockStmt:
			h.lookAll(n.List)
			return false
		case *ast.CaseClause:
			for _, e := range n.List {
				h.look(e)
			}
			h.lookAll(n.Body)
			return false
		case *ast.IfStmt:
			if always, left := h.decided(n.Cond); always != 0 {
				if n.Init != nil {
					h.look(n.Init)
				}
				for _, e := range left {
					h.look(e)
				}
				if always > 0 {
					h.look(n.Body)
				} else if n.Else != nil {
					h.look(n.Else)
				}
				return false
			}
		case *ast.ForStmt:
			if n.Cond == nil {
				break
			}
			if always, _ := h.decided(n.Cond); always < 0 {
				if n.Init != nil {
					h.look(n.Init)
				}
				return false
			}
		case *ast.SwitchStmt:
			if body, ok := h.chosen(n); ok {
				if n.Init != nil {
					h.look(n.Init)
				}
				h.lookAll(body)
				return false
			}
		}
		return true
	})
}

// lookAll does so for a list of statements. Those after a return, a goto or a panic are left
// out if there is no label among them.
func (h *holdings) lookAll(list []ast.Stmt) {
	labeled := func(s ast.Stmt) bool {
		_, ok := s.(*ast.LabeledStmt)
		return ok
	}
	for i, s := range list {
		if i > 0 && h.ends(list[i-1]) && !slices.ContainsFunc(list[i:], labeled) {
			return
		}
		h.look(s)
	}
}

// ends reports whether Go's compiler sees at once that nothing comes after s.
func (h *holdings) ends(s ast.Stmt) bool {
	switch s := s.(type) {
	case *ast.BranchStmt:
		return s.Tok == token.GOTO
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		x, ok := ast.Unparen(s.X).(*ast.CallExpr)
		return ok && h.p.info.Types[x.Fun].IsBuiltin() && ownName(x) == "panic"
	case *ast.IfStmt:
		always, _ := h.decided(s.Cond)
		return (always < 0 || h.ends(s.Body)) && (always > 0 || h.ends(s.Else))
	case *ast.BlockStmt:
		for _, s := range slices.Backward(s.List) {
			if _, empty := s.(*ast.EmptyStmt); !empty {
				return h.ends(s)
			}
		}
	}
	return false
}

// chosen returns what a switch does if that is always the same.
func (h *holdings) chosen(n *ast.SwitchStmt) (body []ast.Stmt, ok bool) {
	is := constant.MakeBool(true)
	if n.Tag != nil {
		if is = h.p.info.Types[n.Tag].Value; is == nil {
			return nil, false
		}
	}
	found := false
	for _, s := range n.Body.List {
		c := s.(*ast.CaseClause)
		if c.List == nil {
			body = c.Body
		}
		for _, e := range c.List {
			v := h.p.info.Types[e].Value
			if v == nil {
				return nil, false
			}
			if found = constant.Compare(is, token.EQL, v); found {
				body = c.Body
				break
			}
		}
		if found {
			break
		}
	}
	_, on := falls(body)
	return body, !on
}

// loop does so for the variables of a loop with range.
func (h *holdings) loop(n *ast.RangeStmt) {
	var key, value types.Type
	switch u := types.Unalias(h.p.info.TypeOf(n.X)).Underlying().(type) {
	case *types.Map:
		key, value = u.Key(), u.Elem()
	case *types.Signature:
		if n.Tok == token.ASSIGN { // with :=, these are the parameters of a function
			params := u.Params().At(0).Type().Underlying().(*types.Signature).Params()
			if params.Len() > 0 {
				key = params.At(0).Type()
			}
			if params.Len() > 1 {
				value = params.At(1).Type()
			}
		}
	default:
		value = elemIn(u) // nil for a text or a number
	}
	h.put(n.Key, holding{t: key})
	h.put(n.Value, holding{t: value})
}

// decided returns 1 if the condition e is always true, -1 if it is always false, and 0 if nobody
// knows, with those parts of e that the compiler leaves then.
func (h *holdings) decided(e ast.Expr) (always int, left []ast.Expr) {
	if v := h.p.info.Types[e].Value; v != nil {
		if constant.BoolVal(v) {
			return 1, nil
		}
		return -1, nil
	}
	left = []ast.Expr{e}
	x, ok := e.(*ast.BinaryExpr)
	if !ok || x.Op != token.LAND && x.Op != token.LOR {
		return 0, left
	}
	last := 1 // what decides a || b, and -1 for a && b
	if x.Op == token.LAND {
		last = -1
	}
	a, first := h.decided(x.X)
	if a == last {
		return a, first
	}
	b, second := h.decided(x.Y)
	if a != 0 || b == last {
		return b, append(first, second...)
	}
	return 0, left
}
