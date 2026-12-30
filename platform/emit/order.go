package emit

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"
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
//
// Go also leaves open which of two packages starts first when neither imports
// the other. starts refuses start-up code for which that would matter.

// A place is something that can be read and changed: a variable, a field of a
// struct type, the elements of a type of slice, array or map, or all values of a type
// that something points to.
type place any

// places is a set of them.
type places map[place]bool

func (p places) add(q places) {
	for k := range q {
		p[k] = true
	}
}

// meets reports whether the sets have something in common.
func (p places) meets(q places) bool {
	for k := range p {
		if q[k] {
			return true
		}
	}
	return false
}

// firsts returns the same places with only one of those that are the same field of
// the same struct type, see Program.nameless.
func (o *order) firsts(set places) places {
	list := places{}
	for k := range set {
		if v, ok := k.(*types.Var); ok && o.b.prog.first[v] != nil {
			k = o.b.prog.first[v]
		}
		list[k] = true
	}
	return list
}

// fresh is a variable of the function f that the body of a loop over a function in f
// changes. A call from f doesn't change it: while such a body runs, Go doesn't let it run
// again, and after its loop neither. If the call leads to f, that has variables of its own.
type fresh struct {
	v *types.Var
	f ast.Node
}

type order struct {
	b      *builder
	now    body                // what check looks at
	direct map[*decl]places    // what a function changes itself
	more   map[*decl][]*decl   // what else it leads to: functions that are used as values
	all    map[*decl]places    // and what all of these change
	open   map[*types.Var]bool // variables that can be changed through a pointer, or nil for all

	// Functions that are used as values.
	local    map[*types.Var][]*ast.FuncLit // what a variable of a function is set to, with nil for anything else
	given    map[*types.Var]bool           // variables of functions that are used for something else than a call
	lits     map[*ast.FuncLit]*decl        // see literal
	literals []body                        // those without a name
	outer    map[*types.Var]bool           // variables that they use, but don't declare
	named    []*decl                       // the others, and the functions that literals call
	kinds    map[string]*decl              // all with one signature, see kind
	methods  places                        // what all methods change that are called through interfaces
	printers map[[2]bool]*decl             // see printer
}

func (o *order) pointed(v *types.Var) bool { return o.open == nil || o.open[v] }

// body is code that is checked: a function, or the value of a variable.
type body struct {
	p    *pkg
	node ast.Node
}

func (b *builder) checkOrder(parts []*decl) *order {
	o := &order{b: b, direct: map[*decl]places{}, more: map[*decl][]*decl{}, all: map[*decl]places{}, methods: places{}, open: map[*types.Var]bool{}, outer: map[*types.Var]bool{}, kinds: map[string]*decl{},
		local: map[*types.Var][]*ast.FuncLit{}, given: map[*types.Var]bool{}, lits: map[*ast.FuncLit]*decl{}}
	for _, d := range b.decls {
		for _, x := range d.bodies() {
			o.pointers(x)
			o.locals(x)
		}
	}
	for _, d := range b.decls {
		o.direct[d] = places{}
		for _, x := range d.bodies() {
			o.direct[d].add(o.changes(x.p, x.node, func(v *types.Var) bool { return v.Parent() != v.Pkg().Scope() }))
		}
	}
	for _, d := range b.decls {
		for _, x := range d.bodies() {
			o.functions(d, x)
		}
	}
	for _, w := range b.wishes {
		o.methods.add(o.reach(w))
	}
	for _, d := range b.decls {
		done := b.looksAt(d)
		for _, x := range d.bodies() {
			o.now = x
			o.check(x.p, x.node)
		}
		done()
	}
	o.starts(parts)
	return o
}

// bodies returns the Go code of d.
func (d *decl) bodies() []body {
	var list []body
	switch {
	case d.src != nil:
		if d.src.Body != nil { // it was refused otherwise
			list = append(list, body{d.pkg, d.src.Body})
		}
	case d.init != nil:
		list = append(list, body{d.pkg, d.init})
	case d.kind == startDecl && d.pkg != nil:
		for _, e := range d.values {
			list = append(list, body{d.pkg, e})
		}
		for _, src := range d.pkg.inits {
			list = append(list, body{d.pkg, src.Body})
		}
	}
	return list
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
		case *ast.SliceExpr:
			if classOf(x.p.info.TypeOf(n.X)) == array {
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

// locals finds the functions that variables are set to, and the variables of which only
// calls make use.
func (o *order) locals(x body) {
	calls := map[*ast.Ident]bool{}
	set := func(e, value ast.Expr) {
		if id, ok := e.(*ast.Ident); ok {
			calls[id] = true
			if v, ok := x.p.info.ObjectOf(id).(*types.Var); ok {
				lit, _ := ast.Unparen(value).(*ast.FuncLit)
				if _, born := x.p.info.Defs[id]; !born && o.local[v] == nil {
					lit = nil // a parameter has a value from outside, too
				}
				o.local[v] = append(o.local[v], lit)
			}
		}
	}
	ast.Inspect(x.node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, l := range n.Lhs {
				var value ast.Expr
				if len(n.Lhs) == len(n.Rhs) {
					value = n.Rhs[i]
				}
				set(l, value)
			}
		case *ast.RangeStmt:
			set(n.Key, nil)
			set(n.Value, nil)
		case *ast.ValueSpec:
			for i, id := range n.Names {
				if len(n.Values) == 0 {
					if v, ok := x.p.info.Defs[id].(*types.Var); ok { // and not a constant that repeats the one before it
						o.local[v] = []*ast.FuncLit{} // a call fails until there is another value
					}
				} else if len(n.Values) == len(n.Names) {
					set(id, n.Values[i])
				} else {
					set(id, nil)
				}
			}
		case *ast.CallExpr:
			if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
				calls[id] = true
			}
		case *ast.Ident:
			if v, ok := x.p.info.Uses[n].(*types.Var); ok && !calls[n] {
				o.given[v] = true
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

// leads stands for the functions that a call of the value e can go to. Of a variable that
// has only one, that is this one.
func (o *order) leads(p *pkg, e ast.Expr) *decl {
	switch x := ast.Unparen(e).(type) {
	case *ast.FuncLit:
		return o.literal(x)
	case *ast.Ident:
		if lit := o.only(p, x); lit != nil {
			return o.literal(lit)
		}
	}
	return o.kind(p.info.TypeOf(e))
}

// literal stands for a function without a name.
func (o *order) literal(n *ast.FuncLit) *decl {
	if o.lits[n] == nil {
		o.lits[n] = &decl{}
	}
	return o.lits[n]
}

// only returns the function of the variable that e names if it has no other one, and nil for
// everything else.
func (o *order) only(p *pkg, e ast.Expr) *ast.FuncLit {
	if id, ok := ast.Unparen(e).(*ast.Ident); ok {
		if v, ok := p.info.ObjectOf(id).(*types.Var); ok && !o.pointed(v) {
			if list := o.local[v]; len(list) == 1 {
				return list[0]
			}
		}
	}
	return nil
}

// kind stands for all functions with the signature of t that are used as values. A
// call of a value can only go to one of them.
func (o *order) kind(t types.Type) *decl {
	sig := types.Unalias(t).Underlying().(*types.Signature)
	key := fmt.Sprint(sig.Variadic())
	for _, l := range []*types.Tuple{sig.Params(), sig.Results()} {
		key += ";"
		for v := range l.Variables() {
			if t := o.b.prog.canon(v.Type()); o.b.prog.doubled(t) {
				key += "library," // the type checker takes some of these for others that are the same here
			} else {
				key += o.b.typeKey(t) + ","
			}
		}
	}
	if o.kinds[key] == nil {
		o.kinds[key] = &decl{}
	}
	return o.kinds[key]
}

// functions finds the functions that the code of d stores or hands on, and those that
// it calls without knowing which.
func (o *order) functions(d *decl, x body) {
	calls := map[ast.Expr]bool{}
	// here says that a function is called where it stands, or by the name of a variable that
	// is used for nothing else. Nobody else can call it.
	here := map[*ast.FuncLit]bool{}
	bound := func(id ast.Expr) {
		if lit := o.only(x.p, id); lit != nil && !o.given[x.p.info.ObjectOf(id.(*ast.Ident)).(*types.Var)] {
			here[lit] = true
		}
	}
	// literal looks at a function without a name, of type t.
	literal := func(n ast.Node, code *ast.BlockStmt, t types.Type) {
		o.literals = append(o.literals, body{x.p, code})
		lit := &decl{}
		if n, ok := n.(*ast.FuncLit); ok {
			lit = o.literal(n)
		}
		inside := func(v *types.Var) bool { return n.Pos() <= v.Pos() && v.Pos() < n.End() }
		set := o.changes(x.p, n, inside)
		if _, loop := n.(*ast.RangeStmt); loop {
			f := x.around(n.Pos())
			for k := range set {
				if v, ok := k.(*types.Var); ok && !v.IsField() && v.Parent() != v.Pkg().Scope() && x.around(v.Pos()) == f {
					delete(set, v)
					set[fresh{v, f}] = true
				}
			}
		}
		o.direct[lit] = set
		if n, ok := n.(*ast.FuncLit); !ok || !here[n] {
			k := o.kind(t)
			o.more[k] = append(o.more[k], lit)
		}
		ast.Inspect(code, func(m ast.Node) bool {
			switch m := m.(type) {
			case *ast.CallExpr:
				if d := o.b.forCall[m]; d != nil {
					o.more[lit] = append(o.more[lit], d)
				}
				if d := o.callee(x.p, m.Fun); d != nil {
					o.named = append(o.named, d)
					o.more[lit] = append(o.more[lit], d)
				} else if o.unknown(x.p, m) {
					o.more[lit] = append(o.more[lit], o.leads(x.p, m.Fun))
				} else {
					o.more[lit] = append(o.more[lit], o.handed(x.p, m)...)
				}
			case *ast.RangeStmt:
				if t := x.p.info.TypeOf(m.X); classOf(t) == function {
					o.more[lit] = append(o.more[lit], o.kind(t))
				}
			case *ast.Ident:
				if v, ok := x.p.info.Uses[m].(*types.Var); ok && !inside(v) {
					o.outer[v] = true
				}
			}
			return true
		})
	}
	ast.Inspect(x.node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				for _, l := range n.Lhs {
					bound(l)
				}
			}
		case *ast.ValueSpec:
			for _, id := range n.Names {
				bound(id)
			}
		case *ast.CallExpr:
			calls[ast.Unparen(n.Fun)] = true
			if lit, ok := ast.Unparen(n.Fun).(*ast.FuncLit); ok {
				here[lit] = true
			}
			if o.unknown(x.p, n) {
				o.more[d] = append(o.more[d], o.leads(x.p, n.Fun))
			} else {
				o.more[d] = append(o.more[d], o.handed(x.p, n)...)
			}
		case *ast.RangeStmt:
			// The loop calls the function, and that calls the body of the loop.
			if t := x.p.info.TypeOf(n.X); classOf(t) == function {
				o.more[d] = append(o.more[d], o.kind(t))
				literal(n, n.Body, yields(t))
			}
		case *ast.FuncLit:
			literal(n, n.Body, x.p.info.TypeOf(n))
		case *ast.Ident, *ast.SelectorExpr:
			e := n.(ast.Expr)
			if d := o.callee(x.p, e); d != nil && !calls[e] {
				o.named = append(o.named, d)
				k := o.kind(x.p.info.TypeOf(e))
				o.more[k] = append(o.more[k], d)
			}
			if s, ok := n.(*ast.SelectorExpr); ok {
				calls[s.Sel] = true // it was looked at as a part of s
			}
		}
		return true
	})
}

// around returns the innermost function of x that the code at pos belongs to.
func (x body) around(pos token.Pos) ast.Node {
	in := x.node
	ast.Inspect(x.node, func(n ast.Node) bool {
		if n == nil || pos < n.Pos() || n.End() <= pos {
			return false
		}
		if lit, ok := n.(*ast.FuncLit); ok {
			in = lit
		}
		return true
	})
	return in
}

// named returns the function or method that e names, or nil.
func named(p *pkg, e ast.Expr) *types.Func {
	fn, _ := p.info.Uses[nameIn(e)].(*types.Func)
	return fn
}

// callee returns the function that e names, or nil if it is none that the page has.
// For a method of an interface that is the wish, which stands for the methods of all
// types.
func (o *order) callee(p *pkg, e ast.Expr) *decl {
	fn := named(p, e)
	if fn == nil {
		return nil
	}
	if through(p, e) != nil {
		if i := slices.IndexFunc(o.b.wishes, func(w *decl) bool { return w.wish.method != nil && o.b.sameMethod(w.wish.method, fn) }); i >= 0 {
			return o.b.wishes[i]
		}
		return nil
	}
	if own := o.b.prog.callee(p, e); own != nil {
		if fn.Pkg().Path() == "fmt" && fn.Signature().Variadic() {
			return o.printer(strings.HasPrefix(fn.Name(), "F"), o.b.quiet[ast.Unparen(e)])
		}
		if name := fn.FullName(); (name == "errors.As" || name == "errors.AsType") && o.b.byObj[own] == nil {
			own = o.b.prog.libraryFunction("errors.find") // see finding
		}
		fn = own
	}
	return o.b.byObj[fn]
}

// printer stands for the methods that a call of fmt.Println and its relatives may call:
// those that print a value, unless it is quiet, and that of a writer.
func (o *order) printer(writer, quiet bool) *decl {
	key := [2]bool{writer, quiet}
	if d := o.printers[key]; d != nil {
		return d
	}
	d := &decl{}
	var names []string
	if writer {
		names = append(names, "write")
	}
	if !quiet {
		names = append(names, "Errorf", "Sprintf", "format", "show", "told")
	}
	for _, n := range names {
		if f := o.b.byObj[o.b.prog.libraryFunction("fmt."+n)]; f != nil {
			d.refs = append(d.refs, f)
		}
	}
	if o.printers == nil {
		o.printers = map[[2]bool]*decl{}
	}
	o.printers[key] = d
	return d
}

// reach returns what a function changes, directly or through others.
func (o *order) reach(d *decl) places {
	if set := o.all[d]; set != nil {
		return set
	}
	set := places{}
	for x := range reachAny([]*decl{d}, o.more) {
		set.add(o.direct[x])
	}
	o.all[d] = set
	return set
}

// parts adds the fields of a struct type, and those inside them.
func (o *order) parts(set places, t types.Type) {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Struct:
		for f := range u.Fields() {
			set[f] = true
			o.value(set, f.Type(), o.b.prog.aimed[o.b.prog.field(f)])
		}
	case *types.Array:
		set[o.b.prog.elements(t)] = true
		o.value(set, u.Elem(), o.b.prog.aimed[anElement(u.Elem())])
	}
}

// value adds what belongs to a value of type t: the parts of a struct or an array, and all
// values of other types that pointers lead to, if one of them may lead to this value.
func (o *order) value(set places, t types.Type, pointed bool) {
	if owned(t) {
		o.parts(set, t)
	} else if pointed {
		set[values(t)] = true
	}
}

// elements stands for the elements of all slices, arrays or maps of one type. An array
// counts as a slice if there is a slice that looks into any with the same elements. t can
// also be a pointer to an array.
func (prog *Program) elements(t types.Type) place {
	if a := arrayIn(t); a != nil {
		if prog.sliced[types.TypeString(a.Elem(), nil)] {
			t = types.NewSlice(a.Elem())
		} else {
			t = a
		}
	}
	return "elements of " + types.TypeString(types.Unalias(t).Underlying(), nil)
}

// changes returns what the code in n changes, without the functions it calls.
// Each call of a function has variables of its own, so nobody else notices what
// it does to them. If own is not nil, it tells which those are for the code
// outside of function literals, and they are left out. Those of a literal are
// the ones inside it.
func (o *order) changes(p *pkg, n ast.Node, own func(*types.Var) bool) places {
	set := places{}
	target := func(e ast.Expr) { o.target(p, e, set, own) }
	heads := map[ast.Node]bool{} // v := x.(type)
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			if own != nil {
				set.add(o.changes(p, x.Body, func(v *types.Var) bool { return x.Pos() <= v.Pos() && v.Pos() < x.End() }))
				return false
			}
		case *ast.TypeSwitchStmt:
			heads[x.Assign] = true // its variable is new in each case
		case *ast.AssignStmt:
			if heads[x] {
				break
			}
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

// target adds what changes when something is assigned to e.
func (o *order) target(p *pkg, e ast.Expr, set places, own func(*types.Var) bool) {
	if e == nil || blank(e) {
		return
	}
	e = ast.Unparen(e)
	if v := root(p, e); v != nil {
		if own != nil && own(v) {
			return
		}
		set[v] = true
		if !o.pointed(v) {
			return
		}
	}
	switch x := e.(type) {
	case *ast.SelectorExpr:
		if s := p.info.Selections[x]; s != nil {
			set[s.Obj()] = true
		}
	case *ast.IndexExpr:
		set[o.b.prog.elements(p.info.TypeOf(x.X))] = true
	}
	o.value(set, p.info.TypeOf(e), o.b.prog.pointedTo(p, e))
}

// builtin returns what a call to a built-in or library function without Go code changes. Of
// the latter, only the ones below change something that the page has. For those that call
// methods of the page, see callee.
func (o *order) builtin(p *pkg, x *ast.CallExpr) places {
	set := places{}
	if p.info.Types[x.Fun].IsBuiltin() {
		if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
			switch id.Name {
			case "append", "copy", "delete", "clear":
				t := p.info.TypeOf(x.Args[0])
				set[o.b.prog.elements(t)] = true
				switch u := types.Unalias(t).Underlying().(type) {
				case *types.Slice:
					o.value(set, u.Elem(), o.b.prog.aimed[anElement(u.Elem())])
				case *types.Map:
					o.parts(set, u.Elem()) // those of a missing element are zero
				}
			}
		}
		return set
	}
	if fn := named(p, x.Fun); fn != nil {
		switch fn.FullName() {
		case "encoding/json.Unmarshal", "encoding/json.unmarshalBytes", "encoding/json.unmarshal", "(*encoding/json.Decoder).Decode":
			// It can change all that the pointer leads to. The arguments can also be the results
			// of another function.
			for _, e := range x.Args {
				t := p.info.TypeOf(e)
				if list, ok := t.(*types.Tuple); ok {
					t = list.At(list.Len() - 1).Type()
				}
				if c := classOf(t); c == pointer || c == dynamic {
					o.inside(set, t, map[types.Type]bool{})
				}
			}
		case "errors.As":
			o.target(p, o.b.prog.simpleAs(p, x), set, nil)
		case "crypto/rand.random", "fmt.Append", "fmt.Appendf", "fmt.Appendln", "slices.sortIntegers", "slices.sortTexts":
			if t := p.info.TypeOf(x.Args[0]); classOf(t) == slice { // and not nil
				set[o.b.prog.elements(t)] = true
				o.value(set, elemOf(t), o.b.prog.aimed[anElement(elemOf(t))])
			}
		case "sort.swapper": // a slice that is in an interface
			for _, d := range o.b.made {
				if classOf(d.t) == slice {
					set[o.b.prog.elements(d.t)] = true
					o.value(set, elemOf(d.t), o.b.prog.aimed[anElement(elemOf(d.t))])
				}
			}
		case "errors.reach": // with a pointer that is in an interface
			for _, d := range o.b.made {
				if classOf(d.t) == pointer && isError(pointee(d.t)) {
					o.value(set, pointee(d.t), true)
				}
			}
		}
	}
	return set
}

// inside adds everything that can be found in a value of type t, also behind
// its pointers.
func (o *order) inside(set places, t types.Type, seen map[types.Type]bool) {
	if seen[t] {
		return
	}
	seen[t] = true
	// a value of type t that something may point to
	pointed := func(t types.Type, yes bool) {
		if yes && !owned(t) {
			set[values(t)] = true
		}
		o.inside(set, t, seen)
	}
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Pointer:
		pointed(u.Elem(), true)
	case *types.Slice:
		set[o.b.prog.elements(t)] = true
		pointed(u.Elem(), o.b.prog.aimed[anElement(u.Elem())])
	case *types.Array:
		set[o.b.prog.elements(t)] = true
		pointed(u.Elem(), o.b.prog.aimed[anElement(u.Elem())])
	case *types.Map:
		set[o.b.prog.elements(t)] = true
		o.inside(set, u.Key(), seen)
		o.inside(set, u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			set[f] = true
			pointed(f.Type(), o.b.prog.aimed[o.b.prog.field(f)])
		}
	case *types.Signature:
		set[anyFunction] = true
	case *types.Interface:
		set[anyMethod] = true
		for _, m := range o.b.made {
			o.inside(set, m.t, seen)
		}
	}
}

// anyFunction is a place in which there can be any function that is used as a
// value, and anyMethod one with a value whose methods an interface can call.
const (
	anyFunction = "a function"
	anyMethod   = "a method"
)

// called returns what the calls inside e change, and the first of them.
func (o *order) called(p *pkg, e ast.Node) (places, *ast.CallExpr) {
	set := places{}
	var first *ast.CallExpr
	var args []ast.Expr
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false // it runs later
		case *ast.CallExpr:
			if p.info.Types[x.Fun].IsType() {
				return true
			}
			args = append(args, x.Args...)
			if first == nil {
				first = x
			}
			set.add(o.builtin(p, x))
			if d := o.b.forCall[x]; d != nil {
				set.add(o.reach(d))
			}
			if d := o.callee(p, x.Fun); d != nil {
				set.add(o.reach(d))
			} else if o.unknown(p, x) {
				set.add(o.reach(o.leads(p, x.Fun)))
			} else {
				for _, d := range o.handed(p, x) {
					set.add(o.reach(d))
				}
			}
		}
		return true
	})
	for k := range set {
		if v, ok := k.(fresh); ok && o.now.around(e.Pos()) != v.f {
			set[v.v] = true
		}
	}
	// A call can change a variable through its address.
	if len(set) > 0 {
		for _, a := range args {
			ast.Inspect(a, func(n ast.Node) bool {
				if x, ok := n.(*ast.UnaryExpr); ok && x.Op == token.AND {
					if v := root(p, x.X); v != nil {
						set[v] = true
					}
				}
				return true
			})
		}
	}
	return set, first
}

// unknown reports whether a call goes to a function that is only known when the
// page runs.
func (o *order) unknown(p *pkg, x *ast.CallExpr) bool {
	tv := p.info.Types[x.Fun]
	return !tv.IsBuiltin() && !tv.IsType() && named(p, x.Fun) == nil
}

// handed returns the functions that x hands to a function without Go code, such as
// strings.FieldsFunc. That calls them.
func (o *order) handed(p *pkg, x *ast.CallExpr) []*decl {
	if named(p, x.Fun) == nil || o.callee(p, x.Fun) != nil {
		return nil
	}
	var list []*decl
	for _, a := range x.Args {
		if classOf(p.info.TypeOf(a)) == function {
			list = append(list, o.leads(p, a))
		}
	}
	return list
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
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				var list []operand
				for _, l := range []ast.Expr{x.Key, x.Value} {
					if l == nil {
						continue
					}
					if classOf(p.info.TypeOf(x.X)) == function { // one after the other
						o.sequence(p, targets(p, l, false))
						continue
					}
					list = append(list, targets(p, l, false)...)
				}
				o.sequence(p, list)
			}
		case *ast.BinaryExpr:
			if x.Op != token.LAND && x.Op != token.LOR {
				o.sequence(p, whole([]ast.Expr{x.X, x.Y}))
			}
		case *ast.CallExpr:
			var list []operand
			if s, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && p.info.Selections[s] != nil && !o.unknown(p, x) {
				list = append(list, operand{s, onPointer(p, s)})
			} else if o.unknown(p, x) {
				list = append(list, operand{x.Fun, false})
			}
			o.sequence(p, append(list, whole(x.Args)...))
		case *ast.IndexExpr:
			o.sequence(p, whole([]ast.Expr{x.X, x.Index}))
		case *ast.SliceExpr:
			o.sequence(p, whole([]ast.Expr{x.X, x.Low, x.High, x.Max}))
		case *ast.CompositeLit:
			var list []ast.Expr
			_, keys := p.literal(x).(*types.Map)
			for _, e := range x.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if keys {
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

// sequence looks at operands of which Go doesn't say when their values are read.
func (o *order) sequence(p *pkg, list []operand) {
	later := map[place]*ast.CallExpr{} // what is changed further right, and the next call that does it
	for _, x := range slices.Backward(list) {
		if len(later) > 0 {
			reads := places{}
			if x.only {
				o.way(p, x.e, reads)
			} else {
				o.reads(p, x.e, reads)
			}
			var next *ast.CallExpr
			for r := range o.firsts(reads) {
				if call := later[r]; call != nil && (next == nil || call.Pos() < next.Pos()) {
					next = call
				}
			}
			if next != nil {
				o.b.fail(x.e.Pos(), "page code can't use this value next to the call on line %d, which can change it: Go doesn't say which comes first, so put one of them in a variable", o.b.prog.position(next.Pos()).Line)
			}
		}
		changed, call := o.called(p, x.e)
		for c := range o.firsts(changed) {
			later[c] = call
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
	case *ast.TypeAssertExpr:
		o.reads(p, x.X, set) // nobody can change what is in an interface
	case *ast.Ident, *ast.SelectorExpr, *ast.StarExpr, *ast.IndexExpr:
		o.way(p, e, set)
		if v := root(p, e); v != nil {
			set[v] = true
			if !o.pointed(v) {
				return
			}
		} else if given(p, e) {
			return
		}
		if s, ok := e.(*ast.SelectorExpr); ok && p.info.Selections[s] != nil {
			if sel := p.info.Selections[s]; sel.Kind() != types.FieldVal {
				if !onPointer(p, s) {
					o.reads(p, s.X, set)
				}
				// A method of a value gets a copy of all that a pointer leads to.
				recv := sel.Obj().(*types.Func).Signature().Recv().Type()
				_, wants := types.Unalias(recv).(*types.Pointer)
				_, has := types.Unalias(sel.Recv()).Underlying().(*types.Pointer)
				if !wants && (has || len(embedded(sel)) > 0) {
					for _, f := range between(sel) {
						set[f] = true
					}
					o.value(set, recv, true)
				}
				return
			}
			set[p.info.Selections[s].Obj()] = true
		}
		if i, ok := e.(*ast.IndexExpr); ok {
			set[o.b.prog.elements(p.info.TypeOf(i.X))] = true
		}
		// The value of a struct or array is all of its parts.
		if t := p.info.TypeOf(e); t != nil {
			o.value(set, t, o.b.prog.pointedTo(p, e))
		}
	case *ast.SliceExpr:
		if classOf(p.info.TypeOf(x.X)) == array { // only its address
			o.way(p, x.X, set)
		} else {
			o.reads(p, x.X, set)
		}
		for _, i := range []ast.Expr{x.Low, x.High, x.Max} {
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
		_, keys := p.literal(x).(*types.Map)
		for _, e := range x.Elts {
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				if keys {
					o.reads(p, kv.Key, set)
				}
				e = kv.Value
			}
			o.reads(p, e, set)
		}
	case *ast.CallExpr:
		if p.info.Types[x.Fun].IsType() {
			o.reads(p, x.Args[0], set)
			if t := p.info.TypeOf(x.Args[0]); classOf(t) == slice {
				set[o.b.prog.elements(t)] = true // a text gets all of them, and an array
				o.value(set, elemIn(t), o.b.prog.aimed[anElement(elemIn(t))])
			}
		} else if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && p.info.Types[x.Fun].IsBuiltin() && (id.Name == "len" || id.Name == "min" || id.Name == "max") {
			for _, a := range x.Args {
				o.reads(p, a, set)
			}
			if _, ok := types.Unalias(p.info.TypeOf(x.Args[0])).Underlying().(*types.Map); ok {
				set[o.b.prog.elements(p.info.TypeOf(x.Args[0]))] = true
			}
		}
	}
}

// given reports whether e belongs to a struct or array that a call has just
// given back. Nobody else can change it then.
func given(p *pkg, e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		return !p.info.Types[x.Fun].IsType()
	case *ast.TypeAssertExpr:
		return true
	case *ast.SelectorExpr:
		s := p.info.Selections[x]
		return s != nil && s.Kind() == types.FieldVal && !s.Indirect() && given(p, x.X)
	case *ast.IndexExpr:
		_, ok := types.Unalias(p.info.TypeOf(x.X)).Underlying().(*types.Array)
		return ok && given(p, x.X)
	}
	return false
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
		if ptrs := embedded(s); len(ptrs) > 0 {
			set.add(ptrs)
			if v := root(p, x.X); v != nil {
				set[v] = true // they are parts of it
			}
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
	case *ast.CallExpr, *ast.CompositeLit, *ast.TypeAssertExpr:
		o.reads(p, x, set)
	}
}

// embedded returns the embedded pointers that a selection goes through.
func embedded(s *types.Selection) places {
	set := places{}
	for _, f := range between(s) {
		if _, ok := types.Unalias(f.Type()).Underlying().(*types.Pointer); ok {
			set[f] = true
		}
	}
	return set
}

// between returns the embedded fields that a selection goes through.
func between(s *types.Selection) []*types.Var {
	var list []*types.Var
	t := s.Recv()
	for _, i := range s.Index()[:len(s.Index())-1] {
		if ptr, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
			t = ptr.Elem()
		}
		f := types.Unalias(t).Underlying().(*types.Struct).Field(i)
		list = append(list, f)
		t = f.Type()
	}
	return list
}

// around returns the structs and arrays that the place e is a part of. In Go,
// nothing is read to find it there. But JavaScript has to read them, and a value
// that replaces one of them is another object.
func (o *order) around(p *pkg, e ast.Expr) places {
	set := places{}
	for {
		var in ast.Expr
		switch x := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			if s := p.info.Selections[x]; s != nil {
				for _, f := range between(s) {
					set[f] = true
				}
				in = x.X
			}
		case *ast.IndexExpr:
			in = x.X
		}
		if in == nil || !owned(p.info.TypeOf(in)) {
			return set
		}
		switch x := ast.Unparen(in).(type) {
		case *ast.Ident:
			set[p.info.ObjectOf(x)] = true
		case *ast.SelectorExpr:
			set[p.info.ObjectOf(x.Sel)] = true
		case *ast.IndexExpr:
			set[o.b.prog.elements(p.info.TypeOf(x.X))] = true
		}
		e = in
	}
}

// starts looks for two packages of which neither imports the other, and whose
// start-up code gets to the same thing and changes it. Which of them Go starts
// first follows from the names of all packages in the program, and from what
// the compiler could compute before.
func (o *order) starts(parts []*decl) {
	of := map[*pkg]*decl{}
	for _, d := range parts {
		of[d.pkg] = d
	}

	// uses returns the package variables that start-up code gets to. A variable of
	// a package may hold what that package got from others when it started. Two packages
	// can lead to each other this way, because a call through an interface can go to a
	// method of any package.
	used := map[*decl]map[*decl]bool{}
	uses := func(d *decl) map[*decl]bool {
		if used[d] == nil {
			set, seen := map[*decl]bool{}, map[*decl]bool{d: true}
			for todo := []*decl{d}; len(todo) > 0; todo = todo[1:] {
				for v := range reachAny(todo[:1], nil) {
					if v.kind != varDecl {
						continue
					}
					set[v] = true
					if s := of[v.pkg]; s != nil && !seen[s] {
						seen[s] = true
						todo = append(todo, s)
					}
				}
			}
			used[d] = set
		}
		return used[d]
	}

	// holds returns what code can get to through a variable.
	held := map[*decl]places{}
	holds := func(v *decl) places {
		if held[v] == nil {
			set := places{v.v: true}
			o.value(set, v.v.Type(), o.b.prog.boxed(v.v))
			o.inside(set, v.v.Type(), map[types.Type]bool{})
			if set[anyFunction] || set[anyMethod] {
				o.functionsUse(set)
			}
			held[v] = o.firsts(set)
		}
		return held[v]
	}

	values := places{} // what all functions change that are used as values
	for _, k := range o.kinds {
		values.add(o.reach(k))
	}
	changed := map[*decl]places{}
	for _, d := range parts {
		changed[d] = maps.Clone(o.reach(d))
		for v := range uses(d) {
			if holds(v)[anyFunction] {
				changed[d].add(values)
			}
			if holds(v)[anyMethod] {
				changed[d].add(o.methods)
			}
		}
		changed[d] = o.firsts(changed[d])
	}

	prog := o.b.prog
	for i, x := range parts {
		for _, y := range parts[i+1:] {
			if imports(prog, y.pkg, x.pkg) {
				continue
			}
			// What only one of the packages imports can't be known to the other.
			both := func(v *decl) bool { return imports(prog, x.pkg, v.pkg) && imports(prog, y.pkg, v.pkg) }
			open := func(v, w *decl) bool {
				for k := range holds(v) {
					local, ok := k.(*types.Var)
					if ok && (local.Pkg() == x.pkg.types || local.Pkg() == y.pkg.types) && !local.IsField() {
						continue
					}
					if holds(w)[k] && (changed[x][k] || changed[y][k]) {
						return true
					}
				}
				return false
			}
			const settle = "neither imports the other, so the order is not certain. An import in one of them settles it"
			mine, theirs := ordered(uses(x)), ordered(uses(y))
			if i := slices.IndexFunc(mine, func(v *decl) bool { return uses(y)[v] && both(v) && open(v, v) }); i >= 0 {
				o.b.fail(mine[i].pos, "page code can't use %s in the start-up code of both %s and %s, because one of them changes it: %s", mine[i].v.Name(), x.pkg.path, y.pkg.path, settle)
				continue
			}
			for _, v := range mine {
				if i := slices.IndexFunc(theirs, func(w *decl) bool { return both(v) && both(w) && open(v, w) }); i >= 0 {
					o.b.fail(v.pos, "page code can't use %s in the start-up code of %s and %s in that of %s, because one of them changes what can be the same in both: %s", v.v.Name(), x.pkg.path, theirs[i].v.Name(), y.pkg.path, settle)
					break
				}
			}
		}
	}
}

// functionsUse adds what functions get to that are used as values, and methods that
// interfaces call.
func (o *order) functionsUse(set places) {
	list := slices.Clone(o.literals)
	for d := range reachAny(append(slices.Clip(o.named), o.b.wishes...), nil) {
		list = append(list, d.bodies()...)
	}
	seen := map[types.Type]bool{}
	for _, x := range list {
		ast.Inspect(x.node, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := x.p.info.Uses[id].(*types.Var); ok && (o.outer[v] || v.IsField() || v.Parent() == v.Pkg().Scope()) {
					set[v] = true
				}
			}
			if e, ok := n.(ast.Expr); ok {
				if t := x.p.info.TypeOf(e); t != nil {
					o.inside(set, t, seen)
				}
			}
			return true
		})
	}
}
