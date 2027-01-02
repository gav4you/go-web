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

// What can a call change? That is asked in a few places: a job of its own can't use what page code
// changes, and x.f = next() has to look for x.f again if next can put another struct into x. A
// tracker knows what each function may change, also through others that it calls, but not in which
// value. So it can only say no for sure.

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
func (o *tracker) firsts(set places) places {
	list := places{}
	for k := range set {
		if v, ok := k.(*types.Var); ok {
			k = o.b.prog.field(v)
		}
		list[k] = true
	}
	return list
}

type tracker struct {
	b      *builder
	direct map[*decl]places    // what a function changes itself
	more   map[*decl][]*decl   // what else it leads to: functions that are used as values
	all    map[*decl]places    // and what all of these change
	open   map[*types.Var]bool // variables that can be changed through a pointer, or nil for all

	// Functions that are used as values.
	local    map[*types.Var][]*ast.FuncLit // what a variable of a function is set to, with nil for anything else
	given    map[*types.Var]bool           // variables of functions that are used for something else than a call
	lits     map[*ast.FuncLit]*decl        // see literal
	takes    map[*decl][]*types.Var        // variables of other functions that a literal uses
	names    map[*decl][]*decl             // and package variables
	kinds    map[string]*decl              // all with one signature, see kind
	printers map[string]*decl              // see printer
}

func (o *tracker) pointed(v *types.Var) bool { return o.open == nil || o.open[v] }

// body is code that is looked at: a function, or the value of a variable.
type body struct {
	p    *pkg
	node ast.Node
}

// track finds out what the functions of a page can change. beside is the code of another
// program that has the same variables, see alone.
func (b *builder) track(beside ...*decl) *tracker {
	o := &tracker{b: b, direct: map[*decl]places{}, more: map[*decl][]*decl{}, all: map[*decl]places{}, open: map[*types.Var]bool{}, takes: map[*decl][]*types.Var{}, names: map[*decl][]*decl{}, kinds: map[string]*decl{},
		local: map[*types.Var][]*ast.FuncLit{}, given: map[*types.Var]bool{}, lits: map[*ast.FuncLit]*decl{}}
	for _, d := range beside {
		for _, x := range d.bodies() {
			o.pointers(x)
		}
	}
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
func (o *tracker) pointers(x body) {
	mark := func(e ast.Expr) {
		if v := root(x.p, e); v != nil {
			if o.b != nil {
				v = o.b.prog.field(v)
			}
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
func (o *tracker) locals(x body) {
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
func (o *tracker) leads(p *pkg, e ast.Expr) *decl {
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
func (o *tracker) literal(n *ast.FuncLit) *decl {
	if o.lits[n] == nil {
		o.lits[n] = &decl{}
	}
	return o.lits[n]
}

// only returns the function of the variable that e names if it has no other one, and nil for
// everything else.
func (o *tracker) only(p *pkg, e ast.Expr) *ast.FuncLit {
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
func (o *tracker) kind(t types.Type) *decl {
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
func (o *tracker) functions(d *decl, x body) {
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
		lit := &decl{}
		if n, ok := n.(*ast.FuncLit); ok {
			lit = o.literal(n)
		}
		inside := func(v *types.Var) bool { return n.Pos() <= v.Pos() && v.Pos() < n.End() }
		set := o.changes(x.p, n, inside)
		if _, loop := n.(*ast.RangeStmt); loop {
			// It can change variables of the function f around it, and nobody else sees that: Go
			// doesn't let it run after the loop.
			f := x.around(n.Pos())
			maps.DeleteFunc(set, func(k place, _ bool) bool {
				v, ok := k.(*types.Var)
				return ok && !v.IsField() && v.Parent() != v.Pkg().Scope() && x.around(v.Pos()) == f
			})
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
				if v, ok := x.p.info.Uses[m].(*types.Var); !ok || inside(v) || v.IsField() {
				} else if v.Parent() != v.Pkg().Scope() {
					o.takes[lit] = append(o.takes[lit], v)
				} else if d := o.b.byObj[o.b.prog.field(v)]; d != nil {
					o.names[lit] = append(o.names[lit], d)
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
func (o *tracker) callee(p *pkg, e ast.Expr) *decl {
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
		if quiet := o.b.quiet[ast.Unparen(e)]; writesLog(fn) {
			if fn.Signature().Recv() == nil {
				return o.printer("log.std", quiet)
			}
			return o.printer("log", quiet)
		} else if fn.Pkg().Path() == "fmt" && fn.Signature().Variadic() {
			if strings.HasPrefix(fn.Name(), "F") {
				return o.printer("fmt", quiet)
			}
			return o.printer("", quiet)
		}
		if name := fn.FullName(); (name == "errors.As" || name == "errors.AsType") && o.b.byObj[own] == nil {
			own = o.b.prog.libraryFunction("errors.find") // see finding
		}
		fn = own
	}
	return o.b.byObj[fn]
}

// printer stands for the methods that a call of fmt.Println and its relatives may call:
// those that print a value, unless it is quiet, and that of a writer, which package fmt, a logger or
// the standard one calls, or nobody.
func (o *tracker) printer(writer string, quiet bool) *decl {
	key := writer
	if quiet {
		key += " quiet"
	}
	if d := o.printers[key]; d != nil {
		return d
	}
	d := &decl{}
	var names []string
	switch writer {
	case "fmt":
		names = append(names, "fmt.write")
	case "log", "log.std":
		names = append(names, "log.line", "log.front", "log.said", "log.begin", "log.goes", "log.panics", "log.says", "log.fails")
		if std := o.b.byObj[o.b.prog.lib["log"].types.Scope().Lookup("std")]; std != nil && writer == "log.std" {
			d.refs = append(d.refs, std)
		}
	}
	if !quiet {
		names = append(names, "fmt.Errorf", "fmt.Sprintf", "fmt.format", "fmt.show", "fmt.told")
	}
	for _, n := range names {
		if f := o.b.byObj[o.b.prog.libraryFunction(n)]; f != nil {
			d.refs = append(d.refs, f)
		}
	}
	if o.printers == nil {
		o.printers = map[string]*decl{}
	}
	o.printers[key] = d
	return d
}

// reach returns what a function changes, directly or through others.
func (o *tracker) reach(d *decl) places {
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

// needs returns all functions that can run in the given ones, with those that run later, and the package
// variables that they name.
func (o *tracker) needs(roots []*decl) map[*decl]bool {
	more := maps.Clone(o.more)
	for d, list := range o.names {
		more[d] = append(slices.Clip(more[d]), list...)
	}
	return reachAny(roots, more)
}

// parts adds the fields of a struct type, and those inside them.
func (o *tracker) parts(set places, t types.Type) {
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
func (o *tracker) value(set places, t types.Type, pointed bool) {
	if owned(t) {
		o.parts(set, t)
	} else if pointed {
		set[values(t)] = true
	}
}

// elements stands for the elements of all slices, arrays, maps or channels of one type. An array
// counts as a slice if there is a slice that looks into any with the same elements. t can
// also be a pointer to an array.
func (prog *Program) elements(t types.Type) place {
	if a := arrayIn(t); a != nil {
		if prog.sliced[shape(a.Elem())] {
			t = types.NewSlice(a.Elem())
		} else {
			t = a
		}
	} else if c, ok := types.Unalias(t).Underlying().(*types.Chan); ok {
		t = types.NewChan(types.SendRecv, c.Elem())
	}
	return "elements of " + shape(types.Unalias(t).Underlying())
}

// changes returns what the code in n changes, without the functions it calls.
// Each call of a function has variables of its own, so nobody else notices what
// it does to them. If own is not nil, it tells which those are for the code
// outside of function literals, and they are left out. Those of a literal are
// the ones inside it.
func (o *tracker) changes(p *pkg, n ast.Node, own func(*types.Var) bool) places {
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
func (o *tracker) target(p *pkg, e ast.Expr, set places, own func(*types.Var) bool) {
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
func (o *tracker) builtin(p *pkg, x *ast.CallExpr) places {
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
			case "close":
				set[o.b.prog.elements(p.info.TypeOf(x.Args[0]))] = true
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
		case "runtime.receive", "runtime.received", "runtime.send", "runtime.choose", "runtime.poll":
			for _, e := range x.Args {
				if t := p.info.TypeOf(e); classOf(t) == channel {
					set[o.b.prog.elements(t)] = true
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
func (o *tracker) inside(set places, t types.Type, seen map[types.Type]bool) {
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
	case *types.Chan:
		set[o.b.prog.elements(t)] = true
		o.inside(set, u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			set[f] = true
			pointed(f.Type(), o.b.prog.aimed[o.b.prog.field(f)])
		}
	case *types.Signature:
		set[anyFunction] = true
	case *types.Interface:
		for _, m := range o.b.made {
			o.inside(set, m.t, seen)
		}
	}
}

// anyFunction is a place in which there can be any function that is used as a value.
const anyFunction = "a function"

// unknown reports whether a call goes to a function that is only known when the
// page runs.
func (o *tracker) unknown(p *pkg, x *ast.CallExpr) bool {
	tv := p.info.Types[x.Fun]
	return !tv.IsBuiltin() && !tv.IsType() && named(p, x.Fun) == nil
}

// handed returns the functions that x hands to a function without Go code, such as
// strings.FieldsFunc. That calls them.
func (o *tracker) handed(p *pkg, x *ast.CallExpr) []*decl {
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
func (o *tracker) around(p *pkg, e ast.Expr) places {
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
