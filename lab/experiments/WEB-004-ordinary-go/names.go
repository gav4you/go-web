package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/build"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The guide of the platform's translator has a table of the functions that page code can use. This takes every name in
// Go's library, asks whether page code can use it, and whether the table says so. What page code can use has to be the
// same as in Go: the constants, and the types when they become JSON, because Go treats some of them in a way of its own.

// A name is what a package gives to everybody else, or a method of one of its types.
type name struct {
	kind, text string // such as function and math.Abs
	use        string // the body of a function that uses it
	of         types.Object
}

const (
	functions = "functions"
	values    = "functions as values"
	methods   = "methods"
	variables = "variables"
	typeNames = "types"
	constants = "constants"
)

const namesStart = `package names

import web "PLATFORM/web"

IMPORTS
type goWebState struct{ N int }

func goWebOpen(s *goWebState, b *web.Browser, start web.Start) {}
`

const namesPage = `
func goWebDoN(s *goWebState, b *web.Browser, e web.Event) {
USE}

var GoWebN = web.Page[goWebState]{Open: goWebOpen, Actions: []web.Action[goWebState]{{Name: "act", Do: goWebDoN}}}
`

var forJS = []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}

// names asks for all of them. Each package gets a folder, with a page for each of its names.
func (r *result) names(p *platform, part, dir string) error {
	packages, err := publicPackages()
	if err != nil {
		return err
	}
	all := filepath.Join(dir, "all")
	if err := write(filepath.Join(all, "go.mod"), p.mod("site")); err != nil {
		return err
	}
	of := map[page]name{}
	var groups [][]page
	for i, pkg := range packages {
		var code, imports strings.Builder
		var group []page
		names, uses := namesOf(pkg)
		for n, x := range names {
			number := fmt.Sprint(n)
			code.WriteString(strings.NewReplacer("goWebDoN", "goWebDo"+number, "GoWebN", "GoWeb"+number, "USE", x.use).Replace(namesPage))
			ask := page{Path: "site/" + folderOf(i), Var: "GoWeb" + number}
			of[ask] = x
			group = append(group, ask)
		}
		if group == nil {
			continue
		}
		groups = append(groups, group)
		for _, path := range uses {
			fmt.Fprintf(&imports, "import %q\n", path)
		}
		text := strings.NewReplacer("PLATFORM", p.path, "IMPORTS", imports.String()).Replace(namesStart) + code.String()
		if err := write(filepath.Join(all, folderOf(i), "names.go"), text); err != nil {
			return err
		}
	}
	answers, err := p.translate(all, testDriver, groups, patience)
	if err != nil {
		return err
	}

	asked, works := map[string]int{}, map[string][]name{}
	for _, ask := range slices.Concat(groups...) {
		x, reasons := of[ask], answers[ask]
		asked[x.kind]++
		if len(reasons) == 0 {
			works[x.kind] = append(works[x.kind], x)
		} else if r.all {
			fmt.Fprintf(&r.text, "    %-10s %s\n               %s\n", refused, x.text, reasons[0])
		}
		if len(reasons) > 0 && (strings.HasPrefix(reasons[0], crash) || strings.HasPrefix(reasons[0], "go list")) {
			return fmt.Errorf("%s: %s", x.text, reasons[0])
		}
	}
	fmt.Fprintf(&r.text, "\nEvery name in Go's library: %d packages\n  %-20s %5s  %s\n", len(groups), "", "asked", "page code can use")
	for _, kind := range []string{functions, values, methods, variables, typeNames, constants} {
		fmt.Fprintf(&r.text, "  %-20s %5d  %5d\n", kind, asked[kind], len(works[kind]))
	}

	// What the guide says.
	guide, err := guided(filepath.Join(p.dir, "emit", "README.md"), packages)
	if err != nil {
		return err
	}
	var more []string
	said := program{part, "what the guide says about functions", right}
	for _, x := range slices.Concat(works[functions], works[variables], works[typeNames]) {
		if x.kind == functions {
			if !guide[x.text] {
				more = append(more, x.text)
			}
			r.programs = append(r.programs, program{part, x.text, right})
		}
		delete(guide, x.text)
	}
	if len(guide) > 0 {
		said.result = wrong
	}
	r.programs = append(r.programs, said)
	for _, line := range []struct {
		says  string
		names []string
	}{
		{"functions that page code can use, but the guide doesn't name", more},
		{"names that the guide has, but page code can't use", slices.Sorted(maps.Keys(guide))},
	} {
		list := "none"
		if len(line.names) > 0 {
			list = strings.Join(line.names, ", ")
		}
		fmt.Fprintf(&r.text, "  %s: %s\n", line.says, list)
	}
	if err := r.sameConstants(p, part, filepath.Join(dir, "constants"), works[constants]); err != nil {
		return err
	}
	return r.sameJSON(p, part, filepath.Join(dir, "types"), works[typeNames])
}

// librarySource reads Go's library from its source, as a browser would get it.
func librarySource() (types.Importer, error) {
	tags, err := command(".", forJS, "go", "list", "-f", `{{join context.ToolTags " "}}`, "errors")
	if err != nil {
		return nil, err
	}
	return forBrowsers{importer.ForCompiler(token.NewFileSet(), "source", nil), strings.Fields(tags)}, nil
}

type forBrowsers struct {
	types.Importer
	tags []string
}

func (f forBrowsers) Import(path string) (*types.Package, error) {
	defer func(old build.Context) { build.Default = old }(build.Default)
	build.Default.GOOS, build.Default.GOARCH, build.Default.CgoEnabled, build.Default.ToolTags = "js", "wasm", false, f.tags
	return f.Importer.Import(path)
}

// publicPackages are all packages of Go's library that others can import.
func publicPackages() ([]*types.Package, error) {
	list, err := command(".", forJS, "go", "list", "std")
	if err != nil {
		return nil, err
	}
	from, err := librarySource()
	if err != nil {
		return nil, err
	}
	var packages []*types.Package
	for _, path := range strings.Fields(list) {
		if strings.Contains("/"+path+"/", "/internal/") || strings.HasPrefix(path, "vendor/") || path == "unsafe" {
			continue
		}
		pkg, err := from.Import(path)
		if err != nil {
			return nil, err
		}
		packages = append(packages, pkg)
	}
	return packages, nil
}

// namesOf gives the names of a package with a use of each, and the packages that these uses need.
func namesOf(pkg *types.Package) (names []name, uses []string) {
	needed := map[string]bool{}
	in := func(o *types.Package) string { needed[o.Path()] = true; return o.Name() }
	add := func(kind, text, use string, of types.Object) {
		needed[pkg.Path()] = true
		if short := pkg.Name() + "."; strings.HasPrefix(text, short) {
			text = pkg.Path() + "." + strings.TrimPrefix(text, short)
		}
		names = append(names, name{kind, text, use, of})
	}
	function := func(kind, text, before string, s *types.Signature) {
		f, value, s, ok := concrete(text, s, in)
		if !ok {
			return
		}
		var args []string
		body := before
		for i := range s.Params().Len() {
			t := s.Params().At(i).Type()
			switch u, _ := t.Underlying().(*types.Interface); {
			case s.Variadic() && i == s.Params().Len()-1:
			case hidden(t) && u == nil:
				return // nobody else can make such a value
			case hidden(t):
				args = append(args, "nil")
			case text == "errors.As" && i == 1:
				args = append(args, "&a0") // it only takes the address of a variable for errors
			case u != nil && u.Empty():
				args = append(args, "s") // the page's own struct
			default:
				body += fmt.Sprintf("\tvar a%d %s\n", i, types.TypeString(t, in))
				args = append(args, fmt.Sprintf("a%d", i))
			}
		}
		if before != "" {
			f = "x" + f[strings.LastIndex(text, "."):]
		}
		add(kind, text, body+"\t"+f+"("+strings.Join(args, ", ")+")\n", nil)
		if before == "" {
			add(values, text, "\tf := "+value+"\n\t_ = f\n", nil)
		}
	}
	for _, id := range pkg.Scope().Names() {
		o := pkg.Scope().Lookup(id)
		if !o.Exported() {
			continue
		}
		text := pkg.Name() + "." + id
		switch o := o.(type) {
		case *types.Func:
			function(functions, text, "", o.Signature())
		case *types.Var:
			add(variables, text, "\t_ = "+text+"\n", o)
		case *types.Const:
			// Some are too large for a variable of any type.
			add(constants, text, "\tconst c = "+text+" == "+text+"\n\t_ = c\n", o)
		case *types.TypeName:
			t := o.Type()
			if i, ok := t.Underlying().(*types.Interface); ok && !i.IsMethodSet() {
				continue // it's for type parameters alone
			}
			full := text
			if g, ok := t.(interface{ TypeParams() *types.TypeParamList }); ok && g.TypeParams().Len() > 0 {
				args, ok := choose(g.TypeParams())
				if !ok {
					continue
				}
				t, _ = types.Instantiate(nil, t, args, false)
				full = types.TypeString(t, in)
			}
			add(typeNames, text, "\tvar x "+full+"\n\t_ = x\n", o)
			set := types.NewMethodSet(t)
			if !types.IsInterface(t) {
				set = types.NewMethodSet(types.NewPointer(t))
			}
			for i := range set.Len() {
				if m := set.At(i); m.Obj().Exported() {
					function(methods, text+"."+m.Obj().Name(), "\tvar x "+full+"\n", m.Type().(*types.Signature))
				}
			}
		}
	}
	return names, slices.Sorted(maps.Keys(needed))
}

// concrete gives a function without type parameters, and how to write it: when it's called, and as a value.
func concrete(text string, s *types.Signature, in types.Qualifier, more ...types.Type) (call, value string, full *types.Signature, ok bool) {
	list := s.TypeParams()
	if list.Len() == 0 {
		return text, text, s, true
	}
	args, ok := choose(list, more...)
	if !ok {
		return "", "", nil, false
	}
	t, err := types.Instantiate(nil, s, args, true)
	if err != nil {
		return "", "", nil, false
	}
	full = t.(*types.Signature)
	var names []string
	for _, a := range args {
		names = append(names, types.TypeString(a, in))
	}
	value = text + "[" + strings.Join(names, ", ") + "]"
	if infers(s, full) {
		return text, value, full, true
	}
	return value, value, full, true
}

// infers says whether Go finds the types by itself when s is called with what full wants.
func infers(s, full *types.Signature) bool {
	p := types.NewPackage("p", "p")
	p.Scope().Insert(types.NewFunc(token.NoPos, p, "f", s))
	n := full.Params().Len()
	if full.Variadic() {
		n--
	}
	args := make([]string, n)
	for i := range args {
		args[i] = fmt.Sprintf("a%d", i)
		p.Scope().Insert(types.NewVar(token.NoPos, p, args[i], full.Params().At(i).Type()))
	}
	call, err := parser.ParseExpr("f(" + strings.Join(args, ", ") + ")")
	return err == nil && types.CheckExpr(token.NewFileSet(), p, token.NoPos, call, nil) == nil
}

// choose finds a type for each type parameter: a number, a text, one of more, or an interface itself.
func choose(list *types.TypeParamList, more ...types.Type) ([]types.Type, bool) {
	args := make([]types.Type, list.Len())
	var fill func(t types.Type) types.Type
	fill = func(t types.Type) types.Type {
		switch t := t.(type) {
		case *types.TypeParam:
			return args[t.Index()]
		case *types.Slice:
			return types.NewSlice(fill(t.Elem()))
		case *types.Map:
			return types.NewMap(fill(t.Key()), fill(t.Elem()))
		}
		return t
	}
	// Those that are made of the others come last, such as S in [S ~[]E, E any].
	for _, made := range []bool{false, true} {
		for i := range args {
			limit := list.At(i).Constraint().Underlying().(*types.Interface)
			var form types.Type
			if limit.NumEmbeddeds() == 1 {
				if u, ok := limit.EmbeddedType(0).(*types.Union); ok && u.Len() == 1 {
					form = u.Term(0).Type()
				}
			}
			switch {
			case made != (form != nil):
			case made:
				args[i] = fill(form)
			case types.Satisfies(types.Typ[types.Int], limit):
				args[i] = types.Typ[types.Int]
			case types.Satisfies(types.Typ[types.String], limit):
				args[i] = types.Typ[types.String]
			case slices.ContainsFunc(more, func(t types.Type) bool { args[i] = t; return types.Satisfies(t, limit) }):
			case limit.IsMethodSet():
				args[i] = list.At(i).Constraint() // such as error
			default:
				return nil, false
			}
		}
	}
	return args, true
}

// hidden says whether only Go's own packages can write the name of this type.
func hidden(t types.Type) bool {
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		o := t.Obj()
		return o.Pkg() != nil && (!o.Exported() || strings.Contains("/"+o.Pkg().Path()+"/", "/internal/"))
	case *types.Pointer:
		return hidden(t.Elem())
	case *types.Slice:
		return hidden(t.Elem())
	}
	return false
}

// guided reads the names in the guide's table, where a line begins with the name of a package, or of several. These
// turns of phrase have a meaning: "`A` and `B`, each also with `f` at the end", "everything that begins with `A`",
// "except for complex numbers and `A`", and "`T`, without `M`", where M is a method.
func guided(file string, packages []*types.Package) (map[string]bool, error) {
	text, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	named := map[string]bool{}
	code := regexp.MustCompile("`([^`]*)`")
	for line := range strings.Lines(plain(string(text))) {
		cells := strings.Split(line, "|")
		if len(cells) != 4 || !strings.HasPrefix(cells[1], " `") {
			continue
		}
		short := map[string]*types.Package{}
		var first *types.Package
		for _, m := range code.FindAllStringSubmatch(cells[1], -1) {
			for _, pkg := range packages {
				if pkg.Path() == m[1] {
					first, short[pkg.Name()] = pkg, pkg
				}
			}
		}
		if first == nil {
			continue
		}
		var here []string // the names in this line so far
		add := func(pkg *types.Package, id string) {
			named[pkg.Path()+"."+id] = true
			if pkg == first {
				here = append(here, id)
			}
		}
		says, end, upTo := "", 0, 0
		for _, at := range code.FindAllStringSubmatchIndex(cells[2], -1) {
			between, what := cells[2][end:at[0]], cells[2][at[2]:at[3]]
			end = at[1]
			switch strings.Trim(between, " ,") {
			case "", "and", "or": // goes on
			default:
				says, upTo = between, len(here)
			}
			switch {
			case strings.Contains(says, "without"):
			case strings.HasSuffix(between, " and ") && strings.Contains(between, "except for"):
				delete(named, first.Path()+"."+what)
				says = "" // only this one
			case strings.Contains(says, "also with"):
				for _, id := range here[:upTo] {
					add(first, id+what)
				}
			case strings.Contains(says, "begins with"):
				complex := !strings.Contains(cells[2], "except for complex numbers")
				for _, id := range first.Scope().Names() {
					if strings.HasPrefix(id, what) && (complex || !strings.Contains(id, "Complex")) {
						add(first, id)
					}
				}
			default:
				if pkg, id, ok := strings.Cut(what, "."); ok && short[pkg] != nil {
					add(short[pkg], id)
				} else if token.IsExported(what) {
					add(first, what)
				}
			}
		}
	}
	if len(named) == 0 {
		return nil, errors.New("the guide has no table of functions any more, so guided in names.go has to learn where they are")
	}
	return named, nil
}

// sameConstants prints all of them with Go and with a page. Go has to run in Node.js for that, too, because some differ
// between systems.
func (r *result) sameConstants(p *platform, part, dir string, list []name) error {
	var imports, body strings.Builder
	packages := map[string]string{}
	n := 0
	for _, x := range list {
		c := x.of.(*types.Const)
		path := c.Pkg().Path()
		if packages[path] == "" {
			packages[path] = fmt.Sprintf("p%d", len(packages))
			fmt.Fprintf(&imports, "\t%s %q\n", packages[path], path)
		}
		full := packages[path] + "." + c.Name()
		switch b := c.Type().Underlying().(*types.Basic); {
		case b.Info()&types.IsInteger != 0:
			if _, small := constant.Int64Val(constant.ToInt(c.Val())); small {
				full = "int64(" + full + ")"
			} else {
				full = "uint64(" + full + ")"
			}
		case b.Info()&types.IsFloat != 0:
			full = "math.Float64bits(" + full + ")"
		}
		fmt.Fprintf(&body, "\tprintln(%q, %s)\n", "= "+x.text, full)
		n++
	}
	code := "package prog\n\nimport (\n\t\"math\"\n" + imports.String() + ")\n\nvar GoWebOut string\n\nfunc GoWebRun() {\n\tprintln(math.Float64bits(1))\n" + body.String() + "}\n"
	fill := strings.NewReplacer("example.test/programs/", "site/", "TEST", "all", "PLATFORM", p.path)
	for file, text := range map[string]string{
		"go.mod":           p.mod("site"),
		"all/prog/prog.go": code,
		"all/page/page.go": fill.Replace(testPage),
		"all/main/main.go": fill.Replace(testMain),
	} {
		if err := write(filepath.Join(dir, file), text); err != nil {
			return err
		}
	}
	ask := page{"site/all/page", "Page", filepath.Join(dir, "page.mjs")}
	answers, err := p.translate(dir, testDriver, [][]page{{ask}}, patience)
	if err != nil {
		return err
	}
	if len(answers[ask]) > 0 {
		return fmt.Errorf("page code can use each constant alone, and not all together: %s", answers[ask][0])
	}
	_, here, err := timed(patience, dir, nil, "node", "page.mjs")
	if err != nil {
		return err
	}
	if _, _, err := timed(patience, dir, forJS, "go", "build", "-o", "main.wasm", "./all/main"); err != nil {
		return err
	}
	root, err := command(".", nil, "go", "env", "GOROOT")
	if err != nil {
		return err
	}
	cmd := exec.Command("node", filepath.Join(strings.TrimSpace(root), "lib", "wasm", "wasm_exec_node.js"), "main.wasm")
	var out bytes.Buffer
	cmd.Dir, cmd.Stderr = dir, &out
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "SYSTEMROOT=" + os.Getenv("SYSTEMROOT")} // it has little room for more
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w\n%s", err, &out)
	}
	pages, native := strings.Split(here, "\n= "), strings.Split(out.String(), "\n= ") // some have more than one line
	if len(pages) != n+1 || len(native) != n+1 {
		return fmt.Errorf("%d constants, but the page printed %d and Go %d", n, len(pages)-1, len(native)-1)
	}
	result := right
	for i, line := range pages {
		if line != native[i] {
			result = wrong
			fmt.Fprintf(&r.text, "    %-10s Go prints %q, Go Web prints %q\n", wrong, native[i], line)
		}
	}
	r.programs = append(r.programs, program{part, "the values of all constants", result})
	if result == right {
		fmt.Fprintf(&r.text, "  all of these constants have the same value as in Go\n")
	}
	return nil
}

// sameJSON writes a value of each type as JSON, and reads it and other texts.
func (r *result) sameJSON(p *platform, part, dir string, list []name) error {
	var tests []*test
	for _, x := range list {
		t := x.of.Type()
		if path := x.of.Pkg().Path(); path == "syscall" || path == "syscall/js" {
			continue // the programs of Go run on this computer, where these are others
		}
		full := "p." + x.of.Name()
		value := "*new(" + full + ")"
		switch u := t.Underlying().(type) {
		case *types.Basic:
			value = full + "(7)"
			if u.Info()&types.IsString != 0 {
				value = full + `("a<b é")`
			} else if u.Info()&types.IsBoolean != 0 {
				value = full + "(true)"
			}
		case *types.Slice:
			value = "make(" + full + ", 2)"
		case *types.Map:
			value = full + `{"b": nil, "a": nil}`
		case *types.Array:
			value = full + "{}"
		}
		code := strings.NewReplacer("PATH", x.of.Pkg().Path(), "TYPE", full, "VALUE", value).Replace(typeProgram)
		tests = append(tests, &test{group: part, name: "JSON with " + x.text, code: code})
	}
	err := p.compareIn(dir, "1.26", tests)
	fmt.Fprintf(&r.text, "  JSON with these types, but for those of syscall:\n")
	r.add(part, tests)
	for _, t := range tests {
		r.unusual(t)
	}
	return err
}

const typeProgram = `package prog

import (
	"encoding/json"

	p "PATH"
)

type box struct {
	X TYPE
	L []TYPE
}

var GoWebOut string

func say(b []byte, err error) {
	if err != nil {
		b = []byte("error")
	}
	GoWebOut += string(b) + "\n"
}

func GoWebRun() {
	say(json.Marshal(box{}))
	x := VALUE
	b, err := json.Marshal(box{X: x, L: []TYPE{x}})
	say(b, err)
	for _, text := range []string{string(b), "{\"X\":0}", "{\"X\":300}", "{\"X\":-1}", "{\"X\":1.5}", "{\"X\":1e2}", "{\"X\":null}", "{\"X\":true}", "{\"X\":\"\"}", "{\"X\":\"12\"}", "{\"X\":\"x\"}", "{\"X\":[1]}", "{\"X\":[null]}", "{\"X\":{\"a\":1}}", "{\"X\":{\"a\":[\"x\"]}}"} {
		var back box
		if json.Unmarshal([]byte(text), &back) != nil {
			GoWebOut += "can't read " + text + "\n"
			continue
		}
		say(json.Marshal(back))
	}
}
`
