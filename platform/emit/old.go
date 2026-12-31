package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

// Before Go 1.22, all rounds of a loop had the same variables. That still is so in modules and
// files that ask for an older Go. It makes a difference if something keeps a variable for longer
// than a round, such as a function literal or a pointer. So the variables of such a loop are
// declared before it, and then the rest of the translator needs no other rules for it:
//
//	for i := 0; i < 3; i++ {           {
//		list = append(list, &i)        	i := 0
//	}                                  	for ; i < 3; i++ {
//	                                   		list = append(list, &i)
//	                                   	}
//	                                   }
//
//	for k, v := range m {              {
//		defer func() { show(k, v) }()  	var k K
//	}                                  	var v V
//	                                   	for k, v = range m {
//	                                   		defer func() { show(k, v) }()
//	                                   	}
//	                                   }

// age does so for the loops of p. It comes before talk, because that makes other loops out of some.
func (prog *Program) age(p *pkg) {
	if len(p.old) == 0 {
		return
	}
	to := map[types.Object]bool{} // the labels that a goto leads to
	for _, n := range p.code() {
		ast.Inspect(n, func(n ast.Node) bool {
			if x, ok := n.(*ast.BranchStmt); ok && x.Tok == token.GOTO {
				to[p.info.Uses[x.Label]] = true
			}
			return true
		})
	}
	made := map[*ast.BlockStmt]bool{}
	outside := func(loop ast.Stmt, vars ...ast.Stmt) ast.Stmt {
		block := &ast.BlockStmt{Lbrace: loop.Pos(), List: append(vars, loop), Rbrace: loop.End() - 1}
		made[block] = true
		return block
	}
	change := func(n ast.Node) ast.Node {
		switch x := n.(type) {
		case *ast.ForStmt:
			if init, ok := x.Init.(*ast.AssignStmt); ok && init.Tok == token.DEFINE && p.old[prog.fset.File(x.For)] && p.keeps(x, init.Lhs...) {
				x.Init = nil
				return outside(x, init)
			}
		case *ast.RangeStmt:
			if x.Tok != token.DEFINE || !p.old[prog.fset.File(x.For)] || !p.keeps(x, x.Key, x.Value) {
				return n
			}
			x.Tok = token.ASSIGN
			var vars []ast.Stmt
			for _, e := range []*ast.Expr{&x.Key, &x.Value} {
				if *e == nil || blank(*e) {
					continue
				}
				id := (*e).(*ast.Ident)
				vars = append(vars, &ast.DeclStmt{Decl: &ast.GenDecl{TokPos: id.NamePos, Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{id}}}}})
				*e = p.use(id.NamePos, p.info.Defs[id].(*types.Var))
			}
			return outside(x, vars...)
		case *ast.LabeledStmt:
			block, ok := x.Stmt.(*ast.BlockStmt)
			if !ok || !made[block] {
				return n
			}
			// break and continue mean the loop itself, and a goto leads to its variables.
			loop := &block.List[len(block.List)-1]
			label := p.info.Defs[x.Label]
			if !to[label] {
				*loop = &ast.LabeledStmt{Label: x.Label, Colon: x.Colon, Stmt: *loop}
				return block
			}
			own := &ast.Ident{NamePos: x.Label.NamePos, Name: x.Label.Name}
			p.info.Defs[own] = types.NewLabel(own.NamePos, p.types, own.Name)
			ast.Inspect(*loop, func(n ast.Node) bool {
				if b, ok := n.(*ast.BranchStmt); ok && b.Tok != token.GOTO && b.Label != nil && p.info.Uses[b.Label] == label {
					p.info.Uses[b.Label] = p.info.Defs[own]
				}
				return true
			})
			*loop = &ast.LabeledStmt{Label: own, Colon: x.Colon, Stmt: *loop}
		}
		return n
	}
	for _, n := range p.code() {
		rewrite(reflect.ValueOf(n), change)
	}
}

// keeps reports whether something in the loop n can keep one of the variables that vars declare:
// a function literal that uses it, or a pointer.
func (p *pkg) keeps(n ast.Stmt, vars ...ast.Expr) bool {
	o := &tracker{open: map[*types.Var]bool{}}
	o.pointers(body{p, n})
	of, kept := map[types.Object]bool{}, false
	for _, e := range vars {
		if id, ok := e.(*ast.Ident); ok && !blank(id) {
			v := p.info.Defs[id].(*types.Var)
			of[v], kept = true, kept || o.open[v]
		}
	}
	ast.Inspect(n, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok {
			ast.Inspect(lit, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				kept = kept || ok && of[p.info.Uses[id]]
				return !kept
			})
		}
		return !kept
	})
	return kept
}
