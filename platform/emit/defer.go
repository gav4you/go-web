package emit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// A function with a defer has a list of the calls that wait for its end:
//
//	function f(a){let r=0;const d=[];try{d.push([g,a]);return r=h(a);}catch(e){d.p=e;}finally{$run(d);return r;}}
//
// $run makes them, the last one first. If the function panicked, each of them gets the panic
// as one more argument, which only a function that calls recover has a parameter for. So
// recover finds a panic in the function that was deferred, and nowhere else, as in Go. When
// one has recovered, the function returns what is in r, or in the variables of results that
// have names.

// ending is what a function needs for its defer and recover.
type ending struct {
	list   string    // the variable with the calls that wait, or "" without a defer
	result string    // that with the results, or "" if they have names or there are none
	caught string    // the parameter with the panic, or "" without a recover
	saves  bool      // whether a deferred call may recover, so that somebody sees the results
	whole  bool      // whether a loop over a function returns something, see halfway
	waits  bool      // whether one may have to wait, see pause.go
	at     token.Pos // where the function ends
}

// end returns the ending of the innermost function. Start-up code has none.
func (f *fn) end() ending {
	if len(f.ends) == 0 {
		return ending{}
	}
	return f.ends[len(f.ends)-1]
}

// ends reports whether there is a defer or a recover in the body of a function that needs an
// ending. Functions inside of it have their own. For Go, the body of a loop over a function
// is one of these, so recover finds nothing in there. But a defer in there waits for the end
// of the function around it.
func (p *pkg) ends(body ast.Node) (defers, recovers bool) {
	var look func(n ast.Node, over bool)
	look = func(n ast.Node, over bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.DeferStmt:
				defers = true
				recovers = recovers || p.recovers(n.Call)
			case *ast.CallExpr:
				recovers = recovers || !over && p.recovers(n)
			case *ast.RangeStmt:
				if t := p.info.TypeOf(n.X); !over && t != nil && yields(t) != nil {
					look(n.X, false)
					look(n.Body, true)
					return false
				}
			}
			return true
		})
	}
	look(body, false)
	return defers, recovers
}

// recovers reports whether x is recover().
func (p *pkg) recovers(x *ast.CallExpr) bool {
	id, ok := ast.Unparen(x.Fun).(*ast.Ident)
	return ok && id.Name == "recover" && p.info.Types[x.Fun].IsBuiltin()
}

// catches reports whether a method called name can call recover. If so, everything that
// leads from an interface to such methods hands on the panic.
func (prog *Program) catches(name string) bool {
	if prog.catching == nil {
		prog.catching = map[string]bool{}
		for _, p := range prog.all() {
			for _, file := range p.files {
				for _, d := range file.Decls {
					if d, ok := d.(*ast.FuncDecl); ok && d.Recv != nil && d.Body != nil {
						if _, recovers := p.ends(d.Body); recovers {
							prog.catching[d.Name.Name] = true
						}
					}
				}
			}
		}
	}
	return prog.catching[name]
}

// open writes the beginning of an ending, after the variables for results that have names. It
// returns the parameter for the panic, or "".
func (f *fn) open(sig *types.Signature, body *ast.BlockStmt) string {
	e := ending{at: body.Rbrace}
	defers, recovers := f.p.ends(body)
	if recovers {
		e.caught = f.temp()
	}
	if defers {
		if r := sig.Results(); r.Len() > 0 && r.At(0).Name() == "" {
			var zeros []string
			for v := range r.Variables() {
				if f.b.prog.badType(v.Type()) == "" {
					zeros = append(zeros, f.b.zero(f.d, v.Type()))
				}
			}
			value := strings.Join(zeros, ",")
			if r.Len() > 1 {
				value = "[" + value + "]"
			}
			e.result = f.temp()
			f.line("let " + e.result + "=" + value + ";")
		}
		e.saves, e.whole = f.saves(body), f.loopReturns(body)
		e.list = f.temp()
		f.line("const " + e.list + "=[];")
		f.line("try{")
		f.indent++
	}
	f.ends = append(f.ends, e)
	return e.caught
}

// saves reports whether a call that is deferred in this body may recover.
func (f *fn) saves(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		x, ok := n.(*ast.DeferStmt)
		if ok && !f.p.info.Types[x.Call.Fun].IsBuiltin() && f.fromLibrary(x.Call) == nil {
			if lit, ok := ast.Unparen(x.Call.Fun).(*ast.FuncLit); !ok {
				found = true
			} else if _, recovers := f.p.ends(lit.Body); recovers {
				found = true
			}
		}
		_, inner := n.(*ast.FuncLit)
		return !inner
	})
	return found
}

// loopReturns reports whether a loop over a function in this body returns a value. Its body is
// a function of its own for Go, which leads to the results then.
func (f *fn) loopReturns(body ast.Node) bool {
	found := false
	var look func(n ast.Node, over bool)
	look = func(n ast.Node, over bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				found = found || over && len(n.Results) > 0
			case *ast.RangeStmt:
				if !over && classOf(f.typeOf(n.X)) == function {
					look(n.Body, true)
					return false
				}
			}
			return !found
		})
	}
	look(body, false)
	return found
}

// halfway returns the literal r if Go's compiler gives its value to the result v field by
// field, and somebody can see that: when one of the fields fails, and a deferred call
// recovers, the caller gets those that came before it. Go doesn't do that if the result is
// in memory. See oaslit in Go's cmd/compile/internal/walk/complit.go.
func (f *fn) halfway(v *types.Var, r ast.Expr) *ast.CompositeLit {
	x, ok := f.inner(r).(*ast.CompositeLit)
	if e := f.end(); !ok || !e.saves || e.whole || !owned(v.Type()) || !types.Identical(v.Type(), f.typeOf(x)) || f.exposed(v) {
		return nil
	}
	ast.Inspect(x, func(n ast.Node) bool {
		id, uses := n.(*ast.Ident)
		ok = ok && !(uses && f.p.info.Uses[id] == v)
		return ok
	})
	t := &turns{f: f, done: map[ast.Expr]bool{}, at: map[turn]int{}}
	t.early(part{e: x})
	calls := len(t.list)
	t.finish(part{e: x})
	if !ok || len(t.list) == calls {
		return nil
	}
	return x
}

// fill returns the statements that give a result the value of the literal x in this way.
func (f *fn) fill(place string, x *ast.CompositeLit) []string {
	code := []string{place + "=" + f.b.zero(f.d, f.typeOf(x))}
	var fill func(place string, x *ast.CompositeLit, constants, others bool)
	fill = func(place string, x *ast.CompositeLit, constants, others bool) {
		next := 0 // in an array
		for i, o := range (&turns{f: f}).elements(x) {
			kv, _ := x.Elts[i].(*ast.KeyValueExpr)
			at := place
			switch t := f.p.literal(x).(type) {
			case *types.Struct:
				path := []int{i}
				if kv != nil {
					_, path, _ = types.LookupFieldOrMethod(f.typeOf(x), false, f.p.types, kv.Key.(*ast.Ident).Name)
				}
				in := f.typeOf(x)
				if kv == nil && t.Field(i).Name() == "_" { // nobody can look at it
					if !f.fixed(o.e) {
						f.unsupported(o.e, "a value for a field called _ that is not a constant")
					}
					continue
				}
				for _, i := range path {
					v := types.Unalias(in).Underlying().(*types.Struct).Field(i)
					own, ok := types.Unalias(f.b.prog.canon(in)).Underlying().(*types.Struct)
					if !ok || fieldIndex(own, v.Name()) < 0 {
						f.unsupported(o.e, "the field %s of %s", v.Name(), typeName(in))
					}
					at += "." + v.Name()
					in = v.Type()
				}
			case *types.Array:
				if kv != nil {
					n, _ := constant.Int64Val(constant.ToInt(f.p.info.Types[kv.Key].Value))
					next = int(n)
				}
				at += "[" + strconv.Itoa(next) + "]"
				next++
			}
			if y, ok := ast.Unparen(o.e).(*ast.CompositeLit); ok && owned(f.typeOf(y)) && !types.IsInterface(o.to) {
				fill(at, y, constants, others)
			} else if known := f.p.info.Types[o.e].Value != nil; known && constants || !known && others {
				code = append(code, f.rest(o)...)
				code = append(code, at+"="+f.value(o.e, o.to))
			}
		}
	}
	if len(x.Elts) > 4 {
		fill(place, x, true, false) // Go has a copy of the constants, and starts with it
		fill(place, x, false, true)
	} else {
		fill(place, x, true, true)
	}
	return code
}

// partly returns what comes before the return statement for this list, if halfway finds a
// literal in it.
func (f *fn) partly(list []ast.Expr, results *types.Tuple) []string {
	first := 0
	for first < len(list) && f.target(list[first]) == results.At(first) {
		first++ // return x, where x is the result
	}
	if first == len(list) {
		return nil
	}
	v := results.At(first)
	x := f.halfway(v, list[first])
	if x == nil {
		return nil
	}
	// Go has all other results before.
	at := func(i int) part { return part{e: list[i], to: results.At(i).Type()} }
	code := f.ahead(true, func(t *turns) {
		for i := range list {
			t.early(at(i))
		}
		for i := range list {
			t.read(at(i))
		}
	})
	for i, r := range list {
		if i != first && f.p.info.Types[r].Value == nil && !f.p.info.Types[r].IsNil() {
			code = append(code, f.rest(at(i))...)
			name, t := f.temp(), types.Default(f.typeOf(r)) // the return statement puts it into an interface
			code = append(code, "let "+name+"="+f.value(r, t))
			f.keepAs(r, name)
			f.copied[r] = owned(t)
		}
	}
	place := f.end().result
	if place == "" {
		place = f.local(v)
	} else if results.Len() > 1 {
		place += "[" + strconv.Itoa(first) + "]"
	}
	code = append(code, f.fill(place, x)...)
	f.keepAs(x, place)
	return code
}

// close writes the rest of an ending.
func (f *fn) close() {
	e := f.end()
	f.ends = f.ends[:len(f.ends)-1]
	if e.list == "" {
		return
	}
	result := e.result
	if result == "" && f.sigs[len(f.sigs)-1].Results().Len() > 0 {
		result = f.results()
	}
	// Go names the last line of a function when a deferred call fails there.
	defer func(before token.Pos) { f.at = before }(f.at)
	f.at = e.at
	p := f.temp()
	f.indent--
	f.line("}catch(" + p + "){")
	f.indent++
	f.line(e.list + ".p=" + p + ";")
	f.indent--
	f.line("}finally{")
	f.indent++
	run := call(f.use("$run") + "(" + e.list + ")")
	if e.waits {
		run = f.stops(call(f.use("$runs") + "(" + e.list + ")"))
	}
	f.line(run.s + ";")
	if result != "" {
		f.line(together("return", result) + ";")
	}
	f.indent--
	f.line("}")
}

// deferStmt puts a call into the list, with the function and the arguments that it has now.
func (f *fn) deferStmt(x *ast.DeferStmt) {
	c, list := x.Call, f.end().list
	f.lines(f.ahead(false, func(t *turns) { t.deferred(c) }))
	if f.p.recovers(c) {
		// This function calls recover when it ends, but not if it ends with a panic: then
		// recover is called by nobody, and finds neither that one nor the one before.
		p := f.temp()
		f.line(list + ".push([" + f.own(p+"=>"+p+"||"+f.use("$recover")+"("+f.end().caught+")") + "]);")
		return
	}
	code, to := f.later(c)
	f.b.follow(f.flow(true), to)
	if f.b.pauses(to) {
		f.ends[len(f.ends)-1].waits = true
	}
	f.line(list + ".push([" + code + "]);")
}

// later returns what makes the call c later: a function and the arguments that it has now. It
// also returns the flow of the function.
func (f *fn) later(c *ast.CallExpr) (code string, to flow) {
	if f.p.info.Types[c.Fun].IsBuiltin() || f.fromLibrary(c) != nil {
		// There may be no function for this in JavaScript.
		for i, a := range c.Args {
			// The place of a variable doesn't change.
			if i != 1 || f.b.prog.simpleAs(f.p, c) == nil {
				f.keep(a)
			}
		}
		f.unused = c
		f.flows = append(f.flows, c)
		call := f.expr(c)
		f.flows = f.flows[:len(f.flows)-1]
		code := call.at(precAssign)
		if strings.Contains(code, yields_) {
			return f.own("function*()") + generator(code), c
		}
		if !strings.HasPrefix(bare(code), "console.") {
			code = lasting(js{code, max(call.prec, precAssign)})
		}
		return f.own("()=>") + code, c
	}
	fun, args, to := f.parts(c, true)
	if args != "" {
		args = "," + args
	}
	return fun.at(precAssign) + args, to
}

// goStmt starts a goroutine. It runs when the current one has to wait.
func (f *fn) goStmt(x *ast.GoStmt) {
	f.lines(f.ahead(false, func(t *turns) { t.deferred(x.Call) }))
	if !f.p.recovers(x.Call) { // which does nothing there
		code, _ := f.later(x.Call)
		f.line(f.use("$go") + "(" + code + ");")
	}
}

// keep evaluates e before its turn. The value has a name from then on, and belongs to nobody
// else.
func (f *fn) keep(e ast.Expr) {
	tv := f.p.info.Types[e]
	if tv.Value != nil || tv.IsNil() || tv.IsType() || f.kept[e] != "" && (isTuple(tv.Type) || !owned(tv.Type) || f.fresh(e)) {
		return
	}
	code := ""
	if isTuple(tv.Type) {
		code = f.expr(e).at(precAssign)
	} else {
		code = f.value(e, types.Default(tv.Type))
	}
	name := f.temp()
	f.line("const " + name + "=" + code + ";")
	f.keepAs(e, name)
}

// waits reports whether something can come between a panic and the end of the page: a
// deferred call, or package fmt, which recovers when a method that it calls panics.
func (b *builder) waits() bool {
	return b.finds("waits", func(f *fn, n ast.Node) bool {
		switch n := n.(type) {
		case *ast.DeferStmt:
			return true
		case *ast.ImportSpec:
			return n.Path.Value == `"fmt"`
		}
		return false
	})
}
