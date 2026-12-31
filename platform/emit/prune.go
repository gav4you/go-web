package emit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

// Go's compiler first leaves out what it sees at once that it never runs:
//
//	const debug = false
//
//	if debug {              // the condition is a constant
//		fmt.Println(orders)
//	}
//	switch runtime.GOOS {   // so is this, and only one of the cases is left
//	case "windows":
//		…
//	}
//	return total
//	fmt.Println("done")     // nothing comes after a return
//
// Page code does the same, by the same rules, and before anything else looks at it. So such code
// costs a page nothing, and it may use what page code can't. It also has to be the same code that
// the rest of Go's compiler sees, because that decides which variables are in memory and what
// type is in an interface. See staticBool, terminates, forStmt and switchStmt in Go's
// cmd/compile/internal/noder/writer.go.

// prune takes such code out of p.
func (p *pkg) prune() {
	r := &pruner{p, map[*ast.BranchStmt]bool{}}
	for _, f := range p.files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.BlockStmt:
				x.List = r.run(x.List)
			case *ast.CaseClause:
				x.Body = r.run(x.Body)
			case *ast.CommClause:
				x.Body = r.run(x.Body)
			case *ast.LabeledStmt:
				x.Stmt = r.left(x.Stmt)
			case *ast.IfStmt:
				if x.Else != nil {
					x.Else = r.left(x.Else)
				}
				if _, empty := x.Else.(*ast.EmptyStmt); empty {
					x.Else = nil
				}
			case *ast.RangeStmt:
				if isFunction(p.info.TypeOf(x.X)) {
					r.leave(x.Body)
				}
			}
			return true
		})
	}
	p.inits = slices.DeleteFunc(p.inits, func(d *ast.FuncDecl) bool { return len(d.Body.List) == 0 })
}

type pruner struct {
	p      *pkg
	leaves map[*ast.BranchStmt]bool // see leave
}

// leave notes each break and continue that ends a round of a loop over a function, whose body this
// is. For Go, it is a function of its own, and these are its return statements. See editBranch in
// Go's cmd/compile/internal/rangefunc/rewrite.go.
func (r *pruner) leave(body *ast.BlockStmt) {
	// loop says that at is in a loop inside of the body, and choice that it is in something that a break ends.
	var look func(at ast.Node, loop, choice bool)
	look = func(at ast.Node, loop, choice bool) {
		ast.Inspect(at, func(n ast.Node) bool {
			if n == at {
				return true
			}
			switch x := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ForStmt:
				look(x, true, true)
				return false
			case *ast.RangeStmt:
				if !isFunction(r.p.info.TypeOf(x.X)) {
					look(x, true, true)
				}
				return false
			case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
				look(x, loop, true)
				return false
			case *ast.BranchStmt:
				if x.Label != nil {
					to := r.p.info.Uses[x.Label].Pos()
					r.leaves[x] = to < body.Pos() || to > body.End()
				} else {
					r.leaves[x] = x.Tok == token.CONTINUE && !loop || x.Tok == token.BREAK && !choice
				}
			}
			return true
		})
	}
	look(body, false, false)
}

// isFunction reports whether a value of type t is a function, also in generic code.
func isFunction(t types.Type) bool {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Signature:
		return true
	case *types.Interface:
		for e := range u.EmbeddedTypes() {
			if union, ok := e.(*types.Union); ok {
				e = union.Term(0).Type()
			}
			if isFunction(e) {
				return true
			}
		}
	}
	return false
}

// run returns what is left of a list of statements. What follows a return, a goto or a panic goes
// if there is no label behind it.
func (r *pruner) run(list []ast.Stmt) []ast.Stmt {
	label := -1
	for i, s := range list {
		if _, ok := s.(*ast.LabeledStmt); ok {
			label = i
		}
	}
	var some []ast.Stmt
	for i, s := range list {
		ends := r.stops(s)
		some = append(some, r.left(s))
		if ends && i >= label {
			break
		}
	}
	return some
}

// left returns what is left of a statement.
func (r *pruner) left(s ast.Stmt) ast.Stmt {
	switch x := s.(type) {
	case *ast.IfStmt:
		always := r.always(&x.Cond)
		var to ast.Stmt = x.Body
		if always < 0 {
			to = x.Else
			x.Body = &ast.BlockStmt{Lbrace: x.Body.Lbrace, Rbrace: x.Body.Rbrace}
		} else if always > 0 {
			x.Else = nil
		}
		if r.p.info.Types[x.Cond].Value != nil { // otherwise it may do something
			return r.inBlock(s, x.Init, to)
		}
	case *ast.ForStmt:
		if x.Cond != nil && r.always(&x.Cond) < 0 {
			x.Post = nil
			x.Body = &ast.BlockStmt{Lbrace: x.Body.Lbrace, Rbrace: x.Body.Rbrace}
		}
	case *ast.SwitchStmt:
		if to, ok := r.chosen(x); !ok {
			break
		} else if to == nil {
			return r.inBlock(s, x.Init, nil)
		} else {
			to.List, x.Tag, x.Body.List = nil, nil, []ast.Stmt{to}
		}
	}
	return s
}

// inBlock returns a statement for s that is only init and to. Both can be nil.
func (r *pruner) inBlock(s, init, to ast.Stmt) ast.Stmt {
	switch {
	case init != nil && to != nil:
		return &ast.BlockStmt{Lbrace: s.Pos(), List: []ast.Stmt{init, to}, Rbrace: s.End() - 1}
	case init != nil:
		return &ast.BlockStmt{Lbrace: s.Pos(), List: []ast.Stmt{init}, Rbrace: s.End() - 1}
	case to != nil:
		return to
	}
	return &ast.EmptyStmt{Semicolon: s.Pos(), Implicit: true}
}

// always returns 1 if a condition is always true, -1 if it is always false, and 0 if nobody knows.
// It takes out what doesn't matter for that.
func (r *pruner) always(e *ast.Expr) int {
	if v := r.p.info.Types[*e].Value; v != nil {
		if constant.BoolVal(v) {
			return 1
		}
		return -1
	}
	x, ok := (*e).(*ast.BinaryExpr)
	if !ok || x.Op != token.LAND && x.Op != token.LOR {
		return 0
	}
	last := 1 // what decides a || b, and -1 for a && b
	if x.Op == token.LAND {
		last = -1
	}
	a := r.always(&x.X)
	if a == last {
		*e = x.X
		return a
	}
	b := r.always(&x.Y)
	if a == 0 && b != last {
		return 0
	}
	if r.p.info.Types[x.X].Value != nil {
		*e = x.Y
	}
	return b
}

// chosen returns the case of a switch that is always the right one, and nil if there never is one.
func (r *pruner) chosen(x *ast.SwitchStmt) (to *ast.CaseClause, ok bool) {
	is := constant.MakeBool(true)
	if x.Tag != nil {
		if is = r.p.info.Types[x.Tag].Value; is == nil {
			return nil, false
		}
	}
	for _, s := range x.Body.List {
		c := s.(*ast.CaseClause)
		if c.List == nil {
			to = c
		}
		for _, e := range c.List {
			v := r.p.info.Types[e].Value
			if v == nil {
				return nil, false
			}
			if constant.Compare(is, token.EQL, v) {
				return c, !r.fallsOn(c)
			}
		}
	}
	return to, to == nil || !r.fallsOn(to)
}

func (r *pruner) fallsOn(c *ast.CaseClause) bool {
	_, on := falls(c.Body)
	return on
}

// stops reports whether Go's compiler sees at once that nothing comes after s.
func (r *pruner) stops(s ast.Stmt) bool {
	switch s := s.(type) {
	case *ast.BranchStmt:
		return s.Tok == token.GOTO || r.leaves[s]
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		x, ok := ast.Unparen(s.X).(*ast.CallExpr)
		return ok && r.p.info.Types[x.Fun].IsBuiltin() && ownName(x) == "panic"
	case *ast.IfStmt:
		always := r.always(&s.Cond)
		return (always < 0 || r.stops(s.Body)) && (always > 0 || r.stops(s.Else))
	case *ast.BlockStmt:
		for _, s := range slices.Backward(s.List) {
			if _, empty := s.(*ast.EmptyStmt); !empty {
				return r.stops(s)
			}
		}
	}
	return false
}
