package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The translator may refuse whatever it wants, but it may not fail itself. The strangest Go is in the files
// that Go tests its own compiler with, and much ordinary Go is in the standard library. So this names every
// function in them on a page of its own, and only looks for failures.

const failure = "the translator itself failed"

// functions asks for them all. Nobody runs what comes out.
func (r *result) functions(p *platform, part, dir string) error {
	if err := write(filepath.Join(dir, "go.mod"), p.mod("site")); err != nil {
		return err
	}
	from, err := librarySource()
	if err != nil {
		return err
	}
	names := map[page]string{}
	var groups [][]page
	files, packages, generic := 0, 0, 0
	// add puts files of one package into the module, with a page for each function.
	add := func(name string, sources map[string]string) error {
		folder := folderOf(len(groups))
		var group []page
		var code strings.Builder
		var parsed []*ast.File
		fset := token.NewFileSet()
		for _, file := range slices.Sorted(maps.Keys(sources)) {
			f, err := parser.ParseFile(fset, file, sources[file], parser.SkipObjectResolution)
			if err != nil {
				return nil // some of Go's tests look what the compiler says to that
			}
			parsed = append(parsed, f)
		}
		chosen := withTypes(fset, parsed, from)
		for _, f := range parsed {
			if len(group) == 0 {
				code.Reset()
				fmt.Fprintf(&code, "package %s\n\nimport goweb %q\n\ntype goWebState struct{ N int }\n\nfunc goWebOpen(s *goWebState, b *goweb.Browser, start goweb.Start) {}\n", f.Name.Name, p.path+"/web")
			}
			for _, d := range f.Decls {
				expression := nameable(d)
				if expression == "" {
					if expression = chosen[d]; expression == "" {
						continue
					}
					generic++
				}
				n := len(group)
				fmt.Fprintf(&code, "\nfunc goWebDo%d(s *goWebState, b *goweb.Browser, e goweb.Event) {\n\tf := %s\n\t_ = f\n}\n\nvar GoWeb%d = goweb.Page[goWebState]{Open: goWebOpen, Actions: []goweb.Action[goWebState]{{Name: \"a\", Do: goWebDo%d}}}\n", n, expression, n, n)
				q := page{Path: "site/" + folder, Var: fmt.Sprintf("GoWeb%d", n)}
				names[q] = name + " " + strings.NewReplacer("(*", "", ")", "").Replace(expression)
				group = append(group, q)
			}
		}
		if len(group) == 0 {
			return nil
		}
		groups = append(groups, group)
		for file, text := range sources {
			if err := write(filepath.Join(dir, folder, file), text); err != nil {
				return err
			}
		}
		return write(filepath.Join(dir, folder, "goweb.go"), code.String())
	}

	root, err := command(".", nil, "go", "env", "GOROOT")
	if err != nil {
		return err
	}
	folder := filepath.Join(strings.TrimSpace(root), "test")
	err = filepath.WalkDir(folder, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(file) != ".go" {
			return err
		}
		text, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(folder, file)
		if err != nil || strings.Contains(name, ".dir") || !strings.HasPrefix(string(text), "// ") {
			return err
		}
		before := len(groups)
		err = add(filepath.ToSlash(name), map[string]string{"prog.go": string(text)})
		files += len(groups) - before
		return err
	})
	if err != nil {
		return err
	}

	// Nobody else may ask for the internal packages, and assembly can't be translated.
	list, err := command(".", []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}, "go", "list", "-json=ImportPath,Dir,GoFiles,Imports,SFiles", "std")
	if err != nil {
		return err
	}
	for d := json.NewDecoder(strings.NewReader(list)); ; {
		var lib struct {
			ImportPath, Dir          string
			GoFiles, Imports, SFiles []string
		}
		if err := d.Decode(&lib); err == io.EOF {
			break
		} else if err != nil {
			return err
		}
		internal := func(path string) bool {
			return strings.Contains("/"+path+"/", "/internal/") || strings.HasPrefix(path, "vendor/") || strings.HasPrefix(path, "golang.org/")
		}
		if internal(lib.ImportPath) || slices.ContainsFunc(lib.Imports, internal) || len(lib.SFiles) > 0 || lib.ImportPath == "unsafe" {
			continue
		}
		sources := map[string]string{}
		for _, file := range lib.GoFiles {
			text, err := os.ReadFile(filepath.Join(lib.Dir, file))
			if err != nil {
				return err
			}
			sources[file] = string(text)
		}
		before := len(groups)
		if err := add(lib.ImportPath, sources); err != nil {
			return err
		}
		packages += len(groups) - before
	}

	answers, err := p.translate(dir, "export default 1", groups, patience)
	accepted := 0
	var failed []*test
	for q, reasons := range answers {
		if len(reasons) == 0 {
			accepted++
		}
		for _, reason := range reasons {
			if strings.Contains(reason, failure) || strings.HasPrefix(reason, crash) || strings.HasPrefix(reason, tooLong) {
				first, _, _ := strings.Cut(reason, "\n")
				failed = append(failed, &test{name: names[q], result: crashed, refused: []string{first}})
				break
			}
		}
	}
	slices.SortFunc(failed, func(a, b *test) int { return strings.Compare(a.name, b.name) })
	fmt.Fprintf(&r.text, "\nEvery function in %d of Go's own test files and in %d standard packages\n", files, packages)
	fmt.Fprintf(&r.text, "  %d are accepted, and %d refused. %d of them are generic, and got types that fit\n", accepted, len(answers)-accepted-len(failed), generic)
	r.add(part, failed)
	for _, t := range failed {
		r.line(t)
	}
	return err
}

// withTypes says how Go code in the same package names its generic functions and methods, for those where this test
// finds types that fit: a number, a text, or one of the package's own.
func withTypes(fset *token.FileSet, files []*ast.File, from types.Importer) map[ast.Decl]string {
	names := map[ast.Decl]string{}
	conf := types.Config{Importer: from, FakeImportC: true, Error: func(error) {}} // some have mistakes on purpose
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}}
	pkg, _ := conf.Check("p", fset, files, info)
	if pkg == nil {
		return names
	}
	var own []types.Type
	for _, id := range pkg.Scope().Names() {
		if o, ok := pkg.Scope().Lookup(id).(*types.TypeName); ok {
			if n, ok := o.Type().(*types.Named); ok && n.TypeParams().Len() == 0 {
				own = append(own, n, types.NewPointer(n))
			}
		}
	}
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || nameable(d) != "" || fn.Name.Name == "_" {
				continue
			}
			o, ok := info.Defs[fn.Name].(*types.Func)
			if !ok {
				continue // init
			}
			strange := false // needs the name of another package
			in := func(q *types.Package) string {
				strange = strange || q != pkg
				return ""
			}
			text, signature := o.Name(), o.Signature()
			if recv := signature.Recv(); recv != nil {
				t := types.Unalias(recv.Type())
				if to, ok := t.(*types.Pointer); ok {
					t = types.Unalias(to.Elem())
				}
				n, ok := t.(*types.Named)
				if !ok {
					continue
				}
				if list := n.TypeParams(); list.Len() > 0 {
					args, ok := choose(list, own...)
					if !ok {
						continue
					}
					if t, err := types.Instantiate(nil, n.Origin(), args, true); err != nil {
						continue
					} else if n, ok = t.(*types.Named); !ok {
						continue
					}
					for m := range n.Methods() {
						if m.Name() == o.Name() {
							signature = m.Signature() // with the receiver's types, for one that has types of its own
						}
					}
				}
				text = "(*" + types.TypeString(n, in) + ")." + text
			}
			if _, value, _, ok := concrete(text, signature, in, own...); ok && !strange {
				if e, err := parser.ParseExpr(value); err == nil && types.CheckExpr(token.NewFileSet(), pkg, token.NoPos, e, nil) == nil {
					names[d] = value
				}
			}
		}
	}
	return names
}

// nameable returns how Go code in the same package names a function or method, or "" if that needs types.
func nameable(d ast.Decl) string {
	f, ok := d.(*ast.FuncDecl)
	if !ok || f.Name.Name == "init" || f.Name.Name == "_" || f.Type.TypeParams != nil {
		return ""
	}
	if f.Recv == nil {
		return f.Name.Name
	}
	if len(f.Recv.List) != 1 {
		return ""
	}
	t := f.Recv.List[0].Type
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	if name, ok := t.(*ast.Ident); ok {
		return "(*" + name.Name + ")." + f.Name.Name
	}
	return ""
}
