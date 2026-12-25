// Package emit turns page code written in a small, typed part of Go into
// JavaScript modules.
//
// It is not a general Go compiler. It reads the page's packages with Go's own
// parser and type checker, and translates only what it can translate exactly.
// Everything else is refused with the file, the line and the construct, before
// anything is written. README.md in this directory has the list.
package emit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// WebPath is the import path of the package that page code talks to.
const WebPath = "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"

// A Program is a set of type-checked packages that pages are built from.
type Program struct {
	fset *token.FileSet
	root string // positions in messages are relative to this directory
	pkgs map[string]*pkg
	// shared holds the struct types whose values may be changed in place
	// through a pointer, a slice element or a map. See copying. filled holds
	// those that JSON is read into.
	shared, filled map[*types.Named]bool
	sizes          types.Sizes // of values in native Go on a computer with 64 bits
}

// pkg is one package that is not part of the standard library.
type pkg struct {
	path    string
	dir     string
	imports []string
	files   []*ast.File
	types   *types.Package
	info    *types.Info
	funcs   map[*types.Func]*ast.FuncDecl
	inits   []*ast.FuncDecl
	adapter string // JavaScript that goes with the package, or ""
}

// listed is the part of go list's answer that is used.
type listed struct {
	ImportPath string
	Name       string
	Dir        string
	Export     string
	Standard   bool
	GoFiles    []string
	SFiles     []string
	Imports    []string
	Module     *struct {
		Path      string
		Main      bool
		GoVersion string
	}
}

// Error is one reason why page code can't be built.
type Error struct {
	Pos token.Position // Filename is relative to the directory given to Load
	Msg string
}

func (e *Error) Error() string {
	if !e.Pos.IsValid() {
		return e.Msg
	}
	return e.Pos.String() + ": " + e.Msg
}

// Errors is a list of reasons, in source order.
type Errors []*Error

func (l Errors) Error() string {
	const most = 20
	var b strings.Builder
	for i, e := range l {
		if i == most {
			fmt.Fprintf(&b, "\nand %d more", len(l)-most)
			break
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(e.Error())
	}
	return b.String()
}

// Load reads and type-checks the packages that match the patterns, and
// everything they import. The patterns are those of the go command, relative to
// dir. Load runs the go command, and nothing else.
//
// The files are chosen as for GOOS=js and GOARCH=wasm, the only system for
// browsers that the go command knows. So page_js.go is for the browser alone,
// packages use their plain Go code instead of assembly, and the result is the
// same on every computer. Nothing is compiled to WebAssembly.
func Load(dir string, patterns ...string) (*Program, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	args := append([]string{"list", "-deps", "-export", "-json=ImportPath,Name,Dir,Export,Standard,GoFiles,SFiles,Imports,Module", "--"}, patterns...)
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0") // Environ also says that Dir is where we are, so that symbolic links stay
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w\n%s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	var list []*listed
	for dec := json.NewDecoder(bytes.NewReader(out)); ; {
		p := new(listed)
		if err := dec.Decode(p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		list = append(list, p)
	}

	prog := &Program{sizes: types.SizesFor("gc", "wasm"), fset: token.NewFileSet(), root: root, pkgs: map[string]*pkg{}, shared: map[*types.Named]bool{}, filled: map[*types.Named]bool{}}
	export := map[string]string{}
	for _, p := range list {
		if p.Standard {
			export[p.ImportPath] = p.Export
		}
	}
	std := importer.ForCompiler(prog.fset, "gc", func(path string) (io.ReadCloser, error) {
		if export[path] == "" {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(export[path])
	})
	// go list -deps prints a package after everything it imports.
	for _, p := range list {
		if p.Standard {
			continue
		}
		if err := prog.check(p, std); err != nil {
			return nil, err
		}
	}
	for _, p := range prog.pkgs {
		prog.findShared(p)
	}
	return prog, nil
}

type importFunc func(path string) (*types.Package, error)

func (f importFunc) Import(path string) (*types.Package, error) { return f(path) }

func (prog *Program) check(l *listed, std types.Importer) error {
	p := &pkg{path: l.ImportPath, dir: l.Dir, funcs: map[*types.Func]*ast.FuncDecl{}}
	switch {
	case len(l.SFiles) > 0:
		return fmt.Errorf("%s contains assembly, which can't run in a browser", l.ImportPath)
	case l.Module != nil && l.Module.GoVersion != "" && olderThan(l.Module.GoVersion, 1, 22):
		return fmt.Errorf("%s: module %s says go %s; page code needs go 1.22 or newer, because loops share their variable before that", l.ImportPath, l.Module.Path, l.Module.GoVersion)
	}
	for _, name := range l.GoFiles {
		file := filepath.Join(l.Dir, name)
		src, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(prog.fset, file, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		p.files = append(p.files, f)
		if f.GoVersion != "" && olderThan(strings.TrimPrefix(f.GoVersion, "go"), 1, 22) && hasLoop(f) {
			return prog.errorf(f.Pos(), "a //go:build line with %s means that loops share their variable, as they did before Go 1.22; page code can't use that", f.GoVersion)
		}
		for _, group := range f.Comments {
			for _, c := range group.List {
				name, ok := strings.CutPrefix(c.Text, "//goweb:adapter ")
				if !ok {
					continue
				}
				name = strings.TrimSpace(name)
				if p.adapter != "" || name != filepath.Base(name) || !strings.HasSuffix(name, ".js") {
					return prog.errorf(c.Pos(), "goweb:adapter needs the name of one .js file in this directory, once per package")
				}
				js, err := os.ReadFile(filepath.Join(l.Dir, name))
				if err != nil {
					return prog.errorf(c.Pos(), "%v", err)
				}
				p.adapter = string(js)
			}
		}
	}
	p.imports = slices.Sorted(slices.Values(l.Imports))
	p.info = &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits:  map[ast.Node]types.Object{},
		Instances:  map[*ast.Ident]types.Instance{},
	}
	conf := types.Config{
		Sizes: prog.sizes,
		Importer: importFunc(func(path string) (*types.Package, error) {
			if q := prog.pkgs[path]; q != nil {
				return q.types, nil
			}
			return std.Import(path)
		}),
	}
	tp, err := conf.Check(l.ImportPath, prog.fset, p.files, p.info)
	if err != nil {
		return err
	}
	p.types = tp
	for _, f := range p.files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fd.Recv == nil && fd.Name.Name == "init" {
				p.inits = append(p.inits, fd)
				continue
			}
			if fn, ok := p.info.Defs[fd.Name].(*types.Func); ok {
				p.funcs[fn] = fd
			}
		}
	}
	prog.pkgs[p.path] = p
	return nil
}

// hasLoop reports whether f has a loop that declares variables.
func hasLoop(f *ast.File) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ForStmt:
			found = found || x.Init != nil
		case *ast.RangeStmt:
			found = found || x.Tok == token.DEFINE
		}
		return !found
	})
	return found
}

// olderThan reports whether a go version such as "1.21.3" is older than
// major.minor.
func olderThan(version string, major, minor int) bool {
	var a, b int
	if n, _ := fmt.Sscanf(version, "%d.%d", &a, &b); n < 2 {
		return false
	}
	return a < major || a == major && b < minor
}

func (prog *Program) position(pos token.Pos) token.Position {
	p := prog.fset.Position(pos)
	if rel, err := filepath.Rel(prog.root, p.Filename); err == nil && !strings.HasPrefix(rel, "..") {
		p.Filename = filepath.ToSlash(rel)
	}
	return p
}

func (prog *Program) errorf(pos token.Pos, format string, args ...any) *Error {
	return &Error{prog.position(pos), fmt.Sprintf(format, args...)}
}

// where gives a position as file:line.
func (prog *Program) where(pos token.Pos) string {
	p := prog.position(pos)
	return fmt.Sprintf("%s:%d", p.Filename, p.Line)
}
