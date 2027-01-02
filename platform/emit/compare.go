package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// Code that sorts calls package cmp very often. In
//
//	slices.SortFunc(list, func(a, b Item) int {
//		return cmp.Or(cmp.Compare(a.Price, b.Price), strings.Compare(a.Name, b.Name))
//	})
//
// JavaScript needs neither a list for cmp.Or nor the comparison of names that comes too late to
// count: $order(a.Price,b.Price)||$Compare(a.Name,b.Name).

// compares reports whether fn is cmp.Compare for one type. A piece of the runtime stands for it.
func (prog *Program) compares(fn *types.Func) bool {
	made := prog.made[fn]
	return made != nil && made.of.FullName() == "cmp.Compare"
}

// comparer returns that piece for values of the type t.
func (b *builder) comparer(t types.Type) *decl {
	if classOf(t) == text {
		return b.piece("$Compare")
	}
	return b.piece("$order")
}

// either translates x, a call of cmp.Or, if JavaScript's || does the same: zero values have to be
// false there, and nobody can tell that the values behind the first one that counts are missing.
func (f *fn) either(x *ast.CallExpr) (js, bool) {
	t := f.typeOf(x)
	switch classOf(t) {
	case integer, text, boolean:
	default: // NaN counts in Go, and a nil can stand for something in JavaScript
		return js{}, false
	}
	if len(x.Args) == 0 || x.Ellipsis.IsValid() || f.handsOn(x) || slices.ContainsFunc(x.Args[1:], func(e ast.Expr) bool { return !f.plain(e) }) {
		return js{}, false
	}
	v := f.valueJS(x.Args[0], t)
	for _, e := range x.Args[1:] {
		v = binary(v, "||", precOr, f.valueJS(e, t))
	}
	return v, true
}

// plain reports whether e does nothing but give a value, and can't fail.
func (f *fn) plain(e ast.Expr) bool {
	e = ast.Unparen(e)
	if f.kept[e] != "" || f.p.info.Types[e].Value != nil {
		return true
	}
	// all reports whether that also goes for these, and an operation with them only gives a value.
	all := func(list ...ast.Expr) bool {
		return !slices.ContainsFunc(list, func(e ast.Expr) bool { return !isPlain(f.typeOf(e)) || !f.plain(e) })
	}
	switch x := e.(type) {
	case *ast.Ident:
		_, ok := f.p.info.Uses[x].(*types.Var)
		return ok
	case *ast.SelectorExpr:
		s := f.p.info.Selections[x]
		if s == nil {
			_, ok := f.p.info.Uses[x.Sel].(*types.Var)
			return ok
		}
		return s.Kind() == types.FieldVal && !s.Indirect() && f.plain(x.X)
	case *ast.UnaryExpr:
		return x.Op != token.AND && x.Op != token.ARROW && all(x.X)
	case *ast.BinaryExpr:
		switch x.Op {
		case token.QUO, token.REM, token.SHL, token.SHR:
			return false
		}
		return all(x.X, x.Y)
	case *ast.CallExpr:
		if f.handsOn(x) || x.Ellipsis.IsValid() {
			return false
		}
		if f.p.info.Types[x.Fun].IsType() {
			return isPlain(f.typeOf(x)) && all(x.Args...)
		}
		if callee := f.fromLibrary(x); callee != nil {
			switch callee.FullName() {
			case "cmp.Compare", "cmp.Less", "strings.Compare":
				return all(x.Args...)
			}
		}
	}
	return false
}

// isPlain reports whether t is the type of a number, a text or a boolean.
func isPlain(t types.Type) bool {
	switch classOf(t) {
	case integer, floating, text, boolean:
		return true
	}
	return false
}
