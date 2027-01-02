package emit

import (
	"go/ast"
	"go/types"
)

// A pointer to a struct can become one for another type with the same fields. The usual
// reason is a type without methods, for one's own UnmarshalJSON:
//
//	type plain Options
//	return json.Unmarshal(data, (*plain)(o))
//
// The object stays the same, so nothing has to happen in the page. But then the two types
// have the same places: what changes a field of a plain also changes one of an Options. The
// same goes for a slice whose elements are such structs, and so on. The tags of the fields can
// differ, too.

// link finds the types in the code of p that have the same places because of a conversion.
func (prog *Program) link(p *pkg) {
	for _, n := range p.code() {
		ast.Inspect(n, func(n ast.Node) bool {
			if x, ok := n.(*ast.CallExpr); ok && len(x.Args) == 1 && p.info.Types[x.Fun].IsType() {
				from, to := p.info.TypeOf(x.Args[0]), p.info.TypeOf(x)
				if !owned(to) {
					prog.join(from, to)
				} else if classOf(from) == classOf(to) { // a copy, but not of what pointers in it lead to
					prog.joinParts(from, to)
				}
			}
			return true
		})
	}
}

// join notes that a value of the type a can have the same places as one of the type b.
func (prog *Program) join(a, b types.Type) {
	if types.Identical(a, b) || classOf(a) != classOf(b) {
		return
	}
	switch classOf(a) {
	case object:
		for _, t := range []types.Type{a, b} {
			if n, ok := types.Unalias(t).(*types.Named); ok {
				prog.shared[prog.unique(n)] = true
			}
		}
		prog.sameFields(types.Unalias(a).Underlying(), types.Unalias(b).Underlying())
	case array:
		prog.arrays[arrayKey(a)], prog.arrays[arrayKey(b)] = true, true
	}
	prog.joinParts(a, b)
}

// joinParts does so for what is in them.
func (prog *Program) joinParts(a, b types.Type) {
	switch u := types.Unalias(a).Underlying().(type) {
	case *types.Struct:
		if v, ok := types.Unalias(b).Underlying().(*types.Struct); ok && u.NumFields() == v.NumFields() {
			for i := range u.NumFields() {
				prog.join(u.Field(i).Type(), v.Field(i).Type())
			}
		}
	case *types.Map:
		if v, ok := types.Unalias(b).Underlying().(*types.Map); ok {
			prog.join(u.Key(), v.Key())
			prog.join(u.Elem(), v.Elem())
		}
	case *types.Signature:
		if v, ok := types.Unalias(b).Underlying().(*types.Signature); ok {
			for _, l := range [][2]*types.Tuple{{u.Params(), v.Params()}, {u.Results(), v.Results()}} {
				for i := range min(l[0].Len(), l[1].Len()) {
					prog.join(l[0].At(i).Type(), l[1].At(i).Type())
				}
			}
		}
	case *types.Interface:
		if v, ok := types.Unalias(b).Underlying().(*types.Interface); ok && u.NumMethods() == v.NumMethods() {
			for i := range u.NumMethods() {
				prog.joinParts(u.Method(i).Type(), v.Method(i).Type())
			}
		}
	case interface{ Elem() types.Type }: // a pointer, a slice, an array or a channel
		if v, ok := types.Unalias(b).Underlying().(interface{ Elem() types.Type }); ok {
			prog.join(u.Elem(), v.Elem())
		}
	}
}
