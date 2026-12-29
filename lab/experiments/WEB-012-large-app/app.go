package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

//go:embed _translate/main.go
var translator string

// The types that the program in _translate reads and writes.
type request struct {
	Dir      string
	Packages []string
	Driver   string
	Pages    []page
}

type page struct{ Path, Var, File string }

type refusal struct {
	File string
	Line int
	Why  string
}

// An app is a copy of the program, with a page for each of its functions.
type app struct {
	dir       string // the copy
	module    string
	platform  string // the platform's module
	tool      string // the program that asks it
	packages  []*pkg
	functions []*function
}

// A pkg is one package of the program.
type pkg struct {
	path, name, folder string
	layer              bool // it reaches the browser with syscall/js, which page code can't
	files              []*ast.File
	fset               *token.FileSet
	imports            []string
	starts             []refusal // what is in the way of its start-up code, and that of all that it imports
}

type function struct {
	pkg        *pkg
	name       string // such as Tree.Find
	expression string // how code in the same package names it, or "" if it is generic
	decl       *ast.FuncDecl
	file       string
	from, to   int // its lines
	own        []refusal
	all        []refusal // also of what it calls, and of start-up code
	page       string    // the variable with its page
	detail     string    // the first call that shows it
	result     string    // what came of running it, or "" if nobody ran it
}

type listed struct {
	ImportPath, Name, Dir                string
	GoFiles, EmbedFiles, SFiles, Imports []string
	Standard                             bool
	Module                               *struct{ Path, Dir string }
}

var browser = []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}

// newApp copies the packages of the program into work, and adds the pages.
func newApp(work, goweb, dir string, packages []string) (*app, error) {
	platform, err := filepath.Abs(filepath.Join(goweb, "platform"))
	if err != nil {
		return nil, err
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return nil, err
	}
	a := &app{dir: filepath.Join(work, "app"), tool: filepath.Join(work, "translate", "translate.exe")}
	name, err := command(platform, nil, "go", "list", "-m")
	if err != nil {
		return nil, err
	}
	a.platform = strings.TrimSpace(name)
	tool := filepath.Dir(a.tool)
	mod := fmt.Sprintf("module example.test/translate\n\ngo 1.26\n\nrequire %s v0.0.0\n\nreplace %s => %q\n", a.platform, a.platform, filepath.ToSlash(platform))
	if err := errors.Join(write(filepath.Join(tool, "main.go"), strings.ReplaceAll(translator, "PLATFORM", a.platform)), write(filepath.Join(tool, "go.mod"), mod)); err != nil {
		return nil, err
	}
	if _, err := command(tool, nil, "go", "build", "-o", a.tool, "."); err != nil {
		return nil, err
	}

	list, err := command(dir, browser, "go", append([]string{"list", "-deps", "-json=ImportPath,Name,Dir,GoFiles,EmbedFiles,SFiles,Imports,Standard,Module"}, packages...)...)
	if err != nil {
		return nil, err
	}
	root := ""
	for d := json.NewDecoder(strings.NewReader(list)); ; {
		var l listed
		if err := d.Decode(&l); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		if l.Standard {
			continue
		}
		if l.Module == nil || root != "" && l.Module.Dir != root {
			return nil, fmt.Errorf("%s is from another module. This only asks about the program's own packages", l.ImportPath)
		}
		a.module, root = l.Module.Path, l.Module.Dir
		p := &pkg{path: l.ImportPath, name: l.Name, layer: slices.Contains(l.Imports, "syscall/js"), imports: l.Imports, fset: token.NewFileSet()}
		p.folder = strings.TrimPrefix(strings.TrimPrefix(l.ImportPath, l.Module.Path), "/")
		for _, name := range slices.Concat(l.GoFiles, l.EmbedFiles) {
			text, err := os.ReadFile(filepath.Join(l.Dir, name))
			if err == nil {
				err = write(filepath.Join(a.dir, p.folder, name), string(text))
			}
			if err != nil {
				return nil, err
			}
			if slices.Contains(l.GoFiles, name) {
				f, err := parser.ParseFile(p.fset, name, text, parser.SkipObjectResolution)
				if err != nil {
					return nil, err
				}
				p.files = append(p.files, f)
			}
		}
		a.packages = append(a.packages, p)
	}
	mod = fmt.Sprintf("module %s\n\ngo 1.26\n\nrequire %s v0.0.0\n\nreplace %s => %q\n", a.module, a.platform, a.platform, filepath.ToSlash(platform))
	if err := write(filepath.Join(a.dir, "go.mod"), mod); err != nil {
		return nil, err
	}
	for _, p := range a.packages {
		if err := a.addPages(p); err != nil {
			return nil, err
		}
	}
	return a, nil
}

// addPages writes a page into the package that does nothing, and one for each function that only names it.
func (a *app) addPages(p *pkg) error {
	var code strings.Builder
	fmt.Fprintf(&code, `package %s

import goweb %q

type goWebState struct{ Out string }

func goWebOpen(s *goWebState, b *goweb.Browser, start goweb.Start) {}

var GoWebStart = goweb.Page[goWebState]{Open: goWebOpen}
`, p.name, a.platform+"/web")
	for _, f := range p.files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Name.Name == "init" || fd.Name.Name == "_" {
				continue // init is start-up code
			}
			from, to := p.fset.Position(fd.Pos()), p.fset.Position(fd.End())
			fn := &function{pkg: p, decl: fd, file: path.Join(p.folder, from.Filename), from: from.Line, to: to.Line}
			fn.name, fn.expression = nameOf(fd)
			a.functions = append(a.functions, fn)
			if fn.expression == "" {
				continue
			}
			n := len(a.functions)
			fn.page = fmt.Sprintf("GoWeb%d", n)
			fmt.Fprintf(&code, "\nfunc goWebDo%d(s *goWebState, b *goweb.Browser, e goweb.Event) {\n\tf := %s\n\t_ = f\n}\n\nvar GoWeb%d = goweb.Page[goWebState]{Open: goWebOpen, Actions: []goweb.Action[goWebState]{{Name: \"a\", Do: goWebDo%d}}}\n", n, fn.expression, n, n)
		}
	}
	return write(filepath.Join(a.dir, p.folder, "goweb_pages.go"), code.String())
}

// nameOf returns a function's name for people, and how code in its package names it. A generic one has no name
// of its own there.
func nameOf(f *ast.FuncDecl) (name, expression string) {
	if f.Recv == nil {
		if f.Type.TypeParams != nil {
			return f.Name.Name, ""
		}
		return f.Name.Name, f.Name.Name
	}
	t, form := f.Recv.List[0].Type, "%s.%s"
	if star, ok := t.(*ast.StarExpr); ok {
		t, form = star.X, "(*%s).%s"
	}
	switch x := t.(type) {
	case *ast.Ident:
		return x.Name + "." + f.Name.Name, fmt.Sprintf(form, x.Name, f.Name.Name)
	case *ast.IndexExpr:
		return x.X.(*ast.Ident).Name + "." + f.Name.Name, ""
	case *ast.IndexListExpr:
		return x.X.(*ast.Ident).Name + "." + f.Name.Name, ""
	}
	return f.Name.Name, ""
}

const generic = "page code can't use generic functions"

// ask gets the platform's answer about every function.
func (a *app) ask() error {
	var pages []page
	for _, p := range a.packages {
		pages = append(pages, page{p.path, "GoWebStart", ""})
	}
	for _, f := range a.functions {
		if f.page != "" {
			pages = append(pages, page{f.pkg.path, f.page, ""})
		}
	}
	answers, err := a.translate("export default 1", pages)
	if err != nil {
		return err
	}
	for i, p := range a.packages {
		p.starts = answers[i]
	}
	answers = answers[len(a.packages):]
	// A refusal stands in the function whose code it is about, whoever calls it.
	place := map[string][]*function{}
	for _, f := range a.functions {
		place[f.file] = append(place[f.file], f)
	}
	seen := map[refusal]bool{}
	own := func(list []refusal) {
		for _, r := range list {
			if seen[r] {
				continue
			}
			seen[r] = true
			for _, f := range place[r.File] {
				if f.from <= r.Line && r.Line <= f.to {
					f.own = append(f.own, r)
				}
			}
		}
	}
	for _, p := range a.packages {
		own(p.starts)
	}
	for _, f := range a.functions {
		if f.page == "" {
			f.own = []refusal{{f.file, f.from, generic}}
			f.all = f.own
			continue
		}
		f.all, answers = answers[0], answers[1:]
		own(f.all)
	}
	return nil
}

// translate asks about the pages, some at a time on each processor, and returns the answers in their order.
func (a *app) translate(driver string, pages []page) ([][]refusal, error) {
	var paths []string
	for _, p := range a.packages {
		paths = append(paths, p.path)
	}
	answers := make([][]refusal, len(pages))
	const step = 100
	errs := make([]error, (len(pages)+step-1)/step)
	gate := make(chan bool, runtime.NumCPU())
	var group sync.WaitGroup
	for i := range errs {
		group.Go(func() {
			gate <- true
			defer func() { <-gate }()
			part := pages[i*step : min(len(pages), (i+1)*step)]
			input, err := json.Marshal(request{a.dir, paths, driver, part})
			if err != nil {
				errs[i] = err
				return
			}
			cmd := exec.Command(a.tool)
			var problems bytes.Buffer
			cmd.Stdin, cmd.Stderr = bytes.NewReader(input), &problems
			out, err := cmd.Output()
			d := json.NewDecoder(bytes.NewReader(out))
			for j := range part {
				var r struct{ Refused []refusal }
				if d.Decode(&r) != nil {
					errs[i] = fmt.Errorf("no answer about %s in %s: %v\n%s", part[j].Var, part[j].Path, err, problems.String())
					return
				}
				answers[i*step+j] = r.Refused
			}
		})
	}
	group.Wait()
	return answers, errors.Join(errs...)
}

// command runs a program in dir and returns its output. env adds to the environment.
func command(dir string, env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), env...)
	var out, problems bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &problems
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("%s %s: %w\n%s", name, args[0], err, problems.String())
	}
	return out.String(), nil
}

func write(file, text string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(text), 0o644)
}
