package emit

import (
	"cmp"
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
// a name, and what start-up code leaves to goroutines and timers.
func (l *layout) after() map[*decl]bool {
	o := l.changing
	roots := slices.DeleteFunc(slices.Clone(l.roots), func(d *decl) bool { return d.kind == startDecl })
	for _, f := range l.features {
		roots = append(roots, f.roots...)
	}
	for d := range o.needs(l.starts) {
		for _, x := range d.bodies() {
			ast.Inspect(x.node, func(n ast.Node) bool {
				if f := o.later(x.p, n); f != nil {
					roots = append(roots, f)
				}
				return true
			})
		}
	}
	return o.needs(roots)
}

// later returns what stands for the function that n starts as a goroutine or hands to a timer, or
// nil for everything else.
func (o *tracker) later(p *pkg, n ast.Node) *decl {
	switch n := n.(type) {
	case *ast.GoStmt:
		return cmp.Or(o.callee(p, n.Call.Fun), o.leads(p, n.Call.Fun))
	case *ast.CallExpr:
		if fn := named(p, n.Fun); fn != nil && fn.FullName() == "time.calls" {
			return o.leads(p, n.Args[1])
		}
	}
	return nil
}

// alone refuses the job of l if it uses a package variable that can have another value in
// the program of the page, or that page code or the job itself changes.
func (l *layout) alone(j job, page *layout) {
	// One of the two can point to a variable that the other one changes.
	b, mine, other := l.b, *l, *page
	mine.changing, other.changing = b.track(page.b.decls...), page.b.track(b.decls...)
	mine.faces = append(inFaces(b), inFaces(page.b)...)
	mine.either = func(is func(b *builder) bool) bool { return is(b) || is(page.b) }
	other.faces, other.either = mine.faces, mine.either
	l, page = &mine, &other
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
		k := &keeper{l: l, late: late, changed: changed, always: always, known: map[question]bool{}, same: map[types.Type]bool{}}
		return func(v *types.Var) bool { return k.stays(l.changing, v) }
	}
	stays, sure, whole := keeps(changed, false), keeps(chance, true), keeps(missed, true)
	for _, d := range b.decls {
		if d.v == nil || !late[l][d] {
			continue
		}
		// What a package of Go keeps for itself makes no difference to others. Page code can give the
		// variables with a capital letter another value, and it can change what is in some others.
		what, deep, ours := "the variable "+d.label(), true, true
		if b.prog.lib[d.pkg.path] == d.pkg {
			name, known := "", false
			name, deep, known = l.inLibrary(d.pkg.path + "." + d.v.Name())
			if !known && !d.v.Exported() {
				continue
			} else if name != "" {
				what, ours = name, false
			}
		}
		at := l.user(j, d, late[l])
		refuse := func(why, how string) {
			b.fail(at, "the job %q uses %s, and %s. A job has package variables of its own, and new ones each time. %s", j.name, what, why, how)
		}
		const (
			input   = "Hand over what the job needs in its input"
			moment  = "its first value comes from the clock or from chance"
			later   = "start-up code of a package that the job's own one doesn't import changes it"
			changes = "its value changes while the page runs"
			inside  = "what it holds can change while the page runs"
		)
		holds := places{}
		l.std = !ours && d.pkg.path+"."+d.v.Name() == "log.std"
		if own := func(x *layout) bool { return x.changing.pointed(d.v) }; !deep {
		} else if own(l) || own(page) {
			if !owned(d.v.Type()) {
				holds[values(d.v.Type())] = true
			}
			l.held(holds, d.v.Type(), map[types.Type]bool{})
		} else {
			l.behind(holds, d.v.Type(), map[types.Type]bool{})
		}
		l.std = false
		hidden := places{}
		if begun[d.v] || begun.meets(holds) {
			hidden = l.changing.firsts(l.taken(holds))
		}
		holds = l.changing.firsts(holds)
		within := changed.meets(hidden) || changed.meets(holds) && !stays(d.v)
		switch {
		case !ours && (changed[d.v] || within):
			refuse(changes, "Change it in an init function, so that both have it")
		case changed[d.v]:
			refuse(changes, input+", or use a variable inside of the function")
		case within:
			refuse(inside, input+", or make it inside of the function")
		case missed[d.v] || missed.meets(hidden) || missed.meets(holds) && !whole(d.v):
			refuse(later, input)
		case chance[d.v] || chance.meets(hidden) || chance.meets(holds) && !sure(d.v):
			refuse(moment, input)
		}
	}
}

// taken returns what the functions in holds take along where nobody else sees it: the variables that a
// function without a name uses, or the value of a method.
func (l *layout) taken(holds places) places {
	set, seen := places{}, map[types.Type]bool{}
	for todo := slices.Collect(maps.Keys(holds)); len(todo) > 0; todo = todo[1:] {
		kind, ok := todo[0].(*decl)
		if !ok {
			continue
		}
		more := places{}
		for _, f := range l.changing.more[kind] {
			for _, v := range l.changing.takes[f] {
				more[v] = true
				l.held(more, v.Type(), seen)
			}
			var recv types.Type
			if f.src != nil && f.src.Recv != nil {
				recv = f.pkg.info.TypeOf(f.src.Recv.List[0].Type)
			} else if f.wish != nil && f.wish.method != nil {
				recv = f.wish.method.Signature().Recv().Type()
			}
			if recv != nil {
				l.behind(more, recv, seen)
			}
		}
		for x := range more {
			if !set[x] && !holds[x] {
				todo = append(todo, x)
			}
			set[x] = true
		}
	}
	return set
}

// user returns the place in the job's code that leads to d.
func (l *layout) user(j job, d *decl, late map[*decl]bool) token.Pos {
	seen := map[*decl]bool{d: true}
	for list := []*decl{d}; len(list) > 0; list = list[1:] {
		for _, user := range l.b.decls {
			pos, ok := user.where[list[0]]
			if !ok || user.kind != funcDecl || !late[user] || seen[user] {
				continue
			} else if l.b.prog.lib[user.pkg.path] != user.pkg {
				return pos
			}
			seen[user] = true
			list = append(list, user)
		}
	}
	return j.pos
}

// inLibrary says what the variables of Go's library are for which others can change, and whether
// that is in something that the variable leads to.
func (l *layout) inLibrary(name string) (what string, deep, known bool) {
	switch name {
	case "log.std":
		return "the standard logger of package log", true, true
	case "log/slog.defaultLogger":
		return "the default logger of package slog", true, l.mentions("log/slog.SetDefault")
	case "log/slog.logLoggerLevel":
		return "the level of the default logger of package slog", true, l.mentions("log/slog.SetLogLoggerLevel")
	case "os.environment":
		return "the environment in package os", false, true
	case "os.Args", "os.Stdout", "os.Stderr":
		return "", true, true
	}
	return "", false, false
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
		if s.pkg == l.b.prog.lib["log/slog"] {
			x.reads, x.chance = places{}, false // it only hands the function to its default logger that writes a line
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
// and for a function what stands for all with its signature, see taken. Of the types that can be
// in an interface, it takes those that have its methods.
func (l *layout) held(set places, t types.Type, seen map[types.Type]bool) {
	if t = l.b.prog.canon(t); seen[t] || settled(t) {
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
			if f.Pkg() != nil && l.settles(f.Pkg().Path()+"."+f.Name()) {
				continue
			}
			set[f] = true
			in(f.Type(), o.b.prog.aimed[o.b.prog.field(f)])
		}
	case *types.Signature:
		set[anyFunction], set[o.kind(u)] = true, true
	case *types.Interface:
		for _, t := range l.faces {
			if types.Implements(t, u) {
				l.held(set, t, seen)
			}
		}
	}
}

// settles reports whether a field of Go's library makes no difference to a job: a lock is free again when
// it begins, and nobody ever changes the lists of a slog.Handler. The standard logger only writes
// somewhere else if code says so.
func (l *layout) settles(field string) bool {
	switch field {
	case "log.outMu", "log/slog.mu", "log/slog.groups", "log/slog.preformattedAttrs":
		return true
	case "log.out":
		return l.std && !l.mentions("log.SetOutput", "log.Default", "log/slog.SetDefault") && !l.either((*builder).closes)
	}
	return false
}

// mentions reports whether the code of the page or of the job names one of these functions.
func (l *layout) mentions(names ...string) bool {
	return l.either(func(b *builder) bool { return b.mentions(names...) })
}

// inFaces returns the types of all values that the code of b puts into interfaces.
func inFaces(b *builder) []types.Type {
	var list []types.Type
	for _, m := range b.made {
		list = append(list, m.t)
	}
	for _, d := range b.decls {
		for _, x := range d.bodies() {
			ast.Inspect(x.node, func(n ast.Node) bool {
				// The translator leaves the interface out in any(v).(T).
				if call, ok := n.(*ast.CallExpr); ok && x.p.info.Types[call.Fun].IsType() && types.IsInterface(x.p.info.TypeOf(call)) {
					list = append(list, x.p.info.TypeOf(call.Args[0]))
				}
				return true
			})
		}
	}
	return list
}

// settled reports whether t is a type of Go's library whose values stay as they are for
// everybody else. A Replacer prepares something when it's used for the first time, and nobody
// can tell. A jsonText is gone at the end of the call that makes it.
func settled(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil {
		return false
	}
	path := n.Obj().Pkg().Path()
	return path == "errors" || path == "fmt" || path == "strings" && n.Obj().Name() == "Replacer" || path == "log/slog" && n.Obj().Name() == "jsonText"
}

// behind adds what a copy of a value of type t shares with that value.
func (l *layout) behind(set places, t types.Type, seen map[types.Type]bool) {
	t = l.b.prog.canon(t)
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
// to the variables and parameters that get it, and back to where it comes from. alone asks it when
// something in the page or in a job changes a value of the same type, which can be another one. What it
// doesn't know counts as a change.
type keeper struct {
	l       *layout
	late    map[*layout]map[*decl]bool // both programs, with what runs after their start
	changed places
	always  bool // start-up code may not change it either
	known   map[question]bool
	deep    int
	same    map[types.Type]bool // see shares
}

// A question is whether everybody only looks at what a variable or a field holds, or at the result n of a
// function, or whether nobody else has what the variable got first.
type question struct {
	v     *types.Var
	first bool
	fn    *ast.FuncDecl
	n     int
}

// ask answers q with f, once. A question that comes up in its own answer has yes as its answer there.
func (k *keeper) ask(q question, f func() bool) bool {
	if is, ok := k.known[q]; ok {
		return is
	}
	k.known[q] = true
	k.deep++
	is := f()
	k.known[q] = is
	if k.deep--; k.deep == 0 && !is {
		// Others may only have yes as their answer because of this one.
		maps.DeleteFunc(k.known, func(_ question, is bool) bool { return is })
	}
	return is
}

// stays reports whether nobody can change what v holds after the start.
func (k *keeper) stays(o *tracker, v *types.Var) bool {
	return !o.pointed(v) && k.keeps(v) && k.made(v)
}

// keeps reports whether all code of both programs only looks at what v holds. Start-up
// code can change it, because it does so in both, unless always is set.
func (k *keeper) keeps(v *types.Var) bool {
	return k.ask(question{v: v}, func() bool {
		return k.everywhere(v, func(l *layout, d *decl, x body) bool {
			return k.looks(l, d, x, func(n ast.Node) ast.Expr {
				if id, ok := n.(*ast.Ident); ok {
					if u, _ := x.p.info.Uses[id].(*types.Var); u != nil && l.b.prog.field(u) == v {
						return id
					}
				}
				return nil
			})
		})
	})
}

// returned reports the same about the result i of the function src. Nobody may use it as a value.
func (k *keeper) returned(src *ast.FuncDecl, i int) bool {
	return k.ask(question{fn: src, n: i}, func() bool {
		return k.everywhere(nil, func(l *layout, d *decl, x body) bool {
			calls, fine := map[ast.Expr]bool{}, true
			return k.looks(l, d, x, func(n ast.Node) ast.Expr {
				e, ok := n.(ast.Expr)
				if !ok {
					return nil
				}
				if call, ok := n.(*ast.CallExpr); ok {
					calls[ast.Unparen(call.Fun)] = true
					if d := l.changing.callee(x.p, call.Fun); d != nil && d.src == src {
						_, several := x.p.info.TypeOf(call).(*types.Tuple)
						fine = fine && !several
						return call
					}
				}
				if sel, ok := n.(*ast.SelectorExpr); ok && calls[sel] {
					calls[sel.Sel] = true
				}
				if d := l.changing.callee(x.p, e); d != nil && d.src == src && !calls[e] {
					fine = false
				}
				return nil
			}) && fine
		})
	})
}

// everywhere reports whether f says yes for all code that can use v.
func (k *keeper) everywhere(v *types.Var, f func(l *layout, d *decl, x body) bool) bool {
	inside := v != nil && !v.IsField() && v.Parent() != v.Pkg().Scope()
	for l := range k.late {
		for _, d := range l.b.decls {
			if d.src != nil && inside && (v.Pos() < d.src.Pos() || d.src.End() <= v.Pos()) {
				continue
			}
			for _, x := range d.bodies() {
				if !f(l, d, x) {
					return false
				}
			}
		}
	}
	return true
}

// looks reports whether the code in x only looks at what the expressions that are asked for hold, or runs
// before everything else and changes it.
func (k *keeper) looks(l *layout, d *decl, x body, asked func(n ast.Node) ast.Expr) bool {
	fine, start := true, !k.always && (!k.late[l][d] || d.v != nil)
	var way []ast.Node
	ast.Inspect(x.node, func(n ast.Node) bool {
		if n == nil {
			way = way[:len(way)-1]
			return true
		}
		if e := asked(n); e != nil && fine {
			fine = k.look(l.changing, d, x.p, e, way, start && !slices.ContainsFunc(way, func(n ast.Node) bool {
				lit, ok := n.(*ast.FuncLit)
				return ok && k.late[l][l.changing.literal(lit)]
			}))
		}
		way = append(way, n)
		return true
	})
	return fine
}

// look says so for one place, where e stands. way has what is around it, in the code of d.
func (k *keeper) look(o *tracker, d *decl, p *pkg, e ast.Expr, way []ast.Node, start bool) bool {
	own := e
	for i, n := range slices.Backward(way) {
		t := valueType(p, e)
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
			if !k.shares(t) {
				return true
			}
			if structOf(p.literal(way[i-1].(*ast.CompositeLit))) != nil {
				return k.named(o, p, x.Key, t)
			}
			e = x
		case *ast.CompositeLit:
			if _, pair := e.(*ast.KeyValueExpr); !pair && !k.shares(t) {
				return true
			}
			if s := structOf(p.literal(x)); s != nil {
				return k.within(o, s.Field(slices.Index(x.Elts, e)))
			}
			e = x
		case *ast.ReturnStmt:
			if !k.shares(t) {
				return true
			}
			if d.src == nil || len(x.Results) != 1 || slices.ContainsFunc(way, func(n ast.Node) bool { _, ok := n.(*ast.FuncLit); return ok }) {
				return false
			}
			return k.returned(d.src, 0)
		case *ast.SelectorExpr:
			if x.Sel == e { // the name of a field, or of a variable in another package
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
			if _, ok := ast.Unparen(e).(*ast.CompositeLit); !ok {
				return x.Op != token.AND
			}
			e = x
		case *ast.BinaryExpr, *ast.IfStmt, *ast.ForStmt, *ast.SwitchStmt, *ast.CaseClause, *ast.TypeSwitchStmt:
			return true
		case *ast.IncDecStmt:
			return start
		case *ast.RangeStmt:
			if x.X != e { // it changes in each round
				return (start || e == own && x.Tok == token.ASSIGN) && k.fresh(o, p, x.X, 0)
			}
			if inner(t) == nil {
				return !k.shares(t) // a function gives its loop anything
			}
			if m, ok := types.Unalias(t).Underlying().(*types.Map); ok && !k.named(o, p, x.Key, m.Key()) {
				return false
			}
			return k.named(o, p, x.Value, inner(t))
		case *ast.AssignStmt:
			if i := slices.Index(x.Lhs, e); i >= 0 {
				// Another value in the variable changes nothing in the old one.
				return (start || e == own) && k.gets(o, p, x.Lhs, x.Rhs, i)
			}
			if i := slices.Index(x.Rhs, e); len(x.Lhs) == len(x.Rhs) {
				return k.named(o, p, x.Lhs[i], t)
			}
			return !k.shares(t) || k.named(o, p, x.Lhs[0], t)
		case *ast.ValueSpec:
			if i := slices.Index(x.Values, e); len(x.Names) == len(x.Values) {
				return k.named(o, p, x.Names[i], t)
			}
			return !k.shares(t) || k.named(o, p, x.Names[0], t)
		case *ast.CallExpr:
			switch i := slices.Index(x.Args, e); {
			case i < 0: // a function that is called
				return !k.shares(p.info.TypeOf(x.Fun))
			case p.info.Types[x.Fun].IsType():
				if !k.shares(p.info.TypeOf(x)) {
					return true
				}
				e = x
			case i == 0 && start && p.info.Types[x.Fun].IsBuiltin() && nameIn(x.Fun).Name == "append":
				e = x // the longer list can be in the same place
			case i == 0 && start && named(p, x.Fun) != nil && sorters.MatchString(named(p, x.Fun).FullName()):
				return !k.shares(inner(t))
			default:
				return !k.shares(t) || k.given(o, p, x, i)
			}
		default:
			return !k.shares(t)
		}
	}
	if !k.shares(valueType(p, e)) {
		return true
	}
	// It's the first value of a package variable.
	i := slices.IndexFunc(p.info.InitOrder, func(i *types.Initializer) bool { return i.Rhs == e })
	return i >= 0 && !slices.ContainsFunc(p.info.InitOrder[i].Lhs, func(v *types.Var) bool { return o.pointed(v) || !k.keeps(v) })
}

// valueType returns the type of e, and that of the value for an e that also says whether it's there.
func valueType(p *pkg, e ast.Expr) types.Type {
	t := p.info.TypeOf(e)
	if list, ok := t.(*types.Tuple); ok && list.Len() > 0 {
		return list.At(0).Type()
	}
	return t
}

// gets reports whether the value i of an assignment or a declaration is fresh. Other results of the
// same call can lead to the same place.
func (k *keeper) gets(o *tracker, p *pkg, names, values []ast.Expr, i int) bool {
	switch len(values) {
	case 0:
		return true
	case len(names):
		return k.fresh(o, p, values[i], 0)
	}
	for j, e := range names {
		if j != i && !k.named(o, p, e, p.info.TypeOf(e)) {
			return false
		}
	}
	return k.fresh(o, p, values[0], i)
}

// fresh reports whether nobody else can change what the result i of e holds: e makes it, or
// takes it from variables of which nobody changes anything.
func (k *keeper) fresh(o *tracker, p *pkg, e ast.Expr, i int) bool {
	t := p.info.TypeOf(e)
	if list, ok := t.(*types.Tuple); ok {
		t = list.At(i).Type()
	}
	if p.info.Types[e].IsNil() || !k.shares(t) {
		return true
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.CompositeLit:
		for _, e := range x.Elts {
			if pair, ok := e.(*ast.KeyValueExpr); ok {
				if _, table := types.Unalias(p.literal(x)).Underlying().(*types.Map); table && !k.fresh(o, p, pair.Key, 0) {
					return false
				}
				e = pair.Value
			}
			if !k.fresh(o, p, e, 0) {
				return false
			}
		}
		return true
	case *ast.UnaryExpr:
		lit, ok := ast.Unparen(x.X).(*ast.CompositeLit)
		return ok && x.Op == token.AND && k.fresh(o, p, lit, 0)
	case *ast.StarExpr:
		return k.fresh(o, p, x.X, 0)
	case *ast.IndexExpr:
		return k.fresh(o, p, x.X, 0)
	case *ast.SliceExpr:
		return classOf(p.info.TypeOf(x.X)) != array && k.fresh(o, p, x.X, 0)
	case *ast.TypeAssertExpr:
		return k.fresh(o, p, x.X, 0)
	case *ast.SelectorExpr:
		if s := p.info.Selections[x]; s != nil {
			return s.Kind() == types.FieldVal && k.fresh(o, p, x.X, 0)
		}
		return k.fresh(o, p, x.Sel, 0)
	case *ast.Ident:
		v, ok := p.info.ObjectOf(x).(*types.Var)
		return ok && k.stays(o, o.b.prog.field(v))
	case *ast.CallExpr:
		return k.closed(o, p, x)
	}
	return false
}

// closed reports whether what the call x gives is new, or comes from arguments and package variables of
// which nobody changes anything.
func (k *keeper) closed(o *tracker, p *pkg, x *ast.CallExpr) bool {
	tv := p.info.Types[x.Fun]
	for _, a := range x.Args {
		if p.info.Types[a].IsType() {
			continue
		}
		n := 1
		if list, ok := p.info.TypeOf(a).(*types.Tuple); ok {
			n = list.Len()
		}
		for i := range n {
			if !k.fresh(o, p, a, i) {
				return false
			}
		}
	}
	if tv.IsType() || tv.IsBuiltin() {
		return tv.IsType() || nameIn(x.Fun).Name != "recover"
	}
	d := o.callee(p, x.Fun)
	if sel := selector(x.Fun); sel != nil && p.info.Selections[sel] != nil {
		if onPointer(p, sel) || !k.fresh(o, p, sel.X, 0) {
			return false
		}
	}
	if d == nil {
		if fn := named(p, x.Fun); fn != nil {
			return o.b.prog.standard(fn.Pkg()) // what is JavaScript there makes something new
		} else if k.shares(p.info.TypeOf(x.Fun)) {
			return false
		}
		d = o.leads(p, x.Fun)
	}
	for f := range o.needs([]*decl{d}) {
		if f.v != nil && k.leads(o, f.v) && !k.stays(o, f.v) {
			return false
		}
		for _, x := range f.bodies() {
			later := false
			ast.Inspect(x.node, func(n ast.Node) bool {
				later = later || o.later(x.p, n) != nil
				return !later
			})
			if later {
				return false
			}
		}
	}
	return true
}

// leads reports whether something may change what others can reach through v, or v itself if there are
// pointers to it.
func (k *keeper) leads(o *tracker, v *types.Var) bool {
	return k.shares(v.Type()) || o.pointed(v) && k.shares(types.NewPointer(v.Type()))
}

// made reports whether the first value of the variable v is fresh. keeps has looked at all
// others that it gets.
func (k *keeper) made(v *types.Var) bool {
	return k.ask(question{v: v, first: true}, func() bool {
		if v.Parent() == v.Pkg().Scope() {
			for l := range k.late {
				p := l.b.prog.of[v.Pkg()]
				if p == nil {
					return false
				}
				if init := p.initializer(v); init != nil {
					if !k.fresh(l.changing, p, init.Rhs, slices.Index(init.Lhs, v)) || slices.ContainsFunc(init.Lhs, func(v *types.Var) bool {
						return k.shares(v.Type()) && (l.changing.pointed(v) || !k.keeps(v))
					}) {
						return false
					}
				}
			}
			return true
		}
		found := false // it isn't there for a parameter
		return k.everywhere(v, func(l *layout, _ *decl, x body) bool {
			fine := true
			ast.Inspect(x.node, func(n ast.Node) bool {
				var names []ast.Expr
				var values []ast.Expr
				switch n := n.(type) {
				case *ast.AssignStmt:
					names, values = n.Lhs, n.Rhs
				case *ast.ValueSpec:
					for _, id := range n.Names {
						names = append(names, id)
					}
					values = n.Values
				case *ast.RangeStmt:
					names, values = []ast.Expr{n.Key, n.Value}, []ast.Expr{n.X, n.X}
				}
				for i, e := range names {
					if id, ok := e.(*ast.Ident); ok && x.p.info.Defs[id] == v {
						found = true
						fine = fine && k.gets(l.changing, x.p, names, values, i)
					}
				}
				return fine
			})
			return fine
		}) && found
	})
}

// named reports whether nobody changes a value of type t that gets the name e, or a place in what e names.
func (k *keeper) named(o *tracker, p *pkg, e ast.Expr, t types.Type) bool {
	if e == nil || blank(e) || t != nil && !k.shares(t) {
		return true
	}
	for part := false; ; part = true {
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			v, ok := p.info.ObjectOf(x).(*types.Var)
			if ok && v.IsField() {
				return k.within(o, v)
			}
			return ok && !o.pointed(v) && k.keeps(v) && (!part || k.made(v))
		case *ast.SelectorExpr:
			if v, ok := p.info.ObjectOf(x.Sel).(*types.Var); ok && v.IsField() {
				return k.within(o, v)
			}
			e = x.Sel
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		default:
			return false
		}
	}
}

// within reports whether nobody changes what is in the field v of any value. Code that reads JSON
// doesn't name the fields that it fills.
func (k *keeper) within(o *tracker, v *types.Var) bool {
	v = o.b.prog.field(v)
	for l := range k.late {
		if l.changing.pointed(v) || slices.ContainsFunc([]string{"$unmarshal", "$unmarshalBytes"}, func(name string) bool { return l.b.byKey[name] != nil }) {
			return false
		}
	}
	return k.keeps(v)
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

// sorters are functions of Go's library that change the order of a list, and nothing else.
var sorters = regexp.MustCompile(`^(slices\.(Sort|SortFunc|SortStableFunc|Reverse)|sort\.(Float64s|Ints|Strings|Slice|SliceStable))$`)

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
		set.add(k.l.taken(set))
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
