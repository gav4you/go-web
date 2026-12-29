package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// A kind is a type, as the code of one package sees it.
type kind struct {
	text       string // how that package writes it
	base       string // a basic type, or struct, pointer, slice, array, map, func, error, or "" for everything else
	named      bool
	elem, key  *kind
	fields     []field
	results    []*kind
	parameters string   // of a func
	constants  []string // of the program, with this type
}

type field struct {
	name string
	kind *kind
}

// A maker writes the code of one package that calls its functions with inputs, and shows what they give.
type maker struct {
	app     *app
	pkg     *pkg
	imports map[string]string // from a path to its name
	kinds   map[string]*kind
	shows   map[string]string // from a type to the function that shows it
	code    strings.Builder
}

func newMaker(a *app, p *pkg) *maker {
	return &maker{app: a, pkg: p, imports: map[string]string{}, kinds: map[string]*kind{}, shows: map[string]string{}}
}

func (m *maker) file() string {
	imports := ""
	for path, name := range m.imports {
		imports += fmt.Sprintf("import %s %q\n", name, path)
	}
	return fmt.Sprintf(`package %s

import (
	goweberrors "errors"
	gowebstrconv "strconv"

	goweb %q
)
%s
// goWebFloat writes every digit of a number.
func goWebFloat(f float64) string {
	if f != f {
		return "NaN"
	}
	sign, e := "", 0
	if f < 0 || f == 0 && 1/f < 0 {
		sign, f = "-", -f
	}
	if f == 0 || f > 1.7976931348623157e308 {
		if f > 0 {
			return sign + "Inf"
		}
		return sign + "0"
	}
	for f >= 2 {
		f /= 2
		e++
	}
	for f < 1 {
		f *= 2
		e--
	}
	return sign + gowebstrconv.Itoa(int(f*4503599627370496)) + "p" + gowebstrconv.Itoa(e)
}

var goWebError = goweberrors.New("an error")

func goWebShowError(e error) string {
	if e == nil {
		return "no error"
	}
	return "error " + e.Error()
}
%s`, m.pkg.name, m.app.platform+"/web", imports, m.code.String())
}

// add writes the calls of function number n. It is false if no inputs can be made.
func (m *maker) add(f *function, n int) bool {
	file := m.pkg.files[slices.IndexFunc(m.pkg.files, func(x *ast.File) bool { return x.FileStart <= f.decl.Pos() && f.decl.Pos() < x.FileEnd })]
	var kinds []*kind
	var parameters, arguments []string
	take := func(list *ast.FieldList) bool {
		if list == nil {
			return true
		}
		for _, x := range list.List {
			e, dots := x.Type, ""
			if v, ok := e.(*ast.Ellipsis); ok {
				e, dots = &ast.ArrayType{Elt: v.Elt}, "..."
			}
			k := m.kind(m.pkg, file, e)
			if !m.makes(k, 0) {
				return false
			}
			for range max(1, len(x.Names)) {
				a := fmt.Sprintf("a%d", len(kinds))
				kinds = append(kinds, k)
				parameters = append(parameters, a+" "+k.text)
				arguments = append(arguments, a+dots)
			}
		}
		return true
	}
	if !take(f.decl.Recv) || !take(f.decl.Type.Params) {
		return false
	}
	call := fmt.Sprintf("%s(%s)", f.decl.Name.Name, strings.Join(arguments, ", "))
	if f.decl.Recv != nil {
		call = fmt.Sprintf("a0.%s(%s)", f.decl.Name.Name, strings.Join(arguments[1:], ", "))
	}
	var results []string
	shows := ""
	if f.decl.Type.Results != nil {
		for _, x := range f.decl.Type.Results.List {
			k := m.kind(m.pkg, file, x.Type)
			for range max(1, len(x.Names)) {
				r := fmt.Sprintf("r%d", len(results))
				results = append(results, r)
				shows += fmt.Sprintf("\tout += %s\n\tout += \"; \"\n", m.show(k, r, "0"))
			}
		}
	}
	for i, k := range kinds {
		shows += fmt.Sprintf("\tout += %s\n\tout += \"; \"\n", m.show(k, fmt.Sprintf("a%d", i), "0"))
	}
	if len(results) > 0 {
		call = strings.Join(results, ", ") + " := " + call
	}
	fmt.Fprintf(&m.code, "\nfunc goWebTry%d(%s) string {\n\t%s\n\tout := \"\"\n%s\treturn out\n}\n", n, strings.Join(parameters, ", "), call, shows)
	fmt.Fprintf(&m.code, "\nfunc GoWebCall%d(n int) string {\n\tswitch n {\n", n)
	r := random(n)
	actions := ""
	for i := range calls {
		var values []string
		for _, k := range kinds {
			values = append(values, m.value(k, r, 0))
		}
		fmt.Fprintf(&m.code, "\tcase %d:\n\t\treturn goWebTry%d(%s)\n", i, n, strings.Join(values, ", "))
		actions += fmt.Sprintf("{Name: \"%d\", Do: goWebAct%d}, ", i, n)
	}
	fmt.Fprintf(&m.code, "\t}\n\treturn \"\"\n}\n\nfunc goWebAct%d(s *goWebState, b *goweb.Browser, e goweb.Event) {\n\tn, _ := gowebstrconv.Atoi(e.Name)\n\ts.Out = GoWebCall%d(n)\n}\n", n, n)
	fmt.Fprintf(&m.code, "\nvar GoWebRun%d = goweb.Page[goWebState]{Open: goWebOpen, Actions: []goweb.Action[goWebState]{%s}}\n", n, strings.TrimSuffix(actions, ", "))
	return true
}

var basic = map[string]string{
	"string": "string", "bool": "bool", "float64": "float", "float32": "float", "int": "int", "int8": "small", "int16": "int", "int32": "int", "int64": "int",
	"uint": "small", "uint8": "small", "uint16": "small", "uint32": "small", "uint64": "small", "byte": "small", "rune": "rune",
}

// kind reads a type that stands in a file of package p.
func (m *maker) kind(p *pkg, file *ast.File, e ast.Expr) *kind {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return m.kind(p, file, x.X)
	case *ast.Ident:
		if owner, spec := p.typeNamed(x.Name); spec != nil {
			return m.namedKind(p, owner, spec)
		}
		if x.Name == "error" {
			return &kind{text: "error", base: "error"}
		}
		return &kind{text: x.Name, base: basic[x.Name]}
	case *ast.SelectorExpr:
		of, ok := x.X.(*ast.Ident)
		if !ok {
			break
		}
		for _, i := range file.Imports {
			target, _ := strconv.Unquote(i.Path.Value)
			for _, q := range m.app.packages {
				if q.path != target || i.Name != nil && i.Name.Name != of.Name || i.Name == nil && q.name != of.Name {
					continue
				}
				if owner, spec := q.typeNamed(x.Sel.Name); spec != nil {
					return m.namedKind(q, owner, spec)
				}
			}
		}
	case *ast.StarExpr:
		elem := m.kind(p, file, x.X)
		if elem.base == "struct" {
			return &kind{text: "*" + elem.text, base: "pointer", elem: elem}
		}
	case *ast.ArrayType:
		elem := m.kind(p, file, x.Elt)
		if elem.text == "" {
			break
		}
		if x.Len == nil {
			return &kind{text: "[]" + elem.text, base: "slice", elem: elem}
		}
		if n, ok := x.Len.(*ast.BasicLit); ok && n.Kind == token.INT {
			return &kind{text: "[" + n.Value + "]" + elem.text, base: "array", elem: elem}
		}
	case *ast.MapType:
		key, elem := m.kind(p, file, x.Key), m.kind(p, file, x.Value)
		if key.text != "" && elem.text != "" {
			return &kind{text: "map[" + key.text + "]" + elem.text, base: "map", key: key, elem: elem}
		}
	case *ast.FuncType:
		var in, out []string
		k := &kind{base: "func"}
		read := func(list *ast.FieldList, add func(*kind)) bool {
			if list == nil {
				return true
			}
			for _, x := range list.List {
				t := m.kind(p, file, x.Type)
				if t.text == "" {
					return false
				}
				for range max(1, len(x.Names)) {
					add(t)
				}
			}
			return true
		}
		if !read(x.Params, func(t *kind) { in = append(in, t.text) }) || !read(x.Results, func(t *kind) { k.results, out = append(k.results, t), append(out, t.text) }) {
			break
		}
		k.parameters = strings.Join(in, ", ")
		k.text = "func(" + k.parameters + ")"
		if len(out) > 0 {
			k.text += " (" + strings.Join(out, ", ") + ")"
		}
		return k
	}
	return &kind{}
}

// namedKind reads a type that package p declares.
func (m *maker) namedKind(p *pkg, file *ast.File, spec *ast.TypeSpec) *kind {
	id := p.path + "." + spec.Name.Name
	if k := m.kinds[id]; k != nil {
		return k
	}
	k := &kind{named: true}
	m.kinds[id] = k
	here := p == m.pkg
	if spec.TypeParams != nil || !here && !spec.Name.IsExported() {
		return k
	}
	k.text = spec.Name.Name
	if !here {
		name := "goweb" + strconv.Itoa(slices.Index(m.app.packages, p))
		k.text = name + "." + k.text
	}
	if s, ok := spec.Type.(*ast.StructType); ok {
		k.base = "struct"
		for _, f := range s.Fields.List {
			names := f.Names
			if len(names) == 0 { // embedded
				e := f.Type
				if star, ok := e.(*ast.StarExpr); ok {
					e = star.X
				}
				switch x := e.(type) {
				case *ast.Ident:
					names = []*ast.Ident{x}
				case *ast.SelectorExpr:
					names = []*ast.Ident{x.Sel}
				}
			}
			for _, name := range names {
				if name.Name != "_" && (here || name.IsExported()) {
					k.fields = append(k.fields, field{name.Name, m.kind(p, file, f.Type)})
				}
			}
		}
		return k
	}
	under := m.kind(p, file, spec.Type)
	k.base, k.elem, k.key, k.results, k.parameters, k.fields = under.base, under.elem, under.key, under.results, under.parameters, under.fields
	for _, name := range p.constantsOf(spec.Name.Name) {
		if here || ast.IsExported(name) {
			k.constants = append(k.constants, strings.TrimSuffix(k.text, spec.Name.Name)+name)
		}
	}
	return k
}

// use says that the code names a type, so that its packages are imported.
func (m *maker) use(text string) string {
	for i, p := range m.app.packages {
		if name := "goweb" + strconv.Itoa(i); strings.Contains(text, name+".") {
			m.imports[p.path] = name
		}
	}
	return text
}

// makes is true if there can be a value of this kind.
func (m *maker) makes(k *kind, depth int) bool {
	switch {
	case k.text == "" || k.base == "":
		return false
	case depth > 3:
		return true
	case k.base == "slice" || k.base == "array" || k.base == "pointer":
		return m.makes(k.elem, depth+1)
	case k.base == "map":
		return m.makes(k.key, depth+1) && m.makes(k.elem, depth+1)
	case k.base == "func":
		return !slices.ContainsFunc(k.results, func(r *kind) bool { return !m.makes(r, depth+1) })
	}
	return true
}

var values = map[string][]string{
	"string": {`""`, `"a"`, `"B"`, `"Hello, world"`, `"  two  words "`, `"é😀日本"`, `"https://example.com/a?b=c&d=%20e#f"`, `"12:30"`, `"2026-03-29"`, `"#ff8800"`,
		`"<b class=\"x\">y</b> &amp; z"`, `"line\nnext\r\n\tlast"`, `"-12.50"`, `"0"`, `"42"`, `"a, b, c"`, `"ab"`, `"abc"`, `"rgba(1, 2, 3, 0.5)"`, `"e\u0301\u200d\ufeff"`, `"UPPER lower"`, `"/p/1"`, `"%"`, `"100%"`},
	"int":   {"0", "1", "2", "3", "5", "7", "10", "12", "24", "31", "59", "60", "100", "1439", "2026", "-1", "-2", "-7", "-60", "30000"},
	"small": {"0", "1", "2", "3", "9", "10", "65", "97", "100", "127"},
	"rune":  {"'a'", "'Z'", "' '", "'0'", "'é'", "'日'", "'😀'", "'\\n'", "0x200d", "0xfeff"},
	"float": {"0", "1", "-1", "0.5", "0.1", "2.25", "3.7", "100", "-12.5", "359.9", "1e-7", "1234567.891", "1e21", "0.30000000000000004"},
	"bool":  {"true", "false"},
	"error": {"nil", "goWebError"},
}

// value writes a value of a kind that makes allows.
func (m *maker) value(k *kind, r *rand.Rand, depth int) string {
	m.use(k.text)
	list := func(most int) []string {
		var all []string
		for range r.IntN(most + 1) {
			all = append(all, m.value(k.elem, r, depth+1))
		}
		return all
	}
	switch k.base {
	case "struct":
		if depth > 3 {
			return k.text + "{}"
		}
		var set []string
		for _, f := range k.fields {
			if m.makes(f.kind, depth+1) && r.IntN(8) > 0 {
				set = append(set, f.name+": "+m.value(f.kind, r, depth+1))
			}
		}
		return k.text + "{" + strings.Join(set, ", ") + "}"
	case "pointer":
		if depth > 3 || depth > 0 && r.IntN(4) == 0 {
			return "nil"
		}
		return "&" + m.value(k.elem, r, depth+1)
	case "slice":
		if depth > 3 || r.IntN(8) == 0 {
			return "(" + k.text + ")(nil)"
		}
		return k.text + "{" + strings.Join(list(4), ", ") + "}"
	case "array":
		return k.text + "{}"
	case "map":
		if depth > 3 {
			return "(" + k.text + ")(nil)"
		}
		all := map[string]string{}
		for range r.IntN(3) {
			all[m.value(k.key, r, depth+1)] = m.value(k.elem, r, depth+1)
		}
		text := k.text + "{"
		for _, key := range slices.Sorted(maps.Keys(all)) {
			text += key + ": " + all[key] + ", "
		}
		return strings.TrimSuffix(text, ", ") + "}"
	case "func":
		var results []string
		for _, x := range k.results {
			results = append(results, m.value(x, r, depth+1))
		}
		m.use(k.text)
		literal := "func(" + k.parameters + ")"
		if len(results) > 0 {
			literal += strings.TrimPrefix(signature(k), literal) + " { return " + strings.Join(results, ", ") + " }"
		} else {
			literal += " {}"
		}
		return literal
	}
	if len(k.constants) > 0 && r.IntN(8) > 0 {
		return k.constants[r.IntN(len(k.constants))]
	}
	v := values[k.base][r.IntN(len(values[k.base]))]
	if k.base == "int" && slices.Contains([]string{"int", "int64"}, k.text) && r.IntN(20) == 0 {
		v = []string{"9007199254740993", "-9223372036854775808", "4294967296"}[r.IntN(3)]
	}
	if k.base == "error" {
		return v
	}
	return k.text + "(" + v + ")"
}

func signature(k *kind) string {
	var out []string
	for _, r := range k.results {
		out = append(out, r.text)
	}
	return "func(" + k.parameters + ") (" + strings.Join(out, ", ") + ")"
}

// show writes the expression that turns v into text.
func (m *maker) show(k *kind, v, depth string) string {
	switch {
	case k.text == "" || k.base == "":
		return `"?"`
	case k.base == "error":
		return "goWebShowError(" + v + ")"
	}
	name := m.shows[k.text]
	if name == "" {
		name = "goWebShow" + strconv.Itoa(len(m.shows))
		m.shows[k.text] = name
		body := ""
		loop := func() string {
			return fmt.Sprintf("\tout := \"[\"\n\tfor _, x := range v {\n\t\tout += %s\n\t\tout += \", \"\n\t}\n\treturn out + \"]\"\n", m.show(k.elem, "x", "d+1"))
		}
		switch k.base {
		case "string":
			body = "\treturn gowebstrconv.Itoa(len(v)) + \":\" + string(v)\n"
		case "bool":
			body = "\tif v {\n\t\treturn \"true\"\n\t}\n\treturn \"false\"\n"
		case "float":
			body = "\treturn goWebFloat(float64(v))\n"
		case "int", "small", "rune":
			body = "\treturn gowebstrconv.Itoa(int(v))\n"
		case "func":
			body = "\tif v == nil {\n\t\treturn \"no func\"\n\t}\n\treturn \"func\"\n"
		case "pointer":
			body = "\tif v == nil {\n\t\treturn \"nil\"\n\t}\n\treturn \"&\" + " + m.show(k.elem, "*v", "d+1") + "\n"
		case "slice":
			body = "\tif v == nil {\n\t\treturn \"nil\"\n\t}\n" + loop()
		case "array":
			body = loop()
		case "map": // in the order of the texts, since Go's own is another each time
			body = fmt.Sprintf("\tvar all []string\n\tfor k, x := range v {\n\t\tone := %s\n\t\tone += \": \"\n\t\tone += %s\n\t\tall = append(all, one)\n\t}\n"+
				"\tfor i := range all {\n\t\tfor j := i; j > 0 && all[j] < all[j-1]; j-- {\n\t\t\tall[j], all[j-1] = all[j-1], all[j]\n\t\t}\n\t}\n"+
				"\tout := \"map[\"\n\tfor _, one := range all {\n\t\tout += one\n\t\tout += \", \"\n\t}\n\treturn out + \"]\"\n", m.show(k.key, "k", "d+1"), m.show(k.elem, "x", "d+1"))
		case "struct":
			body = "\tout := \"{\"\n"
			for _, f := range k.fields {
				if show := m.show(f.kind, "v."+f.name, "d+1"); show != `"?"` {
					body += fmt.Sprintf("\tout += %q\n\tout += %s\n\tout += \", \"\n", f.name+": ", show)
				}
			}
			body += "\treturn out + \"}\"\n"
		}
		fmt.Fprintf(&m.code, "\nfunc %s(v %s, d int) string {\n\tif d > 6 {\n\t\treturn \"…\"\n\t}\n%s}\n", name, m.use(k.text), body)
	}
	return fmt.Sprintf("%s(%s, %s)", name, v, depth)
}

// typeNamed finds a type that a package declares, and its file.
func (p *pkg) typeNamed(name string) (*ast.File, *ast.TypeSpec) {
	for _, f := range p.files {
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.TYPE {
				for _, s := range g.Specs {
					if t := s.(*ast.TypeSpec); t.Name.Name == name {
						return f, t
					}
				}
			}
		}
	}
	return nil, nil
}

// constantsOf names the constants that a package declares with one of its types.
func (p *pkg) constantsOf(name string) []string {
	var all []string
	for _, f := range p.files {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.CONST {
				continue
			}
			var of ast.Expr
			for _, s := range g.Specs {
				v := s.(*ast.ValueSpec)
				if v.Type != nil || len(v.Values) > 0 {
					of = v.Type
				}
				if id, ok := of.(*ast.Ident); ok && id.Name == name {
					for _, n := range v.Names {
						if n.Name != "_" {
							all = append(all, n.Name)
						}
					}
				}
			}
		}
	}
	return all
}
