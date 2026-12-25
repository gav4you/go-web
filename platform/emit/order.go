package emit

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Go leaves some orders open. In
//
//	s.Count + next(s)
//
// a compiler may read s.Count before or after the call. JavaScript always reads
// from left to right, and Go's own compiler usually reads variables after the
// calls. If next changes s.Count, both are right and they differ. checkOrder
// refuses such code, so that page code can't behave in two ways.
//
// The check knows what every function may change, but not which value it is
// changed in. It can refuse code that would be fine. A variable solves it.

// A place is something that can be read and changed: a variable, a field of a
// struct type, or the elements of a type of slice, array or map.
type place any

// places is a set of them.
type places map[place]bool

func (p places) add(q places) {
	for k := range q {
		p[k] = true
	}
}

type order struct {
	b      *builder
	direct map[*decl]places    // what a function changes itself
	all    map[*decl]places    // and what the functions it uses change
	values places              // what functions that are used as values change
	open   map[*types.Var]bool // variables that can be changed through a pointer
}

// body is code that is checked: a function, or the value of a variable.
type body struct {
	p    *pkg
	node ast.Node
}

func (b *builder) checkOrder() {
	o := &order{b: b, direct: map[*decl]places{}, all: map[*decl]places{}, values: places{}, open: map[*types.Var]bool{}}
	var bodies []body
	for _, d := range b.decls {
		switch {
		case d.kind == funcDecl && d.src != nil:
			bodies = append(bodies, body{d.pkg, d.src.Body})
		case d.kind == startDecl && d.pkg != nil:
			for _, i := range d.pkg.info.InitOrder {
				bodies = append(bodies, body{d.pkg, i.Rhs})
			}
			for _, src := range d.pkg.inits {
				bodies = append(bodies, body{d.pkg, src.Body})
			}
		}
	}
	for _, x := range bodies {
		o.pointers(x)
	}
	for _, d := range b.decls {
		if d.kind == funcDecl && d.src != nil {
			o.direct[d] = o.changes(d.pkg, d.src.Body)
		}
	}
	for _, x := range bodies {
		o.functions(x)
	}
	for _, x := range bodies {
		o.check(x.p, x.node)
	}
}

// pointers finds the variables that something points to.
func (o *order) pointers(x body) {
	mark := func(e ast.Expr) {
		if v := root(x.p, e); v != nil {
			o.open[v] = true
		}
	}
	ast.Inspect(x.node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				mark(n.X)
			}
		case *ast.SelectorExpr:
			if onPointer(x.p, n) {
				mark(n.X)
			}
		}
		return true
	})
}

// onPointer reports whether x.X.Sel is a method that gets a pointer to x.X,
// which is not a pointer itself.
func onPointer(p *pkg, x *ast.SelectorExpr) bool {
	s := p.info.Selections[x]
	if s == nil || s.Kind() != types.MethodVal {
		return false
	}
	_, already := types.Unalias(s.Recv()).Underlying().(*types.Pointer)
	recv := s.Obj().(*types.Func).Signature().Recv()
	_, wants := types.Unalias(recv.Type()).(*types.Pointer)
	return wants && !already
}

// root returns the variable that holds e, if e is a variable or a part of one
// that is reached without a pointer, slice or map.
func root(p *pkg, e ast.Expr) *types.Var {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := p.info.ObjectOf(x).(*types.Var)
		return v
	case *ast.SelectorExpr:
		s := p.info.Selections[x]
		if s == nil {
			v, _ := p.info.Uses[x.Sel].(*types.Var)
			return v
		}
		if s.Kind() == types.FieldVal && !s.Indirect() {
			return root(p, x.X)
		}
	case *ast.IndexExpr:
		if _, ok := types.Unalias(p.info.TypeOf(x.X)).Underlying().(*types.Array); ok {
			return root(p, x.X)
		}
	}
	return nil
}

// functions records what functions change that are stored or handed on.
func (o *order) functions(x body) {
	calls := map[ast.Expr]bool{}
	ast.Inspect(x.node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			calls[ast.Unparen(n.Fun)] = true
		case *ast.FuncLit:
			o.values.add(o.changes(x.p, n.Body))
			ast.Inspect(n.Body, func(m ast.Node) bool {
				if call, ok := m.(*ast.CallExpr); ok {
					if d := o.callee(x.p, call.Fun); d != nil {
						o.values.add(o.reach(d))
					}
				}
				return true
			})
		case *ast.Ident, *ast.SelectorExpr:
			e := n.(ast.Expr)
			if d := o.callee(x.p, e); d != nil && !calls[e] {
				o.values.add(o.reach(d))
			}
			if s, ok := n.(*ast.SelectorExpr); ok {
				calls[s.Sel] = true // it was looked at as a part of s
			}
		}
		return true
	})
}

// callee returns the page function that e names, or nil.
func (o *order) callee(p *pkg, e ast.Expr) *decl {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		if fn, ok := p.info.Uses[x].(*types.Func); ok {
			return o.b.byObj[fn]
		}
	case *ast.SelectorExpr:
		if fn, ok := p.info.Uses[x.Sel].(*types.Func); ok {
			return o.b.byObj[fn]
		}
	}
	return nil
}

// reach returns what a function changes, directly or through others.
func (o *order) reach(d *decl) places {
	if set := o.all[d]; set != nil {
		return set
	}
	set := places{}
	for x := range reach([]*decl{d}) {
		set.add(o.direct[x])
	}
	o.all[d] = set
	return set
}

// parts adds the fields of a struct type, and those inside them.
func parts(set places, t types.Type) {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Struct:
		for i := range u.NumFields() {
			set[u.Field(i)] = true
			parts(set, u.Field(i).Type())
		}
	case *types.Array:
		set[elements(t)] = true
		parts(set, u.Elem())
	}
}

// elements stands for the elements of all slices, arrays or maps of one type.
func elements(t types.Type) place {
	return "elements of " + types.TypeString(types.Unalias(t).Underlying(), nil)
}

// changes returns what the code in n changes, without the functions it calls.
func (o *order) changes(p *pkg, n ast.Node) places {
	set := places{}
	target := func(e ast.Expr) {
		if e == nil || blank(e) {
			return
		}
		e = ast.Unparen(e)
		if v := root(p, e); v != nil {
			set[v] = true
			if !o.open[v] {
				return
			}
		}
		switch x := e.(type) {
		case *ast.SelectorExpr:
			if s := p.info.Selections[x]; s != nil {
				set[s.Obj()] = true
			}
		case *ast.IndexExpr:
			set[elements(p.info.TypeOf(x.X))] = true
		}
		parts(set, p.info.TypeOf(e))
	}
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if x.Tok != token.DEFINE || p.info.Defs[l.(*ast.Ident)] == nil {
					target(l)
				}
			}
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				target(x.Key)
				target(x.Value)
			}
		case *ast.IncDecStmt:
			target(x.X)
		case *ast.CallExpr:
			set.add(o.builtin(p, x))
		}
		return true
	})
	return set
}

// builtin returns what a call to a built-in or library function changes.
func (o *order) builtin(p *pkg, x *ast.CallExpr) places {
	set := places{}
	if p.info.Types[x.Fun].IsBuiltin() {
		if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
			switch id.Name {
			case "append", "copy", "delete", "clear":
				t := p.info.TypeOf(x.Args[0])
				set[elements(t)] = true
				if s, ok := types.Unalias(t).Underlying().(*types.Slice); ok {
					parts(set, s.Elem())
				}
			}
		}
		return set
	}
	if s, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
		if fn, ok := p.info.Uses[s.Sel].(*types.Func); ok && fn.FullName() == "encoding/json.Unmarshal" {
			o.filled(set, p.info.TypeOf(x.Args[1]), map[types.Type]bool{})
		}
	}
	return set
}

// filled adds everything that reading JSON into a t can change.
func (o *order) filled(set places, t types.Type, seen map[types.Type]bool) {
	if seen[t] {
		return
	}
	seen[t] = true
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Pointer:
		o.filled(set, u.Elem(), seen)
	case *types.Slice:
		set[elements(t)] = true
		o.filled(set, u.Elem(), seen)
	case *types.Array:
		set[elements(t)] = true
		o.filled(set, u.Elem(), seen)
	case *types.Map:
		set[elements(t)] = true
		o.filled(set, u.Elem(), seen)
	case *types.Struct:
		for i := range u.NumFields() {
			set[u.Field(i)] = true
			o.filled(set, u.Field(i).Type(), seen)
		}
	}
}

// called returns what the calls inside e change, and the first of them.
func (o *order) called(p *pkg, e ast.Node) (places, *ast.CallExpr) {
	set := places{}
	var first *ast.CallExpr
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false // it runs later
		case *ast.CallExpr:
			if p.info.Types[x.Fun].IsType() {
				return true
			}
			if first == nil {
				first = x
			}
			set.add(o.builtin(p, x))
			if d := o.callee(p, x.Fun); d != nil {
				set.add(o.reach(d))
			} else if o.value(p, x) {
				set.add(o.values)
			}
		}
		return true
	})
	// Reading JSON can change a variable through its address.
	if len(set) > 0 {
		ast.Inspect(e, func(n ast.Node) bool {
			if x, ok := n.(*ast.UnaryExpr); ok && x.Op == token.AND {
				if v := root(p, x.X); v != nil {
					set[v] = true
				}
			}
			return true
		})
	}
	return set, first
}

// value reports whether a call goes to a function that is only known when the
// page runs.
func (o *order) value(p *pkg, x *ast.CallExpr) bool {
	if tv := p.info.Types[x.Fun]; tv.IsBuiltin() || tv.IsType() {
		return false
	}
	var fn types.Object
	switch f := ast.Unparen(x.Fun).(type) {
	case *ast.Ident:
		fn = p.info.Uses[f]
	case *ast.SelectorExpr:
		fn = p.info.Uses[f.Sel]
	case *ast.FuncLit:
		return true
	}
	_, static := fn.(*types.Func)
	return !static
}

// check looks for reads to the left of a call that changes what is read.
func (o *order) check(p *pkg, n ast.Node) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			var list []operand
			if x.Tok != token.DEFINE {
				for _, l := range x.Lhs {
					list = append(list, targets(p, l, x.Tok != token.ASSIGN)...)
				}
			}
			o.sequence(p, append(list, whole(x.Rhs)...))
		case *ast.ValueSpec:
			o.sequence(p, whole(x.Values))
		case *ast.ReturnStmt:
			o.sequence(p, whole(x.Results))
		case *ast.BinaryExpr:
			if x.Op != token.LAND && x.Op != token.LOR {
				o.sequence(p, whole([]ast.Expr{x.X, x.Y}))
			}
		case *ast.CallExpr:
			var list []operand
			if s, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && p.info.Selections[s] != nil && !o.value(p, x) {
				list = append(list, operand{s.X, onPointer(p, s)})
			} else if o.value(p, x) {
				list = append(list, operand{x.Fun, false})
			}
			o.sequence(p, append(list, whole(x.Args)...))
		case *ast.IndexExpr:
			o.sequence(p, whole([]ast.Expr{x.X, x.Index}))
		case *ast.SliceExpr:
			o.sequence(p, whole([]ast.Expr{x.X, x.Low, x.High}))
		case *ast.CompositeLit:
			var list []ast.Expr
			for _, e := range x.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if _, ok := types.Unalias(p.info.TypeOf(x)).Underlying().(*types.Map); ok {
						list = append(list, kv.Key)
					}
					e = kv.Value
				}
				list = append(list, e)
			}
			o.sequence(p, whole(list))
		}
		return true
	})
}

// operand is an expression whose value is read, or only the way to it.
type operand struct {
	e    ast.Expr
	only bool // only its address
}

func whole(list []ast.Expr) []operand {
	var out []operand
	for _, e := range list {
		if e != nil {
			out = append(out, operand{e, false})
		}
	}
	return out
}

// targets returns what is read to find the place that l names. An operation
// such as += reads the place itself, too.
func targets(p *pkg, l ast.Expr, itself bool) []operand {
	if itself {
		return []operand{{l, false}}
	}
	switch x := ast.Unparen(l).(type) {
	case *ast.SelectorExpr:
		if p.info.Selections[x] != nil {
			return []operand{{x.X, !p.info.Selections[x].Indirect()}}
		}
	case *ast.StarExpr:
		return []operand{{x.X, false}}
	case *ast.IndexExpr:
		_, array := types.Unalias(p.info.TypeOf(x.X)).Underlying().(*types.Array)
		return []operand{{x.X, array}, {x.Index, false}}
	}
	return nil
}

func (o *order) sequence(p *pkg, list []operand) {
	for i, x := range list {
		var reads places
		for _, later := range list[i+1:] {
			changed, call := o.called(p, later.e)
			if len(changed) == 0 {
				continue
			}
			if reads == nil {
				reads = places{}
				if x.only {
					o.way(p, x.e, reads)
				} else {
					o.reads(p, x.e, reads)
				}
			}
			for r := range reads {
				if changed[r] {
					o.b.fail(x.e.Pos(), "page code can't use this value next to the call on line %d, which can change it: Go doesn't say which comes first, so put one of them in a variable", o.b.prog.position(call.Pos()).Line)
					break
				}
			}
		}
	}
}

// reads adds what is read by e, except for what is finished before its value is
// known: the arguments of a call and the sides of && and ||.
func (o *order) reads(p *pkg, e ast.Expr, set places) {
	if tv := p.info.Types[e]; tv.Value != nil || tv.IsType() || tv.IsNil() {
		return
	}
	switch x := e.(type) {
	case *ast.ParenExpr:
		o.reads(p, x.X, set)
	case *ast.Ident, *ast.SelectorExpr, *ast.StarExpr, *ast.IndexExpr:
		o.way(p, e, set)
		if v := root(p, e); v != nil {
			set[v] = true
			if !o.open[v] {
				return
			}
		}
		if s, ok := e.(*ast.SelectorExpr); ok && p.info.Selections[s] != nil {
			if p.info.Selections[s].Kind() != types.FieldVal {
				if !onPointer(p, s) {
					o.reads(p, s.X, set) // a method value keeps a copy
				}
				return
			}
			set[p.info.Selections[s].Obj()] = true
		}
		if i, ok := e.(*ast.IndexExpr); ok {
			set[elements(p.info.TypeOf(i.X))] = true
		}
		// The value of a struct or array is all of its parts.
		if t := p.info.TypeOf(e); t != nil && owned(t) {
			parts(set, t)
		}
	case *ast.SliceExpr:
		o.reads(p, x.X, set)
		for _, i := range []ast.Expr{x.Low, x.High} {
			if i != nil {
				o.reads(p, i, set)
			}
		}
	case *ast.UnaryExpr:
		if x.Op != token.AND {
			o.reads(p, x.X, set)
		} else if lit, ok := ast.Unparen(x.X).(*ast.CompositeLit); ok {
			o.reads(p, lit, set)
		} else {
			o.way(p, x.X, set)
		}
	case *ast.BinaryExpr:
		if x.Op != token.LAND && x.Op != token.LOR {
			o.reads(p, x.X, set)
			o.reads(p, x.Y, set)
		}
	case *ast.CompositeLit:
		for _, e := range x.Elts {
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				e = kv.Value
			}
			o.reads(p, e, set)
		}
	case *ast.CallExpr:
		if p.info.Types[x.Fun].IsType() {
			o.reads(p, x.Args[0], set)
		} else if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && p.info.Types[x.Fun].IsBuiltin() && (id.Name == "len" || id.Name == "min" || id.Name == "max") {
			for _, a := range x.Args {
				o.reads(p, a, set)
			}
			if _, ok := types.Unalias(p.info.TypeOf(x.Args[0])).Underlying().(*types.Map); ok {
				set[elements(p.info.TypeOf(x.Args[0]))] = true
			}
		}
	}
}

// way adds what is read to find the place of e: pointers, slices, maps and
// indexes on the way, but not e itself.
func (o *order) way(p *pkg, e ast.Expr, set places) {
	switch x := ast.Unparen(e).(type) {
	case *ast.StarExpr:
		o.reads(p, x.X, set)
	case *ast.SelectorExpr:
		s := p.info.Selections[x]
		if s == nil {
			return
		}
		// Embedded pointers are read on the way, too.
		t := s.Recv()
		for _, i := range s.Index()[:len(s.Index())-1] {
			if ptr, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
				t = ptr.Elem()
			}
			f := types.Unalias(t).Underlying().(*types.Struct).Field(i)
			if _, ok := types.Unalias(f.Type()).Underlying().(*types.Pointer); ok {
				set[f] = true
			}
			t = f.Type()
		}
		if _, ok := types.Unalias(s.Recv()).Underlying().(*types.Pointer); ok {
			o.reads(p, x.X, set)
		} else {
			o.way(p, x.X, set)
		}
	case *ast.IndexExpr:
		if _, ok := types.Unalias(p.info.TypeOf(x.X)).Underlying().(*types.Array); ok {
			o.way(p, x.X, set)
		} else {
			o.reads(p, x.X, set)
		}
		o.reads(p, x.Index, set)
	case *ast.CallExpr, *ast.CompositeLit:
		o.reads(p, x.(ast.Expr), set)
	}
}
