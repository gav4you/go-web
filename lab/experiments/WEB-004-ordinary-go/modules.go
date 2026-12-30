package main

import (
	_ "embed"
	"fmt"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// 64 popular modules with functions that a page could want, in fixed versions, and up to six packages
// of each.
var (
	//go:embed modules/go.mod.txt
	modulesMod string
	//go:embed modules/go.sum.txt
	modulesSum string
	//go:embed modules/packages.txt
	modulePackages string
)

var oldGo = regexp.MustCompile(`^go 1\.(\d|1\d|2[01])(\.|$)`)

// A function is an exported function or method of a module.
type function struct {
	module, name string
	refused      []string
}

type survey struct {
	modules, packages int
	old, silent       int // modules whose go.mod asks for Go 1.21 or older, or for nothing
	functions         []*function
}

// askModules asks the platform for each function: could page code use it?
func (p *platform) askModules(dir string) (*survey, error) {
	browser := []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0", "GOFLAGS=-mod=mod"}
	mod := plain(modulesMod) + fmt.Sprintf("\nrequire %s v0.0.0\n\nreplace %s => %q\n", p.path, p.path, filepath.ToSlash(p.dir))
	if err := write(filepath.Join(dir, "go.mod"), mod); err != nil {
		return nil, err
	}
	if err := write(filepath.Join(dir, "go.sum"), plain(modulesSum)); err != nil {
		return nil, err
	}
	s := &survey{}
	var paths, modules []string
	lines := strings.Split(strings.TrimSpace(plain(modulePackages)), "\n")
	for _, line := range lines {
		module, path, _ := strings.Cut(line, " ")
		paths = append(paths, path)
		if !slices.Contains(modules, module) {
			modules = append(modules, module)
		}
	}
	s.packages, s.modules = len(paths), len(modules)
	versions, err := command(dir, browser, "go", append([]string{"list", "-m", "-f", "go {{.GoVersion}}"}, modules...)...)
	if err != nil {
		return nil, err
	}
	for version := range strings.Lines(versions) {
		if version = strings.TrimSpace(version); version == "go" {
			s.silent++
		} else if oldGo.MatchString(version) {
			s.old++
		}
	}

	// The compiler's own notes say which functions a package has.
	list, err := command(dir, browser, "go", append([]string{"list", "-deps", "-export", "-f", "{{.ImportPath}} {{.Export}}"}, paths...)...)
	if err != nil {
		return nil, err
	}
	notes := map[string]string{}
	for line := range strings.Lines(list) {
		path, file, _ := strings.Cut(strings.TrimSpace(line), " ")
		notes[path] = file
	}
	imports := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) { return os.Open(notes[path]) })
	var groups [][]page
	pageOf := map[page]*function{}
	for i, line := range lines {
		module, path, _ := strings.Cut(line, " ")
		lib, err := imports.Import(path)
		if err != nil {
			return nil, err
		}
		folder := fmt.Sprintf("p%03d", i)
		var code strings.Builder
		fmt.Fprintf(&code, "package page\n\nimport (\n\tlib %q\n\n\t%q\n)\n\ntype State struct{ N int }\n\nfunc open(s *State, b *web.Browser, start web.Start) {}\n", path, p.path+"/web")
		var group []page
		// Generic code can only be used with certain types, so it gets some that fit.
		in := func(q *types.Package) string {
			if q == lib {
				return "lib"
			}
			return q.Name()
		}
		here := types.NewPackage("page", "page")
		here.Scope().Insert(types.NewPkgName(token.NoPos, here, "lib", lib))
		add := func(name, expression string) {
			f := &function{module: module, name: path + "." + name}
			s.functions = append(s.functions, f)
			if e, err := parser.ParseExpr(expression); err != nil || types.CheckExpr(token.NewFileSet(), here, token.NoPos, e, nil) != nil {
				f.refused = []string{"page code can't use generic code for which this test finds no types"}
				return
			}
			n := len(group)
			fmt.Fprintf(&code, "\nfunc do%d(s *State, b *web.Browser, e web.Event) {\n\tf := %s\n\t_ = f\n}\n\nvar P%d = web.Page[State]{Open: open, Actions: []web.Action[State]{{Name: \"a\", Do: do%d}}}\n", n, expression, n, n)
			q := page{Path: "example.test/modules/" + folder, Var: fmt.Sprintf("P%d", n)}
			pageOf[q] = f
			group = append(group, q)
		}
		for _, id := range lib.Scope().Names() {
			switch o := lib.Scope().Lookup(id).(type) {
			case *types.Func:
				if o.Exported() {
					_, value, _, _ := concrete("lib."+id, o.Signature(), in)
					add(id, value)
				}
			case *types.TypeName:
				named, ok := o.Type().(*types.Named)
				if !ok || !o.Exported() || o.IsAlias() || types.IsInterface(named) {
					continue
				}
				full := types.TypeString(named, in)
				if list := named.TypeParams(); list.Len() > 0 {
					full = ""
					if args, ok := choose(list); ok {
						t, _ := types.Instantiate(nil, named, args, false)
						named = t.(*types.Named)
						full = types.TypeString(named, in)
					}
				}
				for m := range named.Methods() {
					if m.Exported() {
						value := ""
						if full != "" {
							_, value, _, _ = concrete("(*"+full+")."+m.Name(), m.Signature(), in)
						}
						add(id+"."+m.Name(), value)
					}
				}
			}
		}
		if len(group) == 0 {
			continue
		}
		groups = append(groups, group)
		if err := write(filepath.Join(dir, folder, "page.go"), code.String()); err != nil {
			return nil, err
		}
	}
	answers, err := p.translate(dir, "export default 1", groups, patience)
	for q, f := range pageOf {
		f.refused = answers[q]
	}
	return s, err
}
