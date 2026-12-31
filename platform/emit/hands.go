package emit

import (
	"go/ast"
	"go/token"
	"go/types"
)

// unpacked changes a call that gives a built-in function all results of another one. Go's
// compiler puts them into variables first, and so does this with a function of its own:
//
//	append(f())
//	func(a []int, b int) []int { return append(a, b) }(f())
func (p *pkg) unpacked(x *ast.CallExpr) *ast.CallExpr {
	if len(x.Args) != 1 || !p.info.Types[x.Fun].IsBuiltin() || !isTuple(p.info.TypeOf(x.Args[0])) {
		return x
	}
	at, end := x.Pos(), x.End()-1
	call := *x
	call.Args = nil
	list := &ast.FieldList{Opening: at, Closing: at}
	var params []*types.Var
	for given := range p.info.TypeOf(x.Args[0]).(*types.Tuple).Variables() {
		v := types.NewParam(at, p.types, string(rune('a'+len(params)%26)), given.Type())
		name := &ast.Ident{NamePos: at, Name: v.Name()}
		p.info.Defs[name] = v
		list.List = append(list.List, &ast.Field{Names: []*ast.Ident{name}})
		params = append(params, v)
		call.Args = append(call.Args, p.use(at, v))
	}
	tv := p.info.Types[x]
	p.info.Types[&call] = tv
	var does ast.Stmt = &ast.ExprStmt{X: &call}
	var results []*types.Var
	if !tv.IsVoid() {
		does = &ast.ReturnStmt{Return: at, Results: []ast.Expr{&call}}
		results = append(results, types.NewParam(token.NoPos, p.types, "", tv.Type))
	}
	fun := &ast.FuncLit{
		Type: &ast.FuncType{Func: at, Params: list},
		Body: &ast.BlockStmt{Lbrace: at, List: []ast.Stmt{does}, Rbrace: end},
	}
	is := aValue
	is.Type = types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), types.NewTuple(results...), false)
	p.info.Types[fun] = is
	whole := &ast.CallExpr{Fun: fun, Lparen: at, Args: x.Args, Rparen: end}
	p.info.Types[whole] = tv
	return whole
}
