package emit

import (
	"embed"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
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

// fromGo are the packages of the standard library that page code can use as they are: their
// code comes from the Go that is installed, apart from what the directory library has.
var fromGo = map[string]bool{
	"cmp": true, "slices": true, "maps": true, "sort": true, "math/bits": true, "context": true,
	"strings": true, "bytes": true, "unicode": true, "unicode/utf8": true, "unicode/utf16": true,
	"container/heap": true, "container/list": true, "container/ring": true, "io": true,
	"path": true, "net/url": true, "net/netip": true, "html": true, "time": true,
	"math": true, "math/cmplx": true, "math/rand": true, "math/rand/v2": true, "encoding/base64": true,
	"bufio": true, "io/fs": true, "log": true,
	"internal/bytealg": true, "internal/byteorder": true, "internal/chacha8rand": true, "internal/oserror": true,
}

// leftOut are files and functions of these packages that page code can do nothing with.
var leftOut = map[string][]string{
	"time":      {"sleep.go", "tick.go", "LoadLocation"}, // timers, and the files of time zones, see zone
	"math/rand": {"globalRandGenerator", "randautoseed", "randseednop"},
	"log":       {"init"}, // it is there for log/slog
	// What asks the processor and changes memory as if it had another type.
	"internal/chacha8rand": {"chacha8_generic.go", "offsetLOONG64HasLSX", "offsetRISCV64HasV"},
}

// ofGo ends the name by which code in the directory library calls what it stands for.
const ofGo = "OfGo"

// readLibrary reads what page code can use of a package of the standard library. For many
// packages that is nothing.
func (prog *Program) readLibrary(l *listed) (*pkg, error) {
	name := l.ImportPath
	p := newPkg(name, "/"+path.Join("library", name))
	p.fixed = name == "unicode" // its tables have several names each
	parse := func(file string, src []byte) (*ast.File, error) {
		return parser.ParseFile(prog.fset, file, src, parser.SkipObjectResolution)
	}
	own := map[string]bool{}
	for _, name := range leftOut[name] {
		own[name] = true
	}
	list, _ := library.ReadDir(p.dir[1:]) // most have no directory there
	for _, file := range list {
		if file.IsDir() {
			continue
		}
		src, err := library.ReadFile(path.Join(p.dir[1:], file.Name()))
		if err != nil {
			return nil, err
		}
		f, err := parse(path.Join(p.dir, file.Name()), src)
		if err != nil {
			return nil, err
		}
		declares(f, own)
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && strings.HasSuffix(id.Name, ofGo) {
				own[id.Name] = true
			}
			return true
		})
		p.files = append(p.files, f)
	}
	if name == "time" {
		prog.zones = filepath.Join(l.Dir, "..", "..", "lib", "time", "zoneinfo.zip")
	}
	if fromGo[name] {
		for _, file := range l.GoFiles {
			if own[file] {
				continue
			}
			file = filepath.Join(l.Dir, file)
			src, err := os.ReadFile(file)
			if err != nil {
				return nil, err
			}
			f, err := parse(file, src)
			if err != nil {
				return nil, err
			}
			without(f, own)
			p.files = append(p.files, f)
		}
	}
	for _, f := range p.files {
		for _, i := range f.Imports {
			p.imports = append(p.imports, strings.Trim(i.Path.Value, `"`))
		}
	}
	return p, nil
}

// checkLibrary runs the type checker on what readLibrary has read, if there is anything. std
// is nil if page code can't name what is in there.
func (prog *Program) checkLibrary(p *pkg, std types.Importer) error {
	if p == nil || len(p.files) == 0 {
		return nil
	}
	name := p.path
	// What is all written here works with what is written here. Go's own code sees the real
	// packages, as page code does.
	if err := prog.checkTypes(p, "", importFunc(func(path string) (*types.Package, error) {
		if q := prog.lib[path]; q != nil && !fromGo[name] {
			return q.types, nil
		}
		return std.Import(path)
	})); err != nil {
		return fmt.Errorf("the library of page code: %w", err)
	}
	prog.lib[name] = p
	prog.libs = append(prog.libs, p)

	if std == nil {
		return nil
	}
	// The variables of both packages and the fields of both types are one place for track.go.
	real, err := std.Import(name)
	if err != nil {
		return err
	}
	for _, n := range p.types.Scope().Names() {
		if v, ok := p.types.Scope().Lookup(n).(*types.Var); ok {
			if o, ok := real.Scope().Lookup(n).(*types.Var); ok {
				prog.first[o] = v
			}
			continue
		}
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
		prog.short[a] = shown(s) != shown(t)
		for f := range t.Fields() {
			if i := fieldIndex(s, f.Name()); i >= 0 {
				prog.first[f] = s.Field(i)
			}
		}
	}
	return nil
}

// declares notes the names that a file declares, a method as Type.Name.
func declares(f *ast.File, names map[string]bool) {
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			names[declared(d)] = true
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					names[s.Name.Name] = true
				case *ast.ValueSpec:
					for _, n := range s.Names {
						names[n.Name] = true
					}
				}
			}
		}
	}
}

func declared(d *ast.FuncDecl) string {
	if d.Recv == nil {
		return d.Name.Name
	}
	return receiverName(d) + "." + d.Name.Name
}

// receiverName returns the name of the type that d is a method of.
func receiverName(d *ast.FuncDecl) string {
	name := ""
	ast.Inspect(d.Recv.List[0].Type, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && name == "" {
			name = id.Name
		}
		return name == ""
	})
	return name
}

// without takes out of a file what is in names, also the methods of such a type, and the
// imports that nothing in the rest needs. A function that something in names still needs gets
// a longer name.
func without(f *ast.File, names map[string]bool) {
	f.Decls = slices.DeleteFunc(f.Decls, func(d ast.Decl) bool {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if names[declared(d)] && names[d.Name.Name+ofGo] {
				d.Name.Name += ofGo
				return false
			}
			return names[declared(d)] || d.Recv != nil && names[receiverName(d)]
		case *ast.GenDecl:
			if d.Tok == token.IMPORT || d.Tok == token.CONST && !separate(d) {
				return false
			}
			d.Specs = slices.DeleteFunc(d.Specs, func(s ast.Spec) bool {
				switch s := s.(type) {
				case *ast.TypeSpec:
					return names[s.Name.Name]
				case *ast.ValueSpec:
					return !slices.ContainsFunc(s.Names, func(n *ast.Ident) bool { return !names[n.Name] })
				}
				return false
			})
			return len(d.Specs) == 0
		}
		return false
	})
	used := map[string]bool{}
	for _, d := range f.Decls {
		if d, ok := d.(*ast.GenDecl); ok && d.Tok == token.IMPORT {
			continue
		}
		ast.Inspect(d, func(n ast.Node) bool {
			if x, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := x.X.(*ast.Ident); ok {
					used[id.Name] = true
				}
			}
			return true
		})
	}
	unused := func(s ast.Spec) bool {
		i, ok := s.(*ast.ImportSpec)
		return ok && i.Name == nil && !used[path.Base(strings.Trim(i.Path.Value, `"`))]
	}
	f.Decls = slices.DeleteFunc(f.Decls, func(d ast.Decl) bool {
		if d, ok := d.(*ast.GenDecl); ok && d.Tok == token.IMPORT {
			d.Specs = slices.DeleteFunc(d.Specs, unused)
			return len(d.Specs) == 0
		}
		return false
	})
	f.Imports = slices.DeleteFunc(f.Imports, func(i *ast.ImportSpec) bool { return unused(i) })
}

// separate reports whether each constant of a declaration says its value itself.
func separate(d *ast.GenDecl) bool {
	for _, s := range d.Specs {
		s := s.(*ast.ValueSpec)
		counts := false
		for _, v := range s.Values {
			ast.Inspect(v, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				counts = counts || ok && id.Name == "iota"
				return true
			})
		}
		if len(s.Values) == 0 || counts {
			return false
		}
	}
	return true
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
	return p != nil && p.types == n.Obj().Pkg() && (prog.other[n.Obj()] || p.path == "fmt" && n.Obj().Name() == "pp" || n.Obj().Name() == "boundsError")
}

// shown names the fields of a struct that JSON can have.
func shown(s *types.Struct) string {
	list := ""
	for i := range s.NumFields() {
		if f := s.Field(i); f.Exported() || f.Embedded() {
			list += f.Name() + " " + types.TypeString(f.Type(), (*types.Package).Name) + " " + s.Tag(i) + "\n"
		}
	}
	return list
}

// fewer reports whether t is a struct type of the directory library that lacks a field which
// JSON has in Go.
func (prog *Program) fewer(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && prog.short[n.Obj()]
}

// canon returns the type of the directory library that stands for t, if t is a type
// of the standard library or a pointer to one, and t itself otherwise. Nothing in the
// library asks for a type that has one of its own inside.
func (prog *Program) canon(t types.Type) types.Type {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		if own := prog.ours(u.Obj()); own != nil {
			if u.TypeArgs().Len() == 0 {
				return own.Type()
			}
			if t, err := types.Instantiate(prog.context, own.Type(), typeArgs(u.TypeArgs()), false); err == nil {
				return t
			}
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
// the page: those that it gets, and methods of the values that it gets. Some also let other
// goroutines go on.
func (prog *Program) callsBack(fn *types.Func) bool {
	sig, seen := fn.Signature(), map[types.Type]bool{}
	if recv := sig.Recv(); recv != nil && (prog.ours(fn) == nil || callable(recv.Type(), seen)) {
		return true
	}
	if name := fn.FullName(); name == "time.Sleep" || name == "runtime.Gosched" || name == "runtime.GC" {
		return true
	}
	for v := range sig.Params().Variables() {
		if callable(v.Type(), seen) {
			return true
		}
	}
	return false
}

// callable reports whether there can be a function or a value with methods inside of a
// value of type t.
func callable(t types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(t)
	if seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Signature, *types.Interface:
		return true
	case *types.Map:
		return callable(u.Key(), seen) || callable(u.Elem(), seen)
	case interface{ Elem() types.Type }: // a pointer, slice or array
		return callable(u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			if callable(f.Type(), seen) {
				return true
			}
		}
	}
	return false
}

// find returns a package of page code or of the directory library, or nil.
func (prog *Program) find(path string) *pkg {
	if p := prog.pkgs[path]; p != nil {
		return p
	}
	return prog.lib[path]
}

// embedded reports whether pos is in the directory library.
func (prog *Program) embedded(pos token.Pos) bool {
	return strings.HasPrefix(prog.fset.Position(pos).Filename, "/library/")
}

// libraryLine names a line of a package that page code has from the standard library, such as
// strings/builder.go:47, or is "" if pos is somewhere else.
func (prog *Program) libraryLine(pos token.Pos) string {
	for _, p := range prog.libs {
		for _, f := range p.files {
			if f.FileStart <= pos && pos < f.FileEnd {
				at := prog.fset.Position(pos)
				return p.path + "/" + filepath.Base(at.Filename) + ":" + strconv.Itoa(at.Line)
			}
		}
	}
	return ""
}
