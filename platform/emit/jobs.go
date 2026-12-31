package emit

import (
	_ "embed" // for job.js
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"regexp"
	"slices"
	"sort"

	"github.com/gav4you/go-web/platform/internal/sourcemap"
)

// A job of a page runs beside it, in a program of its own that browsers call a worker. So
// each job becomes one more module, with everything that its function needs and with the
// start-up code of the packages behind it. It has no document, and it shares nothing with
// the page but its input and what it says.
//
// In Go, both have the same package variables. With two programs, nobody can tell the
// difference as long as such a variable stays as start-up code leaves it, and start-up code
// always gives it the same value. So alone refuses a job that uses another one.

// job is one entry of the list Jobs of a web.Page.
type job struct {
	name string
	fn   *types.Func
	pos  token.Pos
}

// JobName is in front of the name of a job in Module.Name. No import path begins like this.
const JobName = ":job/"

// These names become a part of the name of a file.
var goodJob = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// jobJS starts the program of a job.
//
//go:embed job.js
var jobJS string

const jobPath = "github.com/gav4you/go-web/platform/emit/job.js"

// readJobs reads the Jobs of a web.Page.
func (prog *Program) readJobs(p *pkg, e ast.Expr) ([]job, error) {
	if e == nil {
		return nil, nil
	}
	list, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		return nil, prog.errorf(e.Pos(), "Jobs has to be written as a literal")
	}
	var jobs []job
	for _, el := range list.Elts {
		entry, ok := el.(*ast.CompositeLit)
		if !ok {
			return nil, prog.errorf(el.Pos(), "a job has to be written as a literal")
		}
		fields, err := prog.fields(p, entry)
		if err != nil {
			return nil, err
		}
		j := job{pos: entry.Pos()}
		if e := fields["Name"]; e != nil {
			value := p.info.Types[e].Value
			if value == nil {
				return nil, prog.errorf(e.Pos(), "Name has to be a constant")
			}
			j.name = constant.StringVal(value)
		}
		if j.fn, err = prog.named(p, entry, fields["Do"]); err != nil {
			return nil, err
		}
		switch {
		case j.name == "":
			return nil, prog.errorf(entry.Pos(), "the job has no Name")
		case !goodJob.MatchString(j.name):
			return nil, prog.errorf(fields["Name"].Pos(), `the name of a job can have letters from a to z, digits, "-" and "_", because it's in the name of a file`)
		case slices.ContainsFunc(jobs, func(k job) bool { return k.name == j.name }):
			return nil, prog.errorf(entry.Pos(), "there are two jobs called %q", j.name)
		case j.fn == nil:
			return nil, prog.errorf(entry.Pos(), "the job %q has no Do function", j.name)
		}
		jobs = append(jobs, j)
	}
	return jobs, nil
}

// work collects the program of a job.
func (l *layout) work(j job) {
	b := l.b
	l.why = map[*decl]string{}
	l.entry = b.add(startDecl, "$entry")
	l.root(b.prog.pkgs[WebPath].types.Scope().Lookup("worked").(*types.Func), "the program of a job")
	l.root(j.fn, "the job "+j.name)
	b.follow(valueOf(j.fn.Type()), j.fn) // worked gets it as a value
	l.startup()
	b.drain()
	l.takeTurns()
	b.warm(true)
	l.changing = b.track()
}

// program writes it.
func (l *layout) program(j job) *Module {
	m := &Module{Name: JobName + j.name, Path: l.t.pkg.path, Events: []string{"job " + j.name}, Why: "the page starts the job " + j.name}
	s := &scope{b: l.b, names: map[*decl]string{}}
	roots := append([]*decl{l.entry}, l.roots...)
	code := l.write(m, s, reach(roots, nil), roots, nil)
	starts := ""
	for _, d := range l.starts {
		starts += s.name(d) + "();"
	}
	js := l.adapterCode(l.b.prog.pkgs[WebPath], jobPath, jobJS, false)
	size, _ := l.b.finish(js)
	m.Parts = append(m.Parts, Part{Name: "job", Kind: "adapter", Bytes: len(size), Why: []string{m.Why}})
	worked, do, turn := s.name(l.roots[0]), s.name(l.roots[1]), ""
	if d := l.b.byKey["$turn"]; d != nil {
		pool := s.name(l.b.byKey["$pool"])
		turn = "turn:" + s.name(d) + ",asleep:()=>!(" + pool + ".s||" + pool + ".at),"
	}
	m.Code, m.pieces = l.b.finish(`(()=>{"use strict";` + code + "(" + js + ")({start(){" + starts + "}," + turn + "work:(input,tell,end)=>" + worked + "(" + do + ",input,tell,end)})})();\n")
	m.Map = sourcemap.Encode(m.pieces)
	return m
}

// after returns everything that runs after the start of a program, also the functions without
// a name.
func (l *layout) after() map[*decl]bool {
	roots := slices.DeleteFunc(slices.Clone(l.roots), func(d *decl) bool { return d.kind == startDecl })
	for _, f := range l.features {
		roots = append(roots, f.roots...)
	}
	return reachAny(roots, l.changing.more)
}

// alone refuses the job of l if it uses a package variable that can have another value in
// the program of the page, or that page code or the job itself changes.
func (l *layout) alone(j job, page *layout) {
	b := l.b
	changed := places{}
	late := map[*layout]map[*decl]bool{page: page.after(), l: l.after()}
	for x, list := range late {
		for d := range list {
			changed.add(x.changing.direct[d])
		}
	}
	// The program of the job has nothing of the packages that its own one doesn't import.
	missed := places{}
	for _, s := range page.starts {
		if !l.begun[s.pkg] {
			missed.add(page.changing.reach(s))
		}
	}
	changed, missed = l.changing.firsts(changed), l.changing.firsts(missed)
	begun, chance := l.begins()
	keeps := func(changed places, always bool) func(*types.Var) bool {
		return (&keeper{l: l, late: late, changed: changed, always: always, known: map[*types.Var]bool{}, same: map[types.Type]bool{}}).keeps
	}
	stays, sure, whole := keeps(changed, false), keeps(chance, true), keeps(missed, true)
	for _, d := range b.decls {
		// What a package of Go keeps for itself makes no difference to others, and page code
		// can't change the rest.
		if d.v == nil || !late[l][d] || b.prog.lib[d.pkg.path] == d.pkg {
			continue
		}
		at := j.pos
		for _, user := range b.decls {
			if pos, ok := user.where[d]; ok && user.kind == funcDecl && late[l][user] {
				at = pos
				break
			}
		}
		refuse := func(why, how string) {
			b.fail(at, "the job %q uses the variable %s, and %s. A job has package variables of its own, and new ones each time. %s", j.name, d.label(), why, how)
		}
		const (
			input   = "Hand over what the job needs in its input"
			moment  = "its first value comes from the clock or from chance"
			later   = "start-up code of a package that the job's own one doesn't import changes it"
			changes = "its value changes while the page runs"
			inside  = "what it holds can change while the page runs"
		)
		holds, hidden := places{}, places{}
		if own := func(x *layout) bool { return x.changing.pointed(d.v) }; own(l) || own(page) {
			if !owned(d.v.Type()) {
				holds[values(d.v.Type())] = true
			}
			l.held(holds, d.v.Type(), map[types.Type]bool{})
		} else {
			l.behind(holds, d.v.Type(), map[types.Type]bool{})
		}
		if holds[anyFunction] && (begun[d.v] || begun.meets(holds)) {
			// A function that a call has made can have variables that nobody else sees.
			for v := range l.changing.outer {
				hidden[v] = true
			}
		}
		holds = l.changing.firsts(holds)
		switch {
		case changed[d.v]:
			refuse(changes, input+", or use a variable inside of the function")
		case changed.meets(hidden) || changed.meets(holds) && !stays(d.v):
			refuse(inside, input+", or make it inside of the function")
		case missed[d.v] || missed.meets(hidden) || missed.meets(holds) && !whole(d.v):
			refuse(later, input)
		case chance[d.v] || chance.meets(hidden) || chance.meets(holds) && !sure(d.v):
			refuse(moment, input)
		}
	}
}

// begins returns what start-up code sets, and which part of that can be something else each
// time, because it comes from the clock or from chance.
func (l *layout) begins() (all, chance places) {
	o := l.changing
	type piece struct {
		reads, sets places
		chance      bool
	}
	var pieces []*piece
	add := func(s *decl, n ast.Node, sets places) {
		x := &piece{reads: places{}, sets: sets}
		shared := func(v *types.Var) bool { return v.Parent() == v.Pkg().Scope() }
		sets.add(o.changes(s.pkg, n, func(v *types.Var) bool { return !shared(v) }))
		roots := slices.Clone(o.more[s]) // functions that it calls without knowing which
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				roots = append(roots, o.literal(n))
			case *ast.Ident, *ast.SelectorExpr:
				if d := o.callee(s.pkg, n.(ast.Expr)); d != nil {
					roots = append(roots, d)
				}
				if v, ok := s.pkg.info.Uses[nameIn(n.(ast.Expr))].(*types.Var); ok && !v.IsField() && shared(v) {
					x.reads[v] = true
				}
			}
			return true
		})
		for d := range reachAny(roots, o.more) {
			sets.add(o.direct[d])
			if d.v != nil {
				x.reads[d.v] = true
			}
			if d.kind == runtimeDecl && slices.Contains([]string{"$clock", "$ticks", "$word32", "$random"}, d.name) {
				x.chance = true
			}
		}
		for v := range maps.Clone(x.reads) {
			l.held(x.reads, v.(*types.Var).Type(), map[types.Type]bool{})
		}
		x.reads, x.sets = o.firsts(x.reads), o.firsts(sets)
		pieces = append(pieces, x)
	}
	for _, s := range l.starts {
		for _, i := range s.pkg.info.InitOrder {
			if !slices.Contains(s.values, i.Rhs) {
				continue
			}
			sets := places{}
			for _, v := range i.Lhs {
				sets[v] = true
			}
			add(s, i.Rhs, sets)
		}
		for _, src := range s.pkg.inits {
			add(s, src.Body, places{})
		}
	}
	all, chance = places{}, places{}
	for again := true; again; {
		again = false
		for _, x := range pieces {
			all.add(x.sets)
			if x.sets != nil && (x.chance || chance.meets(x.reads)) {
				chance.add(x.sets)
				x.sets, again = nil, true
			}
		}
	}
	return all, chance
}

// held adds everything that can be found in a value of type t, also behind its pointers,
// and anyFunction if there can be a function. Of the types that can be in an interface, it
// takes those that have its methods.
func (l *layout) held(set places, t types.Type, seen map[types.Type]bool) {
	if seen[t] || settled(t) {
		return
	}
	seen[t] = true
	o := l.changing
	in := func(t types.Type, pointed bool) {
		if pointed && !owned(t) {
			set[values(t)] = true
		}
		l.held(set, t, seen)
	}
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Pointer:
		in(u.Elem(), true)
	case *types.Slice:
		set[o.b.prog.elements(t)] = true
		in(u.Elem(), o.b.prog.aimed[anElement(u.Elem())])
	case *types.Array:
		set[o.b.prog.elements(t)] = true
		in(u.Elem(), o.b.prog.aimed[anElement(u.Elem())])
	case *types.Map:
		set[o.b.prog.elements(t)] = true
		l.held(set, u.Key(), seen)
		l.held(set, u.Elem(), seen)
	case *types.Chan:
		set[o.b.prog.elements(t)] = true
		l.held(set, u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			set[f] = true
			in(f.Type(), o.b.prog.aimed[o.b.prog.field(f)])
		}
	case *types.Signature:
		set[anyFunction] = true
	case *types.Interface:
		for _, m := range o.b.made {
			if types.Implements(m.t, u) {
				l.held(set, m.t, seen)
			}
		}
	}
}

// settled reports whether t is a type of Go's library whose values stay as they are for
// everybody else. A Replacer prepares something when it's used for the first time, and nobody
// can tell.
func settled(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil {
		return false
	}
	path := n.Obj().Pkg().Path()
	return path == "errors" || path == "fmt" || path == "strings" && n.Obj().Name() == "Replacer"
}

// behind adds what a copy of a value of type t shares with that value.
func (l *layout) behind(set places, t types.Type, seen map[types.Type]bool) {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Array:
		l.behind(set, u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			l.behind(set, f.Type(), seen)
		}
	default:
		l.held(set, t, seen)
	}
}

// keeper finds out whether anybody can change what a variable holds. It follows the value
// to the variables and parameters that get it. alone asks it when something in the page or
// in a job changes a value of the same type, which can be another one.
type keeper struct {
	l       *layout
	late    map[*layout]map[*decl]bool // both programs, with what runs after their start
	changed places
	always  bool // start-up code may not change it either
	known   map[*types.Var]bool
	deep    int
	same    map[types.Type]bool // see shares
}

// keeps reports whether all code of both programs only looks at what v holds. Start-up
// code can change it, because it does so in both, unless always is set.
func (k *keeper) keeps(v *types.Var) bool {
	if is, ok := k.known[v]; ok {
		return is
	}
	k.known[v] = true // as long as it calls itself
	k.deep++
	for l, late := range k.late {
		for _, d := range l.b.decls {
			if d.src != nil && v.Parent() != v.Pkg().Scope() && (v.Pos() < d.src.Pos() || d.src.End() <= v.Pos()) {
				continue
			}
			for _, x := range d.bodies() {
				if k.known[v] && !k.looks(l.changing, x, v, !k.always && (!late[d] || d.v != nil)) {
					k.known[v] = false
				}
			}
		}
	}
	is := k.known[v]
	if k.deep--; k.deep == 0 && !is {
		// Others may only count as kept because v did.
		maps.DeleteFunc(k.known, func(_ *types.Var, is bool) bool { return is })
	}
	return is
}

// looks reports whether the code in x only looks at what v holds, or runs before
// everything else and changes it.
func (k *keeper) looks(o *tracker, x body, v *types.Var, start bool) bool {
	fine := true
	var way []ast.Node
	ast.Inspect(x.node, func(n ast.Node) bool {
		if n == nil {
			way = way[:len(way)-1]
			return true
		}
		if id, ok := n.(*ast.Ident); ok && fine && x.p.info.Uses[id] == v {
			fine = k.look(o, x.p, id, way, start)
		}
		way = append(way, n)
		return true
	})
	return fine
}

// look says so for one place, where the name e of the variable stands. way has what is
// around it.
func (k *keeper) look(o *tracker, p *pkg, e ast.Expr, way []ast.Node, start bool) bool {
	own := e
	for _, n := range slices.Backward(way) {
		t := p.info.TypeOf(e)
		switch x := n.(type) {
		case *ast.ParenExpr:
			e = x
		case *ast.StarExpr:
			e = x
		case *ast.TypeAssertExpr:
			if x.Type == nil { // v := e.(type)
				return !k.shares(t)
			}
			e = x
		case *ast.KeyValueExpr:
			return !k.shares(t)
		case *ast.SelectorExpr:
			if x.Sel == e { // the name of a variable in another package
				own, e = x, x
				continue
			}
			if s := p.info.Selections[x]; s.Kind() != types.FieldVal {
				return !onPointer(p, x) && !k.shares(t) || k.handed(o, p, x, -1)
			}
			e = x
		case *ast.IndexExpr:
			if x.X != e {
				return !k.shares(t)
			}
			e = x
		case *ast.SliceExpr:
			if x.X != e {
				return true
			}
			if classOf(t) == array {
				return false
			}
			e = x
		case *ast.UnaryExpr:
			return x.Op != token.AND
		case *ast.BinaryExpr, *ast.IfStmt, *ast.ForStmt, *ast.SwitchStmt, *ast.CaseClause, *ast.TypeSwitchStmt:
			return true
		case *ast.IncDecStmt:
			return start
		case *ast.RangeStmt:
			if x.X != e { // it changes in each round
				return start || e == own && x.Tok == token.ASSIGN
			}
			if m, ok := types.Unalias(t).Underlying().(*types.Map); ok && !k.named(o, p, x.Key, m.Key()) {
				return false
			}
			return k.named(o, p, x.Value, inner(t))
		case *ast.AssignStmt:
			if i := slices.Index(x.Lhs, e); i >= 0 {
				// Another value in the variable changes nothing in the old one.
				return start || e == own
			}
			if i := slices.Index(x.Rhs, e); len(x.Lhs) == len(x.Rhs) {
				return k.named(o, p, x.Lhs[i], t)
			}
			return !k.shares(t) || k.named(o, p, x.Lhs[0], t)
		case *ast.ValueSpec:
			if i := slices.Index(x.Values, e); len(x.Names) == len(x.Values) {
				return k.named(o, p, x.Names[i], t)
			}
			return !k.shares(t)
		case *ast.CallExpr:
			if p.info.Types[x.Fun].IsType() {
				if !k.shares(p.info.TypeOf(x)) {
					return true
				}
				e = x
				continue
			}
			i := slices.Index(x.Args, e)
			if i < 0 { // a function that is called
				return true
			}
			return !k.shares(t) || k.given(o, p, x, i)
		default:
			return !k.shares(t)
		}
	}
	return !k.shares(p.info.TypeOf(e))
}

// named reports whether nobody changes a value of type t that gets the name e.
func (k *keeper) named(o *tracker, p *pkg, e ast.Expr, t types.Type) bool {
	if e == nil || t == nil || blank(e) || !k.shares(t) {
		return true
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := p.info.ObjectOf(id).(*types.Var)
	return ok && !o.pointed(v) && k.keeps(v)
}

// given reports whether the function of a call only looks at what the argument i holds.
func (k *keeper) given(o *tracker, p *pkg, x *ast.CallExpr, i int) bool {
	elem := inner(p.info.TypeOf(x.Args[i]))
	if p.info.Types[x.Fun].IsBuiltin() {
		switch ast.Unparen(x.Fun).(*ast.Ident).Name {
		case "len", "cap":
			return true
		case "append", "copy":
			// append(list, v...) copies the elements, and append(list, v) the value itself.
			return i > 0 && elem != nil && !k.shares(elem) && (nameIn(x.Fun).Name == "copy" || x.Ellipsis.IsValid())
		}
		return false
	}
	if fn := named(p, x.Fun); fn != nil && slices.Contains(lookers, fn.FullName()) {
		return elem != nil && !k.shares(elem)
	}
	return k.handed(o, p, x.Fun, i)
}

// lookers are functions of Go's library that only look at the elements of a list.
var lookers = []string{
	"slices.BinarySearch", "slices.BinarySearchFunc", "slices.Clone", "slices.Concat", "slices.Contains", "slices.ContainsFunc", "slices.Equal", "slices.Index", "slices.IndexFunc",
	"slices.IsSorted", "slices.Max", "slices.MaxFunc", "slices.Min", "slices.MinFunc", "sort.SearchFloat64s", "sort.SearchInts", "sort.SearchStrings", "strings.Join",
	"maps.Clone", "bytes.Contains", "bytes.Equal", "bytes.Index",
}

// handed reports whether the function or method that e names only looks at what its
// parameter i holds, or its receiver for -1.
func (k *keeper) handed(o *tracker, p *pkg, e ast.Expr, i int) bool {
	d := o.callee(p, e)
	if d == nil || d.src == nil || d.src.Body == nil {
		return false
	}
	list := d.src.Type.Params.List
	if i < 0 {
		list, i = d.src.Recv.List, 0
	}
	for _, f := range list {
		for _, id := range f.Names {
			if i == 0 {
				_, many := f.Type.(*ast.Ellipsis)
				v, ok := d.pkg.info.Defs[id].(*types.Var)
				return !many && (!ok || !o.pointed(v) && k.keeps(v))
			}
			i--
		}
		if len(f.Names) == 0 {
			if i == 0 {
				return true // nobody can use it
			}
			i--
		}
	}
	return false
}

// shares reports whether something may change what a copy of a value of type t shares with
// that value.
func (k *keeper) shares(t types.Type) bool {
	is, known := k.same[t]
	if !known {
		set := places{}
		k.l.behind(set, t, map[types.Type]bool{})
		is = k.changed.meets(k.l.changing.firsts(set))
		k.same[t] = is
	}
	return is
}

// inner returns the type of the elements of a list or a map, and nil for everything else.
func inner(t types.Type) types.Type {
	if m, ok := types.Unalias(t).Underlying().(*types.Map); ok {
		return m.Elem()
	}
	return elemIn(t)
}

// sorted puts messages in the order of the source, each one once.
func (l Errors) sorted() Errors {
	sort.SliceStable(l, func(i, j int) bool {
		x, y := l[i].Pos, l[j].Pos
		if x.Filename != y.Filename {
			return x.Filename < y.Filename
		}
		return x.Offset < y.Offset
	})
	return slices.CompactFunc(l, func(a, b *Error) bool { return a.Pos == b.Pos && a.Msg == b.Msg })
}
