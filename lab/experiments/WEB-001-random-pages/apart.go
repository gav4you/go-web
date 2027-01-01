package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"math/rand/v2"
	"slices"
	"strings"
)

// Go Web looks for struct types that nothing in the whole page changes through a second name, such as a pointer. It
// can replace a value of such a type where it would have to change the others, and it doesn't always copy them.
// Ordinary pages have many types like that. In random ones, something points to nearly every struct. So apart takes
// all of that out of a page for some of its types.
func (c *checker) apart(code string, seed uint64) string {
	r := rand.New(rand.NewPCG(seed, 7))
	var names []string
	for _, line := range strings.Split(code, "\n") {
		if name, ok := strings.CutPrefix(line, "type T"); ok && strings.HasSuffix(name, " struct {") {
			names = append(names, "T"+strings.TrimSuffix(name, " struct {"))
		}
	}
	names = slices.DeleteFunc(names, func(string) bool { return len(names) > 1 && r.IntN(3) == 0 })
	for range 10 {
		s := c.check(code)
		if s.file == nil {
			return ""
		}
		var offsets []int
		for _, m := range s.second() {
			if slices.Contains(names, m.name) {
				offsets = append(offsets, int(m.pos-s.file.FileStart))
			}
		}
		if len(offsets) == 0 {
			return code
		}
		if code = c.without(code, offsets...); code == "" {
			return ""
		}
	}
	return ""
}

// A mark is a place that changes a value of a struct type through a second name, or can do so later.
type mark struct {
	name string
	pos  token.Pos
}

// second finds all of them: the address of a variable, or a method that takes it, a field of an element that is
// assigned, and JSON that is read into something.
func (s source) second() (marks []mark) {
	typeOf := func(e ast.Expr) types.Type {
		if t := s.info.TypeOf(e); t != nil {
			return t
		}
		return types.Typ[types.Invalid]
	}
	add := func(t types.Type, pos token.Pos) {
		if n, ok := types.Unalias(t).(*types.Named); ok && under[*types.Struct](n) {
			marks = append(marks, mark{n.Obj().Name(), pos})
		}
	}
	// parts are the structs that a selection goes through, because they are embedded.
	parts := func(x *types.Selection, pos token.Pos) {
		t := x.Recv()
		for _, i := range x.Index()[:len(x.Index())-1] {
			if p, ok := t.Underlying().(*types.Pointer); ok {
				t = p.Elem()
			}
			t = t.Underlying().(*types.Struct).Field(i).Type()
			add(t, pos)
		}
	}
	// all are the values that e is a part of.
	all := func(e ast.Expr) {
		pos := e.Pos()
		for {
			e = ast.Unparen(e)
			add(typeOf(e), pos)
			switch x := e.(type) {
			case *ast.SelectorExpr:
				selected := s.info.Selections[x]
				if selected == nil {
					return
				}
				parts(selected, pos)
				if under[*types.Pointer](typeOf(x.X)) {
					return
				}
				e = x.X
			case *ast.IndexExpr:
				if !under[*types.Array](typeOf(x.X)) {
					return
				}
				e = x.X
			default:
				return
			}
		}
	}
	assigned := func(e ast.Expr) {
		for {
			switch x := ast.Unparen(e).(type) {
			case *ast.SelectorExpr:
				if s.info.Selections[x] == nil || under[*types.Pointer](typeOf(x.X)) {
					return
				}
				if _, ok := ast.Unparen(x.X).(*ast.IndexExpr); ok {
					all(x.X)
				}
				e = x.X
			case *ast.IndexExpr:
				e = x.X
			default:
				return
			}
		}
	}
	seen := map[types.Type]bool{}
	var read func(t types.Type, pos token.Pos)
	read = func(t types.Type, pos token.Pos) {
		if seen[t] {
			return
		}
		seen[t] = true
		add(t, pos)
		switch u := t.Underlying().(type) {
		case interface{ Elem() types.Type }: // a pointer, a slice, an array or a map
			read(u.Elem(), pos)
		case *types.Struct:
			for f := range u.Fields() {
				read(f.Type(), pos)
			}
		}
	}
	ast.Inspect(s.file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.UnaryExpr:
			if _, fresh := ast.Unparen(x.X).(*ast.CompositeLit); x.Op == token.AND && !fresh {
				all(x.X)
			}
		case *ast.SelectorExpr:
			selected := s.info.Selections[x]
			if selected == nil || selected.Kind() == types.FieldVal {
				break
			}
			if r := selected.Obj().(*types.Func).Signature().Recv(); r != nil && under[*types.Pointer](r.Type()) {
				parts(selected, x.Pos())
				if under[*types.Struct](typeOf(x.X)) {
					all(x.X)
				}
			}
		case *ast.CallExpr:
			if f, ok := x.Fun.(*ast.SelectorExpr); ok && f.Sel.Name == "Unmarshal" && len(x.Args) == 2 {
				clear(seen)
				read(typeOf(x.Args[1]), x.Pos())
			}
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				assigned(l)
			}
		case *ast.IncDecStmt:
			assigned(x.X)
		case *ast.RangeStmt:
			for _, l := range []ast.Expr{x.Key, x.Value} {
				if l != nil {
					assigned(l)
				}
			}
		}
		return true
	})
	return marks
}

func under[T types.Type](t types.Type) bool { _, ok := t.Underlying().(T); return ok }
