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
	startDecl                   // all start-up code of a package, or the end of the opening module
)

// decl is one thing that is put into a module as a whole.
type decl struct {
	index int
	kind  declKind
	name  string // readable and unique, such as player$Play
	code  string // JavaScript in which other decls are written as references
	refs  []*decl
	pkg   *pkg
	pos   token.Pos
	src   *ast.FuncDecl // of a function
	sends bool          // it asks for a request that changes something on the server
	fires []string      // the actions that it starts

	// For package variables.
	v        *types.Var
	init     ast.Expr // the first value, or nil if start-up code computes it
	value    string   // the first value in JavaScript
	assigned bool     // changed after its first value, so it has to exist once

	values []ast.Expr // of start-up code: those of package variables

	where map[*decl]token.Pos // where refs come from, to explain a download
}

// builder translates the code that one page needs.
type builder struct {
	prog     *Program
	readable bool // keep the names from the Go code
	decls    []*decl
	byObj    map[types.Object]*decl
	byKey    map[string]*decl
	queue    []func()
	now      token.Pos // the code that is being translated
	errs     Errors
	seen     map[string]bool // messages already reported
	names    map[string]bool
	types    map[string][]types.Type // see typeKey
	looks    int                     // see look
	lines    []srcLine               // what the marks in the code stand for, see lines.go
	marks    map[srcLine]int         // the number of each
	ops      map[string]bool         // what page code can ask the browser for, "" if that only shows when it runs
	actions  map[string]bool         // the names of the page's actions
}

func newBuilder(prog *Program) *builder {
	return &builder{prog: prog, byObj: map[types.Object]*decl{}, byKey: map[string]*decl{}, seen: map[string]bool{}, names: map[string]bool{}, types: map[string][]types.Type{}, ops: map[string]bool{}, actions: map[string]bool{}, marks: map[srcLine]int{}}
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

func (b *builder) fail(pos token.Pos, format string, args ...any) {
	e := b.prog.errorf(pos, format, args...)
	if msg := e.Error(); !b.seen[msg] {
		b.seen[msg] = true
		b.errs = append(b.errs, e)
	}
}

func (b *builder) add(kind declKind, name string) *decl {
	for i, base := 2, name; b.names[name]; i++ {
		name = base + "$" + strconv.Itoa(i)
	}
	b.names[name] = true
	d := &decl{index: len(b.decls), kind: kind, name: name, where: map[*decl]token.Pos{}}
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
	for {
		i := strings.IndexByte(code, 0)
		if i < 0 {
			out.WriteString(code)
			return out.String()
		}
		out.WriteString(code[:i])
		code = code[i+1:]
		j := strings.IndexByte(code, 0)
		n, _ := strconv.Atoi(code[:j])
		out.WriteString(name(b.decls[n]))
		code = code[j+1:]
	}
}

// use refers to a piece of the runtime.
func (b *builder) use(user *decl, name string) string {
	d := b.byKey[name]
	if d == nil {
		src, ok := runtime[name]
		if !ok {
			panic("emit: no runtime function " + name)
		}
		d = b.add(runtimeDecl, name)
		b.byKey[name] = d
		d.code = runtimeName.ReplaceAllStringFunc(src, func(n string) string { return b.use(d, n) })
	}
	return b.ref(user, d)
}

// function returns the decl of a Go function, and has it translated.
func (b *builder) function(fn *types.Func) *decl {
	if d := b.byObj[fn]; d != nil {
		return d
	}
	p := b.prog.pkgs[fn.Pkg().Path()]
	name := p.types.Name() + "$"
	if recv := fn.Signature().Recv(); recv != nil {
		t := types.Unalias(recv.Type())
		if ptr, ok := t.(*types.Pointer); ok {
			t = types.Unalias(ptr.Elem())
		}
		if n, ok := t.(*types.Named); ok {
			name += n.Obj().Name() + "$"
		}
	}
	d := b.add(funcDecl, name+fn.Name())
	d.pkg, d.pos = p, fn.Pos()
	b.byObj[fn] = d
	b.adapter(d)
	src := p.funcs[fn]
	d.src = src
	b.queue = append(b.queue, func() {
		if src == nil || src.Body == nil {
			b.fail(fn.Pos(), "%s has no body in Go", fn.Name())
			return
		}
		f := newFn(b, p, d)
		d.code = f.declaration(src)
	})
	return d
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
	p := b.prog.pkgs[v.Pkg().Path()]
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
	b.queue = append(b.queue, func() {
		init := p.initializer(v)
		switch {
		case init == nil:
			d.value = b.zero(d, v.Type())
		case p.plain(init):
			d.init = init
			d.value = newFn(b, p, d).value(init, v.Type())
		default:
			// Start-up code sets it. Until then it is the zero value, which other
			// start-up code can see.
			d.value = b.zero(d, v.Type())
			d.assigned = true
		}
	})
	return d
}

func (b *builder) drain() {
	for len(b.queue) > 0 {
		next := b.queue[0]
		b.queue = b.queue[1:]
		next()
	}
}

// initializer returns the expression that gives v its first value, or nil.
func (p *pkg) initializer(v *types.Var) ast.Expr {
	for _, i := range p.info.InitOrder {
		for _, l := range i.Lhs {
			if l == v {
				return i.Rhs
			}
		}
	}
	return nil
}

// computed returns the values of package variables that start-up code computes,
// in Go's order.
func (p *pkg) computed() []*types.Initializer {
	return slices.DeleteFunc(slices.Clone(p.info.InitOrder), func(i *types.Initializer) bool { return p.plain(i.Rhs) })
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
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				if _, field := p.info.Types[x].Type.Underlying().(*types.Struct); !field && !p.plain(kv.Key) {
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
		return p.converts(x) && p.plain(x.Args[0])
	case *ast.FuncLit:
		return true
	case *ast.Ident:
		_, fn := p.info.Uses[x].(*types.Func)
		return fn
	case *ast.SelectorExpr:
		_, fn := p.info.Uses[x.Sel].(*types.Func)
		return fn && p.info.Selections[x] == nil
	}
	return false
}

// reach returns everything the roots need.
func reach(roots []*decl) map[*decl]bool {
	seen := map[*decl]bool{}
	todo := append([]*decl(nil), roots...)
	for len(todo) > 0 {
		d := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if seen[d] {
			continue
		}
		seen[d] = true
		todo = append(todo, d.refs...)
	}
	return seen
}

// routes says for everything that the roots need what refers to it, on the
// shortest way from a root. The roots stand for themselves.
func routes(roots []*decl) map[*decl]*decl {
	from := map[*decl]*decl{}
	for _, r := range roots {
		from[r] = r
	}
	for queue := slices.Clone(roots); len(queue) > 0; queue = queue[1:] {
		for _, r := range queue[0].refs {
			if from[r] == nil {
				from[r] = queue[0]
				queue = append(queue, r)
			}
		}
	}
	return from
}
