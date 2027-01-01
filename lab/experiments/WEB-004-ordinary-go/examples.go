package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build"
	"go/doc"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Examples are what people copy first. The documentation of Go's packages has them, A Tour of Go, and Go by
// Example. Almost all of them show what they do with fmt.Println. If page code doesn't have that, they are changed as
// little as they can be: println shows what it can, and nobody sees the rest. Go runs the same program, and both have
// to write the same.

// The modules with the programs of A Tour of Go and Go by Example. Today the Tour is in a module of 169 MB
// with all of go.dev. This one is its last own version, from May 2021. The programs have the same names today,
// and two about generic code are new.
var collections = []struct{ name, module, folder string }{
	{"A Tour of Go", "golang.org/x/tour@v0.0.0-20210526031051-3891a3eb15c0", "content"},
	{"Go by Example", "github.com/mmcgrana/gobyexample@v0.0.0-20261122024534-0383d41ee84b", "examples"},
}

const documentation = "the documentation of Go's packages"

// Two programs of the Tour can't be compared: one never ends, as it should, and one says on which system it
// runs. In a page that is js, also with Go itself.
var apart = []string{"flowcontrol/forever.go", "flowcontrol/switch.go"}

// An example is a complete program. The more it had to change, the less it helps somebody who copies it.
type example struct {
	*test
	change change
}

type change int

const (
	nothing change = iota // it works as it stands
	advised               // println instead of fmt.Println, as the platform's own message says
	more                  // Go has other rules for what fmt and log can show, so the page has to show it itself
)

func (r *result) examples(p *platform, part, dir string) error {
	prints := &test{name: "fmt.Println", code: "package prog\n\nimport \"fmt\"\n\nfunc goWebMain() { fmt.Println(\"Hello, 世界\") }" + goWebRun}
	if err := p.compareIn(dir+"-fmt", "1.26", []*test{prints}); err != nil {
		return err
	}
	hasFmt := prints.result != refused
	list, err := standardExamples(hasFmt)
	if err != nil {
		return err
	}
	for _, c := range collections {
		found, err := collected(c.name, c.module, c.folder, hasFmt)
		if err != nil {
			return fmt.Errorf("%s: %w", c.name, err)
		}
		list = append(list, found...)
	}
	var tests []*test
	for _, e := range list {
		tests = append(tests, e.test)
	}
	err = p.compareIn(dir, "1.26", tests)
	fmt.Fprintf(&r.text, "\nExamples that people copy: %d programs\n", len(tests))
	r.add(part, tests)
	groups := []string{documentation}
	for _, c := range collections {
		groups = append(groups, c.name)
	}
	for _, name := range groups {
		var units []unit
		var works [more + 1]int
		for _, e := range list {
			if e.group != name || e.result == useless {
				continue
			}
			units = append(units, newUnit(e.refused, 1))
			if e.result == right {
				works[e.change]++
			}
		}
		fmt.Fprintf(&r.text, "  %s: %d programs\n", name, len(units))
		fmt.Fprintf(&r.text, "    %3d work as they stand, %d more with println instead of fmt.Println, and %d more if the page shows the results itself\n", works[nothing], works[advised], works[more])
		if name == documentation {
			r.packages(list)
		}
		r.ranking(units)
	}
	for _, t := range tests {
		r.unusual(t)
	}
	return err
}

// packages says how many examples of each package work.
func (r *result) packages(list []example) {
	var names []string
	all, works := map[string]int{}, map[string]int{}
	for _, e := range list {
		if name, _, _ := strings.Cut(e.name, " "); e.group == documentation && e.result != useless {
			if all[name]++; all[name] == 1 {
				names = append(names, name)
			}
			if e.result == right {
				works[name]++
			}
		}
	}
	var some, none []string
	for _, name := range names {
		if works[name] > 0 {
			some = append(some, fmt.Sprintf("%s %d of %d", name, works[name], all[name]))
		} else {
			none = append(none, fmt.Sprintf("%s %d", name, all[name]))
		}
	}
	fmt.Fprintf(&r.text, "    of these packages: %s\n", strings.Join(some, ", "))
	fmt.Fprintf(&r.text, "    none of these: %s\n", strings.Join(none, ", "))
}

// standardExamples are the examples in the documentation of the standard library that are complete programs
// and say what they print.
func standardExamples(hasFmt bool) ([]example, error) {
	root, err := command(".", nil, "go", "env", "GOROOT")
	if err != nil {
		return nil, err
	}
	src := filepath.Join(strings.TrimSpace(root), "src")
	var list []example
	err = filepath.WalkDir(src, func(folder string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if slices.Contains([]string{"cmd", "internal", "testdata", "vendor"}, d.Name()) {
			return filepath.SkipDir
		}
		set := token.NewFileSet()
		var files []*ast.File
		names, err := filepath.Glob(filepath.Join(folder, "*_test.go"))
		if err != nil {
			return err
		}
		for _, name := range names {
			// Some files are only for another system, or for a package that has two versions.
			if ours, err := build.Default.MatchFile(folder, filepath.Base(name)); err != nil {
				return err
			} else if !ours {
				continue
			}
			f, err := parser.ParseFile(set, name, nil, parser.ParseComments)
			if err != nil {
				return err
			}
			files = append(files, f)
		}
		path, err := filepath.Rel(src, folder)
		if err != nil {
			return err
		}
		for _, e := range doc.Examples(files...) {
			if e.Play == nil || e.Output == "" && !e.EmptyOutput {
				continue
			}
			var text bytes.Buffer
			if err := format.Node(&text, set, e.Play); err != nil {
				return err
			}
			if err := add(&list, documentation, filepath.ToSlash(path)+" Example"+e.Name, text.Bytes(), hasFmt); err != nil {
				return err
			}
		}
		return nil
	})
	return list, err
}

// collected are the programs in a folder of a module.
func collected(group, module, folder string, hasFmt bool) ([]example, error) {
	answer, err := command(".", nil, "go", "mod", "download", "-json", module)
	if err != nil {
		return nil, err
	}
	var place struct{ Dir string }
	if err := json.Unmarshal([]byte(answer), &place); err != nil {
		return nil, err
	}
	var list []example
	root := filepath.Join(place.Dir, folder)
	err = filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(file) != ".go" || strings.HasSuffix(file, "_test.go") {
			return err
		}
		name, err := filepath.Rel(root, file)
		if name = filepath.ToSlash(name); err != nil || slices.Contains(apart, name) {
			return err
		}
		text, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		return add(&list, group, group+": "+name, text, hasFmt)
	})
	return list, err
}

// The types of the packages that examples use.
var standard = importer.Default()

func add(list *[]example, group, name string, text []byte, hasFmt bool) error {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, name, text, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	// An example that doesn't build is found out later.
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	config := types.Config{Importer: standard, Error: func(error) {}}
	config.Check("main", set, []*ast.File{f}, info)
	t := &test{group: group, name: name}
	ast.Inspect(f, func(n ast.Node) bool {
		if s, ok := n.(*ast.RangeStmt); ok {
			_, ok := or(info.Types[s.X].Type).Underlying().(*types.Map)
			t.shuffled = t.shuffled || ok
		}
		return true
	})
	s := &shower{info: info, hasFmt: hasFmt}
	t.code, err = packaged(set, f, s.show)
	*list = append(*list, example{t, s.change})
	return err
}

// A shower lets println show what log would print, and fmt if page code doesn't have it.
type shower struct {
	info   *types.Info
	hasFmt bool
	change change
}

func (s *shower) show(list []ast.Stmt) {
	for i, statement := range list {
		x, ok := statement.(*ast.ExprStmt)
		if !ok {
			continue
		}
		call, ok := x.X.(*ast.CallExpr)
		if !ok {
			continue
		}
		f, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		id, ok := f.X.(*ast.Ident)
		if !ok {
			continue
		}
		from, ok := s.info.Uses[id].(*types.PkgName)
		if !ok || s.hasFmt && from.Imported().Path() == "fmt" {
			continue
		}
		args, leaves, change := call.Args, false, more
		switch from.Imported().Path() + "." + f.Sel.Name {
		case "fmt.Println":
			change = advised
		case "fmt.Print", "log.Print", "log.Println":
		case "fmt.Printf", "log.Printf":
			args = args[1:]
		case "log.Fatal", "log.Fatalln":
			leaves = true
		case "log.Fatalf":
			args, leaves = args[1:], true
		case "os.Exit":
			args, leaves = nil, true
		default:
			continue
		}
		var body []ast.Stmt
		var line []ast.Expr // println shows as many at once as it can
		for _, x := range args {
			t := s.info.Types[x].Type
			if printable(t) {
				line = append(line, x)
				continue
			}
			change = more
			body = append(append(body, printed(line)...), value(x, t, 0)...)
			line = nil
		}
		body = append(body, printed(line)...)
		s.change = max(s.change, change)
		if leaves {
			body = append(body, &ast.ExprStmt{X: &ast.CallExpr{Fun: ast.NewIdent("panic"), Args: []ast.Expr{text("exit")}}})
		}
		list[i] = &ast.BlockStmt{List: body}
	}
}

func printed(line []ast.Expr) []ast.Stmt {
	if len(line) == 0 {
		return nil
	}
	return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{Fun: ast.NewIdent("println"), Args: line}}}
}

// printable says whether println shows a value like fmt.Println.
func printable(t types.Type) bool {
	b, ok := types.Default(or(t)).Underlying().(*types.Basic)
	return ok && b.Info()&(types.IsInteger|types.IsString|types.IsBoolean) != 0 && speaks(t) == ""
}

func or(t types.Type) types.Type {
	if t == nil {
		return types.Typ[types.Invalid]
	}
	return t
}

// speaks names the method that fmt would ask for a text.
func speaks(t types.Type) string {
	methods := types.NewMethodSet(or(t))
	for _, name := range []string{"Error", "String"} {
		if m := methods.Lookup(nil, name); m != nil {
			if s := m.Type().(*types.Signature); s.Params().Len() == 0 && s.Results().Len() == 1 && types.Identical(s.Results().At(0).Type(), types.Typ[types.String]) {
				return name
			}
		}
	}
	return ""
}

// value makes the statements that show a value with println, piece by piece if it has several. What println
// can't show is only calculated.
func value(x ast.Expr, t types.Type, depth int) []ast.Stmt {
	t = types.Default(or(t))
	v := ast.NewIdent(fmt.Sprintf("goWeb%d", depth))
	show := func(x ast.Expr) []ast.Stmt { return printed([]ast.Expr{x}) }
	unseen := []ast.Stmt{&ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{x}}}
	first := &ast.AssignStmt{Lhs: []ast.Expr{v}, Tok: token.DEFINE, Rhs: []ast.Expr{x}}
	if name := speaks(t); name != "" && depth < 4 {
		speak := show(&ast.CallExpr{Fun: &ast.SelectorExpr{X: v, Sel: ast.NewIdent(name)}})
		if _, ok := t.Underlying().(*types.Interface); ok {
			there := &ast.BinaryExpr{X: v, Op: token.NEQ, Y: ast.NewIdent("nil")}
			speak = []ast.Stmt{&ast.IfStmt{Cond: there, Body: &ast.BlockStmt{List: speak}, Else: &ast.BlockStmt{List: show(text("<nil>"))}}}
		}
		return []ast.Stmt{&ast.BlockStmt{List: append([]ast.Stmt{first}, speak...)}}
	}
	var each types.Type
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Kind() == types.Float32:
			return show(&ast.CallExpr{Fun: ast.NewIdent("float64"), Args: []ast.Expr{x}})
		case u.Info()&(types.IsInteger|types.IsFloat|types.IsString|types.IsBoolean) != 0:
			return show(x)
		}
	case *types.Slice:
		each = u.Elem()
	case *types.Array:
		each = u.Elem()
	case *types.Struct:
		body := []ast.Stmt{first}
		for f := range u.Fields() {
			if f.Name() != "_" && (f.Exported() || f.Pkg().Path() == "main") && depth < 4 {
				body = append(body, value(&ast.SelectorExpr{X: v, Sel: ast.NewIdent(f.Name())}, f.Type(), depth+1)...)
			}
		}
		if len(body) > 1 {
			return []ast.Stmt{&ast.BlockStmt{List: body}}
		}
	case *types.Tuple:
		var names []ast.Expr
		var body []ast.Stmt
		for i := range u.Len() {
			name := ast.NewIdent(fmt.Sprintf("goWeb%d_%d", depth, i))
			names = append(names, name)
			body = append(body, value(name, u.At(i).Type(), depth+1)...)
		}
		all := &ast.AssignStmt{Lhs: names, Tok: token.DEFINE, Rhs: []ast.Expr{x}}
		return []ast.Stmt{&ast.BlockStmt{List: append([]ast.Stmt{all}, body...)}}
	case *types.Map:
		return show(&ast.CallExpr{Fun: ast.NewIdent("len"), Args: []ast.Expr{x}})
	}
	if each != nil && depth < 4 {
		return []ast.Stmt{&ast.RangeStmt{Key: ast.NewIdent("_"), Value: v, Tok: token.DEFINE, X: x, Body: &ast.BlockStmt{List: value(v, each, depth+1)}}}
	}
	return unseen
}

func text(s string) ast.Expr { return &ast.BasicLit{Kind: token.STRING, Value: fmt.Sprintf("%q", s)} }
