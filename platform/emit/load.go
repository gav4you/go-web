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
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"go/version"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/gav4you/go-web/platform/internal/asset"
)

// WebPath is the import path of the package that page code talks to.
const WebPath = "github.com/gav4you/go-web/platform/web"

// A Program is a set of type-checked packages that pages are built from.
type Program struct {
	fset  *token.FileSet
	root  string // positions in messages are relative to this directory
	pkgs  map[string]*pkg
	asked []Package
	// shared holds the struct types whose values may be changed in place
	// through a pointer, a slice element or a map. See copying. filled holds
	// those that JSON is read into.
	shared, filled map[*types.Named]bool
	fillAll        bool // JSON can be read into anything that a pointer leads to
	// arrays are the array types that something points to or that a slice looks into,
	// by arrayKey, and sliced the types of the elements of the latter. aimed has the
	// other places that something points to, see pointers.go.
	arrays, sliced map[string]bool
	// changed are the structs that code changes after they were made, by their outline, and
	// stills are the types about which still knows.
	changed  map[string]bool
	stills   map[*types.Named]bool
	aimed    map[place]bool
	asks     bool            // a type has a method As(any) bool, see simpleAs
	sets     bool            // errors.As gets a pointer that can lead to any error
	catching map[string]bool // the methods that call recover, by their names, see catches
	sizes    types.Sizes     // of values in native Go on a computer with 64 bits
	// nameless are the struct types without a name, each one once. first leads from
	// the fields of the same type at another place in the source to its fields.
	nameless []*types.Struct
	first    map[*types.Var]*types.Var
	// For generic code, see generic.go.
	context   *types.Context                  // makes one type of most that are the same
	generic   map[*types.Named][]*types.Named // the instances of a generic type
	instances map[*types.Func][]*instance     // those of a generic function or method
	made      map[*types.Func]*instance       // the same, by the functions that they became
	inside    map[types.Object]*instance      // and by the types that are declared in them
	late      map[*ast.SelectorExpr]bool      // what was x.m for a type parameter: only m looks where x leads
	copies    int                             // how many there are
	values    map[types.Object]constant.Value // what is no constant in generic code, but known
	locals    map[*pkg]map[token.Pos]int      // see local
	names     map[string]int                  // how many types have a name, see namesakes
	module    string                          // the path of the module that the asked packages are in
	sources   map[string][]byte
	others    map[string]asset.Module
	mod       []byte                       // the text of its go.mod
	letters   string                       // what is wrong with the letters that goweb knows, see tooNew
	of        map[*types.Package]*pkg      // the packages with Go code, those of library.go too
	lib       map[string]*pkg              // those of library.go, by the import path that they stand for
	zones     string                       // the file in which the installed Go has the data of time zones
	libs      []*pkg                       // the same in the order in which they import each other
	other     map[*types.TypeName]bool     // types there that have other fields than those of Go
	short     map[*types.TypeName]bool     // types there that lack a field which JSON has
	begins    map[string]int               // the order in which Go starts the packages, see begins
	varied    map[*types.Var]bool          // the package variables that something sets again, see varies
	sure      map[*ast.TypeAssertExpr]bool // x.(T) that isn't in the source, see settle
	leads     map[*ast.SelectorExpr]bool   // x.m with a pointer in x, see settle
	vague     map[ast.Expr]bool            // what depends on a type parameter, see vary
}

// Package names a package.
type Package struct {
	Path string // its import path
	Name string
}

// Packages returns the packages that matched the patterns given to Load, without
// those that they import.
func (prog *Program) Packages() []Package { return prog.asked }

// Sources returns the path of the module that the packages are in, and what Load
// read of its files, by their names in the module.
func (prog *Program) Sources() (module string, files map[string][]byte) {
	return prog.module, prog.sources
}

// Others returns the other modules that Load read packages from by their paths.
func (prog *Program) Others() map[string]asset.Module { return prog.others }

// source notes what was read from a file of a package.
func (prog *Program) source(l *listed, name string, data []byte) {
	if l.Module == nil {
		return
	}
	from := l.Module.Path
	if from == prog.module {
		if name, err := filepath.Rel(l.Module.Dir, filepath.Join(l.Dir, name)); err == nil {
			prog.sources[filepath.ToSlash(name)] = data
		}
		return
	}
	m, ok := prog.others[from]
	if !ok {
		m = asset.Module{Version: asset.VersionOf(l.Module.Module), Sources: map[string]string{}}
		if l.Module.Main { // It is in the same workspace, which not everybody has who builds these pages.
			line := regexp.MustCompile(`(?m)^\s*(?:require\s+)?"?` + regexp.QuoteMeta(from) + `"?\s+(v\S+)`)
			if found := line.FindSubmatch(prog.mod); found != nil {
				m.Version = string(found[1])
			}
		}
		prog.others[from] = m
	}
	if !strings.HasPrefix(WebPath, from+"/") {
		// With a vendor directory, go list doesn't say where the module is.
		m.Sources[strings.TrimPrefix(path.Join(strings.TrimPrefix(l.ImportPath, from), filepath.ToSlash(name)), "/")] = asset.Source(data)
	}
}

// pkg is one package that is not part of the standard library.
type pkg struct {
	path      string
	dir       string
	imports   []string
	files     []*ast.File
	types     *types.Package
	info      *types.Info
	conf      types.Config // of Go's type checker
	funcs     map[*types.Func]*ast.FuncDecl
	inits     []*ast.FuncDecl
	instances []*ast.FuncDecl   // copies of generic functions for certain types, see generic.go
	adapter   string            // JavaScript that goes with the package, or ""
	script    string            // its file, as srcLine has it
	unset     map[string]string // variables that get their value outside of the source, and how
	fixed     bool              // whether nobody ever sets a variable again after its first value
	// old holds the files for Go 1.21 or older, where all rounds of a loop share
	// its variables.
	old map[*token.File]bool
}

// listed is the part of go list's answer that is used.
type listed struct {
	ImportPath string
	Name       string
	Dir        string
	Export     string
	Standard   bool
	DepOnly    bool
	GoFiles    []string
	SFiles     []string
	Imports    []string
	Module     *struct {
		debug.Module
		Dir       string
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

// Find returns the import paths of the packages that match the patterns and import
// package web, as each page has to do. Other packages may not even be made for a
// browser, and neither may programs.
func Find(dir string, patterns ...string) ([]string, error) {
	list, err := goList(dir, append([]string{"-json=ImportPath,Name,Imports", "--"}, patterns...)...)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, p := range list {
		if p.Name != "main" && slices.Contains(p.Imports, WebPath) {
			paths = append(paths, p.ImportPath)
		}
	}
	return paths, nil
}

// goCommand is the go command in dir, for the system for which page code is built,
// see Load.
func goCommand(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0") // Environ also says that Dir is where we are, so that symbolic links stay
	return cmd
}

// tooOld returns an error if goweb comes from an older version of Go than the go
// command. Its type checker can't read what a newer one writes then, and doesn't
// know newer code.
func tooOld(goweb, command string) error {
	if from, now := lang(goweb), lang(command); from != "" && now != "" && version.Compare(from, now) < 0 {
		return fmt.Errorf("this goweb was made with %s, and can't work with %s. Run it with \"go tool goweb\", or install it again", from, now)
	}
	return nil
}

// tooNew returns what to say where page code needs the tables of letters, if goweb comes
// from a newer version of Go than the go command. These tables come from goweb, and
// Unicode gets new letters nearly every year.
func tooNew(goweb, command string) string {
	if from, now := lang(goweb), lang(command); from != "" && now != "" && version.Compare(from, now) > 0 {
		return fmt.Sprintf("this goweb was made with %s, which can know more letters than %s. Run it with \"go tool goweb\", or install it again", from, now)
	}
	return ""
}

// lang returns the version of the language that belongs to a version of Go.
func lang(v string) string {
	v, _, _ = strings.Cut(strings.TrimSpace(v), " ") // experiments stand after it
	return version.Lang(v)
}

// goList runs go list.
func goList(dir string, args ...string) ([]*listed, error) {
	cmd := goCommand(dir, append([]string{"list"}, args...)...)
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
			return list, nil
		} else if err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		list = append(list, p)
	}
}

// Names returns the names of the packages that match the patterns, also of those
// that Load can't read because they embed a file that isn't there.
func Names(dir string, patterns ...string) (names []string, err error) {
	list, err := goList(dir, append([]string{"-find", "-json=Name", "--"}, patterns...)...)
	for _, p := range list {
		names = append(names, p.Name)
	}
	return names, err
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
	letters := ""
	if out, err := goCommand(root, "env", "GOVERSION").Output(); err == nil {
		if err := tooOld(goruntime.Version(), string(out)); err != nil {
			return nil, err
		}
		letters = tooNew(goruntime.Version(), string(out))
	}
	list, err := goList(root, append([]string{"-deps", "-export", "-json=ImportPath,Name,Dir,Export,Standard,DepOnly,GoFiles,SFiles,Imports,Module", "--"}, patterns...)...)
	if err != nil {
		return nil, err
	}

	prog := &Program{
		sizes: quickSizes{types.SizesFor("gc", "wasm")}, fset: token.NewFileSet(), root: root,
		pkgs: map[string]*pkg{}, of: map[*types.Package]*pkg{}, lib: map[string]*pkg{}, other: map[*types.TypeName]bool{}, short: map[*types.TypeName]bool{},
		shared: map[*types.Named]bool{}, filled: map[*types.Named]bool{}, first: map[*types.Var]*types.Var{},
		changed: map[string]bool{}, stills: map[*types.Named]bool{},
		arrays: map[string]bool{}, sliced: map[string]bool{}, aimed: map[place]bool{},
		sources: map[string][]byte{}, others: map[string]asset.Module{}, letters: letters,
		context: types.NewContext(), generic: map[*types.Named][]*types.Named{}, instances: map[*types.Func][]*instance{}, made: map[*types.Func]*instance{},
		inside: map[types.Object]*instance{}, late: map[*ast.SelectorExpr]bool{}, values: map[types.Object]constant.Value{}, locals: map[*pkg]map[token.Pos]int{},
		sure: map[*ast.TypeAssertExpr]bool{}, leads: map[*ast.SelectorExpr]bool{}, vague: map[ast.Expr]bool{},
	}
	export := map[string]string{}
	for _, p := range list {
		if p.Standard {
			export[p.ImportPath] = p.Export
		}
		if !p.DepOnly && p.Module != nil && p.Module.Main {
			prog.module = p.Module.Path
			prog.mod, _ = os.ReadFile(filepath.Join(p.Module.Dir, "go.mod")) // go list has just read it, too
		}
	}
	std := importer.ForCompiler(prog.fset, "gc", func(path string) (io.ReadCloser, error) {
		if export[path] == "" {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(export[path])
	})
	// go list -deps prints a package after everything it imports.
	library, wanted := map[string]*pkg{}, map[string]bool{"runtime": true} // for recover
	for _, l := range slices.Backward(list) {
		imports := l.Imports
		if l.Standard {
			if !wanted[l.ImportPath] {
				continue
			}
			p, err := prog.readLibrary(l)
			if err != nil {
				return nil, err
			}
			library[p.path], imports = p, p.imports
			if p.path == "encoding/json" {
				imports = append(imports, "encoding/json/jsontext") // json.RawMessage is a type of it
			}
		}
		for _, path := range imports {
			wanted[path] = true
		}
	}
	if library["runtime"] == nil { // nothing here imports a package of Go
		p, err := prog.readLibrary(&listed{ImportPath: "runtime"})
		if err != nil {
			return nil, err
		}
		if err := prog.checkLibrary(p, nil); err != nil {
			return nil, err
		}
	}
	for _, p := range list {
		if p.Standard {
			if err := prog.checkLibrary(library[p.ImportPath], std); err != nil {
				return nil, err
			}
			continue
		}
		if err := prog.check(p, std); err != nil {
			return nil, err
		}
		if !p.DepOnly {
			prog.asked = append(prog.asked, Package{p.ImportPath, p.Name})
		}
	}
	for _, p := range prog.all() {
		p.prune()
	}
	prog.expand()
	for _, p := range prog.all() {
		prog.age(p)
		prog.talk(p)
	}
	prog.settle()
	for _, p := range prog.all() {
		prog.link(p)
	}
	prog.asks = slices.ContainsFunc(prog.all(), (*pkg).asks)
	for _, p := range prog.all() {
		prog.findShared(p)
		prog.findChanged(p)
	}
	if prog.fillAll {
		for _, p := range prog.all() {
			prog.fillPointed(p)
		}
	}
	prog.spread()
	starting := 0
	for _, p := range prog.pkgs {
		if len(p.inits) > 0 || slices.ContainsFunc(p.info.InitOrder, func(i *types.Initializer) bool { return !p.plain(i.Rhs) }) {
			starting++
		}
	}
	if starting > 1 {
		if prog.begins, err = begins(list); err != nil {
			return nil, err
		}
	}
	return prog, nil
}

type importFunc func(path string) (*types.Package, error)

func (f importFunc) Import(path string) (*types.Package, error) { return f(path) }

func newPkg(path, dir string) *pkg {
	return &pkg{path: path, dir: dir, funcs: map[*types.Func]*ast.FuncDecl{}, unset: map[string]string{}, old: map[*token.File]bool{}}
}

func (prog *Program) check(l *listed, std types.Importer) error {
	p := newPkg(l.ImportPath, l.Dir)
	if len(l.SFiles) > 0 {
		return fmt.Errorf("%s contains assembly, which can't run in a browser", l.ImportPath)
	}
	lang := ""
	if l.Module != nil {
		lang = "go" + cmp.Or(l.Module.GoVersion, "1.16") // what a module without a version gets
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
		prog.source(l, name, src)
		if err := prog.embed(l, p, f); err != nil {
			return err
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
				prog.source(l, name, js)
				p.adapter, p.script = string(js), path.Join(p.path, name)
				open := 0
				for line := range strings.Lines(p.adapter) {
					if line = strings.TrimSpace(line); strings.HasPrefix(line, "//goweb:if ") {
						open++
					} else if line == "//goweb:end" {
						if open--; open < 0 {
							break
						}
					}
				}
				if open != 0 {
					return prog.errorf(c.Pos(), "goweb:if and goweb:end don't match in %s", name)
				}
			}
		}
	}
	p.imports = slices.Sorted(slices.Values(l.Imports))
	if err := prog.checkTypes(p, lang, importFunc(func(path string) (*types.Package, error) {
		if q := prog.pkgs[path]; q != nil {
			return q.types, nil
		}
		return std.Import(path)
	})); err != nil {
		return err
	}
	var odd *ast.Ident
	for name := range p.info.Defs {
		if strings.ContainsRune(name.Name, 0x2E2F) && (odd == nil || name.Pos() < odd.Pos()) {
			odd = name
		}
	}
	if odd != nil {
		return prog.errorf(odd.Pos(), "page code can't use the name %s: its letter U+2E2F is the only one that Go allows in names and JavaScript doesn't", odd.Name)
	}
	prog.pkgs[p.path] = p
	return nil
}

// checkTypes runs Go's type checker on the files of p, for the version lang of Go.
func (prog *Program) checkTypes(p *pkg, lang string, from types.Importer) error {
	p.info = &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits:  map[ast.Node]types.Object{},
		Instances:  map[*ast.Ident]types.Instance{},
		// The version of a file is that of its module, or of its //go:build line.
		FileVersions: map[*ast.File]string{},
	}
	p.conf = types.Config{GoVersion: lang, Sizes: prog.sizes, Importer: from, Context: prog.context}
	tp, err := p.conf.Check(p.path, prog.fset, p.files, p.info)
	if err != nil {
		return err
	}
	p.types = tp
	for _, f := range p.files {
		if v := p.info.FileVersions[f]; v != "" && version.Compare(v, "go1.22") < 0 {
			p.old[prog.fset.File(f.FileStart)] = true
		}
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
	prog.of[p.types] = p
	return nil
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
