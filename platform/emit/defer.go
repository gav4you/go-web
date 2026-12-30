package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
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
		e.list = f.temp()
		f.line("const " + e.list + "=[];")
		f.line("try{")
		f.indent++
	}
	f.ends = append(f.ends, e)
	return e.caught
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
	f.line(f.use("$run") + "(" + e.list + ");")
	if result != "" {
		f.line(together("return", result) + ";")
	}
	f.indent--
	f.line("}")
}

// deferStmt puts a call into the list, with the function and the arguments that it has now.
func (f *fn) deferStmt(x *ast.DeferStmt) {
	c, list := x.Call, f.end().list
	if f.p.recovers(c) {
		// This function calls recover when it ends, but not if it ends with a panic: then
		// recover is called by nobody, and finds neither that one nor the one before.
		p := f.temp()
		f.line(list + ".push([" + f.own(p+"=>"+p+"||"+f.use("$recover")+"("+f.end().caught+")") + "]);")
		return
	}
	if f.p.info.Types[c.Fun].IsBuiltin() || f.fromLibrary(c) != nil {
		// There may be no function for this in JavaScript.
		for i, a := range c.Args {
			// The place of a variable doesn't change.
			if i != 1 || f.b.prog.simpleAs(f.p, c) == nil {
				f.keep(a)
			}
		}
		f.unused = c
		f.line(list + ".push([" + f.own("()=>") + f.expr(c).at(precAssign) + "]);")
		return
	}
	if through(f.p, c.Fun) != nil && slices.ContainsFunc(c.Args, f.hasCall) {
		// Go looks whether there is a value in the interface when it has the arguments.
		f.keep(ast.Unparen(c.Fun).(*ast.SelectorExpr).X)
		for _, a := range c.Args {
			f.keep(a)
		}
	}
	fun, args := f.parts(c, true)
	if args != "" {
		args = "," + args
	}
	f.line(list + ".push([" + fun.at(precAssign) + args + "]);")
}

// keep evaluates e before its turn. The value has a name from then on.
func (f *fn) keep(e ast.Expr) {
	tv := f.p.info.Types[e]
	if tv.Value != nil || tv.IsNil() || tv.IsType() || f.kept[e] != "" {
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
	f.kept[e] = name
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
