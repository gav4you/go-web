package emit

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"sort"
	"strings"
)

// Mode says how the code of a page is divided.
type Mode uint8

const (
	// Auto downloads the functions of other packages when they are first used,
	// where that is safe and makes the opening smaller.
	Auto Mode = iota
	// Bundle puts everything into the opening module.
	Bundle
)

// Options change how a page is built, never what it does.
type Options struct {
	Mode     Mode
	Readable bool // keep names and line breaks, for people who read the result
	// Browser is JavaScript that takes the place of web.js, for tests that want to
	// call the functions of a page themselves.
	Browser string
}

// Output is a page as JavaScript.
type Output struct {
	// Modules holds the opening module first, and then those that are downloaded
	// on demand.
	Modules []*Module
	// Adapters lists the hand-written JavaScript that is part of the modules, by
	// the import path of its Go package.
	Adapters []string
}

// Module is one JavaScript file.
type Module struct {
	Name    string   // the name of a Go package, or "" for the opening module
	Path    string   // its import path
	Code    string   // JavaScript
	Actions []string // the actions that need it
	Events  []string // what starts those actions in a browser, such as "click on play"
	Why     string   // why it is downloaded when it is
	Parts   []Part   // what it is made of
}

// Part is a function, variable or helper in a module.
type Part struct {
	Name  string   // such as lesson.Open
	Kind  string   // Go function, Go variable, Go type, runtime, adapter or start-up code
	Bytes int      // its share of the code, before compression
	Why   []string // the chain of uses that brings it in, starting at an entry point
}

// need notes that an action needs the module.
func (m *Module) need(a action) {
	m.Actions = append(m.Actions, a.name)
	switch {
	case a.on != "" && a.id != "":
		m.Events = append(m.Events, a.on+" on "+a.id)
	case a.on != "":
		m.Events = append(m.Events, a.on)
	}
}

// action is one entry of the page table.
type action struct {
	name, on, id, keys string
	fn                 *types.Func
	pos                token.Pos
}

// pageTable is a web.Page as it stands in the source.
type pageTable struct {
	pkg           *pkg
	pos           token.Pos
	state         types.Type
	open, loading *types.Func
	actions       []action
}

// Page translates the web.Page in the package variable path.name.
func (prog *Program) Page(path, name string, opts Options) (*Output, error) {
	t, err := prog.readTable(path, name)
	if err != nil {
		return nil, err
	}
	b := newBuilder(prog)
	b.readable = opts.Readable
	l := &layout{b: b, t: t, fns: map[string]*decl{}, web: or(opts.Browser, prog.pkgs[WebPath].adapter)}
	l.collect()
	if len(b.errs) > 0 {
		sort.SliceStable(b.errs, func(i, j int) bool {
			x, y := b.errs[i].Pos, b.errs[j].Pos
			if x.Filename != y.Filename {
				return x.Filename < y.Filename
			}
			return x.Offset < y.Offset
		})
		return nil, b.errs
	}
	return l.build(opts.Mode)
}

// readTable reads a web.Page from the source.
func (prog *Program) readTable(path, name string) (*pageTable, error) {
	p := prog.pkgs[path]
	if p == nil {
		return nil, fmt.Errorf("package %s was not loaded", path)
	}
	v, _ := p.types.Scope().Lookup(name).(*types.Var)
	if v == nil {
		return nil, fmt.Errorf("%s has no variable %s", path, name)
	}
	n, ok := types.Unalias(v.Type()).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != WebPath || n.Obj().Name() != "Page" {
		return nil, prog.errorf(v.Pos(), "%s has to be a web.Page", name)
	}
	lit, ok := ast.Unparen(p.initializer(v)).(*ast.CompositeLit)
	if !ok {
		return nil, prog.errorf(v.Pos(), "%s has to be written as a web.Page literal", name)
	}
	t := &pageTable{pkg: p, pos: v.Pos(), state: n.TypeArgs().At(0)}
	fields, err := prog.fields(p, lit)
	if err != nil {
		return nil, err
	}
	if t.open, err = prog.named(p, lit, fields["Open"]); err != nil {
		return nil, err
	}
	if t.open == nil {
		return nil, prog.errorf(lit.Pos(), "the page has no Open function")
	}
	if t.loading, err = prog.named(p, lit, fields["Loading"]); err != nil {
		return nil, err
	}
	if fields["Actions"] == nil {
		return t, nil
	}
	list, ok := ast.Unparen(fields["Actions"]).(*ast.CompositeLit)
	if !ok {
		return nil, prog.errorf(fields["Actions"].Pos(), "Actions has to be written as a literal")
	}
	seen := map[string]bool{}
	for _, el := range list.Elts {
		entry, ok := el.(*ast.CompositeLit)
		if !ok {
			return nil, prog.errorf(el.Pos(), "an action has to be written as a literal")
		}
		fields, err := prog.fields(p, entry)
		if err != nil {
			return nil, err
		}
		a := action{pos: entry.Pos()}
		for field, to := range map[string]*string{"Name": &a.name, "On": &a.on, "ID": &a.id, "Keys": &a.keys} {
			if e := fields[field]; e != nil {
				value := p.info.Types[e].Value
				if value == nil {
					return nil, prog.errorf(e.Pos(), "%s has to be a constant", field)
				}
				*to = constant.StringVal(value)
			}
		}
		if a.fn, err = prog.named(p, entry, fields["Do"]); err != nil {
			return nil, err
		}
		switch {
		case a.name == "":
			return nil, prog.errorf(entry.Pos(), "the action has no Name")
		case seen[a.name]:
			return nil, prog.errorf(entry.Pos(), "there are two actions called %q", a.name)
		case a.fn == nil:
			return nil, prog.errorf(entry.Pos(), "the action %q has no Do function", a.name)
		case a.keys != "" && a.on != "keydown" && a.on != "keyup":
			return nil, prog.errorf(entry.Pos(), "the action %q has Keys, which only work with keydown and keyup", a.name)
		case a.on == "" && a.id != "":
			return nil, prog.errorf(entry.Pos(), "the action %q has an ID but no event to wait for", a.name)
		}
		seen[a.name] = true
		t.actions = append(t.actions, a)
	}
	return t, nil
}

func (prog *Program) fields(p *pkg, lit *ast.CompositeLit) (map[string]ast.Expr, error) {
	m := map[string]ast.Expr{}
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return nil, prog.errorf(el.Pos(), "a page has to be written with the names of its fields")
		}
		m[kv.Key.(*ast.Ident).Name] = kv.Value
	}
	return m, nil
}

// named returns the function that e names, or nil if e is missing.
func (prog *Program) named(p *pkg, near ast.Node, e ast.Expr) (*types.Func, error) {
	if e == nil || p.info.Types[e].IsNil() {
		return nil, nil
	}
	var o types.Object
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		o = p.info.Uses[x]
	case *ast.SelectorExpr:
		if p.info.Selections[x] == nil {
			o = p.info.Uses[x.Sel]
		}
	}
	fn, ok := o.(*types.Func)
	if !ok || prog.standard(fn.Pkg()) || fn.Signature().TypeParams().Len() > 0 {
		return nil, prog.errorf(e.Pos(), "name a function here, so that it is clear which package it belongs to")
	}
	return fn, nil
}

// layout divides a page into modules.
type layout struct {
	b        *builder
	t        *pageTable
	roots    []*decl // what the opening needs
	why      map[*decl]string
	features []*feature
	fns      map[string]*decl // the function of each action
	take     *decl
	starts   []*decl
	zeros    [3]string // the state, the Browser and an Event
	entry    *decl     // stands for the last line of the opening module
	web      string    // the adapter that connects the page to the browser
}

// feature is a Go package whose functions are only needed for some actions.
type feature struct {
	pkg     *pkg
	actions []action
	roots   []*decl
}

func (l *layout) collect() {
	b, t := l.b, l.t
	l.why = map[*decl]string{}
	l.entry = b.add(startDecl, "$entry")
	if bad := b.prog.badType(t.state); bad != "" {
		b.fail(t.pos, "page code can't use %s", bad)
		return
	}
	root := func(fn *types.Func, why string) *decl {
		b.now = fn.Pos()
		d := b.function(fn)
		b.ref(l.entry, d)
		l.roots = append(l.roots, d)
		if l.why[d] == "" {
			l.why[d] = why
		}
		return d
	}
	webPkg := b.prog.pkgs[WebPath]
	named := func(name string) types.Type { return webPkg.types.Scope().Lookup(name).Type() }
	l.zeros = [3]string{b.zero(l.entry, t.state), b.zero(l.entry, named("Browser")), b.zero(l.entry, named("Event"))}
	browser := named("Browser").(*types.Named)
	for m := range browser.Methods() {
		if m.Name() == "Take" {
			l.take = root(m, "the browser adapter")
		}
	}
	b.use(l.entry, "$items")
	root(t.open, "the page opens")
	if t.loading != nil {
		root(t.loading, "code is downloaded")
	}
	groups := map[string]*feature{}
	for _, a := range t.actions {
		p := b.prog.pkgs[a.fn.Pkg().Path()]
		if p == t.pkg {
			l.fns[a.name] = root(a.fn, "the action "+a.name)
			continue
		}
		b.now = a.pos
		d := b.function(a.fn)
		l.fns[a.name] = d
		if l.why[d] == "" {
			l.why[d] = "the action " + a.name
		}
		g := groups[p.path]
		if g == nil {
			g = &feature{pkg: p}
			groups[p.path] = g
			l.features = append(l.features, g)
		}
		g.actions = append(g.actions, a)
		g.roots = append(g.roots, d)
	}
	l.startup()
	b.drain()
	b.checkOrder()
}

// startup collects the code that Go runs before main: the values of package
// variables that have to be computed, and init functions. All of it runs when
// the page opens, in Go's order.
func (l *layout) startup() {
	b := l.b
	var order []*pkg
	seen := map[*pkg]bool{}
	var visit func(p *pkg)
	visit = func(p *pkg) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		for _, i := range p.imports {
			visit(b.prog.pkgs[i])
		}
		order = append(order, p)
	}
	visit(l.t.pkg)
	var parts []*decl
	for _, p := range order {
		var d *decl
		var f *fn
		step := func() {
			if d == nil {
				d = b.add(startDecl, p.types.Name()+"$start")
				d.pkg, d.pos = p, p.files[0].Pos()
				f = newFn(b, p, d)
				f.indent = 1
				parts = append(parts, d)
			}
		}
		for _, i := range p.info.InitOrder {
			if p.plain(i.Rhs) {
				continue
			}
			step()
			b.now = i.Rhs.Pos()
			if len(i.Lhs) == 1 {
				v := i.Lhs[0]
				if v.Name() == "_" {
					f.line(f.start(f.expr(i.Rhs).s) + ";")
					continue
				}
				vd := b.variable(v)
				vd.assigned = true
				f.line(f.ref(vd) + "=" + f.value(i.Rhs, v.Type()) + ";")
				continue
			}
			var names, stores []string
			for _, v := range i.Lhs {
				t := f.temp()
				names = append(names, t)
				if v.Name() != "_" {
					vd := b.variable(v)
					vd.assigned = true
					stores = append(stores, f.ref(vd)+"="+t)
				}
			}
			f.line("let [" + strings.Join(names, ",") + "]=" + f.expr(i.Rhs).at(precAssign) + ";")
			for _, s := range stores {
				f.line(s + ";")
			}
		}
		for _, src := range p.inits {
			step()
			if !returns(src.Body) {
				f.block(src.Body.List)
				continue
			}
			f.line("(()=>{")
			f.enter(p.info.Defs[src.Name].(*types.Func).Signature(), src.Type, src.Body)
			f.block(src.Body.List)
			f.leave()
			f.line("})();")
		}
		if d != nil {
			d.code = "function " + b.ref(d, d) + "(){" + f.out.String() + "\n}"
			b.ref(l.entry, d)
			l.roots = append(l.roots, d)
			l.why[d] = "start-up code of " + p.path
		}
	}

	b.drain()
	// The order in which Go starts two packages that don't import each other
	// follows from the names of all packages in the program. It must not matter.
	for i, x := range parts {
		for _, y := range parts[i+1:] {
			if imports(b.prog, y.pkg, x.pkg) {
				continue
			}
			mine := reach([]*decl{x})
			for d := range reach([]*decl{y}) {
				if d.kind == varDecl && mine[d] && d.assigned {
					b.fail(d.pos, "page code can't use %s in the start-up code of both %s and %s: neither imports the other, so the order is not certain", d.name, x.pkg.path, y.pkg.path)
				}
			}
		}
	}
	l.starts = parts
}

func returns(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		}
		return !found
	})
	return found
}

// imports reports whether p imports q, directly or not.
func imports(prog *Program, p, q *pkg) bool {
	for _, path := range p.imports {
		if i := prog.pkgs[path]; i != nil && (i == q || imports(prog, i, q)) {
			return true
		}
	}
	return false
}

// build chooses which features are downloaded on demand and writes the modules.
func (l *layout) build(mode Mode) (*Output, error) {
	late := map[*feature]bool{}
	reasons := map[*feature]string{}
	if mode == Auto {
		for _, f := range l.features {
			late[f] = true
		}
		for _, f := range l.features {
			with := Compressed(l.divide(late)[0].Code)
			late[f] = false
			without := Compressed(l.divide(late)[0].Code)
			if with < without {
				late[f] = true
				reasons[f] = fmt.Sprintf("first use; leaving it out makes the opening %d bytes smaller", without-with)
			}
		}
	}
	mods := l.divide(late)
	out := &Output{}
	for _, m := range mods {
		for _, f := range l.features {
			if m.Path == f.pkg.path {
				m.Why = reasons[f]
			}
		}
		out.Modules = append(out.Modules, m)
	}
	out.Modules[0].Why = "the page opens"
	out.Adapters = append(out.Adapters, WebPath)
	for _, d := range l.b.decls {
		if d.kind == adapterDecl {
			out.Adapters = append(out.Adapters, d.pkg.path)
		}
	}
	sort.Strings(out.Adapters)
	return out, nil
}

// Compressed returns the size of code after gzip at its best level.
func Compressed(code string) int {
	var b bytes.Buffer
	w, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
	w.Write([]byte(code))
	w.Close()
	return b.Len()
}

// divide writes the modules for a choice of features to download on demand.
func (l *layout) divide(late map[*feature]bool) []*Module {
	roots := append([]*decl{l.entry}, l.roots...)
	for _, f := range l.features {
		if !late[f] {
			roots = append(roots, f.roots...)
		}
	}
	// What two features need goes into the opening module, so that it exists once.
	var first map[*decl]bool
	for {
		first = reach(roots)
		count := map[*decl]int{}
		for _, f := range l.features {
			if late[f] {
				for d := range reach(f.roots) {
					if !first[d] {
						count[d]++
					}
				}
			}
		}
		grown := false
		for _, d := range l.b.decls { // in a fixed order
			if count[d] > 1 && !first[d] {
				roots = append(roots, d)
				grown = true
			}
		}
		if !grown {
			break
		}
	}
	needed := map[*decl]bool{} // what the opening module hands out
	var mods []*Module
	for _, f := range l.features {
		if !late[f] {
			continue
		}
		own := reach(f.roots)
		imports := map[*decl]bool{}
		for d := range own {
			if first[d] {
				delete(own, d)
			}
		}
		for d := range own {
			for _, r := range d.refs {
				if first[r] {
					imports[r], needed[r] = true, true
				}
			}
		}
		for _, d := range f.roots {
			if first[d] {
				imports[d], needed[d] = true, true
			}
		}
		mods = append(mods, l.module(f, own, imports, first))
	}
	return append([]*Module{l.opening(late, first, needed)}, mods...)
}

// scope gives names to the parts of one module.
type scope struct {
	b     *builder
	names map[*decl]string
	next  int
}

const uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

func (s *scope) fresh() string {
	n := short(s.next, uppercase)
	if s.next >= len(uppercase) {
		n = "$" + short(s.next-len(uppercase), lowercase+uppercase)
	}
	s.next++
	return n
}

func (s *scope) name(d *decl) string {
	n := s.names[d]
	if n == "" {
		if s.b.readable {
			n = d.name
		} else {
			n = s.fresh()
		}
		s.names[d] = n
	}
	return n
}

func (s *scope) text(code string) string { return s.b.resolve(code, s.name) }

var lazily = regexp.MustCompile(`^(function|class) |^const \S+=(\([^()]*\)|\w+)=>`)

// ordered sorts parts so that what is computed when the module starts comes
// after what it needs. Functions come first: they only run later.
func ordered(set map[*decl]bool) []*decl {
	var list, functions, values []*decl
	for d := range set {
		list = append(list, d)
	}
	group := func(d *decl) string {
		if d.pkg != nil {
			return d.pkg.path
		}
		return ""
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.kind != b.kind {
			return a.kind > b.kind
		}
		if x, y := group(a), group(b); x != y {
			return x < y
		}
		if a.pos != b.pos {
			return a.pos < b.pos
		}
		return a.name < b.name
	})
	done := map[*decl]bool{}
	var visit func(d *decl)
	visit = func(d *decl) {
		if done[d] || !set[d] {
			return
		}
		done[d] = true
		for _, r := range d.refs {
			visit(r)
		}
		if d.kind == varDecl || !lazily.MatchString(strings.Replace(d.code, "\x00", "", 2)) {
			values = append(values, d)
		}
	}
	for _, d := range list {
		visit(d)
	}
	value := map[*decl]bool{}
	for _, d := range values {
		value[d] = true
	}
	for _, d := range list {
		if !value[d] {
			functions = append(functions, d)
		}
	}
	return append(functions, values...)
}

// write writes the parts of a module and records them.
func (l *layout) write(m *Module, s *scope, set map[*decl]bool, roots []*decl) string {
	var out strings.Builder
	list := ordered(set)
	// The parts that are used most get the shortest names.
	uses := map[*decl]int{}
	for _, d := range list {
		for _, r := range d.refs {
			uses[r]++
		}
	}
	byUse := append([]*decl(nil), list...)
	sort.SliceStable(byUse, func(i, j int) bool { return uses[byUse[i]] > uses[byUse[j]] })
	for _, d := range byUse {
		if d.kind != adapterDecl && d != l.entry {
			s.name(d)
		}
	}
	for _, d := range list {
		if d.kind == adapterDecl || d == l.entry {
			continue
		}
		code := d.code
		if d.kind == varDecl {
			code = "let " + l.b.ref(d, d) + "=" + d.value
		}
		code = l.tidy(s.text(code))
		if !strings.HasSuffix(code, "}") || !strings.HasPrefix(code, "function") && !strings.HasPrefix(code, "class") {
			code += ";"
		}
		out.WriteString(code)
		if l.b.readable {
			out.WriteByte('\n')
		}
		m.Parts = append(m.Parts, l.part(d, len(code), roots))
	}
	return out.String()
}

var breaksRE = regexp.MustCompile(`\n\t*`)

// tidy takes the line breaks out of translated code. Strings never hold any.
func (l *layout) tidy(code string) string {
	if l.b.readable {
		return code
	}
	return breaksRE.ReplaceAllString(code, "")
}

func (l *layout) part(d *decl, size int, roots []*decl) Part {
	p := Part{Name: strings.ReplaceAll(d.name, "$", "."), Bytes: size}
	switch d.kind {
	case funcDecl:
		p.Kind = "Go function"
	case varDecl:
		p.Kind = "Go variable"
	case helperDecl:
		p.Kind = "Go type"
	case runtimeDecl:
		p.Kind, p.Name = "runtime", d.name
	case adapterDecl:
		p.Kind = "adapter"
	case startDecl:
		p.Kind = "start-up code"
	}
	chain := path(roots, func(x *decl) bool { return x == d })
	for i, x := range chain {
		switch {
		case i == 0 && l.why[x] != "":
			p.Why = append(p.Why, l.why[x])
		case i > 0 && chain[i-1] != l.entry:
			p.Why = append(p.Why, l.b.prog.where(chain[i-1].where[x])+" uses "+strings.TrimPrefix(strings.ReplaceAll(x.name, "$", "."), "."))
		case i > 0:
			if w := l.why[x]; w != "" {
				p.Why = append(p.Why, w)
			} else {
				p.Why = append(p.Why, "the browser adapter")
			}
		}
	}
	return p
}

// key is the name under which the opening module hands out a part. It doesn't
// change when other parts of the page do.
func key(d *decl) string { return d.name }

func (l *layout) opening(late map[*feature]bool, set, needed map[*decl]bool) *Module {
	m := &Module{Path: l.t.pkg.path}
	s := &scope{b: l.b, names: map[*decl]string{}}
	roots := append([]*decl{l.entry}, l.roots...)
	for _, f := range l.features {
		if !late[f] {
			roots = append(roots, f.roots...)
		}
	}
	code := l.write(m, s, set, roots)
	var table, shared, ops []string
	owner := map[string]string{}
	for _, f := range l.features {
		if late[f] {
			for _, a := range f.actions {
				owner[a.name] = f.pkg.types.Name()
			}
		}
	}
	for _, a := range l.t.actions {
		do := quote(owner[a.name])
		if owner[a.name] == "" {
			do = s.name(l.fns[a.name])
			m.need(a)
		}
		row := []string{quote(a.name), do, quote(a.on), quote(a.id), quote(a.keys)}
		for len(row) > 2 && row[len(row)-1] == `""` {
			row = row[:len(row)-1]
		}
		table = append(table, "["+strings.Join(row, ",")+"]")
	}
	for _, d := range ordered(set) {
		switch {
		case d.kind == adapterDecl:
			js := l.adapterCode(d.code)
			ops = append(ops, js)
			m.Parts = append(m.Parts, l.part(d, len(js), roots))
		case !needed[d]:
		case d.kind == varDecl && d.assigned:
			n := s.name(d)
			shared = append(shared, "get "+key(d)+"(){return "+n+"},set "+key(d)+"(v){"+n+"=v}")
		default:
			shared = append(shared, key(d)+":"+s.name(d))
		}
	}
	for _, d := range l.starts {
		code += s.name(d) + "();"
	}
	loading := ""
	if l.t.loading != nil {
		loading = s.name(l.b.byObj[l.t.loading])
	}
	adapter := l.adapterCode(l.web)
	m.Parts = append(m.Parts, Part{Name: "web", Kind: "adapter", Bytes: len(adapter), Why: []string{"the page opens"}})
	b := s.text(l.zeros[1])
	code += "((state,browser)=>(" + adapter + ")({state,browser,event:()=>(" + s.text(l.zeros[2]) + "),take:()=>" + s.name(l.b.byKey["$items"]) + "(" + s.name(l.take) + "(browser)),open:" + s.name(l.b.byObj[l.t.open]) + ",loading:" + or(loading, "0") + ",actions:[" + strings.Join(table, ",") + "],adapters:[" + strings.Join(ops, ",") + "],shared:{" + strings.Join(shared, ",") + "}}))(" + s.text(l.zeros[0]) + "," + b + ");"
	m.Code = code + "\n"
	return m
}

func or(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

// module writes a module that is downloaded on demand. It is a function that
// gets the shared parts, so that a second attempt under another address can't
// run anything twice.
func (l *layout) module(f *feature, own, imports, first map[*decl]bool) *Module {
	m := &Module{Name: f.pkg.types.Name(), Path: f.pkg.path}
	s := &scope{b: l.b, names: map[*decl]string{}}
	var taken []string
	for _, d := range ordered(imports) {
		if d.kind == adapterDecl {
			continue
		}
		if d.kind == varDecl && d.assigned {
			s.names[d] = "$." + key(d)
			continue
		}
		if l.b.readable {
			s.names[d] = d.name
			taken = append(taken, key(d))
			continue
		}
		taken = append(taken, key(d)+":"+s.name(d))
	}
	code := "export default $=>{"
	if len(taken) > 0 {
		code += "const{" + strings.Join(taken, ",") + "}=$;"
	}
	code += l.write(m, s, own, f.roots)
	var table, ops []string
	for _, a := range f.actions {
		m.need(a)
		table = append(table, quoteKey(a.name)+":"+s.name(l.fns[a.name]))
	}
	for _, d := range ordered(own) {
		if d.kind == adapterDecl {
			js := l.adapterCode(d.code)
			ops = append(ops, js)
			m.Parts = append(m.Parts, l.part(d, len(js), f.roots))
		}
	}
	m.Code = code + "return{actions:{" + strings.Join(table, ",") + "},adapters:[" + strings.Join(ops, ",") + "]}}\n"
	return m
}

// adapterCode takes an adapter out of its file. Adapters are written as
//
//	export default <expression>;
//
// with comments on lines of their own, so that this needs no JavaScript parser.
func (l *layout) adapterCode(js string) string {
	var out strings.Builder
	for line := range strings.Lines(js) {
		line = strings.TrimRight(line, " \t\r\n")
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if !l.b.readable {
			line = trimmed
		}
		out.WriteString(line + "\n")
	}
	code := strings.TrimSpace(out.String())
	code = strings.TrimPrefix(code, "export default ")
	return strings.TrimSuffix(code, ";")
}
