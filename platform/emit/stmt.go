package emit

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// Statements are written one per line with tabs in front. The short form of a
// module leaves both out, so every statement ends with a semicolon or a brace.

func (f *fn) margin() string { return "\n" + strings.Repeat("\t", f.indent) }

func (f *fn) line(s string) { f.out.WriteString(f.margin() + f.here() + s) }

// declaration translates a function or method. self is what others call.
func (f *fn) declaration(src *ast.FuncDecl, self *types.Func) string {
	f.flows = append(f.flows, self)
	sig := f.p.info.Defs[src.Name].(*types.Func).Signature()
	ast.Inspect(src.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			f.closures = true
		}
		return !f.closures
	})
	recv := ""
	if src.Recv != nil {
		if bad := f.b.prog.badType(sig.Recv().Type()); bad != "" {
			f.b.fail(src.Recv.Pos(), "page code can't use %s", bad)
		}
		recv = f.param(sig.Recv())
	}
	params := f.enter(sig, src.Type, src.Body)
	if recv != "" && params != "" {
		recv += ","
	}
	f.block(src.Body.List)
	f.leave()
	body := "(" + recv + params + "){" + f.out.String() + "\n}"
	if f.b.pauses(self) {
		return "function*" + f.ref(f.d) + running(body)
	}
	return "function " + f.ref(f.d) + body
}

// param returns the name of a parameter.
func (f *fn) param(v *types.Var) string {
	if v.Name() == "" || v.Name() == "_" {
		return f.temp()
	}
	return f.given(v)
}

// given returns the name of a variable that comes as a parameter. If something points to
// it, the body has to make the object for its value first.
func (f *fn) given(v *types.Var) string {
	if f.b.prog.boxed(v) {
		f.first = append(f.first, f.name(v)+"="+put(f.name(v), v.Type()).s)
	}
	return f.name(v)
}

// begin writes what the parameters need at the beginning of a body.
func (f *fn) begin() {
	for _, code := range f.first {
		f.line(code + ";")
	}
	f.first = nil
}

// enter starts the body of a function and returns its parameters.
func (f *fn) enter(sig *types.Signature, ft *ast.FuncType, body *ast.BlockStmt) string {
	var params []string
	for i := range sig.Params().Len() {
		v := sig.Params().At(i)
		if bad := f.b.prog.badType(v.Type()); bad != "" {
			f.b.fail(v.Pos(), "page code can't use %s", bad)
		}
		params = append(params, f.param(v))
	}
	var named []*types.Var
	f.spares, f.begins = append(f.spares, nil), append(f.begins, f.out.Len())
	f.indent++
	f.begin()
	for i := range sig.Results().Len() {
		v := sig.Results().At(i)
		if bad := f.b.prog.badType(v.Type()); bad != "" {
			f.b.fail(v.Pos(), "page code can't use %s", bad)
			continue
		}
		if v.Name() != "" {
			named = append(named, v)
			f.line(f.let(v, f.b.zero(f.d, v.Type())) + ";")
		}
	}
	f.sigs = append(f.sigs, sig)
	f.starts = append(f.starts, ft.Pos())
	f.around = append(f.around, nil)
	f.named = append(f.named, named)
	if caught := f.open(sig, body); caught != "" {
		params = append(params, caught)
	}
	f.halt()
	return strings.Join(params, ",")
}

func (f *fn) leave() {
	f.close()
	f.spared()
	f.indent--
	f.sigs = f.sigs[:len(f.sigs)-1]
	f.starts = f.starts[:len(f.starts)-1]
	f.around = f.around[:len(f.around)-1]
	f.named = f.named[:len(f.named)-1]
}

// braces writes a block after head, such as "if(x)".
func (f *fn) braces(head string, list []ast.Stmt) {
	f.out.WriteString(head + "{")
	f.indent++
	f.block(list)
	f.indent--
	f.line("}")
}

func (f *fn) stmt(s ast.Stmt) {
	defer func(at token.Pos) { f.at = at }(f.at)
	f.at = s.Pos()
	switch x := s.(type) {
	case *ast.EmptyStmt:
	case *ast.BlockStmt:
		f.block(x.List) // every variable has a name of its own, so no braces
	case *ast.DeclStmt:
		f.declare(x.Decl.(*ast.GenDecl))
	case *ast.ExprStmt:
		f.lines(f.before(x.X))
		f.unused = ast.Unparen(x.X)
		f.line(f.start(f.expr(x.X).s) + ";")
	case *ast.AssignStmt:
		f.at = x.TokPos
		for _, code := range f.assign(x) {
			f.line(f.start(code) + ";")
		}
	case *ast.IncDecStmt:
		f.at = x.TokPos
		for _, code := range f.incDec(x) {
			f.line(f.start(code) + ";")
		}
	case *ast.ReturnStmt:
		f.ret(x)
	case *ast.IfStmt:
		if yes, known := f.fact(x.Cond); known {
			if yes {
				f.braces("", x.Body.List)
			} else if x.Else != nil {
				f.stmt(x.Else)
			}
			return
		}
		if x.Init != nil {
			f.initStmt(x.Init)
		}
		f.lines(f.before(x.Cond))
		f.line("")
		f.ifStmt(x)
	case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
		label := ""
		if f.needsName(s) {
			label = f.temp() + ":"
		}
		f.looped(s, label)
	case *ast.LabeledStmt:
		switch x.Stmt.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
			label := ""
			if o := f.p.info.Defs[x.Label]; o != nil { // nothing can jump to _
				label = f.name(o) + ":"
			}
			f.looped(x.Stmt, label)
		default:
			f.stmt(x.Stmt) // a goto may lead here, see block
		}
	case *ast.BranchStmt:
		f.branch(x)
	case *ast.DeferStmt:
		f.deferStmt(x)
	case *ast.GoStmt:
		f.goStmt(x)
	default:
		f.unsupported(x, "this statement (%T)", s)
	}
}

// looped translates a loop or a switch. label is its name with a colon, or "".
func (f *fn) looped(s ast.Stmt, label string) {
	switch x := s.(type) {
	case *ast.ForStmt:
		f.forStmt(x, label)
	case *ast.RangeStmt:
		f.rangeStmt(x, label)
	case *ast.SwitchStmt:
		f.switchStmt(x, label)
	case *ast.TypeSwitchStmt:
		f.typeSwitch(x, label)
	}
}

// start puts brackets around code that would mean something else at the start
// of a statement.
func (f *fn) start(code string) string {
	if c := bare(code); strings.HasPrefix(c, "{") || strings.HasPrefix(c, "function") {
		return "(" + code + ")"
	}
	return code
}

func (f *fn) declare(d *ast.GenDecl) {
	if d.Tok != token.VAR {
		return // constants are written where they are used, and types not at all
	}
	for _, s := range d.Specs {
		s := s.(*ast.ValueSpec)
		var lhs []ast.Expr
		for _, n := range s.Names {
			lhs = append(lhs, n)
		}
		if len(s.Values) > 0 {
			for _, code := range f.define(lhs, s.Values) {
				f.line(code + ";")
			}
			continue
		}
		for _, n := range s.Names {
			v, _ := f.p.info.Defs[n].(*types.Var)
			if n.Name == "_" || v == nil {
				continue
			}
			if bad := f.b.prog.badType(v.Type()); bad != "" {
				f.unsupported(n, "%s", bad)
				continue
			}
			f.line(f.let(v, f.b.zero(f.d, v.Type())) + ";")
		}
	}
}

// target returns the variable that e names, or nil.
func (f *fn) target(e ast.Expr) *types.Var {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if x, qualified := ast.Unparen(e).(*ast.SelectorExpr); qualified && f.p.info.Selections[x] == nil {
		id, ok = x.Sel, true // a variable of another package
	}
	if !ok {
		return nil
	}
	if v, ok := f.p.info.Defs[id].(*types.Var); ok {
		return v
	}
	v, _ := f.p.info.Uses[id].(*types.Var)
	return v
}

func blank(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && id.Name == "_"
}

func (f *fn) assign(x *ast.AssignStmt) []string {
	switch x.Tok {
	case token.DEFINE:
		return f.define(x.Lhs, x.Rhs)
	case token.ASSIGN:
	default:
		return f.update(x, x.Lhs[0], assignOps[x.Tok], x.Rhs[0])
	}
	if len(x.Rhs) == 1 && len(x.Lhs) > 1 {
		return f.unpack(x.Lhs, x.Rhs[0], false)
	}
	if len(x.Lhs) == 1 {
		return f.assignOne(x.Lhs[0], x.Rhs[0])
	}
	return f.pairs(x.Lhs, x.Rhs)
}

// pairs translates l1, l2 = r1, r2, also with := in the place of =. Go's compiler does all
// calls first. Then it keeps what one of these assignments could change for a later one, and
// does them one after the other. So with two indices that are out of range, page code has to
// do the same to stop at the same one. See ascompatee in Go's
// cmd/compile/internal/walk/assign.go.
func (f *fn) pairs(lhs, rhs []ast.Expr) []string {
	var right []part
	fresh := make([]*types.Var, len(lhs)) // variables that are new
	all := true
	for i, l := range lhs {
		o := part{e: rhs[i]}
		if !blank(l) {
			o.to = f.typeOf(l)
			if id, ok := l.(*ast.Ident); ok {
				fresh[i], _ = f.p.info.Defs[id].(*types.Var)
			}
			if fresh[i] == nil {
				all = false
			} else if bad := f.b.prog.badType(fresh[i].Type()); bad != "" {
				f.unsupported(rhs[i], "%s", bad)
				return nil
			}
		}
		right = append(right, o)
	}
	if all {
		// Nobody can see one of them before all have their values.
		code := f.ahead(false, func(t *turns) { t.together(lhs, right) })
		for i, l := range lhs {
			if fresh[i] != nil && !blank(l) {
				code = append(code, f.let(fresh[i], f.value(rhs[i], fresh[i].Type())))
			} else {
				code = append(code, f.assignOne(l, rhs[i])...)
			}
		}
		return code
	}
	code := f.ahead(true, func(t *turns) {
		for _, l := range lhs {
			t.earlyPlace(l)
		}
		each(right, t.early)
		for _, l := range lhs {
			t.readPlace(l)
		}
		each(right, t.read)
	})
	kept := make([]string, len(rhs)) // the names of values that are ready
	var before written
	for i, l := range lhs {
		if i > 0 {
			code = append(code, f.hold(l, before.alters)...)
			if !before.alters(f, rhs[i]) {
			} else if blank(l) {
				code = append(code, f.assignOne(l, rhs[i])...)
				kept[i] = "_"
			} else {
				kept[i] = f.temp()
				code = append(code, f.rest(right[i])...)
				code = append(code, "let "+kept[i]+"="+f.value(rhs[i], f.typeOf(l)))
			}
		}
		f.wrote(l, &before)
	}
	for i, l := range lhs {
		switch {
		case kept[i] == "_":
		case fresh[i] != nil && !blank(l):
			if kept[i] == "" {
				code = append(code, f.rest(right[i])...)
				kept[i] = f.value(rhs[i], fresh[i].Type())
			}
			code = append(code, f.let(fresh[i], kept[i]))
		case kept[i] == "":
			if f.entry(l) && f.acting(rhs[i]) {
				code = append(code, f.insert(l)...)
			}
			code = append(code, f.assignOne(l, rhs[i])...)
		default:
			code = append(code, f.putIn(l, kept[i])...)
		}
	}
	return code
}

// putIn returns the statements that put a value that is ready into l.
func (f *fn) putIn(l ast.Expr, value string) []string {
	return append(f.ahead(false, func(t *turns) { t.assign(l, nil) }), f.put(l, value))
}

// written says what the first parts of an assignment have changed.
type written struct {
	names  []*types.Var // variables that nothing else leads to
	memory bool         // anything else
	result bool         // a result that a deferred call can see
}

// outer reports whether v belongs to a function around the current one, or around the body of
// a loop over a function. For Go's compiler, such a variable is always in memory, unless the
// function is called where it stands: then it gets the variable as a parameter.
func (f *fn) outer(v *types.Var) bool {
	n := len(f.starts)
	return n > 0 && v.Pos() < f.starts[n-1]
}

// wrote adds what an assignment to l changes.
func (f *fn) wrote(l ast.Expr, w *written) {
	if blank(l) {
		return
	}
	for {
		switch x := ast.Unparen(l).(type) {
		case *ast.SelectorExpr:
			if s := f.p.info.Selections[x]; s != nil && classOf(s.Recv()) != pointer {
				l = x.X
				continue
			}
		case *ast.IndexExpr:
			if classOf(f.typeOf(x.X)) == array {
				l = x.X
				continue
			}
		case *ast.Ident:
			w.add(f, f.target(x))
			return
		}
		w.memory = true
		return
	}
}

// add adds an assignment to the variable v.
func (w *written) add(f *fn, v *types.Var) {
	outer := f.outer(v)
	if n := len(f.sigs) - 1; n >= 0 && !outer && f.end().list != "" && slices.Contains(slices.Collect(f.sigs[n].Results().Variables()), v) {
		w.result = true
	}
	if outer || f.exposed(v) {
		w.memory = true
	} else {
		w.names = append(w.names, v)
	}
}

// affects reports whether Go's compiler thinks that what is written could change e. It
// doesn't look closely: everything that isn't in a variable could be changed by a write to
// anything else that isn't in one. done has the parts of e that have their values already.
func (w *written) affects(f *fn, e ast.Expr, done map[ast.Expr]bool) bool {
	return w.result && f.acting(e) || w.reaches(f, e, done, func(v *types.Var) bool { return f.outer(v) || f.exposed(v) })
}

// alters reports whether e has to get its value before that is written. If nothing in e can
// fail, that is only so if it really can change.
func (w *written) alters(f *fn, e ast.Expr) bool {
	return f.acting(e) && w.affects(f, e, nil) || w.reaches(f, e, nil, f.exposed)
}

// reaches looks for something in e that could change, where memory says which variables are
// in memory.
func (w *written) reaches(f *fn, e ast.Expr, done map[ast.Expr]bool, memory func(v *types.Var) bool) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		x, ok := n.(ast.Expr)
		if !ok || found {
			return !found
		}
		if v := f.p.info.Types[x]; v.IsType() || v.Value != nil || f.kept[x] != "" || done[x] {
			return false
		}
		reads := true // from memory
		switch x := x.(type) {
		case *ast.Ident:
			v, _ := f.p.info.Uses[x].(*types.Var)
			found = v != nil && slices.Contains(w.names, v)
			reads = v != nil && !v.IsField() && memory(v)
		case *ast.ParenExpr, *ast.TypeAssertExpr:
			reads = false
		case *ast.SelectorExpr:
			s := f.p.info.Selections[x]
			reads = s != nil && (s.Kind() != types.FieldVal || s.Indirect())
		case *ast.UnaryExpr:
			reads = x.Op == token.AND || x.Op == token.NOT
		case *ast.BinaryExpr:
			switch x.Op {
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			default:
				reads = classOf(f.typeOf(x)) == text
			}
		case *ast.CallExpr:
			if !f.p.info.Types[x.Fun].IsType() {
				break
			}
			from, to := f.typeOf(x.Args[0]), f.typeOf(x)
			numbers := func(t types.Type) bool { c := classOf(t); return c == integer || c == floating || c == imaginary }
			reads = !(numbers(to) && numbers(from) || types.IsInterface(to) || types.Identical(types.Unalias(from).Underlying(), types.Unalias(to).Underlying()))
		}
		found = found || reads && w.memory
		return !found
	})
	return found
}

// hold prepares an assignment to l. Go finds all places on the left side before it changes
// the first one, so what leads to l is evaluated and kept if an earlier part of the
// assignment can change it. alters knows what these parts alter. It is nil for an assignment
// that reads its left side, too: there all is kept that must not be evaluated twice.
func (f *fn) hold(l ast.Expr, alters func(f *fn, e ast.Expr) bool) []string {
	var code []string
	f.leads(l, alters, func(e ast.Expr) {
		code = append(code, f.before(e)...)
		t, value := f.typeOf(e), ""
		copies := alters != nil && owned(t) // the key of a map
		if copies {
			value = f.value(e, t)
		} else {
			value = f.expr(e).at(precAssign)
		}
		name := f.temp()
		code = append(code, "let "+name+"="+value)
		f.keepAs(e, name)
		f.copied[e] = copies
	})
	return code
}

// explicit writes x.A.b for x.b, where A is the name of what is embedded in x and has b.
func (p *pkg) explicit(x *ast.SelectorExpr) {
	of := p.info.Selections[x]
	find := func(x *ast.SelectorExpr, v types.Object) {
		s, ok := types.LookupSelection(p.info.TypeOf(x.X), true, v.Pkg(), v.Name())
		if !ok {
			panic("emit: no field " + v.Name())
		}
		p.info.Selections[x] = &s
	}
	for _, v := range between(of) {
		in := &ast.SelectorExpr{X: x.X, Sel: &ast.Ident{NamePos: x.Sel.NamePos, Name: v.Name()}}
		find(in, v)
		tv := p.info.Types[x]
		tv.Type = v.Type()
		p.info.Types[in] = tv
		p.info.Uses[in.Sel] = v
		x.X = in
	}
	find(x, of.Obj())
}

// leads calls keep for all that hold has to keep, in the order in which it is evaluated.
func (f *fn) leads(l ast.Expr, alters func(f *fn, e ast.Expr) bool, found func(e ast.Expr)) {
	keep := func(e ast.Expr) {
		if f.inner(e) != nil && (f.hasCall(e) || alters == nil && !f.steady(e) || alters != nil && alters(f, e)) {
			found(e)
		}
	}
	// place reports whether l belongs to a struct or array that nobody else has, such
	// as the result of a call. Only a pointer in it can lead to a place.
	var place, within func(l ast.Expr) bool
	place = func(l ast.Expr) bool {
		if l = f.inner(l); l == nil {
			return false
		}
		switch x := l.(type) {
		case *ast.Ident:
			return false
		case *ast.StarExpr:
			keep(x.X)
			return false
		case *ast.SelectorExpr:
			s := f.p.info.Selections[x]
			if s == nil {
				return false // a variable of another package
			}
			ptr := func(v *types.Var) bool { return classOf(v.Type()) == pointer }
			if alters != nil && slices.ContainsFunc(between(s), ptr) {
				f.p.explicit(x) // so that the pointer can be kept
				s = f.p.info.Selections[x]
			}
			own := false
			if classOf(s.Recv()) == pointer {
				keep(x.X)
			} else {
				own = within(x.X)
			}
			// What is behind a pointer can belong to others.
			return own && !slices.ContainsFunc(between(s), ptr)
		case *ast.IndexExpr:
			own := false
			if classOf(f.typeOf(x.X)) != array {
				keep(x.X)
			} else if alters == nil {
				own = within(x.X)
			} else { // the last index first
				keep(x.Index)
				return within(x.X)
			}
			keep(x.Index)
			return own
		case *ast.CallExpr:
			if f.p.info.Types[x.Fun].IsType() {
				return within(x.Args[0])
			}
		}
		keep(l)
		return true
	}
	within = func(e ast.Expr) bool {
		if x, ok := ast.Unparen(e).(*ast.IndexExpr); ok && classOf(f.typeOf(x.X)) == table {
			keep(x)
			return true
		}
		return place(e)
	}
	place(l)
}

// entry reports whether l is an entry of a map.
func (f *fn) entry(l ast.Expr) bool {
	x, ok := ast.Unparen(l).(*ast.IndexExpr)
	return ok && classOf(f.typeOf(x.X)) == table
}

// insert returns the statements that put the key of the entry l into its map, for an
// assignment that Go's compiler does in this way: it has the place before it has the value.
func (f *fn) insert(l ast.Expr) []string {
	code := f.ahead(false, func(t *turns) {
		list := t.operands(ast.Unparen(l))
		each(list, t.walk)
		each(list, t.late)
		each(list, t.read)
	})
	if f.singly(l) {
		name := f.temp()
		f.entries[ast.Unparen(l)] = name
		return append(code, "let "+name+"="+f.use("$entry")+"("+f.spotted(l)+")")
	}
	code = append(code, f.hold(l, nil)...)
	return append(code, f.put(l, f.expr(l).at(precAssign)))
}

func (f *fn) assignOne(l, r ast.Expr) []string {
	var code []string
	if blank(l) {
		// Even without a call, reading a value can fail.
		code = f.ahead(false, func(t *turns) { t.assign(l, r) })
		if f.p.info.Types[r].Value != nil {
			return code
		}
		switch x := f.inner(r).(type) {
		case nil:
			f.expr(r) // it is ready, and nobody needs it
			return code
		case *ast.Ident:
			return code
		case *ast.StarExpr:
			return append(code, f.value(r, f.typeOf(r)))
		case *ast.CallExpr:
			// A conversion of a struct does nothing by itself, also if what it converts is
			// behind a nil pointer. A copy reads it.
			if t := f.typeOf(r); f.p.info.Types[x.Fun].IsType() && owned(t) {
				return append(code, f.start(f.value(r, t)))
			}
		}
		return append(code, f.start(f.expr(r).s))
	}
	if v := f.target(l); v != nil && v.Kind() == types.ResultVar {
		if x := f.halfway(v, r); x != nil {
			code = f.ahead(true, func(t *turns) {
				t.early(part{e: r})
				t.read(part{e: r})
			})
			return append(code, f.fill(f.local(v), x)...)
		}
	}
	t := f.typeOf(l)
	if f.replaces(l, r) {
		code = f.ahead(true, func(t *turns) {
			right := part{e: r, to: t.typeOf(l)}
			t.earlyPlace(l)
			t.early(right)
			t.readPlace(l)
			t.read(right)
		})
	}
	code = append(code, f.ahead(false, func(t *turns) { t.assign(l, r) })...)
	if f.inPlace(l, t) {
		return append(code, f.put(l, f.expr(r).at(precAssign))) // the helper copies what has to be copied
	}
	if x := (&turns{f: f}).grown(l, r); x != nil && len(x.Args) > 1 && f.singly(l) {
		list, rest := f.appended(x)
		return append(code, f.upon(l, list, func(old, x js) string { return f.use("$append") + "(" + old.s + "," + x.s + rest + ")" }))
	}
	return append(code, f.put(l, f.value(r, t), r))
}

// replaces reports whether a call in r may replace a struct or array that l is a
// part of. JavaScript must not look for l before that. Any function of a page may
// do it.
func (f *fn) replaces(l, r ast.Expr) bool {
	o := &tracker{b: f.b}
	in := o.firsts(o.around(f.p, l))
	if len(in) == 0 {
		return false
	}
	found := false
	ast.Inspect(r, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && f.kept[e] != "" {
			return false
		}
		if x, ok := n.(*ast.CallExpr); ok {
			fun, fn := f.p.info.Types[x.Fun], named(f.p, x.Fun)
			known := fun.IsType() || fun.IsBuiltin() || fn != nil && f.b.prog.standard(fn.Pkg()) && !f.b.prog.callsBack(fn)
			found = found || !known || o.firsts(o.builtin(f.p, x)).meets(in)
		}
		_, literal := n.(*ast.FuncLit)
		return !found && !literal
	})
	return found
}

// inPlace reports whether assigning to l has to change an existing object,
// because something else may point to it.
func (f *fn) inPlace(l ast.Expr, t types.Type) bool {
	switch x := ast.Unparen(l).(type) {
	case *ast.StarExpr:
		return owned(t)
	case *ast.IndexExpr:
		return classOf(f.typeOf(x.X)) != table && f.b.pointed(t)
	}
	return f.b.pointed(t)
}

// put returns the statement that puts a value into l. from has what the value is made of, if
// that isn't there yet.
func (f *fn) put(l ast.Expr, value string, from ...ast.Expr) string {
	return f.start(f.store(l, value, from...))
}

// store returns the expression that puts a value into l.
func (f *fn) store(l ast.Expr, value string, from ...ast.Expr) string {
	l = ast.Unparen(l)
	t := f.typeOf(l)
	if f.inPlace(l, t) {
		return f.b.setting(f.d, t) + "(" + f.expr(l).at(precAssign) + "," + value + ")"
	}
	if v := f.target(l); v != nil {
		if v.Parent() == v.Pkg().Scope() {
			if f.b.prog.standard(v.Pkg()) {
				f.unsupported(l, "the variable %s.%s", v.Pkg().Name(), v.Name())
				return ""
			}
			return f.setVariable(v, value)
		}
		return f.local(v) + "=" + f.lowest(v, value)
	}
	switch x := l.(type) {
	case *ast.StarExpr:
		return load(f.expr(x.X), t).s + "=" + value // f.expr(x) has only the value of *new(T)
	case *ast.SelectorExpr:
		return f.expr(x).s + "=" + value
	case *ast.IndexExpr:
		at := f.typeOf(x.X)
		var name, i string
		switch classOf(at) {
		case slice:
			if code, ok := f.slotted(x, "$set", value, from); ok {
				return code
			}
			i = f.expr(x.Index).at(precAssign)
			name = f.accessor("$set", at)
		case array, pointer: // to an array
			if f.reaches(x) {
				return f.expr(x).s + "=" + value
			}
			if code, ok := f.slotted(x, "$aset", value, from); ok {
				return code
			}
			return f.accessor("$aset", at) + "(" + f.array(x).at(precAssign) + "," + f.expr(x.Index).at(precAssign) + "," + value + ")"
		case table:
			if e := f.entries[x]; e != "" {
				return e + "[1]=" + value
			}
			i = f.value(x.Index, types.Unalias(at).Underlying().(*types.Map).Key())
			name = f.use("$put")
		default:
			f.unsupported(x, "an assignment to an element of %s", f.b.prog.described(at))
			return ""
		}
		return name + "(" + f.expr(x.X).at(precAssign) + "," + i + "," + value + ")"
	}
	f.unsupported(l, "an assignment to this")
	return ""
}

// setVariable returns the expression that gives the package variable v a value.
func (f *fn) setVariable(v *types.Var, value string) string {
	d := f.b.variable(v)
	if f.b.prog.boxed(v) {
		return f.ref(d) + ".$=" + value
	}
	d.assigned = true
	return f.ref(d) + "=" + value
}

// define translates := and var with values.
func (f *fn) define(lhs, rhs []ast.Expr) []string {
	if len(rhs) == 1 && len(lhs) > 1 {
		return f.unpack(lhs, rhs[0], true)
	}
	return f.pairs(lhs, rhs)
}

// unpack translates an assignment from one expression with several results. Go does all calls
// first, and keeps the results. Then it goes on as in pairs.
func (f *fn) unpack(lhs []ast.Expr, r ast.Expr, define bool) []string {
	held := f.ahead(true, func(t *turns) {
		for _, l := range lhs {
			t.earlyPlace(l)
		}
		for _, l := range lhs {
			t.readPlace(l)
		}
	})
	held = append(held, f.ahead(false, func(t *turns) { t.several(r) })...)
	code, first := f.several(r)
	if code == "" {
		return nil
	}
	// A place that has to be found can fail, and what comes before it is done by then.
	places := slices.IndexFunc(lhs, func(l ast.Expr) bool { return !blank(l) && f.target(l) == nil })
	have := f.typeOf(r).(*types.Tuple)
	names := make([]string, len(lhs))
	var after, late, declared []string
	var before written
	simple, all := true, true
	for i, l := range lhs {
		if blank(l) {
			continue
		}
		v := f.target(l)
		isNew := define && f.p.info.Defs[l.(*ast.Ident)] != nil
		from, to := have.At(i).Type(), f.typeOf(l)
		if i > 0 && v == nil {
			after = append(after, f.hold(l, before.alters)...)
		}
		f.wrote(l, &before)
		switch {
		case i == 0 && first != nil, classOf(to) == dynamic && classOf(from) != dynamic:
			tmp := f.temp()
			names[i] = tmp
			declared = append(declared, tmp)
			value := tmp
			if i == 0 && first != nil {
				value = f.b.given(f.d, first, tmp)
			}
			f.b.now = r.Pos()
			value = f.into(value, from, to)
			if isNew {
				after = append(after, f.let(v, value))
			} else {
				late = append(late, f.putIn(l, value)...)
			}
		case isNew && f.b.prog.boxed(v):
			names[i] = f.temp()
			declared = append(declared, names[i])
			after = append(after, f.let(v, names[i]))
		case isNew:
			names[i] = f.local(v)
			declared = append(declared, names[i])
		case v != nil && v.Parent() != v.Pkg().Scope() && !f.inPlace(l, v.Type()) && places < 0:
			names[i] = f.local(v)
			all = false
		default:
			tmp := f.temp()
			names[i] = tmp
			declared = append(declared, tmp)
			late = append(late, f.putIn(l, tmp)...)
		}
		simple = false
	}
	after = append(after, late...)
	if simple { // nothing is kept
		return append(held, code)
	}
	for len(names) > 0 && names[len(names)-1] == "" {
		names = names[:len(names)-1]
	}
	pattern := "[" + strings.Join(names, ",") + "]=" + code
	if all {
		return append(append(held, "let "+pattern), after...)
	}
	if len(declared) > 0 {
		held = append(held, "let "+strings.Join(declared, ","))
	}
	return append(append(held, pattern), after...)
}

// several translates an expression that gives several values: a call, or reading a
// map or an interface with ok. first is the type of the first value if that still
// belongs to one of these, so that it has to be copied. The code is "" for others.
func (f *fn) several(e ast.Expr) (code string, first types.Type) {
	switch x := ast.Unparen(e).(type) {
	case *ast.IndexExpr:
		if classOf(f.typeOf(x.X)) != table {
			break
		}
		elem := inner(f.typeOf(x.X))
		if owned(elem) {
			first = elem
		}
		return f.use("$get2") + "(" + f.sought(x.X, x.Index) + "," + f.b.zero(f.d, elem) + ")", first
	case *ast.TypeAssertExpr:
		if t := f.typeOf(x.Type); owned(t) {
			first = t
		}
		return f.assertion2(x), first
	case *ast.CallExpr:
		return f.expr(x).at(precAssign), nil
	}
	f.refuse(e, e, "several values from this")
	return "", nil
}

var assignOps = map[token.Token]token.Token{
	token.ADD_ASSIGN: token.ADD, token.SUB_ASSIGN: token.SUB, token.MUL_ASSIGN: token.MUL,
	token.QUO_ASSIGN: token.QUO, token.REM_ASSIGN: token.REM, token.AND_ASSIGN: token.AND,
	token.OR_ASSIGN: token.OR, token.XOR_ASSIGN: token.XOR, token.SHL_ASSIGN: token.SHL,
	token.SHR_ASSIGN: token.SHR, token.AND_NOT_ASSIGN: token.AND_NOT,
}

// steady reports whether evaluating e twice gives the same and does nothing
// else, even when the statement around it assigns to the place that e names.
func (f *fn) steady(e ast.Expr) bool {
	if f.p.info.Types[e].Value != nil {
		return true
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return f.p.info.Selections[x] == nil || f.steady(x.X)
	}
	return false
}

// update translates l op= r. For what happens if a call in r changes l, see turn.go.
func (f *fn) update(n ast.Node, l ast.Expr, op token.Token, r ast.Expr) []string {
	var code []string
	shift := op == token.SHL || op == token.SHR
	if f.singly(l) && op != token.QUO && op != token.REM { // Go only divides before it looks for the place
		code, t, x := f.ahead(false, func(t *turns) { t.update(l, op, r) }), f.typeOf(l), ""
		right := js{}
		if !shift {
			right = f.valueJS(r, t)
		} else {
			right = f.count(r)
		}
		if f.p.info.Types[r].Value == nil {
			x = right.at(precAssign)
		}
		return append(code, f.upon(l, x, func(old, x js) string {
			if x.s == "" {
				x = right
			}
			if b := f.border(r); classOf(t) == text && f.b.loose && b.begins {
				return f.cat(old, x, anyBorder, b).at(precAssign)
			}
			return f.arith(n, op, t, old, x, f.known(r)).at(precAssign)
		}))
	}
	if shift && f.entry(l) && f.p.info.Types[r].Value == nil && kindOf(f.typeOf(r)).signed {
		// The key is there before the shift fails, but not before its count is known.
		code = f.ahead(true, func(t *turns) {
			t.earlyPlace(l)
			t.step(part{e: r})
			t.readPlace(l)
			t.read(part{e: r})
		})
		code = append(code, f.insert(l)...)
	} else {
		code = f.ahead(false, func(t *turns) { t.update(l, op, r) })
		code = append(code, f.hold(l, nil)...)
	}
	t := f.typeOf(l)
	left := f.expr(l)
	var right js
	if shift {
		right = f.count(r)
	} else {
		right = f.valueJS(r, t)
	}
	c := classOf(t)
	if c == text && f.b.loose {
		if b := f.border(r); b.begins {
			return append(code, f.put(l, f.cat(left, right, anyBorder, b).at(precAssign)))
		}
	}
	if (c == text || c == floating && !isFloat32(t)) && f.plainTarget(l) {
		return append(code, f.start(left.s+op.String()+"="+right.at(precAssign)))
	}
	return append(code, f.put(l, f.arith(n, op, t, left, right, f.known(r)).at(precAssign), l, r))
}

// plainTarget reports whether l is written as a JavaScript name or property.
func (f *fn) plainTarget(l ast.Expr) bool {
	if v := f.target(l); v != nil {
		if v.Parent() == v.Pkg().Scope() && !f.b.prog.boxed(v) {
			f.b.variable(v).assigned = true
		}
		return true
	}
	switch ast.Unparen(l).(type) {
	case *ast.SelectorExpr, *ast.StarExpr:
		return true
	}
	return false
}

func (f *fn) incDec(x *ast.IncDecStmt) []string {
	op := token.ADD
	if x.Tok == token.DEC {
		op = token.SUB
	}
	code := f.ahead(false, func(t *turns) { t.update(x.X, op, nil) })
	t := f.typeOf(x.X)
	step := func(old js) string { return f.arith(x, op, t, old, f.constant(x.X, one, t), one).at(precAssign) }
	if f.singly(x.X) {
		return append(code, f.upon(x.X, "", func(old, _ js) string { return step(old) }))
	}
	code = append(code, f.hold(x.X, nil)...)
	return append(code, f.put(x.X, step(f.expr(x.X)), x.X))
}

func (f *fn) ret(x *ast.ReturnStmt) {
	results := f.sigs[len(f.sigs)-1].Results()
	n := results.Len()
	if n == 0 {
		f.give("")
		return
	}
	// The function that a loop goes over can still change the results that have names, and
	// so can a deferred one.
	named := f.outlives(results) || (f.over(-1) != nil || f.end().list != "") && results.At(0).Name() != ""
	var list []string
	if len(x.Results) > 0 {
		if len(x.Results) == n {
			f.lines(f.partly(x.Results, results))
		}
		f.lines(f.ahead(false, func(t *turns) { t.results(x.Results, results) }))
		if len(x.Results) == 1 && n > 1 {
			code := f.tuple(x.Results[0], results, false)
			if !named {
				f.give(f.stay(code))
				return
			}
			for range n {
				list = append(list, f.temp())
			}
			f.line("let [" + strings.Join(list, ",") + "]=" + code.s + ";")
		} else {
			gone := map[*types.Var]bool{}
			for i, r := range x.Results {
				t := results.At(i).Type()
				if v := f.target(r); v != nil && !gone[v] && f.dies(v) {
					gone[v] = true // so nobody needs a copy
					f.b.now = r.Pos()
					list = append(list, f.into(f.local(v), v.Type(), t))
				} else if n == 1 && !named {
					list = append(list, f.stay(f.valueJS(r, t)))
				} else {
					list = append(list, f.value(r, t))
				}
			}
		}
	}
	if len(x.Results) == 0 || named {
		// The results are variables that the function gives a value first.
		if len(x.Results) > 1 {
			for i, value := range list {
				if value != f.local(results.At(i)) {
					list[i] = f.temp()
					f.line("let " + list[i] + "=" + value + ";")
				}
			}
		}
		for i, value := range list {
			v := results.At(i)
			if value == f.local(v) {
				continue
			}
			if f.b.pointed(v.Type()) {
				f.line(f.b.setting(f.d, v.Type()) + "(" + f.local(v) + "," + value + ");")
			} else {
				f.line(f.local(v) + "=" + value + ";")
			}
		}
		if f.over(-1) != nil {
			f.give("") // the code behind the loop looks at them
		} else {
			f.give(f.results())
		}
		return
	}
	if n == 1 {
		f.give(list[0])
	} else {
		f.give("[" + strings.Join(list, ",") + "]")
	}
}

// results returns the values of the variables for the results of this function.
func (f *fn) results() string {
	var list []string
	for v := range f.sigs[len(f.sigs)-1].Results().Variables() {
		if !owned(v.Type()) || f.dies(v) {
			list = append(list, f.local(v))
		} else {
			list = append(list, f.b.given(f.d, v.Type(), f.local(v)))
		}
	}
	if len(list) == 1 {
		return list[0]
	}
	return "[" + strings.Join(list, ",") + "]"
}

// give writes the end of a function with this result, or with none.
func (f *fn) give(result string) {
	if o := f.over(-1); o != nil {
		o.returns = true
		f.line("return[" + result + "];")
		return
	}
	if e := f.end(); e.result == result {
		// It is there already.
	} else if e.result != "" {
		result = e.result + "=" + result
	} else if e.list != "" {
		result = "" // it comes from the variables, after the deferred calls
	}
	f.line(together("return", result) + ";")
}

// together puts a space between a word and what follows, if it needs one.
func together(word, code string) string {
	if c := bare(code); c != "" && !strings.HasPrefix(c, "[") {
		word += " "
	}
	return word + code
}

// stay returns the code of a result. When a function ends with a call, Safari
// forgets the function before the call begins. A mistake in there would then lead
// to the wrong line, so the call must not be the last that a function does. With a defer
// it isn't.
func (f *fn) stay(x js) string {
	if f.end().list != "" {
		return x.s
	}
	return lasting(x)
}

// lasting returns the code of x so that a call isn't the last that it does.
func lasting(x js) string {
	code := bare(x.s)
	if !strings.HasSuffix(code, ")") || strings.HasPrefix(code, "new ") || x.prec > precAnd && x.prec < precCall {
		return x.s
	}
	return x.at(precCall) + "??null"
}

// outlives reports whether something may see the variables of the results after
// the function returned: a function literal, or a pointer.
func (f *fn) outlives(results *types.Tuple) bool {
	for v := range results.Variables() {
		if v.Name() != "" && (f.closures || f.b.pointed(v.Type()) || f.b.prog.boxed(v)) {
			return true
		}
	}
	return false
}

// dies reports whether v is a struct or an array that nothing can see after its
// function returned.
func (f *fn) dies(v *types.Var) bool {
	return owned(v.Type()) && v.Pkg() != nil && v.Parent() != v.Pkg().Scope() && len(f.sigs) == 1 && !f.closures && !f.b.pointed(v.Type()) && !f.lent[v]
}

func (f *fn) ifStmt(x *ast.IfStmt) {
	f.braces("if("+f.expr(x.Cond).s+")", x.Body.List)
	otherwise := x.Else
	for {
		e, ok := otherwise.(*ast.IfStmt)
		if !ok {
			break
		}
		yes, known := f.fact(e.Cond)
		if !known {
			break
		}
		if otherwise = e.Else; yes {
			otherwise = e.Body
		}
	}
	switch e := otherwise.(type) {
	case *ast.BlockStmt:
		f.braces("else", e.List)
	case *ast.IfStmt:
		if e.Init == nil {
			f.at = e.Pos()
			if first := f.before(e.Cond); len(first) > 0 {
				f.out.WriteString("else{")
				f.indent++
				f.lines(first)
				f.line("")
				f.ifStmt(e)
				f.indent--
				f.line("}")
				return
			}
			f.out.WriteString("else " + f.here())
			f.ifStmt(e)
			return
		}
		f.braces("else", []ast.Stmt{e})
	}
}

// initStmt writes the statement in front of an if, for or switch.
func (f *fn) initStmt(s ast.Stmt) {
	f.stmt(s)
}

// clause translates a simple statement to one expression, for the third part of
// a for statement.
func (f *fn) clause(s ast.Stmt) string {
	var code []string
	switch x := s.(type) {
	case nil:
		return ""
	case *ast.IncDecStmt:
		code = f.incDec(x)
	case *ast.ExprStmt:
		code = f.before(x.X)
		f.unused = ast.Unparen(x.X)
		code = append(code, f.start(f.expr(x.X).s))
	case *ast.AssignStmt:
		if names := f.plainVars(x.Lhs); len(names) > 1 && len(names) == len(x.Rhs) && !slices.ContainsFunc(x.Rhs, f.acting) {
			// i, j = i+1, j-1
			var values []string
			for i, r := range x.Rhs {
				values = append(values, f.lowest(f.target(x.Lhs[i]), f.value(r, f.typeOf(x.Lhs[i]))))
			}
			return "[" + strings.Join(names, ",") + "]=[" + strings.Join(values, ",") + "]"
		}
		code = f.assign(x)
	default:
		f.unsupported(s, "this statement (%T)", s) // nothing else can be here
	}
	if len(code) > 1 {
		return f.apply("()", "{"+strings.Join(code, ";")+"}", "").s
	}
	return strings.Join(code, "")
}

// plainVars returns the names of the variables in lhs, or nil if there is
// something else in it than local variables that can just be replaced.
func (f *fn) plainVars(lhs []ast.Expr) []string {
	var names []string
	for _, l := range lhs {
		v := f.target(l)
		if v == nil || v.Parent() == v.Pkg().Scope() || owned(v.Type()) {
			return nil
		}
		names = append(names, f.local(v))
	}
	return names
}

func (f *fn) forStmt(x *ast.ForStmt, label string) {
	var init, post []string
	if a, ok := x.Init.(*ast.AssignStmt); ok && a.Tok == token.DEFINE {
		// Each round has its own variables, in both languages.
		for _, code := range f.define(a.Lhs, a.Rhs) {
			v, ok := strings.CutPrefix(code, "let ")
			if !ok {
				f.unsupported(a, "this start of a for statement")
				return
			}
			init = append(init, v)
		}
		for _, l := range a.Lhs {
			v := f.target(l)
			f.oneForAll(x, v)
			// Go copies structs and arrays for the next round, too, and what something
			// points to.
			if v != nil && (f.b.prog.boxed(v) || owned(v.Type()) && (f.closures || f.b.pointed(v.Type()))) {
				post = append(post, f.name(v)+"="+put(f.b.given(f.d, v.Type(), f.local(v)), v.Type()).s)
			}
		}
	} else if x.Init != nil {
		f.initStmt(x.Init)
	}
	if v := f.b.prog.loops[x]; v != nil {
		f.oneForAll(x, f.target(v))
	}
	cond := ""
	if x.Cond != nil {
		cond = f.inTurn(x.Cond, f.expr).s
	}
	next := f.counting(x)
	if next == "" {
		next = f.clause(x.Post)
	}
	if next != "" {
		post = append(post, next)
	}
	head := label + "for("
	if len(init) > 0 {
		head += "let " + strings.Join(init, ",")
	}
	f.line("")
	defer f.enclose(&frame{label: label, loop: true})()
	f.braces(head+";"+cond+";"+strings.Join(post, ",")+")", x.Body.List)
}

// oneForAll refuses the loop n if all rounds share its variable v, as before Go
// 1.22, and something can tell the difference: a function or a pointer that
// keeps the variable for longer than a round.
func (f *fn) oneForAll(n ast.Stmt, v *types.Var) {
	if v == nil || !f.p.old[f.b.prog.fset.File(n.Pos())] {
		return
	}
	o := &tracker{b: f.b, open: map[*types.Var]bool{}}
	o.pointers(body{f.p, n})
	kept := o.open[v]
	ast.Inspect(n, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok {
			ast.Inspect(lit, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				kept = kept || ok && f.p.info.Uses[id] == v
				return !kept
			})
		}
		return !kept
	})
	if kept {
		f.unsupported(n, "this loop: its file is for Go 1.21 or older, where all rounds share the variable %s; give each round a copy (%[1]s := %[1]s), or ask for go 1.22", v.Name())
	}
}

// counting returns i++ or i-- for a loop such as
//
//	for i := 0; i < n; i++
//
// where i starts as a small number and would take years to become a large one,
// and "" for other loops.
func (f *fn) counting(x *ast.ForStmt) string {
	inc, ok := x.Post.(*ast.IncDecStmt)
	if !ok {
		return ""
	}
	v := f.target(inc.X)
	cond, ok := x.Cond.(*ast.BinaryExpr)
	if !ok || v == nil || classOf(v.Type()) != integer || !kindOf(v.Type()).wide() || f.target(cond.X) != v || f.modifies(x.Body, v) || f.b.prog.boxed(v) {
		return ""
	}
	init, ok := x.Init.(*ast.AssignStmt)
	if !ok || len(init.Lhs) != len(init.Rhs) {
		return ""
	}
	switch init.Tok {
	case token.DEFINE:
	case token.ASSIGN:
		if f.closures || v.Parent() == v.Pkg().Scope() {
			return "" // another function may change it during the loop
		}
	default:
		return ""
	}
	small := false
	for i, l := range init.Lhs {
		if f.target(l) == v {
			if small = f.small(init.Rhs[i]); !small {
				return ""
			}
		}
	}
	if !small || f.modifies(cond, v) {
		return ""
	}
	up := inc.Tok == token.INC && (cond.Op == token.LSS || cond.Op == token.LEQ)
	down := inc.Tok == token.DEC && (cond.Op == token.GTR || cond.Op == token.GEQ) && kindOf(v.Type()).signed
	if !up && !down {
		return ""
	}
	return f.local(v) + inc.Tok.String()
}

// small reports whether e is certainly an integer with few digits: a constant,
// a length, or a sum of such.
func (f *fn) small(e ast.Expr) bool {
	if v := f.p.info.Types[e].Value; v != nil {
		n, exact := constant.Int64Val(constant.ToInt(v))
		return exact && n > -1<<31 && n < 1<<31
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.BinaryExpr:
		return (x.Op == token.ADD || x.Op == token.SUB) && f.small(x.X) && f.small(x.Y)
	case *ast.CallExpr:
		id, ok := ast.Unparen(x.Fun).(*ast.Ident)
		return ok && f.p.info.Uses[id] == types.Universe.Lookup("len")
	}
	return false
}

// modifies reports whether the code in n assigns to the variable v or to a part
// of it. It is asked about integers and about structs that nothing points to.
func (f *fn) modifies(n ast.Node, v *types.Var) bool {
	found := false
	root := func(e ast.Expr) {
		for {
			switch x := ast.Unparen(e).(type) {
			case *ast.SelectorExpr:
				if f.p.info.Selections[x] == nil || classOf(f.typeOf(x.X)) == pointer {
					return
				}
				e = x.X
				continue
			case *ast.IndexExpr:
				if classOf(f.typeOf(x.X)) != array {
					return
				}
				e = x.X
				continue
			case *ast.Ident:
				if f.target(x) == v {
					found = true
				}
			}
			return
		}
	}
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				root(l)
			}
		case *ast.IncDecStmt:
			root(x.X)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				root(x.Key)
				if x.Value != nil {
					root(x.Value)
				}
			}
		}
		return !found
	})
	return found
}

func (f *fn) rangeStmt(x *ast.RangeStmt, label string) {
	t := f.typeOf(x.X)
	var list [2]*types.Var // the key and the value
	for i, e := range []ast.Expr{x.Key, x.Value} {
		if e == nil || blank(e) {
			continue
		}
		if x.Tok == token.DEFINE {
			list[i] = f.p.info.Defs[e.(*ast.Ident)].(*types.Var)
			f.oneForAll(x, list[i])
		} else {
			list[i] = types.NewVar(e.Pos(), f.p.types, "", rounds(t)[i])
			f.names[list[i]] = f.temp()
		}
	}
	key, value := list[0], list[1]
	unseen := arrayIn(t) != nil && value == nil && !f.hasCall(x.X) // Go doesn't look at this array
	if !unseen {
		f.lines(f.before(x.X))
	}
	var head string
	var first []string // the first statements of the body
	var last string    // one that comes when Go has found the places for what a round gives
	// counter returns the variable that counts. The body may change its own.
	counter := func() string {
		if key == nil {
			return f.temp()
		}
		if !f.modifies(x.Body, key) && !f.b.prog.boxed(key) {
			return f.name(key)
		}
		n := f.temp()
		first = append(first, f.let(key, n))
		return n
	}
	// element gives v its value in each round. Something may still change it, or the list.
	element := func(v *types.Var, t types.Type, code string) {
		if v == nil {
			return
		}
		if owned(t) {
			if classOf(t) != object || f.b.sharedStruct(t) || f.modifies(x.Body, v) || x.Tok == token.ASSIGN {
				code = f.b.given(f.d, t, code)
			} else {
				f.lent[v] = true // nothing changes it, so it needs no copy here
			}
		}
		if c := classOf(f.typeOf(x.X)); x.Tok == token.ASSIGN && (c == slice || c == pointer) {
			last = f.let(v, code) // a call in there can change the element
			return
		}
		first = append(first, f.let(v, code))
	}
	switch classOf(t) {
	case integer:
		n := f.expr(x.X)
		if v := f.p.info.Types[x.X]; v.Value != nil {
			if key != nil {
				n = f.constant(x.X, v.Value, key.Type())
			}
			i := counter()
			head = "for(let " + i + "=0;" + i + "<" + n.at(precCompare+1) + ";" + i + "++)"
			break
		}
		end, i := f.temp(), counter()
		head = "for(let " + i + "=0," + end + "=" + n.at(precAssign) + ";" + i + "<" + end + ";" + i + "++)"
	case slice:
		list, i := f.temp(), counter()
		head = "for(let " + i + "=0," + list + "=" + f.expr(x.X).at(precAssign) + ";" + i + "<" + list + ".n;" + i + "++)"
		element(value, elemOf(t), list+".a["+list+".o+"+i+"]")
	case array, pointer: // to an array
		size := fmt.Sprint(arrayIn(t).Len())
		if unseen {
			i := counter()
			head = "for(let " + i + "=0;" + i + "<" + size + ";" + i + "++)"
			break
		}
		list, i := f.temp(), counter()
		if classOf(t) == pointer { // the body can change what the next rounds get
			head = "for(let " + i + "=0," + list + "=" + f.expr(x.X).at(precAssign) + ";" + i + "<" + size + ";" + i + "++)"
			element(value, elemIn(t), list+"["+i+"]")
			break
		}
		from := f.expr(x.X).at(precCall)
		if value != nil && !f.fresh(x.X) {
			from = f.b.copying(f.d, t, from)
		}
		head = "for(let " + i + "=0," + list + "=" + from + ";" + i + "<" + list + ".length;" + i + "++)"
		if value != nil { // the elements were copied with the array
			first = append(first, f.let(value, list+"["+i+"]"))
		}
	case text:
		list, k := f.temp(), f.temp()
		src := f.operand(x.X, t).at(precAssign)
		if key == nil {
			head = "for(let " + k + " of " + src + ")"
			if value != nil {
				first = append(first, f.let(value, f.point(k)))
			}
			break
		}
		i := counter()
		head = "for(let " + i + "=0," + k + "=0," + list + "=[..." + src + "];" + k + "<" + list + ".length;" + i + "+=" + f.use("$width") + "(" + list + "[" + k + "++]))"
		if value != nil {
			first = append(first, f.let(value, f.point(list+"["+k+"]")))
		}
	case table:
		m := f.expr(x.X)
		grows := f.grows(x.Body, t)
		for _, l := range []ast.Expr{x.Key, x.Value} {
			if l == nil || x.Tok == token.DEFINE {
				continue
			}
			if f.grows(l, t) {
				// Go reads the entry after this call. If the call deletes it, or if the map grows, what
				// Go finds there depends on where the entry was in memory.
				f.unsupported(l, "a call in the place for what a loop over a map gives: call it inside of the loop")
				return
			}
			grows = grows || f.entryOf(l, t)
		}
		from := m.at(precOr+1) + "||[]"
		if grows {
			from = f.use("$each") + "(" + m.at(precAssign) + ")"
		}
		k, v := "", ""
		if key != nil && (f.b.prog.boxed(key) || owned(key.Type())) {
			k = f.temp()
			element(key, keyOf(t), k)
		} else if key != nil {
			k = f.name(key)
		}
		if value != nil {
			v = f.temp()
			element(value, inner(t), v)
		}
		head = "for(let [" + k + "," + v + "] of " + from + ")"
	case function:
		f.rangeOver(x, key, value, label)
		return
	default:
		f.unsupported(x, "range over %s", f.b.prog.described(t))
		return
	}
	f.line(label + head + "{")
	f.indent++
	for _, s := range first {
		f.line(s + ";")
	}
	f.round(x, list, last)
	end := f.enclose(&frame{label: label, loop: true})
	f.block(x.Body.List)
	end()
	f.indent--
	f.line("}")
}

// rounds returns the types of what a loop over a value of type t gives in each round.
func rounds(t types.Type) [2]types.Type {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Slice:
		return [2]types.Type{types.Typ[types.Int], u.Elem()}
	case *types.Array:
		return [2]types.Type{types.Typ[types.Int], u.Elem()}
	case *types.Pointer: // to an array
		return rounds(u.Elem())
	case *types.Map:
		return [2]types.Type{u.Key(), u.Elem()}
	case *types.Signature:
		var list [2]types.Type
		for i, v := range slices.Collect(yields(u).Params().Variables()) {
			list[i] = v.Type()
		}
		return list
	}
	if classOf(t) == text {
		return [2]types.Type{types.Typ[types.Int], types.Typ[types.Rune]}
	}
	return [2]types.Type{types.Default(t)}
}

// round gives variables that a loop doesn't declare the values of a round, which are in
// list. The statement last comes before that, if there is one.
func (f *fn) round(x *ast.RangeStmt, list [2]*types.Var, last string) {
	if x.Tok != token.ASSIGN {
		return
	}
	put := func(i int, l ast.Expr) {
		f.b.now = l.Pos()
		f.lines(f.putIn(l, f.into(f.local(list[i]), list[i].Type(), f.typeOf(l))))
	}
	one := classOf(f.typeOf(x.X)) == function
	var before written
	for i, l := range []ast.Expr{x.Key, x.Value} {
		if list[i] == nil {
			continue
		}
		f.lines(f.ahead(true, func(t *turns) {
			t.earlyPlace(l)
			t.readPlace(l)
		}))
		if one {
			// Go's compiler gives the variables of a loop over a function their values one
			// after the other: in "for i, a[i] = range f", the new i counts.
			put(i, l)
			continue
		}
		if i > 0 && list[0] != nil {
			f.lines(f.hold(l, before.alters))
		}
		f.wrote(l, &before)
	}
	if last != "" {
		f.line(last + ";")
	}
	for i, l := range []ast.Expr{x.Key, x.Value} {
		if list[i] != nil && !one {
			put(i, l)
		}
	}
}

// entryOf reports whether l is an entry of a map of type t.
func (f *fn) entryOf(l ast.Expr, t types.Type) bool {
	x, ok := ast.Unparen(l).(*ast.IndexExpr)
	return ok && f.b.prog.elements(f.typeOf(x.X)) == f.b.prog.elements(t)
}

// grows reports whether the code in n may add entries to maps of type t. A
// function of the page that it calls may do that, too.
func (f *fn) grows(n ast.Node, t types.Type) bool {
	found := false
	adds := func(l ast.Expr) { found = found || f.entryOf(l, t) }
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				adds(l)
			}
		case *ast.IncDecStmt:
			adds(x.X)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				adds(x.Key)
				if x.Value != nil {
					adds(x.Value)
				}
			}
			if classOf(f.typeOf(x.X)) == function {
				found = true
			}
		case *ast.CallExpr:
			if tv := f.p.info.Types[x.Fun]; tv.IsType() || tv.IsBuiltin() {
				break
			}
			fn := named(f.p, x.Fun)
			if fn == nil || !f.b.prog.standard(fn.Pkg()) || f.b.prog.callsBack(fn) || (&tracker{b: f.b}).builtin(f.p, x)[f.b.prog.elements(t)] {
				found = true
			}
		}
		return !found
	})
	return found
}

func (f *fn) switchStmt(x *ast.SwitchStmt, label string) {
	if x.Init != nil {
		f.initStmt(x.Init)
	}
	if x.Tag == nil {
		f.cases(x.Body, label, "", func(e ast.Expr) js { return f.inTurn(e, f.expr) }, nil)
		return
	}
	f.lines(f.before(x.Tag))
	t := types.Default(f.typeOf(x.Tag))
	mixed := false // there are interfaces and other values
	for _, c := range x.Body.List {
		mixed = mixed || slices.ContainsFunc(c.(*ast.CaseClause).List, func(e ast.Expr) bool { return classOf(f.typeOf(e)) == dynamic })
	}
	switch c := classOf(t); {
	case !mixed && (c == boolean || c == integer || c == floating || c == text || c == pointer || c == channel):
		f.cases(x.Body, label, f.operand(x.Tag, t).s, func(e ast.Expr) js {
			if f.p.info.Types[e].IsNil() {
				return call(f.b.zero(f.d, t))
			}
			return f.inTurn(e, func(e ast.Expr) js { return f.operand(e, t) })
		}, nil)
	case mixed || c == dynamic || types.Comparable(t):
		// JavaScript's switch can't compare these.
		v := f.temp()
		if mixed || c == dynamic {
			f.line("let " + v + "=" + f.boxed(x.Tag, true).at(precAssign) + ";")
		} else {
			f.line("let " + v + "=" + f.value(x.Tag, t) + ";")
		}
		if len(x.Body.List) == 0 {
			return
		}
		f.cases(x.Body, label, "", func(e ast.Expr) js {
			if f.p.info.Types[e].IsNil() {
				return js{v + "===null", precEqual}
			}
			return f.inTurn(e, func(e ast.Expr) js {
				if mixed || c == dynamic {
					return call(f.use("$same") + "(" + v + "," + f.boxed(e, false).at(precAssign) + ")")
				}
				return call(f.b.comparing(f.d, t, v, f.operand(e, t).at(precAssign)))
			})
		}, nil)
	default:
		f.unsupported(x.Tag, "a switch on %s", typeName(t)) // a slice, map or function, which can only be nil
	}
}

// cases writes the clauses of a switch. If tag is "", test gives the condition of
// each case, and otherwise what JavaScript compares with the tag. For a case that
// can't be it gives nothing. enter writes what comes first in a clause, if it isn't
// nil.
func (f *fn) cases(body *ast.BlockStmt, label, tag string, test func(ast.Expr) js, enter func(*ast.CaseClause)) {
	defer f.enclose(&frame{label: label})()
	inside := func(c *ast.CaseClause, body []ast.Stmt) {
		if enter != nil {
			enter(c)
		}
		f.block(body)
	}
	if tag == "" && label == "" && chain(body) {
		f.line("")
		for i, c := range body.List {
			c := c.(*ast.CaseClause)
			f.at = c.Pos()
			head := ""
			if i > 0 {
				head = "else"
			}
			if c.List != nil {
				var cond js
				for _, e := range c.List {
					if is := test(e); cond.s == "" {
						cond = is
					} else if is.s != "" {
						cond = binary(cond, "||", precOr, is)
					}
				}
				if head != "" {
					head += " "
				}
				head += f.here() + "if(" + cond.s + ")"
			}
			f.out.WriteString(head + "{")
			f.indent++
			inside(c, c.Body)
			f.indent--
			f.line("}")
		}
		return
	}
	if tag == "" {
		tag = "true"
	}
	f.line(label + "switch(" + tag + "){")
	for i, c := range body.List {
		c := c.(*ast.CaseClause)
		f.at = c.Pos()
		var head strings.Builder
		for _, e := range c.List {
			if is := test(e); is.s != "" {
				head.WriteString("case " + is.s + ":")
			}
		}
		if c.List == nil {
			head.WriteString("default:")
		}
		f.line(head.String())
		f.indent++
		list := body.List
		body, through := falls(c.Body)
		inside(c, body)
		if !through && i < len(list)-1 && !leaves(body) {
			f.line("break;")
		}
		f.indent--
	}
	f.line("}")
}

// falls reports whether the statements of a case end with fallthrough, and returns them
// without it. The labels before it stay.
func falls(body []ast.Stmt) ([]ast.Stmt, bool) {
	n := len(body) - 1
	for ; n >= 0; n-- {
		if _, ok := body[n].(*ast.EmptyStmt); !ok {
			break
		}
	}
	if n < 0 {
		return body, false
	}
	var labels []*ast.LabeledStmt
	last := body[n]
	for l, ok := last.(*ast.LabeledStmt); ok; l, ok = last.(*ast.LabeledStmt) {
		labels, last = append(labels, l), l.Stmt
	}
	if b, ok := last.(*ast.BranchStmt); !ok || b.Tok != token.FALLTHROUGH {
		return body, false
	}
	last = &ast.EmptyStmt{Semicolon: last.Pos()}
	for _, l := range slices.Backward(labels) {
		last = &ast.LabeledStmt{Label: l.Label, Colon: l.Colon, Stmt: last}
	}
	return append(body[:n:n], last), true
}

// leaves reports whether the last statement always goes somewhere else.
func leaves(body []ast.Stmt) bool {
	if len(body) == 0 {
		return false
	}
	switch x := body[len(body)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return x.Tok != token.FALLTHROUGH
	}
	return false
}

// chain reports whether the cases of a switch can be written with if and else.
func chain(body *ast.BlockStmt) bool {
	for i, c := range body.List {
		c := c.(*ast.CaseClause)
		if c.List == nil && i < len(body.List)-1 {
			return false
		}
		for _, s := range c.Body {
			if breaks(s) {
				return false
			}
		}
	}
	return len(body.List) > 0
}

// breaks reports whether s has a break or fallthrough for the switch around it.
func breaks(s ast.Stmt) bool {
	found := false
	ast.Inspect(s, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.FuncLit:
			return false
		case *ast.BranchStmt:
			if (x.Tok == token.BREAK || x.Tok == token.FALLTHROUGH) && x.Label == nil {
				found = true
			}
		}
		return !found
	})
	return found
}
