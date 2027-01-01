package emit

import (
	"bytes"
	"cmp"
	"compress/gzip"
	_ "embed" // for start.js
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"regexp"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/sourcemap"
)

// Mode says how the code of a page is divided.
type Mode uint8

const (
	// Auto downloads the functions of other packages when they are first used,
	// where that is safe and makes the opening smaller.
	Auto Mode = iota
	// Bundle puts everything into the opening module.
	Bundle
	// Divided downloads the functions of every other package when they are first
	// used, also where that makes the page larger. It is for tests.
	Divided
)

// Options change how a page is built, never what it does.
type Options struct {
	Mode     Mode
	Readable bool // keep names and line breaks, for people who read the result
	// Trace keeps the names of the Go types that interfaces hold, so that
	// webtest.Replay can compare them, too.
	Trace bool
	// Browser is JavaScript that takes the place of web.js and start.js, for tests
	// that want to call the functions of a page themselves.
	Browser string
	// Pause is for tests, too. All other goroutines can go on whenever something calls a
	// function that is declared at a place for which it returns true. What a page does must
	// not depend on that.
	Pause func(at token.Position) bool
}

// Output is a page as JavaScript.
type Output struct {
	// Modules holds the opening module first, and then those that are downloaded
	// on demand.
	Modules []*Module
	// Adapters lists the hand-written JavaScript that is part of the modules, by
	// the import path of its Go package.
	Adapters []string
	// Forms has the ids of the forms that only page code can send, because their
	// action isn't Native.
	Forms []string
}

// Module is one JavaScript file.
type Module struct {
	Name    string   // that of its feature, JobName and the name of a job, or "" for the opening module
	Path    string   // its import path
	Code    string   // JavaScript
	Actions []string // the actions that need it
	Events  []string // what starts those actions in a browser, such as "click on play"
	Why     string   // why it is downloaded when it is
	Parts   []Part   // what it is made of
	Map     []byte   // a source map, which leads from Code to the lines of Go

	pieces []sourcemap.Piece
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
	form               bool // id is that of a form, and its fields come along
	native             bool // the browser may send the form itself
	optional           bool // the page may lack the element
	prevent            bool // the browser must not react to the event
	links              bool // page code answers the links itself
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
	jobs          []job
}

// Page translates the web.Page in the package variable path.name.
func (prog *Program) Page(path, name string, opts Options) (_ *Output, err error) {
	t, err := prog.readTable(path, name)
	if err != nil {
		return nil, err
	}
	var b *builder
	defer func() {
		if r := recover(); r != nil {
			err = prog.errorf(b.now, "the translator itself failed near this place. Please report it: %v\n%s", r, debug.Stack())
		}
	}()
	// While everything is translated, a text can turn out to have loose bytes, code to wait, and
	// the page to need a piece of the runtime that changes others, see extensions. When all that
	// is settled, it shows what runs often.
	translate := func(t *pageTable, job bool, collect func(l *layout)) *layout {
		loose, had, paused := false, map[string]bool{}, map[flow]bool{}
		var hot *heat
		for {
			b = newBuilder(prog, path)
			b.readable, b.loose, b.had, b.paused, b.pause, b.heat = opts.Readable, loose, had, paused, opts.Pause, hot
			for _, a := range t.actions {
				b.actions[a.name] = true
				b.hears[a.on] = true
			}
			b.jobs = map[string]bool{}
			for _, j := range t.jobs {
				b.jobs[j.name] = true
			}
			l := &layout{b: b, t: t, trace: opts.Trace, fns: map[string]*decl{}, web: or(opts.Browser, prog.pkgs[WebPath].adapter)}
			if collect(l); len(b.errs) > 0 {
				return l
			}
			all, more := b.waiting()
			for name := range extensions {
				if name == "$Ref" && b.byKey["$addressOf"] == nil {
					continue // it changes nothing else
				}
				if b.byKey[name] != nil && !had[name] {
					had, more = maps.Clone(had), true
					had[name] = true
				}
			}
			settled := !more
			if !loose && l.loosens() {
				loose, settled = true, false
			}
			if !settled {
				hot = nil
			} else if hot != nil {
				return l
			} else if hot = b.warm(job); hot == nil {
				return l
			}
			paused = all
		}
	}
	page := translate(t, false, (*layout).collect)
	errs := b.errs
	works := make([]*layout, len(t.jobs))
	for i, j := range t.jobs {
		works[i] = translate(&pageTable{pkg: prog.of[j.fn.Pkg()], pos: j.pos}, true, func(l *layout) { l.work(j) })
		errs = append(errs, b.errs...)
	}
	if len(errs) == 0 {
		for i, w := range works {
			b = w.b
			w.alone(t.jobs[i], page)
			errs = append(errs, b.errs...)
		}
	}
	if len(errs) > 0 {
		return nil, errs.sorted()
	}
	b = page.b
	out, err := page.build(opts.Mode)
	if err != nil {
		return nil, err
	}
	for i, w := range works {
		b = w.b
		out.Modules = append(out.Modules, w.program(t.jobs[i]))
	}
	return out, nil
}

// HasPage reports whether a package has a variable with this name that is a
// web.Page.
func (prog *Program) HasPage(path, name string) bool {
	_, _, err := prog.page(path, name)
	return err == nil
}

func (prog *Program) page(path, name string) (*types.Var, *types.Named, error) {
	p := prog.pkgs[path]
	if p == nil {
		return nil, nil, fmt.Errorf("package %s was not loaded", path)
	}
	v, _ := p.types.Scope().Lookup(name).(*types.Var)
	if v == nil {
		return nil, nil, fmt.Errorf("%s has no variable %s", path, name)
	}
	n, ok := types.Unalias(v.Type()).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != WebPath || n.Obj().Name() != "Page" {
		return nil, nil, prog.errorf(v.Pos(), "%s has to be a web.Page", name)
	}
	return v, n, nil
}

// readTable reads a web.Page from the source.
func (prog *Program) readTable(path, name string) (*pageTable, error) {
	v, n, err := prog.page(path, name)
	if err != nil {
		return nil, err
	}
	p := prog.pkgs[path]
	var lit *ast.CompositeLit
	if i := p.initializer(v); i != nil {
		lit, _ = ast.Unparen(i.Rhs).(*ast.CompositeLit)
	}
	if lit == nil {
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
	if t.jobs, err = prog.readJobs(p, fields["Jobs"]); err != nil {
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
		form := ""
		custom := false
		for _, f := range []struct {
			name string
			text *string
			yes  *bool
		}{
			{"Name", &a.name, nil}, {"On", &a.on, nil}, {"ID", &a.id, nil}, {"Form", &form, nil}, {"Keys", &a.keys, nil},
			{"Native", nil, &a.native}, {"Optional", nil, &a.optional}, {"Prevent", nil, &a.prevent}, {"Links", nil, &a.links}, {"Custom", nil, &custom},
		} {
			e := fields[f.name]
			if e == nil {
				continue
			}
			value := p.info.Types[e].Value
			switch {
			case value == nil:
				return nil, prog.errorf(e.Pos(), "%s has to be a constant", f.name)
			case f.text != nil:
				*f.text = constant.StringVal(value)
			default:
				*f.yes = constant.BoolVal(value)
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
		case a.on == "" && (a.id != "" || form != ""):
			return nil, prog.errorf(entry.Pos(), "the action %q has an element but no event to wait for", a.name)
		case a.id != "" && form != "":
			return nil, prog.errorf(entry.Pos(), "the action %q has both ID and Form", a.name)
		case a.on == "submit" && form == "":
			return nil, prog.errorf(entry.Pos(), "the action %q waits for submit, so it needs a Form", a.name)
		case a.on != "submit" && a.native:
			return nil, prog.errorf(entry.Pos(), "the action %q has Native, which only works with submit", a.name)
		case a.links && a.on != "click":
			return nil, prog.errorf(entry.Pos(), "the action %q has Links, which only works with click", a.name)
		case a.links && a.prevent:
			return nil, prog.errorf(entry.Pos(), "the action %q has Links and Prevent. Links is enough: the browser doesn't follow the links that the function gets", a.name)
		case a.native && a.prevent:
			return nil, prog.errorf(entry.Pos(), "the action %q has Native and Prevent, so the browser should send the form itself, and it shouldn't", a.name)
		case a.prevent && a.on == "":
			return nil, prog.errorf(entry.Pos(), "the action %q has Prevent, but no event to wait for", a.name)
		case a.prevent && a.on == "keydown" && a.id == "" && a.keys == "":
			return nil, prog.errorf(entry.Pos(), "the action %q takes all keys away from the browser, also Tab and F5. Keys says which ones it needs", a.name)
		case a.prevent && a.on == "click" && a.id == "" && form == "":
			return nil, prog.errorf(entry.Pos(), "the action %q switches off all links, boxes and buttons of the page. ID says which one is meant", a.name)
		case a.on == "keyup" && strings.Contains(a.keys, "+") && a.keys != "+":
			return nil, prog.errorf(entry.Pos(), "the action %q waits for keyup, and nobody lets go of two keys at once: use keydown", a.name)
		case a.id == "" && form == "" && a.optional:
			return nil, prog.errorf(entry.Pos(), "the action %q has Optional, but no element that could be missing", a.name)
		case form != "" && (a.on == "click" || a.on == "keydown" || a.on == "keyup"):
			return nil, prog.errorf(entry.Pos(), "the action %q waits for %s, which does not bring the fields of a form along: use ID", a.name, a.on)
		}
		if a.on != "" && !custom {
			wrong := wrongEvent(a.on)
			if wrong == "" {
				wrong = wrongPlace(a.on, a.id != "", form != "")
			}
			if wrong == "" && a.prevent {
				wrong = wrongPrevent(a.on)
			}
			if wrong != "" {
				return nil, prog.errorf(fields["On"].Pos(), "%s", wrong)
			}
		}
		if strings.Trim(a.keys, " ") != a.keys {
			return nil, prog.errorf(fields["Keys"].Pos(), "the keys begin or end with a space. The space bar is called Space")
		}
		for key := range strings.FieldsSeq(a.keys) {
			if wrong := wrongKey(key); wrong != "" {
				return nil, prog.errorf(fields["Keys"].Pos(), "%s", wrong)
			}
		}
		if form != "" {
			a.id, a.form = form, true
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
	var fn *types.Func
	if x, ok := ast.Unparen(e).(*ast.SelectorExpr); !ok || p.info.Selections[x] == nil {
		fn = prog.callee(p, e)
	}
	if fn == nil || prog.standard(fn.Pkg()) {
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
	begun    map[*pkg]bool // all packages that it starts
	changing *tracker
	faces    []types.Type                        // what goes into interfaces, see alone
	std      bool                                // this is about the standard logger, see settles
	either   func(is func(b *builder) bool) bool // asks the page and the job
	zeros    [3]string                           // the state, the Browser and an Event
	looks    map[string]bool                     // the fields of a web.Event that page code looks at
	entry    *decl                               // stands for the last line of the opening module
	web      string                              // the adapter that connects the page to the browser
	trace    bool
}

// A feature is a Go package whose functions are only needed for some actions. It
// goes by the package's name, or by its import path if the page has another one
// with that name.
type feature struct {
	name    string
	pkg     *pkg
	actions []action
	roots   []*decl
}

func (l *layout) collect() {
	b, t := l.b, l.t
	l.why = map[*decl]string{}
	l.entry = b.add(startDecl, "$entry")
	if l.trace {
		b.special(l.entry, "$name")
	}
	if bad := b.prog.badType(t.state); bad != "" {
		b.fail(t.pos, "page code can't use %s", bad)
		return
	}
	webPkg := b.prog.pkgs[WebPath]
	named := func(name string) types.Type { return webPkg.types.Scope().Lookup(name).Type() }
	l.zeros = [3]string{b.zero(l.entry, t.state), b.zero(l.entry, named("Browser"))}
	browser := named("Browser").(*types.Named)
	for m := range browser.Methods() {
		if m.Name() == "Take" {
			l.take = l.root(m, "the browser adapter")
		}
	}
	b.use(l.entry, "$items")
	l.root(t.open, "the page opens")
	if t.loading != nil {
		l.root(t.loading, "code is downloaded")
	}
	groups := map[string]*feature{}
	for _, a := range t.actions {
		p := b.prog.of[a.fn.Pkg()]
		if p == t.pkg {
			l.fns[a.name] = l.root(a.fn, "the action "+a.name)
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
	for _, f := range l.features {
		same := func(g *feature) bool { return g != f && g.pkg.types.Name() == f.pkg.types.Name() }
		f.name = f.pkg.types.Name()
		if slices.ContainsFunc(l.features, same) {
			f.name = f.pkg.path
		}
	}
	l.startup()
	b.drain()
	l.look(named("Event"))
	b.drain()
	l.takeTurns()
	l.changing = b.track()
	for _, a := range t.actions {
		if a.links && !l.looks["Address"] {
			b.fail(a.pos, "the action %q has Links, and no code of the page looks at the Address in the web.Event, which says where a link leads", a.name)
		}
		if (a.on == "input" || a.on == "change") && l.repeats(l.fns[a.name]) {
			b.fail(a.pos, "the action %q sends something when a field changes, so its code has to look at Restored in the web.Event. After Back, the browser fills in the fields again, and then this action runs although nobody changed anything", a.name)
		}
	}
}

// takeTurns adds what runs goroutines if there are any.
func (l *layout) takeTurns() {
	if b := l.b; b.had["$pool"] || b.byKey["$pool"] != nil {
		b.use(l.entry, "$turn")
	}
}

// root makes a function a part of the opening module, or of the program of a job.
func (l *layout) root(fn *types.Func, why string) *decl {
	b := l.b
	b.now = fn.Pos()
	d := b.function(fn)
	b.ref(l.entry, d)
	l.roots = append(l.roots, d)
	if l.why[d] == "" {
		l.why[d] = why
	}
	return d
}

// look finds out which fields of an Event page code looks at. An Event has fields
// for everything that can happen, and most pages need few of them. So the events of
// a page only have these, and the adapter only fills these in.
func (l *layout) look(event types.Type) {
	b := l.b
	fields := event.Underlying().(*types.Struct)
	// Code that compares events, writes them as JSON, or puts them into an interface
	// can look at all of them.
	all := l.trace || len(l.alike(fields, "equal", "json read", "json write", "json write fixed")) > 0
	for _, d := range b.decls {
		all = all || d.t != nil && holds(d.t, event, map[types.Type]bool{})
	}
	l.looks = map[string]bool{}
	named := func(p *pkg, n ast.Node) {
		if n == nil {
			return
		}
		ast.Inspect(n, func(n ast.Node) bool {
			x, ok := n.(*ast.SelectorExpr)
			if !ok || p.info.Selections[x] == nil || p.info.Selections[x].Kind() != types.FieldVal {
				return true
			}
			// An Event can also be a part of another struct, or have been converted to a
			// type that has the same fields.
			at, path := p.info.Selections[x].Recv(), p.info.Selections[x].Index()
			for _, i := range path[:len(path)-1] {
				at = structOf(at).Field(i).Type()
			}
			if s := structOf(at); s != nil && types.IdenticalIgnoreTags(s, fields) {
				l.looks[x.Sel.Name] = true
			}
			return true
		})
	}
	each := func(f func(p *pkg, n ast.Node)) {
		for _, d := range b.decls {
			if d.pkg == nil {
				continue
			}
			if d.src != nil {
				f(d.pkg, d.src)
			}
			if d.init != nil {
				f(d.pkg, d.init)
			}
			for _, e := range d.values {
				f(d.pkg, e)
			}
			if d.kind == startDecl {
				for _, src := range d.pkg.inits {
					f(d.pkg, src)
				}
			}
		}
	}
	each(named)
	if l.looks["HTML"] {
		each(func(p *pkg, n ast.Node) { l.trusts(p, fields, n) })
		for _, d := range l.alike(fields, "json read") {
			b.fail(d.pos, "page code with SetHTML can't read JSON into a web.Event, because the JSON could say that it is HTML from your server. Read it into a type of your own")
		}
	}
	var parts []string
	for f := range fields.Fields() {
		if l.looks[f.Name()] = all || l.looks[f.Name()]; l.looks[f.Name()] {
			parts = append(parts, f.Name()+":"+b.zero(l.entry, f.Type()))
		}
	}
	l.zeros[2] = "{" + strings.Join(parts, ",") + "}"
	if l.looks["Files"] {
		b.use(l.entry, "$list")
	}
}

// alike returns the helpers for types with the fields of an Event, and those for the JSON of a
// struct in which such a type is embedded, because they go through all of its fields, too.
func (l *layout) alike(fields *types.Struct, what ...string) (found []*decl) {
	like := func(t types.Type) bool {
		s := structOf(t)
		return s != nil && types.IdenticalIgnoreTags(s, fields)
	}
	around := func(t types.Type) bool {
		list, _ := l.b.jsonFields(t)
		return slices.ContainsFunc(list, func(f jsonField) bool {
			return slices.ContainsFunc(f.path, func(v *types.Var) bool { return like(v.Type()) })
		})
	}
	for _, list := range l.b.types {
		for _, t := range list {
			if _, ok := types.Unalias(t).Underlying().(*types.Struct); !ok {
				continue
			}
			for _, w := range what {
				if d := l.b.byKey[w+" "+l.b.typeKey(t)]; d != nil && (like(t) || strings.HasPrefix(w, "json") && around(t)) {
					found = append(found, d)
				}
			}
		}
	}
	return found
}

// trusts refuses page code that says itself that a text is HTML from its own server, or
// changes what came from there.
func (l *layout) trusts(p *pkg, event *types.Struct, n ast.Node) {
	wrong := func(at ast.Node, field string) {
		switch field {
		case "HTML":
			l.b.fail(at.Pos(), "only the browser can say that a reply is HTML from your server. SetText shows a text that page code makes")
		case "Body":
			l.b.fail(at.Pos(), "SetHTML trusts what your server has sent, so page code can't change Body. Give the new text a variable of its own")
		}
	}
	set := func(e ast.Expr) {
		x, ok := ast.Unparen(e).(*ast.SelectorExpr)
		if !ok || p.info.Selections[x] == nil || p.info.Selections[x].Kind() != types.FieldVal {
			return
		}
		at, path := p.info.Selections[x].Recv(), p.info.Selections[x].Index()
		for _, i := range path[:len(path)-1] {
			at = structOf(at).Field(i).Type()
		}
		if s := structOf(at); s != nil && types.IdenticalIgnoreTags(s, event) {
			wrong(x.Sel, x.Sel.Name)
		}
	}
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, e := range x.Lhs {
				set(e)
			}
		case *ast.RangeStmt:
			set(x.Key)
			set(x.Value)
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				set(x.X)
			}
		case *ast.CompositeLit:
			if s := structOf(p.info.TypeOf(x)); s == nil || !types.IdenticalIgnoreTags(s, event) {
				return true
			}
			for i, e := range x.Elts {
				name, value := event.Field(i).Name(), e
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					name, value = kv.Key.(*ast.Ident).Name, kv.Value
				}
				if v := p.info.Types[value].Value; name == "HTML" && (v == nil || constant.BoolVal(v)) {
					wrong(e, name)
				}
			}
		}
		return true
	})
}

// structOf returns the struct that t is, or that it points to.
func structOf(t types.Type) *types.Struct {
	if p, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	s, _ := types.Unalias(t).Underlying().(*types.Struct)
	return s
}

// holds reports whether a value of type t leads to one of type event.
func holds(t, event types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(t)
	if types.IdenticalIgnoreTags(t.Underlying(), event.Underlying()) {
		return true
	}
	if seen[t] {
		return false
	}
	seen[t] = true
	in := func(t types.Type) bool { return holds(t, event, seen) }
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		return in(u.Elem())
	case *types.Slice:
		return in(u.Elem())
	case *types.Array:
		return in(u.Elem())
	case *types.Map:
		return in(u.Key()) || in(u.Elem())
	case *types.Struct:
		for f := range u.Fields() {
			if in(f.Type()) {
				return true
			}
		}
	}
	return false
}

// repeats reports whether a function, or an action that it starts, changes
// something on the server and nothing on the way looks at Event.Restored.
func (l *layout) repeats(d *decl) bool {
	sends := false
	seen := map[*decl]bool{}
	for next := []*decl{d}; len(next) > 0; {
		d, next = next[0], next[1:]
		if d == nil || seen[d] {
			continue
		}
		seen[d] = true
		looks := false
		if d.src != nil {
			ast.Inspect(d.src, func(n ast.Node) bool {
				if x, ok := n.(*ast.SelectorExpr); ok && x.Sel.Name == "Restored" {
					o := d.pkg.info.Uses[x.Sel]
					looks = looks || o != nil && o.Pkg() != nil && o.Pkg().Path() == WebPath
				}
				return true
			})
		}
		if looks {
			return false
		}
		sends = sends || d.sends
		next = append(next, d.refs...)
		if d.kind == wishDecl {
			next = append(next, d.pairs...)
		}
		for _, name := range d.fires {
			next = append(next, l.fns[name])
		}
	}
	return sends
}

// startup collects the code that Go runs before main: the values of package
// variables that have to be computed, and init functions. It runs when the page
// opens, in Go's order.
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
			visit(b.prog.find(i))
		}
		order = append(order, p)
	}
	visit(l.t.pkg)
	b.prog.inTurn(order)
	l.begun = seen

	starts := map[*pkg]*fn{}
	code := map[any]string{}   // of a value, or of the init functions of a package
	needs := map[any][]*decl{} // what it refers to
	collect := func(p *pkg, key any, translate func(f *fn)) {
		f := starts[p]
		if f == nil {
			d := b.add(startDecl, p.types.Name()+"$start")
			d.pkg, d.pos = p, p.files[0].Pos()
			f = newFn(b, p, d)
			f.indent = 1
			starts[p] = f
		}
		refs, where := f.d.refs, f.d.where
		f.d.refs, f.d.where = nil, map[*decl]token.Pos{}
		translate(f)
		code[key], needs[key] = f.out.String(), f.d.refs
		f.out.Reset()
		for _, d := range needs[key] {
			if _, known := where[d]; !known {
				refs, where[d] = append(refs, d), f.d.where[d]
			}
		}
		f.d.refs, f.d.where = refs, where
	}
	for _, p := range order {
		if len(p.inits) > 0 {
			collect(p, p, func(f *fn) {
				for _, src := range p.inits {
					f.startInit(src)
				}
			})
		}
	}
	// Go computes every variable. Page code only computes those that something uses,
	// and those that can't be left out without a trace, see idle. What they use comes
	// next, until there is nothing new.
	for again := true; again; {
		again = false
		b.drain()
		for _, p := range order {
			for _, i := range p.info.InitOrder {
				if !b.computed(p, i) {
					continue
				}
				var user *decl
				for _, v := range i.Lhs {
					user = cmp.Or(user, b.byObj[v])
				}
				used := user != nil
				// Nobody notices when a package of Go computes something that no one uses.
				if _, done := code[i]; !done && (used || !p.idle(i.Rhs) && b.prog.lib[p.path] != p) {
					said := len(b.errs)
					collect(p, i, func(f *fn) {
						defer b.looksAt(cmp.Or(user, f.d))()
						f.startValue(i)
					})
					for _, e := range b.errs[said:] {
						if !used && i.Lhs[0].Name() != "_" {
							e.Msg += ". Nothing here uses " + i.Lhs[0].Name() + ", but Go computes it at the start"
						}
					}
					again = true
				}
			}
		}
	}
	l.early(order, needs, func(p *pkg, i *types.Initializer) {
		if delete(code, i); b.computed(p, i) {
			collect(p, i, func(f *fn) { f.startValue(i) })
		}
	})
	for _, p := range order {
		f := starts[p]
		if f == nil {
			continue
		}
		d, all := f.d, ""
		for _, i := range p.info.InitOrder {
			if part, ok := code[i]; ok {
				d.values = append(d.values, i.Rhs)
				all += part
			}
		}
		if all += code[p]; all == "" {
			continue // only code that does nothing in this page
		}
		d.code = "function " + b.ref(d, d) + "(){" + all + "\n}"
		b.ref(l.entry, d)
		l.roots = append(l.roots, d)
		l.why[d] = "start-up code of " + p.path
		l.starts = append(l.starts, d)
	}
}

// startValue translates the first value of one or more package variables.
func (f *fn) startValue(i *types.Initializer) {
	b := f.b
	b.now, f.at = i.Rhs.Pos(), i.Rhs.Pos()
	f.code, f.shared = []body{{f.p, i.Rhs}}, nil
	// It can be the second time, see early. Then the names of the first time are gone.
	f.kept, f.copied, f.entries, f.heads = map[ast.Expr]string{}, map[ast.Expr]bool{}, map[ast.Expr]string{}, nil
	f.asked, f.did = map[ast.Expr]bool{}, map[ast.Expr]bool{}
	defer f.complete()
	f.lines(f.beforeFirst(i.Rhs))
	if len(i.Lhs) == 1 {
		v := i.Lhs[0]
		if v.Name() == "_" {
			f.line(f.start(f.expr(i.Rhs).s) + ";")
			return
		}
		f.line(f.setFirst(v, f.value(i.Rhs, v.Type())) + ";")
		return
	}
	code, first := f.several(i.Rhs)
	if code == "" {
		return
	}
	have := f.typeOf(i.Rhs).(*types.Tuple)
	var names, stores []string
	for k, v := range i.Lhs {
		t := f.temp()
		names = append(names, t)
		if v.Name() != "_" {
			if k == 0 && first != nil {
				t = b.given(f.d, first, t)
			}
			stores = append(stores, f.setFirst(v, f.into(t, have.At(k).Type(), v.Type())))
		}
	}
	f.line("let [" + strings.Join(names, ",") + "]=" + code + ";")
	for _, s := range stores {
		f.line(s + ";")
	}
}

// setFirst returns the expression that gives the package variable v its first value.
func (f *fn) setFirst(v *types.Var, value string) string {
	if f.b.placed[v] && owned(v.Type()) {
		return f.b.setting(f.d, v.Type()) + "(" + f.ref(f.b.variable(v)) + "," + value + ")"
	}
	return f.setVariable(v, value)
}

// startInit translates an init function.
func (f *fn) startInit(src *ast.FuncDecl) {
	defer f.complete()
	f.code, f.shared = []body{{f.p, src.Body}}, nil
	if defers, _ := f.p.ends(src.Body); !defers && !returns(src.Body) {
		f.block(src.Body.List)
		return
	}
	f.at = src.Pos()
	f.line(f.own("(()=>{"))
	if caught := f.enter(f.p.info.Defs[src.Name].(*types.Func).Signature(), src.Type, src.Body); caught != "" {
		// Nobody defers this function, so its own calls of recover find nothing.
		f.line("let " + caught + ";")
	}
	f.block(src.Body.List)
	f.leave()
	f.line(f.own("})();"))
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

// build chooses which features are downloaded on demand and writes the modules.
func (l *layout) build(mode Mode) (*Output, error) {
	late := map[*feature]bool{}
	reasons := map[*feature]string{}
	switch mode {
	case Divided:
		for _, f := range l.features {
			late[f], reasons[f] = true, "first use"
		}
	case Auto:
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
		// What downloads the others takes space, too.
		if none := map[*feature]bool{}; Compressed(l.divide(none)[0].Code) <= Compressed(l.divide(late)[0].Code) {
			late = none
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
		m.Map = sourcemap.Encode(m.pieces)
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
	for _, a := range l.t.actions {
		if a.on == "submit" && !a.native {
			out.Forms = append(out.Forms, a.id)
		}
	}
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
	// What two features need goes into the opening module, so that it exists once. And
	// if one makes a value for an interface, of which only another one asks something,
	// the opening has its class: then the other one can bring the answer along.
	var first map[*decl]bool
	for {
		first = reach(roots, nil)
		own := map[*feature]map[*decl]bool{}
		count := map[*decl]int{}
		for _, f := range l.features {
			if late[f] {
				own[f] = reach(f.roots, first)
				for d := range own[f] {
					count[d]++
				}
			}
		}
		apart := func(made *decl) bool {
			for _, f := range l.features {
				if own[f][made] {
					continue
				}
				asks := func(g *decl) bool { return own[f][g.both[1]] }
				if slices.ContainsFunc(made.pairs, asks) || slices.ContainsFunc(made.class.pairs, asks) {
					return true
				}
			}
			return false
		}
		grown := false
		for _, d := range l.b.decls { // in a fixed order
			if count[d] > 1 || count[d] > 0 && d.kind == madeDecl && apart(d) {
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
		own := reach(f.roots, first)
		imports := map[*decl]bool{}
		for d := range own {
			for _, r := range d.refs {
				if first[r] && !r.silent() {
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

var lazily = regexp.MustCompile(`^(function|class) |^function\*|^const \S+=(\([^()]*\)|\w+)=>`)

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

// write writes the parts of a module and records them. there is what the module gets
// from the opening.
func (l *layout) write(m *Module, s *scope, set map[*decl]bool, roots []*decl, there map[*decl]bool) string {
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
		if d.kind != adapterDecl && d.kind != grantDecl && !d.silent() && d != l.entry {
			s.name(d)
		}
	}
	why := l.chains(roots, there)
	for _, d := range list {
		if d.kind == adapterDecl || d.silent() || d == l.entry {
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
		out.WriteString(l.b.mark(l.b.origin(d)) + code)
		if l.b.readable {
			out.WriteByte('\n')
		}
		m.Parts = append(m.Parts, l.part(d, code, why(d)))
	}
	return out.String() + l.b.mark(srcLine{})
}

var breaksRE = regexp.MustCompile(`\n\t*`)

// tidy takes the line breaks out of translated code. Strings never hold any.
func (l *layout) tidy(code string) string {
	if l.b.readable {
		return code
	}
	return breaksRE.ReplaceAllString(code, "")
}

// part describes d with its code, and why it is needed.
func (l *layout) part(d *decl, code string, why []string) Part {
	code, _ = l.b.finish(code)
	p := Part{Name: d.label(), Bytes: len(code), Why: why}
	switch d.kind {
	case funcDecl:
		p.Kind = "Go function"
	case varDecl:
		p.Kind = "Go variable"
	case helperDecl, classDecl, grantDecl:
		p.Kind = "Go type"
	case runtimeDecl:
		p.Kind = "runtime"
	case adapterDecl:
		p.Kind = "adapter"
	case startDecl:
		p.Kind = "start-up code"
	}
	return p
}

// chains returns a function that gives the uses which bring a part in, starting
// at one of the roots. Many chains begin alike, so it works out each use once.
func (l *layout) chains(roots []*decl, there map[*decl]bool) func(*decl) []string {
	from, known := routes(roots, there), map[*decl][]string{}
	var chain func(d *decl) []string
	chain = func(d *decl) []string {
		by := from[d]
		if known[d] != nil || by == nil {
			return known[d]
		}
		var why []string
		switch {
		case by != d:
			use := "the browser adapter"
			if by != l.entry {
				use = l.b.prog.where(by.where[d]) + " uses " + d.label()
			}
			why = append(slices.Clip(chain(by)), use)
		case l.why[d] != "":
			why = []string{l.why[d]}
		}
		known[d] = why
		return why
	}
	return chain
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
	code := l.write(m, s, set, roots, nil)
	var table, shared, ops []string
	owner := map[string]string{}
	for _, f := range l.features {
		if late[f] {
			for _, a := range f.actions {
				owner[a.name] = f.name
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
		is := 0
		for bit, set := range []bool{a.form, a.native, a.optional, a.prevent, a.links} {
			if set {
				is |= 1 << bit
			}
		}
		if is > 0 {
			row = append(row, strconv.Itoa(is))
		}
		for len(row) > 2 && row[len(row)-1] == `""` {
			row = row[:len(row)-1]
		}
		table = append(table, "["+strings.Join(row, ",")+"]")
	}
	for _, d := range ordered(set) {
		switch {
		case d.kind == adapterDecl:
			js := l.adapterCode(d.pkg, d.pkg.script, d.code, len(owner) > 0)
			ops = append(ops, js)
			m.Parts = append(m.Parts, l.part(d, js, l.chains(roots, nil)(d)))
		case !needed[d]:
		case d.kind == varDecl && d.assigned:
			n := s.name(d)
			shared = append(shared, "get "+key(d)+"(){return "+n+"},set "+key(d)+"(v){"+n+"=v}")
		default:
			shared = append(shared, key(d)+":"+s.name(d))
		}
	}
	starts := ""
	for _, d := range l.starts {
		starts += s.name(d) + "();"
	}
	loading := ""
	if l.t.loading != nil {
		loading = s.name(l.b.byObj[l.t.loading])
	}
	hand := func(name, file, js string) string {
		js = l.adapterCode(l.b.prog.pkgs[WebPath], file, js, len(owner) > 0)
		size, _ := l.b.finish(js)
		m.Parts = append(m.Parts, Part{Name: name, Kind: "adapter", Bytes: len(size), Why: []string{"the page opens"}})
		return "(" + js + ")"
	}
	web := l.b.prog.pkgs[WebPath]
	file := web.script
	if l.web != web.adapter {
		file = "" // a test brought it
	}
	b := s.text(l.zeros[1])
	list := ""
	if l.looks["Files"] {
		list = "list:" + s.name(l.b.byKey["$list"]) + ","
	}
	if turn := l.b.byKey["$turn"]; turn != nil {
		list += "turn:" + s.name(turn) + ","
	}
	page := "((state,browser)=>" + hand("web", file, l.web) + "({state,browser," + list + "event:()=>(" + s.text(l.zeros[2]) + "),take:()=>" + s.name(l.b.byKey["$items"]) + "(" + s.name(l.take) + "(browser)),start(){" + starts + "},open:" + s.name(l.b.byObj[l.t.open]) + ",loading:" + or(loading, "0") + ",actions:[" + strings.Join(table, ",") + "],adapters:[" + strings.Join(ops, ",") + "],shared:{" + strings.Join(shared, ",") + "}}))(" + s.text(l.zeros[0]) + "," + b + ")"
	if file == "" {
		code += page + ";"
	} else {
		// In brackets of its own, engines see that they need the function at once.
		code = hand("start", startPath, startJS) + "((()=>{" + code + "return" + page + "}));"
	}
	m.Code, m.pieces = l.b.finish(code + "\n")
	return m
}

// startJS starts the code of a page.
//
//go:embed start.js
var startJS string

const startPath = "github.com/gav4you/go-web/platform/emit/start.js"

func or(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

// opens reports whether Open may look at one of these fields of its web.Start: it
// names one, or passes the web.Start on.
func (l *layout) opens(fields ...string) bool {
	if l.t.open == nil { // of a job
		return false
	}
	open := l.b.byObj[l.t.open]
	start := l.t.open.Signature().Params().At(2)
	is := func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		return ok && open.pkg.info.Uses[id] == start
	}
	found := false
	ast.Inspect(open.src.Body, func(n ast.Node) bool {
		if x, ok := n.(*ast.SelectorExpr); ok && is(x.X) && !slices.Contains(fields, x.Sel.Name) {
			return false
		}
		found = found || n != nil && is(n)
		return !found
	})
	return found
}

// module writes a module that is downloaded on demand. It is a function that
// gets the shared parts, so that a second attempt under another address can't
// run anything twice.
func (l *layout) module(f *feature, own, imports, first map[*decl]bool) *Module {
	m := &Module{Name: f.name, Path: f.pkg.path}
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
	code += l.write(m, s, own, f.roots, first)
	var table, ops []string
	for _, a := range f.actions {
		m.need(a)
		table = append(table, quoteKey(a.name)+":"+s.name(l.fns[a.name]))
	}
	for _, d := range ordered(own) {
		if d.kind == adapterDecl {
			js := l.adapterCode(d.pkg, d.pkg.script, d.code, true)
			ops = append(ops, js)
			m.Parts = append(m.Parts, l.part(d, js, l.chains(f.roots, first)(d)))
		}
	}
	m.Code, m.pieces = l.b.finish(code + "return{actions:{" + strings.Join(table, ",") + "},adapters:[" + strings.Join(ops, ",") + "]}}\n")
	return m
}

// adapterCode takes JavaScript that was written by hand out of its file. That
// has the form
//
//	export default <expression>;
//
// with comments on lines of their own, so that this needs no JavaScript parser.
// What stands between "//goweb:if a b" and "//goweb:end" is only needed if the
// page uses a or b. web.js has the list of names. One with a capital letter is that of
// a function in the adapter's package p, such as Drawing.FillText. !a is for pages that
// don't use a.
func (l *layout) adapterCode(p *pkg, file, js string, late bool) string {
	uses := map[string]bool{
		"late": late, "form": false, "native": false, "prevent": false, "links": false, "together": false, "editable": false,
		"saved": l.opens("Saved", "Blocked"), "start:Address": l.opens("Address", "Site"), "throws": l.b.byKey["$throws"] != nil, "loose": l.b.loose,
		"turns": l.b.byKey["$turn"] != nil,
	}
	for _, a := range l.t.actions {
		uses["on:"+a.on] = true
		uses["on:drag"] = uses["on:drag"] || a.on == "drop" || strings.HasPrefix(a.on, "drag")
		uses["form"] = uses["form"] || a.form
		uses["native"] = uses["native"] || a.native || a.links || a.prevent && a.on == "click" || late && a.on == "popstate"
		uses["prevent"] = uses["prevent"] || a.prevent
		uses["links"] = uses["links"] || a.links
		uses["editable"] = uses["editable"] || !a.form && slices.Contains([]string{"input", "blur", "focusout"}, a.on)
		uses["together"] = uses["together"] || strings.Contains(strings.ReplaceAll(" "+a.keys, " +", ""), "+")
	}
	for name, on := range l.looks {
		uses["event:"+name] = on
	}
	for _, d := range l.b.decls {
		if d.kind == funcDecl && d.pkg == p {
			uses[strings.TrimPrefix(d.label(), p.types.Name()+".")] = true
		}
	}
	use := func(name string) bool {
		if not, ok := strings.CutPrefix(name, "!"); ok {
			return !uses[not]
		}
		if on, ok := uses[name]; ok || strings.HasPrefix(name, "on:") || ast.IsExported(name) {
			return on
		}
		return l.b.ops[name] || l.b.ops[""]
	}
	needed := []bool{true}
	var out []string
	at := srcLine{file: file}
	for line := range strings.Lines(js) {
		at.line++
		line = strings.TrimRight(line, " \t\r\n")
		trimmed := strings.TrimLeft(line, " \t")
		if names, ok := strings.CutPrefix(trimmed, "//goweb:if "); ok {
			needed = append(needed, needed[len(needed)-1] && slices.ContainsFunc(strings.Fields(names), use))
			continue
		}
		if trimmed == "//goweb:end" {
			needed = needed[:len(needed)-1]
			continue
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || !needed[len(needed)-1] {
			continue
		}
		if !l.b.readable {
			line = trimmed
		}
		if len(out) == 0 {
			line = strings.TrimPrefix(trimmed, "export default ")
		}
		if file != "" {
			line = l.b.mark(at) + line
		}
		out = append(out, line)
	}
	return strings.TrimSuffix(strings.Join(out, "\n"), ";") + l.b.mark(srcLine{})
}
