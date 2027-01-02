package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

type declKind uint8

const (
	funcDecl    declKind = iota // a Go function or method
	varDecl                     // a Go package variable
	helperDecl                  // code for a type
	runtimeDecl                 // a piece of the runtime in runtime.go
	adapterDecl                 // the JavaScript that comes with a Go package
	classDecl                   // stands for a Go type in interfaces, see interfaces.go
	madeDecl                    // stands for the values of a class. It has no code
	wishDecl                    // what code asks of a value in an interface. It has no code
	grantDecl                   // the answer of a type to a wish
	startDecl                   // all start-up code of a package, or the end of the opening module
)

// decl is one thing that is put into a module as a whole.
type decl struct {
	index int
	kind  declKind
	name  string // readable and unique, such as player$Play
	title string // the name for people, if it isn't the same with points
	code  string // JavaScript in which other decls are written as references
	refs  []*decl
	pkg   *pkg
	pos   token.Pos
	src   *ast.FuncDecl // of a function
	made  *instance     // of a function that is generic
	sends bool          // it asks for a request that changes something on the server
	fires []string      // the actions that it starts

	// For package variables.
	v        *types.Var
	init     ast.Expr // the first value, or nil if start-up code computes it
	value    string   // the first value in JavaScript
	assigned bool     // changed after its first value, so it has to exist once

	values []ast.Expr // of start-up code: those of package variables

	// For interfaces.
	t     types.Type // the type of a class, its values or a grant
	class *decl      // of a madeDecl
	wish  *wish
	pairs []*decl  // the grants of a class, its values or a wish
	both  [2]*decl // the class or its values, and the wish of a grant

	noJSON string // why page code can't have the JSON of a type, see there

	where map[*decl]token.Pos // where refs come from, to explain a download
	// For what runs often, see heat.go.
	loops  map[*decl]int  // how many loops are around refs
	wishes map[string]int // and around places that could have a second form
	heat   int            // how many loops are around calls of this function
}

// builder translates the code that one page needs.
type builder struct {
	prog     *Program
	path     string // of the package that the page is in
	readable bool   // keep the names from the Go code
	loose    bool   // texts can have bytes that are no letter, see loose.go
	decls    []*decl
	byObj    map[types.Object]*decl
	byKey    map[string]*decl
	queue    []func()
	now      token.Pos // the code that is being translated
	at       *decl     // what it is a part of
	in       *instance // the generic function that it is in, or nil
	errs     Errors
	seen     map[string]bool // messages already reported
	names    map[string]bool
	types    map[string][]types.Type       // see typeKey
	looks    int                           // see look
	lines    []srcLine                     // what the marks in the code stand for, see lines.go
	marks    map[srcLine]int               // the number of each
	ops      map[string]bool               // what page code can ask the browser for, "" if that only shows when it runs
	actions  map[string]bool               // the names of the page's actions
	jobs     map[string]bool               // and of its jobs
	hears    map[string]bool               // the events for which they wait
	classes  []*decl                       // see class
	made     []*decl                       // see make
	wishes   []*decl                       // see ask
	quiet    map[ast.Expr]bool             // the functions of calls that print without a method of the page, see printing
	moments  map[*types.Initializer]moment // see early
	placed   map[*types.Var]bool           // the variables that something can point to before their turn
	found    map[string]bool               // see finds
	inAny    bool                          // this is about the JSON of values in interfaces, see noJSON
	forCall  map[*ast.CallExpr]*decl       // what the JSON of a call refers to, see withJSON
	hopes    bool                          // some code is only right if lists of bytes have whole letters, see cuts
	follows  map[flow]map[flow]bool        // the flows for whose end others wait, see pause.go
	paused   map[flow]bool                 // those that can wait, as far as that is known
	pause    func(at token.Position) bool  // see Options
	had      map[string]bool               // which pieces of extensions the last translation had, see turns.go
	numbers  bool                          // JSON can put any bytes into a list
	ranges   map[*pkg]*ranges              // see ranges.go
	heat     *heat                         // nil in the first round, see heat.go
}

// silent reports whether d has no code: it only leads to others.
func (d *decl) silent() bool { return d.kind == madeDecl || d.kind == wishDecl }

// label names d for people.
func (d *decl) label() string {
	switch {
	case d.title != "":
		return d.title
	case d.kind == runtimeDecl:
		return d.name
	case d.kind == wishDecl:
		return strings.TrimPrefix(d.wish.name, "$") + " of an interface"
	}
	return strings.TrimPrefix(strings.ReplaceAll(d.name, "$", "."), ".")
}

func newBuilder(prog *Program, path string) *builder {
	return &builder{prog: prog, path: path, byObj: map[types.Object]*decl{}, byKey: map[string]*decl{}, seen: map[string]bool{}, names: map[string]bool{}, types: map[string][]types.Type{}, ops: map[string]bool{}, actions: map[string]bool{}, hears: map[string]bool{}, marks: map[srcLine]int{}, quiet: map[ast.Expr]bool{}, forCall: map[*ast.CallExpr]*decl{}, moments: map[*types.Initializer]moment{}, placed: map[*types.Var]bool{}, found: map[string]bool{}, follows: map[flow]map[flow]bool{}, ranges: map[*pkg]*ranges{}}
}

// typeKey returns a text for t that no other type has. The name alone is not
// enough: two functions can each have a type of their own called T.
func (b *builder) typeKey(t types.Type) string {
	name := types.TypeString(t, nil)
	n := slices.IndexFunc(b.types[name], func(u types.Type) bool { return types.Identical(t, u) })
	if n < 0 {
		n = len(b.types[name])
		b.types[name] = append(b.types[name], t)
	}
	return name + " " + strconv.Itoa(n)
}

// fail reports something that page code can't do, once for each place. In generic code,
// it can depend on the types, and then the message has the first ones for which it is so.
func (b *builder) fail(pos token.Pos, format string, args ...any) {
	e := b.prog.errorf(pos, format, args...)
	if from := b.prog.libraryLine(pos); from != "" && b.at != nil {
		// Nobody can change Go's own packages. So this is about what page code asks of them,
		// and once for each place is enough.
		if at, what := b.asked(b.at); at.IsValid() {
			key := b.prog.where(at) + " " + what.name
			if b.seen[key] {
				return
			}
			b.seen[key] = true
			b.errs = append(b.errs, b.prog.errorf(at, "%s: %s (%s)", what.label(), e.Msg, from))
			return
		}
	}
	if msg := e.Error(); !b.seen[msg] {
		b.seen[msg] = true
		if b.in != nil {
			e.Msg += " (in " + b.in.p.types.Name() + "." + b.in.name + ", which " + b.prog.where(b.in.at) + " needs)"
		}
		b.errs = append(b.errs, e)
	}
}

// asked returns the place in page code that needs d, which is a part of a library, and what
// it names there.
func (b *builder) asked(d *decl) (token.Pos, *decl) {
	seen := map[*decl]bool{d: true}
	list := []*decl{d}
	for i := 0; i < len(list); i++ {
		d := list[i]
		if d.kind == grantDecl { // needed where there is such a value and somebody asks for it
			for _, x := range d.both {
				if !seen[x] {
					seen[x] = true
					list = append(list, x)
				}
			}
		}
		for _, user := range b.decls {
			at, ok := user.where[d]
			if !ok || seen[user] {
				continue
			}
			if user.pkg != nil && b.prog.lib[user.pkg.path] != user.pkg {
				return at, d
			}
			seen[user] = true
			list = append(list, user)
		}
	}
	return token.NoPos, d
}

func (b *builder) add(kind declKind, name string) *decl {
	for i, base := 2, name; b.names[name]; i++ {
		name = base + "$" + strconv.Itoa(i)
	}
	b.names[name] = true
	d := &decl{index: len(b.decls), kind: kind, name: name, where: map[*decl]token.Pos{}, loops: map[*decl]int{}, wishes: map[string]int{}}
	b.decls = append(b.decls, d)
	return d
}

// ref returns a reference to d for use in the code of user. The name is filled
// in when it is known which module both are in.
func (b *builder) ref(user, d *decl) string {
	if _, known := user.where[d]; !known && user != d {
		user.where[d] = b.now
		user.refs = append(user.refs, d)
	}
	return "\x00" + strconv.Itoa(d.index) + "\x00"
}

// resolve replaces the references in code.
func (b *builder) resolve(code string, name func(*decl) string) string {
	var out strings.Builder
	var last *decl
	for {
		i := strings.IndexByte(code, 0)
		if i < 0 {
			out.WriteString(code)
			return out.String()
		}
		before := code[:i]
		out.WriteString(before)
		code = code[i+1:]
		j := strings.IndexByte(code, 0)
		n, _ := strconv.Atoi(code[:j])
		d := b.decls[n]
		out.WriteString(name(d))
		code = code[j+1:]
		if strings.HasPrefix(code, "(") {
			checkCall(d, last, before, code)
		}
		last = d
	}
}

// checkCall stops the translator if it has forgotten that d is a generator, or that it is none.
// Whoever calls a generator has to run what it gives, or hands it over to somebody who does. last
// is the name before the code that stands before the call.
func checkCall(d, last *decl, before, after string) {
	before = bare(before[max(0, len(before)-100):])
	waits := strings.HasSuffix(before, "yield*")
	if !strings.HasPrefix(d.code, "function*") {
		if !waits || d.name == "$may" { // which gives the generator that it gets
			return
		}
	} else if waits || before == "(" && last != nil && (last.name == "$may" || last.name == "$now") {
		return
	} else {
		for _, end := range []string{"function*", "return ", "=>", " of ", "..."} {
			if strings.HasSuffix(before, end) {
				return
			}
		}
	}
	panic("emit: this isn't how to call " + d.name + ": " + before + d.name + after[:min(200, len(after))])
}

// use refers to a piece of the runtime.
func (b *builder) use(user *decl, name string) string { return b.ref(user, b.piece(name)) }

// piece returns the decl of a piece of the runtime.
func (b *builder) piece(name string) *decl {
	d := b.byKey[name]
	if d == nil {
		src, ok := runtime[name]
		if !ok {
			panic("emit: no runtime function " + name)
		}
		if b.loose {
			src = loosened(name)
		}
		src = b.heat.edited(name, b.atOnceIn(b.extended(name, src)))
		b.hopes = b.hopes || hopeful[name]
		if b.prog.letters != "" && lettered[name] {
			b.fail(b.now, "%s", b.prog.letters)
		}
		d = b.add(runtimeDecl, name)
		b.byKey[name] = d
		d.code = runtimeName.ReplaceAllStringFunc(src, func(n string) string {
			if fn, ok := strings.CutPrefix(n, "$go{"); ok {
				return b.ref(d, b.function(b.prog.libraryFunction(strings.TrimSuffix(fn, "}"))))
			}
			if special[n] != nil {
				return b.special(d, n)
			}
			return b.use(d, n)
		})
	}
	return d
}

// function returns the decl of a Go function, and has it translated.
func (b *builder) function(fn *types.Func) *decl {
	if d := b.byObj[fn]; d != nil {
		return d
	}
	p := b.prog.of[fn.Pkg()]
	made := b.prog.made[fn]
	if piece := b.prog.piece(fn); piece != "" {
		return b.piece(piece)
	}
	if b.prog.compares(fn) {
		return b.comparer(made.args[0])
	}
	if fn == b.prog.libraryFunction("fmt.printed") && b.silences() {
		fn = b.prog.libraryFunction("os.printed")
		if d := b.byObj[fn]; d != nil {
			return d
		}
		p = b.prog.of[fn.Pkg()]
	}
	name := fn.Name()
	if n := receiver(fn); n != nil {
		name = n.Obj().Name() + "$" + name
	}
	if made != nil {
		name = strings.TrimRight(notName.ReplaceAllString(made.name, "$"), "$")
	}
	d := b.add(funcDecl, p.types.Name()+"$"+name)
	d.pkg, d.pos, d.made = p, fn.Pos(), made
	if made != nil {
		d.title = p.types.Name() + "." + made.name
	}
	b.byObj[fn] = d
	if b.heat != nil {
		d.heat = b.heat.of[fn]
	}
	b.adapter(d)
	src := p.funcs[fn]
	d.src = src
	b.queue = append(b.queue, func() {
		defer b.looksAt(d)()
		switch {
		case made != nil && made.err != nil:
			b.fail(fn.Pos(), "page code can't use this: %v", made.err)
			return
		case src == nil || src.Body == nil:
			b.fail(fn.Pos(), "%s has no body in Go", fn.Name())
			return
		}
		f := newFn(b, p, d)
		d.code = f.declaration(src, fn)
		f.complete()
	})
	return d
}

// outside reports whether the body of a function in the directory library says that the
// function is a piece of the runtime.
func outside(body *ast.BlockStmt) bool {
	if body == nil {
		return true
	}
	if len(body.List) == 1 {
		if s, ok := body.List[0].(*ast.ExprStmt); ok {
			if c, ok := s.X.(*ast.CallExpr); ok && len(c.Args) == 1 {
				id, ok := c.Args[0].(*ast.Ident)
				return ok && id.Name == "outside"
			}
		}
	}
	return false
}

// looksAt says that messages are about d now, until the function that it returns is
// called.
func (b *builder) looksAt(d *decl) func() {
	in, at := b.in, b.at
	b.in, b.at = d.made, d
	return func() { b.in, b.at = in, at }
}

// adapter makes d need the JavaScript that comes with its package.
func (b *builder) adapter(d *decl) {
	if d.pkg.adapter == "" || d.pkg.path == WebPath {
		return
	}
	key := "adapter " + d.pkg.path
	a := b.byKey[key]
	if a == nil {
		a = b.add(adapterDecl, d.pkg.types.Name()+"$adapter")
		a.pkg, a.code = d.pkg, d.pkg.adapter
		b.byKey[key] = a
	}
	b.ref(d, a)
}

// variable returns the decl of a package variable.
func (b *builder) variable(v *types.Var) *decl {
	if d := b.byObj[v]; d != nil {
		return d
	}
	p := b.prog.of[v.Pkg()]
	d := b.add(varDecl, p.types.Name()+"$"+v.Name())
	d.pkg, d.pos, d.v = p, v.Pos(), v
	b.byObj[v] = d
	if bad := b.prog.badType(v.Type()); bad != "" {
		b.fail(v.Pos(), "page code can't use %s", bad)
		return d
	}
	if how := p.unset[v.Name()]; how != "" {
		b.fail(v.Pos(), "page code can't use the variable %s: %s", v.Name(), how)
		return d
	}
	b.queue = append(b.queue, func() { b.value(d) })
	return d
}

// value translates the value that the package variable of d has before start-up code runs.
func (b *builder) value(d *decl) {
	defer b.looksAt(d)()
	d.refs, d.where = nil, map[*decl]token.Pos{} // it can have had another one, see early
	p, v := d.pkg, d.v
	i := p.initializer(v)
	switch {
	case i == nil:
		d.value = b.zero(d, v.Type())
	case !b.computed(p, i):
		d.init = i.Rhs
		if d.value = b.table(d, p, i.Rhs); d.value == "" {
			d.value = newFn(b, p, d).value(i.Rhs, v.Type())
		}
	default:
		// Start-up code sets it. Until then it is the zero value, which other
		// start-up code can see.
		d.init = nil
		d.value = b.zero(d, v.Type())
		d.assigned = !b.prog.boxed(v)
	}
	if b.prog.boxed(v) {
		d.value = put(d.value, v.Type()).s
	}
}

func (b *builder) drain() {
	for len(b.queue) > 0 {
		next := b.queue[0]
		b.queue = b.queue[1:]
		next()
	}
}

// initializer returns what gives v its first value, or nil.
func (p *pkg) initializer(v *types.Var) *types.Initializer {
	for _, i := range p.info.InitOrder {
		if slices.Contains(i.Lhs, v) {
			return i
		}
	}
	return nil
}

// computed reports whether start-up code computes i, a value of package variables.
func (b *builder) computed(p *pkg, i *types.Initializer) bool {
	if m := b.moments[i]; m != 0 {
		return m == whileStart
	}
	return !p.plain(i.Rhs)
}

// plain reports whether evaluating e at any time gives the same value and does
// nothing else: it is built from constants, literals and names of functions.
func (p *pkg) plain(e ast.Expr) bool {
	if tv := p.info.Types[e]; tv.Value != nil || tv.IsNil() || tv.IsType() {
		return true
	}
	switch x := e.(type) {
	case *ast.ParenExpr:
		return p.plain(x.X)
	case *ast.CompositeLit:
		t := p.literal(x)
		if m, ok := t.(*types.Map); ok && !canCompare(m.Key()) {
			return false // it can panic
		}
		_, fields := t.(*types.Struct)
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				if !fields && !p.plain(kv.Key) {
					return false
				}
				el = kv.Value
			}
			if !p.plain(el) {
				return false
			}
		}
		return true
	case *ast.UnaryExpr:
		_, lit := ast.Unparen(x.X).(*ast.CompositeLit)
		return x.Op == token.AND && lit && p.plain(x.X)
	case *ast.CallExpr:
		if fn := named(p, x.Fun); fn != nil {
			return fn.FullName() == "errors.New" && p.info.Types[x.Args[0]].Value != nil
		}
		return p.converts(x) && p.plain(x.Args[0])
	case *ast.FuncLit:
		return true
	case *ast.Ident:
		switch p.info.Uses[x].(type) {
		case *types.Func:
			return true
		case *types.Var:
			return p.fixed
		}
	case *ast.SelectorExpr:
		_, fn := p.info.Uses[x.Sel].(*types.Func)
		return fn && p.info.Selections[x] == nil
	}
	return false
}

// reach returns everything the roots need. If there is something already, it
// returns what they need in addition to that. A grant is needed when both of its
// sides are there.
func reach(roots []*decl, there map[*decl]bool) map[*decl]bool {
	more := map[*decl]bool{}
	todo := slices.Clone(roots)
	for len(todo) > 0 {
		d := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if more[d] || there[d] {
			continue
		}
		more[d] = true
		todo = append(todo, d.refs...)
		for _, g := range d.pairs {
			if d, w := g.both[0], g.both[1]; (more[d] || there[d]) && (more[w] || there[w]) {
				todo = append(todo, g)
			}
		}
	}
	return more
}

// reachAny returns everything that the roots may need, whatever is in the interfaces
// that they use. more has what a decl leads to besides its refs.
func reachAny(roots []*decl, more map[*decl][]*decl) map[*decl]bool {
	seen := map[*decl]bool{}
	todo := slices.Clone(roots)
	for len(todo) > 0 {
		d := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if seen[d] {
			continue
		}
		seen[d] = true
		todo = append(append(todo, d.refs...), more[d]...)
		if d.kind == wishDecl {
			todo = append(todo, d.pairs...)
		}
	}
	return seen
}

// routes says for everything that the roots need what refers to it, on the
// shortest way from a root. The roots stand for themselves. there is what the
// module gets from the opening.
func routes(roots []*decl, there map[*decl]bool) map[*decl]*decl {
	from := map[*decl]*decl{}
	for _, r := range roots {
		from[r] = r
	}
	for queue := slices.Clone(roots); len(queue) > 0; queue = queue[1:] {
		d := queue[0]
		next := func(r *decl) {
			if from[r] == nil {
				from[r] = d
				queue = append(queue, r)
			}
		}
		for _, r := range d.refs {
			next(r)
		}
		for _, g := range d.pairs {
			if d, w := g.both[0], g.both[1]; (from[d] != nil || there[d]) && (from[w] != nil || there[w]) {
				next(g)
			}
		}
	}
	return from
}
