package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// In Go, each place has a struct of its own, so a = b makes a copy of b. In JavaScript, two
// places can have the same object, and nobody can tell as long as this object stays as it
// is. Most structs do: the records of a list, a point, or what a function gives back is made
// once, and from then on code only reads it. Values of such types are never copied.

// still reports whether nothing in the program changes a struct of the type t after it was
// made.
func (prog *Program) still(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || classOf(n) != object {
		return false
	}
	n = prog.unique(n)
	is, known := prog.stills[n]
	if !known {
		p, s := prog.of[n.Obj().Pkg()], n.Underlying().(*types.Struct)
		// JavaScript that comes with a package may change what it gets and gives.
		is = p != nil && p.adapter == "" && prog.lib[p.path] != p && !prog.changed[outline(s)]
		for f := range s.Fields() {
			is = is && !(f.Embedded() && prog.reached(f)) // see lend
		}
		prog.stills[n] = is
	}
	return is
}

// reached reports whether something may point to the embedded field f, as its methods with a
// pointer receiver do.
func (prog *Program) reached(f *types.Var) bool {
	t := f.Type()
	switch classOf(t) {
	case object:
		n, ok := types.Unalias(t).(*types.Named)
		return !ok || prog.shared[prog.unique(n)]
	case array:
		return prog.arrays[arrayKey(t)]
	}
	return prog.aimed[prog.field(f)]
}

// outline has the names of the fields of a struct. A struct can become one of another type
// that has the same fields, so what happens to one type counts for all of these.
func outline(s *types.Struct) string {
	var names []string
	for f := range s.Fields() {
		names = append(names, f.Id())
	}
	return strings.Join(names, " ")
}

// spread notes the outlines of all other types whose structs can change: something points to
// one of them, so that giving it a new value changes it in place, or it has no name or comes
// from somewhere else, or errors.As may change it.
func (prog *Program) spread() {
	change := func(t types.Type) {
		if s, ok := types.Unalias(t).Underlying().(*types.Struct); ok {
			prog.changed[outline(s)] = true
		}
	}
	for n := range prog.shared {
		change(n)
	}
	for _, p := range prog.pkgs {
		declared := map[ast.Expr]bool{} // struct types that get a name
		for _, file := range p.files {
			ast.Inspect(file, func(n ast.Node) bool {
				if x, ok := n.(*ast.TypeSpec); ok && !x.Assign.IsValid() {
					declared[x.Type] = true
					if t := p.info.TypeOf(x.Name); prog.sets && isError(t) {
						change(t)
					}
				}
				return true
			})
		}
		for e, tv := range p.info.Types {
			switch t := types.Unalias(tv.Type).(type) {
			case *types.Struct:
				if !declared[e] && t.NumFields() > 0 {
					change(t)
				}
			case *types.Named:
				if from := prog.of[t.Obj().Pkg()]; from == nil || from.adapter != "" || prog.lib[from.path] == from {
					change(t)
				}
			}
		}
	}
}

// findChanged notes which structs the code of p changes. That is so when it gives a value to
// one of their fields or to a part of it, and it can be so when something points there. It also
// notes whether errors.As changes the error that a pointer leads to, as new(T) does.
func (prog *Program) findChanged(p *pkg) {
	change := func(t types.Type) {
		if classOf(t) == pointer {
			t = pointee(t)
		}
		if s, ok := types.Unalias(t).Underlying().(*types.Struct); ok {
			prog.changed[outline(s)] = true
		}
	}
	// part notes that e changes, or something in it.
	part := func(e ast.Expr) {
		for {
			switch x := ast.Unparen(e).(type) {
			case *ast.SelectorExpr:
				s := p.info.Selections[x]
				if s == nil {
					return // a variable of another package
				}
				change(s.Recv())
				for _, f := range between(s) {
					change(f.Type())
				}
				if classOf(s.Recv()) == pointer {
					return
				}
				e = x.X
			case *ast.IndexExpr:
				if classOf(p.info.TypeOf(x.X)) != array {
					return
				}
				e = x.X
			case *ast.StarExpr:
				change(p.info.TypeOf(x))
				return
			default:
				return
			}
		}
	}
	simple := map[*ast.Ident]bool{} // see simpleAs
	for _, n := range p.code() {
		ast.Inspect(n, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if prog.simpleAs(p, x) != nil {
					simple[nameIn(x.Fun)] = true
				}
			case *ast.Ident:
				if fn, ok := p.info.Uses[x].(*types.Func); ok && fn.FullName() == "errors.As" && !simple[x] {
					prog.sets = true
				}
			case *ast.AssignStmt:
				for _, l := range x.Lhs {
					part(l)
				}
			case *ast.IncDecStmt:
				part(x.X)
			case *ast.RangeStmt:
				if x.Tok == token.ASSIGN {
					part(x.Key)
					if x.Value != nil {
						part(x.Value)
					}
				}
			case *ast.UnaryExpr:
				if x.Op == token.AND {
					part(x.X)
				}
			case *ast.SliceExpr:
				if classOf(p.info.TypeOf(x.X)) == array {
					part(x.X)
				}
			case *ast.SelectorExpr:
				// A method with a pointer receiver gets the address of x. If it gets that of
				// something embedded, see reached.
				if s := p.info.Selections[x]; s != nil && s.Kind() != types.FieldVal && classOf(s.Recv()) != pointer {
					if classOf(s.Obj().(*types.Func).Signature().Recv().Type()) == pointer {
						part(x.X)
					}
				}
			}
			return true
		})
	}
}

// given returns code for a place of the type t that gets v, a struct or an array which
// belongs to another place already and isn't nil: a copy, or v itself if nobody can tell.
func (b *builder) given(d *decl, t types.Type, v string) string {
	if b.prog.still(t) {
		return v
	}
	return b.copying(d, t, v)
}

// throughPointer reports whether the struct e is what a pointer leads to, which can be nil.
func (f *fn) throughPointer(e ast.Expr) bool {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.StarExpr:
			return true
		case *ast.CallExpr:
			if !f.p.info.Types[x.Fun].IsType() {
				return false
			}
			e = x.Args[0]
		default:
			return false
		}
	}
}
