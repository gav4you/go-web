package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Go tests its own packages with functions such as TestIndex. They know nothing of the platform, look at up to
// thousands of results each, and check them. Every one that needs nothing but what everybody can use is a test here,
// together with the parts of its file that it asks for. What it would say about a mistake needs interfaces and fmt, so
// that is taken out: only whether it finds one counts.

// libraries are packages that a page could want. Those for files, networks, processes and threads are left out.
var libraries = strings.Fields(`
	errors fmt strings strconv bytes unicode unicode/utf8 unicode/utf16 sort slices maps cmp iter
	math math/bits math/cmplx math/rand math/rand/v2 math/big time
	container/heap container/list container/ring
	regexp path html html/template text/template text/tabwriter text/scanner net/url bufio io
	encoding/json encoding/base64 encoding/hex encoding/csv encoding/binary hash/crc32 hash/fnv`)

// stand is what the tests get for Go's package testing.
const stand = `package testing

type T struct {
	name  string
	bad   bool
	after []func()
}

// TB is an interface in Go. Here nothing but a test asks for one.
type TB = *T

func (t *T) Fail()            { t.bad = true }
func (t *T) Failed() bool     { return t.bad }
func (t *T) Name() string     { return t.name }
func (t *T) Helper()          {}
func (t *T) Parallel()        {}
func (t *T) Cleanup(f func()) { t.after = append(t.after, f) }

func (t *T) Run(name string, f func(t *T)) bool {
	sub := &T{name: t.name + "/" + name}
	f(sub)
	sub.End()
	if sub.bad {
		t.bad = true
	}
	return !sub.bad
}

func (t *T) End() {
	for i := len(t.after) - 1; i >= 0; i-- {
		t.after[i]()
	}
}

func Short() bool   { return true }
func Verbose() bool { return false }

// Nothing calls these any more when silent is done.

func (t *T) Error(args ...any)                 {}
func (t *T) Errorf(format string, args ...any) {}
func (t *T) Fatal(args ...any)                 {}
func (t *T) Fatalf(format string, args ...any) {}
func (t *T) FailNow()                          {}
func (t *T) Log(args ...any)                   {}
func (t *T) Logf(format string, args ...any)   {}
func (t *T) Skip(args ...any)                  {}
func (t *T) Skipf(format string, args ...any)  {}
func (t *T) SkipNow()                          {}
`

const standPath = "example.test/programs/testing"

// A part is a function, a method, a group of constants, or one line of a declaration.
type part struct {
	decl    ast.Decl
	bad     bool    // it needs something that only Go's own packages may use
	methods []*part // of a type
	start   []*part // functions init that use this variable
}

// A suite is a package of tests. Some are in the package that they test, and may use more of it than others can.
type suite struct {
	name  string
	own   []*ast.File // the package itself, if the tests are in it
	set   *token.FileSet
	stand *types.Package
	pkg   *types.Package
	info  *types.Info
	parts []*part // in the order of the files
	of    map[types.Object]*part
}

type imports struct {
	types.Importer
	stand *types.Package
}

func (i imports) Import(path string) (*types.Package, error) {
	if path == "testing" {
		return i.stand, nil
	}
	return i.Importer.Import(path)
}

// suites makes a test of each of these functions, and of each line in the table with which Go tests fmt.
func suites() ([]*test, error) {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "testing.go", stand, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	pkg, err := (&types.Config{}).Check(standPath, set, []*ast.File{f}, nil)
	if err != nil {
		return nil, err
	}
	from := imports{importer.ForCompiler(set, "source", nil), pkg}
	list, err := command(".", []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}, "go", append([]string{"list", "-json=ImportPath,Dir,GoFiles,TestGoFiles,XTestGoFiles"}, libraries...)...)
	if err != nil {
		return nil, err
	}
	var tests []*test
	for d := json.NewDecoder(strings.NewReader(list)); ; {
		var lib struct {
			ImportPath, Dir                    string
			GoFiles, TestGoFiles, XTestGoFiles []string
		}
		if err := d.Decode(&lib); err == io.EOF {
			return tests, nil
		} else if err != nil {
			return nil, err
		}
		var files [3][]*ast.File
		for i, names := range [][]string{lib.XTestGoFiles, lib.TestGoFiles, lib.GoFiles} {
			for _, name := range names {
				f, err := parser.ParseFile(set, filepath.Join(lib.Dir, name), nil, parser.SkipObjectResolution)
				if err != nil {
					return nil, err
				}
				files[i] = append(files[i], f)
			}
		}
		tests = append(tests, newSuite(lib.ImportPath, set, from, files[0], nil).tests()...)
		tests = append(tests, newSuite(lib.ImportPath, set, from, files[1], files[2]).tests()...)
	}
}

func newSuite(name string, set *token.FileSet, from imports, files, own []*ast.File) *suite {
	l := &suite{name: name, own: own, set: set, stand: from.stand, of: map[types.Object]*part{}}
	l.info = &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	var errs []token.Pos
	conf := types.Config{Importer: from, Error: func(err error) {
		if e, ok := err.(types.Error); ok {
			errs = append(errs, e.Pos)
		}
	}}
	l.pkg, _ = conf.Check(name, set, slices.Concat(own, files), l.info)
	add := func(d ast.Decl, names ...*ast.Ident) {
		p := &part{decl: d}
		l.parts = append(l.parts, p)
		for _, id := range names {
			if o := l.info.Defs[id]; o != nil && id.Name != "init" && id.Name != "_" {
				l.of[o] = p
			}
		}
	}
	for _, f := range files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				l.silent(d)
				add(d, d.Name)
			case *ast.GenDecl:
				var names []*ast.Ident
				for _, s := range d.Specs {
					one := &ast.GenDecl{TokPos: s.Pos(), Tok: d.Tok, Specs: []ast.Spec{s}}
					switch s := s.(type) {
					case *ast.TypeSpec:
						add(one, s.Name)
					case *ast.ValueSpec:
						if d.Tok == token.VAR {
							l.silent(s)
							add(one, s.Names...)
						}
						names = append(names, s.Names...)
					}
				}
				if d.Tok == token.CONST { // each line can depend on those before it
					add(d, names...)
				}
			}
		}
	}
	for _, p := range l.parts {
		p.bad = slices.ContainsFunc(errs, func(at token.Pos) bool { return p.decl.Pos() <= at && at <= p.decl.End() })
		f, ok := p.decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if f.Body == nil {
			p.bad = true
		}
		if f.Recv != nil {
			ast.Inspect(f.Recv.List[0].Type, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && l.of[l.info.Uses[id]] != nil {
					t := l.of[l.info.Uses[id]]
					t.methods = append(t.methods, p)
				}
				return true
			})
		} else if f.Name.Name == "init" {
			ast.Inspect(f.Body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if v, ok := l.info.Uses[id].(*types.Var); ok && l.of[v] != nil {
						l.of[v].start = append(l.of[v].start, p)
					}
				}
				return true
			})
		}
	}
	return l
}

// taken are the methods that say something, or end a test.
var taken = strings.Fields("Error Errorf Fatal Fatalf FailNow Log Logf Skip Skipf SkipNow")

// told returns the method of testing.T that an expression calls, if silent has to look at it.
func (l *suite) told(x ast.Expr) (*ast.CallExpr, *ast.SelectorExpr) {
	call, ok := x.(*ast.CallExpr)
	if !ok {
		return nil, nil
	}
	s, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || l.info.Selections[s] == nil || l.info.Selections[s].Obj().Pkg() != l.stand {
		return nil, nil
	}
	return call, s
}

// silent takes out what a test says. The variables that it would have shown are still used.
func (l *suite) silent(root ast.Node) {
	used := func(args []ast.Expr) (list []ast.Stmt) {
		var names []string
		for _, x := range args {
			ast.Inspect(x, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if v, ok := l.info.Uses[id].(*types.Var); ok && !v.IsField() && v.Parent() != l.pkg.Scope() && v.Pkg() == l.pkg && !slices.Contains(names, id.Name) {
						names = append(names, id.Name)
						list = append(list, &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{ast.NewIdent(id.Name)}})
					}
				}
				_, inner := n.(*ast.FuncLit)
				return !inner
			})
		}
		return list
	}
	calls := func(x ast.Expr) bool {
		found := false
		ast.Inspect(x, func(n ast.Node) bool {
			_, call := n.(*ast.CallExpr)
			found = found || call
			return !found
		})
		return found
	}
	stop := func(why string) ast.Stmt {
		return &ast.ExprStmt{X: &ast.CallExpr{Fun: ast.NewIdent("panic"), Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(why)}}}}
	}
	change := func(list []ast.Stmt) {
		for i, s := range list {
			statement, ok := s.(*ast.ExprStmt)
			if !ok {
				continue
			}
			call, method := l.told(statement.X)
			if call == nil {
				continue
			}
			var body []ast.Stmt
			switch method.Sel.Name {
			case "Error", "Errorf":
				method.Sel = ast.NewIdent("Fail")
				body = append(used(call.Args), &ast.ExprStmt{X: &ast.CallExpr{Fun: method}})
			case "Fatal", "Fatalf", "FailNow":
				body = append(used(call.Args), stop(testFailed))
			case "Log", "Logf":
				body = used(call.Args)
			case "Skip", "Skipf", "SkipNow":
				body = append(used(call.Args), stop("this test skips itself"))
			case "Run":
				if !calls(call.Args[0]) {
					continue
				}
				body = append(used(call.Args[:1]), &ast.ExprStmt{X: &ast.CallExpr{Fun: method, Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: `""`}, call.Args[1]}}})
			default:
				continue
			}
			list[i] = &ast.BlockStmt{List: body}
		}
	}
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BlockStmt:
			change(n.List)
		case *ast.CaseClause:
			change(n.Body)
		case *ast.CommClause:
			change(n.Body)
		}
		return true
	})
}

// libraryTests asks for all of them that pass with Go.
func (r *result) libraryTests(p *platform, part, dir string) error {
	tests, err := suites()
	if err != nil {
		return err
	}
	// Those for time want to be in California.
	defer os.Setenv("TZ", os.Getenv("TZ"))
	os.Setenv("TZ", "America/Los_Angeles")
	if tests, err = passing(filepath.Join(dir, "go"), tests); err != nil {
		return err
	}
	if err := write(filepath.Join(dir, "programs", "testing", "testing.go"), stand); err != nil {
		return err
	}
	err = p.compareIn(dir, "1.26", tests)
	fmt.Fprintf(&r.text, "\nThe tests that Go has for its own packages: %d functions and lines of a table\n", len(tests))
	r.add(part, tests)
	var groups []string
	all, works, next := map[string]int{}, map[string]int{}, map[string]int{}
	for _, t := range tests {
		if !slices.Contains(groups, t.group) {
			groups = append(groups, t.group)
		}
		all[t.group]++
		switch t.result {
		case right:
			works[t.group]++
		case refused:
			// The reasons name what they are about, such as strings.Builder.
			lib, _, _ := strings.Cut(t.name, " ")
			of := path.Base(strings.TrimSuffix(lib, "/v2")) + "."
			if !slices.ContainsFunc(t.refused, func(s string) bool { return !strings.Contains(s, of) && !strings.Contains(s, lib+".") }) {
				next[t.group]++
			}
		}
	}
	fmt.Fprintf(&r.text, "  %-26s %5s  %5s  %s\n", "", "tests", "right", "wait only for more of the package itself")
	for _, g := range groups {
		fmt.Fprintf(&r.text, "  %-26s %5d  %5d  %5d\n", g, all[g], works[g], next[g])
	}
	for _, t := range tests {
		r.unusual(t)
	}
	return err
}

// passing leaves out the tests that Go itself doesn't pass here, because they skip themselves or need more of Go's
// own files. One program runs them all.
func passing(dir string, tests []*test) ([]*test, error) {
	files := map[string]string{
		"go.mod":             "module example.test/programs\n\ngo 1.26\n",
		"testing/testing.go": stand,
	}
	for i, t := range tests {
		files[folderOf(i)+"/prog/prog.go"] = t.code
	}
	for file, text := range files {
		if err := write(filepath.Join(dir, file), text); err != nil {
			return nil, err
		}
	}
	broken, err := unbuildable(dir, nil, "./.../prog")
	if err != nil {
		return nil, err
	}
	var names, list strings.Builder
	for i := range tests {
		if name := folderOf(i); !slices.Contains(broken, name) {
			fmt.Fprintf(&names, "\t%s %q\n", name, "example.test/programs/"+name+"/prog")
			fmt.Fprintf(&list, "\t%q: %s.GoWebRun,\n", name, name)
		}
	}
	if err := write(filepath.Join(dir, "all", "main.go"), strings.NewReplacer("NAMES", names.String(), "LIST", list.String()).Replace(allMain)); err != nil {
		return nil, err
	}
	out, _, err := runGo(dir, "all")
	if err != nil {
		return nil, err
	}
	var good []*test
	for i, t := range tests {
		if strings.Contains(out, "good "+folderOf(i)+"\n") {
			good = append(good, t)
		}
	}
	return good, nil
}

const allMain = `package main

import (
	"fmt"
	"time"

NAMES)

func main() {
	for name, run := range map[string]func(){
LIST	} {
		done := make(chan bool, 1)
		go func() {
			defer func() { done <- recover() == nil }()
			run()
		}()
		select {
		case good := <-done:
			if good {
				fmt.Println("good", name)
			}
		case <-time.After(time.Minute):
		}
	}
}
`

const testFailed = "the test finds a mistake"

// tests are the functions for testing, and for fmt also the lines of its table.
func (l *suite) tests() (list []*test) {
	for _, p := range l.parts {
		switch d := p.decl.(type) {
		case *ast.FuncDecl:
			o, ok := l.info.Defs[d.Name].(*types.Func)
			if !ok || d.Recv != nil || !strings.HasPrefix(d.Name.Name, "Test") {
				continue
			}
			if s := o.Signature(); s.Params().Len() != 1 || s.TypeParams() != nil || types.TypeString(s.Params().At(0).Type(), nil) != "*"+standPath+".T" {
				continue
			}
			run := fmt.Sprintf("\nfunc GoWebRun() {\n\tt := &testing.T{}\n\t%s(t)\n\tt.End()\n\tif t.Failed() {\n\t\tpanic(%q)\n\t}\n\tGoWebOut = \"done\"\n}\n", d.Name.Name, testFailed)
			if code, ok := l.program(run, d.Name); ok {
				list = append(list, &test{group: l.name, name: l.name + " " + d.Name.Name, code: code})
			}
		case *ast.GenDecl:
			if l.name != "fmt" || d.Tok != token.VAR || d.Specs[0].(*ast.ValueSpec).Names[0].Name != "fmtTests" {
				continue
			}
			names := map[string]bool{}
			for _, line := range d.Specs[0].(*ast.ValueSpec).Values[0].(*ast.CompositeLit).Elts {
				line := line.(*ast.CompositeLit).Elts
				name := fmt.Sprintf("fmt Sprintf(%s, %s)", l.show(line[0]), l.show(line[1]))
				// Nobody knows the address of anything in advance.
				if strings.Contains(l.show(line[2]), "PTR") || names[name] {
					continue
				}
				names[name] = true
				run := fmt.Sprintf("\nfunc GoWebRun() { GoWebOut = fmt.Sprintf(%s, %s) }\n", l.show(line[0]), l.show(line[1]))
				if code, ok := l.program(run, line[0], line[1]); ok {
					list = append(list, &test{group: "fmt.Sprintf, line by line", name: name, code: code})
				}
			}
		}
	}
	return list
}

// show gives the code of an expression in one line.
func (l *suite) show(n ast.Node) string {
	var b bytes.Buffer
	format.Node(&b, l.set, n)
	return strings.Join(strings.Fields(b.String()), " ")
}

// program makes a package of run and all that these pieces of the tests need. It isn't ok if one of them is bad.
func (l *suite) program(run string, roots ...ast.Node) (code string, ok bool) {
	ok = true
	wanted := map[*part]bool{}
	from := map[string]string{"testing": standPath} // the path of each package by its name
	var dots []string
	var take func(p *part)
	look := func(root ast.Node) {
		qualified := map[*ast.Ident]bool{}
		ast.Inspect(root, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				qualified[n.Sel] = true
				if s := l.info.Selections[n]; s != nil && s.Obj().Pkg() == l.stand && slices.Contains(taken, n.Sel.Name) {
					ok = false // silent has left it
				}
			case *ast.Ident:
				o := l.info.Uses[n]
				if o == nil {
					o = l.info.Defs[n]
				}
				switch {
				case o == nil:
				case l.of[o] != nil:
					take(l.of[o])
				case o.Pkg() == nil:
				case slices.ContainsFunc(l.own, func(f *ast.File) bool { return f.FileStart <= o.Pos() && o.Pos() < f.FileEnd }):
					if !o.Exported() {
						ok = false
					} else if o.Parent() == l.pkg.Scope() && !slices.Contains(dots, l.name) {
						dots = append(dots, l.name)
					}
				default:
					if name, is := o.(*types.PkgName); is {
						path := name.Imported().Path()
						if path == "testing" || path == standPath {
							path = standPath
						}
						// flag is for those who start a test by hand.
						if strings.Contains("/"+path+"/", "/internal/") || path == "flag" || from[n.Name] != "" && from[n.Name] != path {
							ok = false
						}
						from[n.Name] = path
					} else if o.Pkg() != l.pkg && o.Parent() == o.Pkg().Scope() && !qualified[n] && !slices.Contains(dots, o.Pkg().Path()) {
						dots = append(dots, o.Pkg().Path())
					}
				}
			}
			return ok
		})
	}
	take = func(p *part) {
		if wanted[p] || !ok {
			return
		}
		wanted[p] = true
		if p.bad {
			ok = false
			return
		}
		look(p.decl)
		for _, m := range slices.Concat(p.methods, p.start) {
			take(m)
		}
	}
	for _, root := range roots {
		look(root)
	}
	if !ok {
		return "", false
	}
	var b bytes.Buffer
	if !strings.Contains(run, "testing.") && !uses(l, wanted, "testing") {
		delete(from, "testing")
	}
	if strings.Contains(run, "fmt.") {
		from["fmt"] = "fmt"
	}
	// Some tests show the name of a type, and that has the name of its package.
	fmt.Fprintf(&b, "package %s\n\nimport (\n", l.pkg.Name())
	for _, name := range slices.Sorted(maps.Keys(from)) {
		fmt.Fprintf(&b, "\t%s %q\n", name, from[name])
	}
	for _, path := range dots {
		fmt.Fprintf(&b, "\t. %q\n", path)
	}
	b.WriteString(")\n\nvar GoWebOut string\n")
	b.WriteString(run)
	for _, p := range l.parts {
		if wanted[p] {
			b.WriteString("\n")
			if err := format.Node(&b, l.set, p.decl); err != nil {
				return "", false
			}
			b.WriteString("\n")
		}
	}
	return b.String(), true
}

// uses says whether one of these parts names a package.
func uses(l *suite, wanted map[*part]bool, name string) bool {
	found := false
	for p := range wanted {
		ast.Inspect(p.decl, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == name {
				_, is := l.info.Uses[id].(*types.PkgName)
				found = found || is
			}
			return !found
		})
	}
	return found
}
