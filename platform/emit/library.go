package emit

import (
	"embed"
	"fmt"
	"go/parser"
	"go/types"
	"path"
	"strings"
)

// A part of the standard library that page code can use is written in Go, too, in
// the directory library: what has types of its own, such as strconv.NumError, and
// what calls functions of the page, such as errors.Is. It goes the same way as page
// code. A function without a body there is a piece of runtime.go.
//
// The type checker sees only the real library. So the types that it finds in page
// code are not those of this directory, although they have the same names. ours and
// canon lead from one to the other.

//go:embed library
var library embed.FS

// loadLibrary reads what the directory library has for a package of the standard
// library, if it has anything.
func (prog *Program) loadLibrary(name string, std types.Importer) error {
	dir := path.Join("library", name)
	list, err := library.ReadDir(dir)
	if err != nil {
		return nil // page code has nothing of it, or only what expr.go knows
	}
	p := newPkg(name, "/"+dir)
	for _, file := range list {
		if file.IsDir() {
			continue
		}
		src, err := library.ReadFile(path.Join(dir, file.Name()))
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(prog.fset, path.Join(p.dir, file.Name()), src, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		p.files = append(p.files, f)
		for _, i := range f.Imports {
			p.imports = append(p.imports, strings.Trim(i.Path.Value, `"`))
		}
	}
	if len(p.files) == 0 {
		return nil
	}
	if err := prog.checkTypes(p, "", importFunc(func(path string) (*types.Package, error) {
		if q := prog.lib[path]; q != nil {
			return q.types, nil
		}
		return std.Import(path)
	})); err != nil {
		return fmt.Errorf("the library of page code: %w", err)
	}
	prog.lib[name] = p
	prog.libs = append(prog.libs, p)

	// The fields of both types are one place for order.go.
	real, err := std.Import(name)
	if err != nil {
		return err
	}
	for _, n := range p.types.Scope().Names() {
		a, _ := p.types.Scope().Lookup(n).(*types.TypeName)
		b, _ := real.Scope().Lookup(n).(*types.TypeName)
		if a == nil || b == nil {
			continue
		}
		s, _ := a.Type().Underlying().(*types.Struct)
		t, _ := b.Type().Underlying().(*types.Struct)
		if s == nil || t == nil {
			continue
		}
		prog.other[a] = prog.goName(s) != prog.goName(t)
		for f := range t.Fields() {
			if i := fieldIndex(s, f.Name()); i >= 0 {
				prog.first[f] = s.Field(i)
			}
		}
	}
	return nil
}

// ours returns what the directory library has for a function, a method, a variable or
// a type of the standard library, or nil.
func (prog *Program) ours(o types.Object) types.Object {
	if o == nil || o.Pkg() == nil {
		return nil
	}
	p := prog.lib[o.Pkg().Path()]
	if p == nil || p.types == o.Pkg() {
		return nil
	}
	if fn, ok := o.(*types.Func); ok && fn.Signature().Recv() != nil {
		t := types.Unalias(fn.Signature().Recv().Type())
		if ptr, ok := t.(*types.Pointer); ok {
			t = types.Unalias(ptr.Elem())
		}
		n, ok := t.(*types.Named)
		if !ok || types.IsInterface(n) {
			return nil
		}
		own := prog.ours(n.Obj())
		if own == nil {
			return nil
		}
		m, _, _ := types.LookupFieldOrMethod(own.Type(), true, p.types, fn.Name())
		if m, ok := m.(*types.Func); ok {
			return m
		}
		return nil
	}
	if own := p.types.Scope().Lookup(o.Name()); own != nil && (own.Exported() || !o.Exported()) {
		return own
	}
	return nil
}

// shortened reports whether a struct type of the directory library has other fields than
// the one that it stands for.
func (prog *Program) shortened(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil {
		return false
	}
	p := prog.lib[n.Obj().Pkg().Path()]
	return p != nil && p.types == n.Obj().Pkg() && (prog.other[n.Obj()] || p.path == "fmt" && n.Obj().Name() == "pp")
}

// canon returns the type of the directory library that stands for t, if t is a type
// of the standard library or a pointer to one, and t itself otherwise. Nothing in the
// library asks for a type that has one of its own inside.
func (prog *Program) canon(t types.Type) types.Type {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		if own := prog.ours(u.Obj()); own != nil {
			return own.Type()
		}
	case *types.Pointer:
		if e := prog.canon(u.Elem()); e != u.Elem() {
			return types.NewPointer(e)
		}
	}
	return t
}

// doubled reports whether t has a type inside that is in the directory library and in the
// standard library, too.
func (prog *Program) doubled(t types.Type) bool {
	return contains(t, func(t types.Type) bool {
		n, ok := t.(*types.Named)
		if !ok || n.Obj().Pkg() == nil {
			return false
		}
		p := prog.lib[n.Obj().Pkg().Path()]
		return p != nil && (p.types == n.Obj().Pkg() || prog.ours(n.Obj()) != nil)
	})
}

// libraryFunction returns the function called name in the directory library, such as
// strconv.syntaxError, for code in runtime.go that calls it.
func (prog *Program) libraryFunction(name string) *types.Func {
	i := strings.LastIndexByte(name, '.')
	if p := prog.lib[name[:i]]; p != nil {
		if fn, ok := p.types.Scope().Lookup(name[i+1:]).(*types.Func); ok {
			return fn
		}
	}
	panic("emit: the library has no function " + name)
}

// callsBack reports whether a function of the standard library may call functions of
// the page: methods of the values that it gets.
func (prog *Program) callsBack(fn *types.Func) bool {
	switch fn.FullName() {
	case "errors.As":
		return true
	case "errors.New":
		return false
	}
	return fn.Signature().Recv() != nil || prog.ours(fn) != nil
}

// find returns a package of page code or of the directory library, or nil.
func (prog *Program) find(path string) *pkg {
	if p := prog.pkgs[path]; p != nil {
		return p
	}
	return prog.lib[path]
}
