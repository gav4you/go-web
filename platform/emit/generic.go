package emit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Generic code is translated once for each set of types that a program uses it with,
// as if somebody had written it for these types. For
//
//	func Map[T, U any](list []T, f func(T) U) []U
//
// and a call with a []int and strconv.Itoa, Load makes a copy of the source with the
// name Map[int, string], in which T is int and U is string, and lets Go's type checker
// look at it once more. From then on it is a function like all others. A method gets
// its receiver as the first parameter.
//
// In one thing that isn't the same as in Go. T(200) is no constant there, because T
// has no size yet, but uint8(200) is one, and then T(200)+T(100) would be too large
// and not 44. So the copy has a variable in the place of such a value, and values
// says what it stands for.

// An instance is a generic function or method with the types that its type parameters
// stand for. For a method, those of its receiver come first.
type instance struct {
	of   *types.Func
	args []types.Type
	name string        // such as Map[int, string] or List[int].Push
	fn   *types.Func   // the function for these types
	src  *ast.FuncDecl // its source
	p    *pkg
	at   token.Pos // the first place outside of generic code that needs it
	err  error     // why Go's type checker doesn't take it, or nil
}

// typeArgs returns the types in a list, or nil if there is none.
func typeArgs(l *types.TypeList) []types.Type { return slices.Collect(l.Types()) }

// receiver returns the type that a method belongs to, without a pointer to it.
func receiver(m *types.Func) *types.Named {
	recv := m.Signature().Recv()
	if recv == nil {
		return nil
	}
	t := types.Unalias(recv.Type())
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	n, _ := t.(*types.Named)
	return n
}

// function returns the function that is translated where code names fn: fn itself, or
// that of the directory library for one of the standard library, and of generic code
// the instance for the types in args and in the receiver. It is nil if page code can't
// have it.
func (prog *Program) function(fn *types.Func, args *types.TypeList) *types.Func {
	of, list := prog.origin(fn, args)
	if of == nil {
		return nil
	}
	if len(list) == 0 {
		return of
	}
	if i := prog.instance(of, list); i != nil {
		return i.fn
	}
	return nil
}

// origin returns the function in the source that fn is made of, and the types for it.
func (prog *Program) origin(fn *types.Func, args *types.TypeList) (*types.Func, []types.Type) {
	of, list := fn.Origin(), typeArgs(args)
	if n := receiver(fn); n != nil {
		list = append(typeArgs(n.TypeArgs()), list...)
	}
	if prog.standard(of.Pkg()) {
		of, _ = prog.ours(of).(*types.Func)
	}
	return of, list
}

// callee returns the function that is translated where e names a function or a method
// in p, or nil.
func (prog *Program) callee(p *pkg, e ast.Expr) *types.Func {
	id := nameIn(e)
	if fn, ok := p.info.Uses[id].(*types.Func); ok {
		if p.path == "math/cmplx" && fn.FullName() == "math.Copysign" {
			return prog.libraryFunction("runtime.towards")
		}
		return prog.function(fn, p.info.Instances[id].TypeArgs)
	}
	return nil
}

// nameIn returns the identifier that says what e is if it names something: that of x,
// p.x and x.m.
func nameIn(e ast.Expr) *ast.Ident {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return x
	case *ast.SelectorExpr:
		return x.Sel
	}
	return nil
}

// bare takes out the types that follow the name of a generic function, as in
// Map[int, string], from everything in v. The type checker has noted them.
func (p *pkg) bare(v reflect.Value) {
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		var of ast.Expr
		switch x := v.Interface().(type) {
		case *ast.IndexExpr:
			of = ast.Unparen(x.X)
		case *ast.IndexListExpr:
			of = ast.Unparen(x.X)
		}
		if of != nil && named(p, of) != nil {
			p.info.Types[of] = p.info.Types[v.Interface().(ast.Expr)]
			v.Set(reflect.ValueOf(of))
		}
		p.bare(v.Elem())
	case reflect.Pointer:
		if _, ok := v.Interface().(ast.Node); ok && !v.IsNil() {
			p.bare(v.Elem())
		}
	case reflect.Struct:
		for i := range v.NumField() {
			p.bare(v.Field(i))
		}
	case reflect.Slice:
		for i := range v.Len() {
			p.bare(v.Index(i))
		}
	}
}

// instance returns what expand has made of a generic function for these types, or nil.
func (prog *Program) instance(of *types.Func, args []types.Type) *instance {
	for _, i := range prog.instances[of] {
		if slices.EqualFunc(i.args, args, types.Identical) {
			return i
		}
	}
	return nil
}

// unique returns the first of all types that are the same instance of a generic type.
// The type checker can make several.
func (prog *Program) unique(n *types.Named) *types.Named {
	if n.TypeArgs().Len() == 0 {
		return n
	}
	of := n.Origin()
	for _, u := range prog.generic[of] {
		if u == n || types.Identical(u, n) {
			return u
		}
	}
	prog.generic[of] = append(prog.generic[of], n)
	return n
}

// expand finds everything that the program does with generic code, and makes the
// instances for it. Go's type checker has seen to it that they come to an end.
func (prog *Program) expand() {
	type code struct {
		p    *pkg
		node ast.Node
		at   token.Pos // see instance
	}
	var todo []code
	var now token.Pos
	add := func(of *types.Func, args []types.Type) {
		if slices.ContainsFunc(args, open) || prog.instance(of, args) != nil {
			return
		}
		i := prog.instantiate(of, args)
		i.at = now
		prog.instances[of] = append(prog.instances[of], i)
		prog.made[i.fn] = i
		if i.err == nil {
			i.p.instances = append(i.p.instances, i.src)
			todo = append(todo, code{i.p, i.src, now})
		}
	}

	// Values of a type can be in interfaces, and then code can call any of its methods.
	// So all of them get an instance, also those of the types inside. And to Go, two
	// struct types without a name are one type if they have the same fields, but the type
	// checker gives each its own fields.
	seen := map[types.Type]bool{}
	var visit, inside func(t types.Type)
	visit = func(t types.Type) {
		t = types.Unalias(t)
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		if s, ok := t.(*types.Struct); ok {
			i := slices.IndexFunc(prog.nameless, func(u *types.Struct) bool { return types.Identical(s, u) })
			if i < 0 {
				prog.nameless = append(prog.nameless, s)
			} else {
				prog.sameFields(prog.nameless[i], s)
			}
		}
		inside(t)
	}
	inside = func(t types.Type) {
		switch u := t.(type) {
		case *types.Named:
			if u.TypeArgs().Len() > 0 {
				args := typeArgs(u.TypeArgs())
				if slices.ContainsFunc(args, open) {
					return
				}
				if own := prog.canon(u); own != u { // a type of the standard library, such as atomic.Pointer[T]
					visit(own)
					return
				}
				if first := prog.unique(u); first != u {
					prog.sameFields(first.Underlying(), u.Underlying())
				}
				for m := range u.Methods() {
					if of := m.Origin(); of.Signature().TypeParams().Len() == 0 && prog.of[of.Pkg()] != nil {
						add(of, args)
					}
				}
			} else if u.TypeParams().Len() > 0 || u.Obj().Pkg() != nil && prog.standard(u.Obj().Pkg()) {
				return
			}
			inside(u.Underlying())
		case *types.Pointer:
			visit(u.Elem())
		case *types.Slice:
			visit(u.Elem())
		case *types.Array:
			visit(u.Elem())
		case *types.Chan:
			visit(u.Elem())
		case *types.Map:
			visit(u.Key())
			visit(u.Elem())
		case *types.Struct:
			for f := range u.Fields() {
				visit(f.Type())
				prog.lend(f)
			}
		case *types.Tuple:
			for v := range u.Variables() {
				visit(v.Type())
			}
		case *types.Signature:
			if u.TypeParams().Len() == 0 {
				visit(u.Params())
				visit(u.Results())
			}
		}
	}

	for _, p := range prog.all() {
		for _, d := range p.plainDecls() {
			todo = append(todo, code{p, d, token.NoPos})
		}
	}
	for len(todo) > 0 {
		p, node, at := todo[0].p, todo[0].node, todo[0].at
		todo = todo[1:]
		ast.Inspect(node, func(n ast.Node) bool {
			e, ok := n.(ast.Expr)
			if !ok {
				return true
			}
			if now = at; at == token.NoPos {
				now = e.Pos()
			}
			visit(p.info.TypeOf(e))
			if id, ok := e.(*ast.Ident); ok {
				if fn, ok := p.info.Uses[id].(*types.Func); ok {
					if args := p.info.Instances[id].TypeArgs; args.Len() > 0 {
						if of, list := prog.origin(fn, args); of != nil {
							add(of, list)
						}
					}
				}
			}
			return true
		})
	}

	for _, p := range prog.all() {
		for _, n := range p.code() {
			p.bare(reflect.ValueOf(n))
		}
		for _, in := range p.info.InitOrder {
			p.bare(reflect.ValueOf(&in.Rhs).Elem())
		}
	}
}

// all returns the packages with Go code, in an order that is always the same.
func (prog *Program) all() []*pkg {
	list := slices.Clone(prog.libs)
	for _, p := range prog.pkgs {
		list = append(list, p)
	}
	slices.SortFunc(list, func(a, b *pkg) int { return strings.Compare(a.dir+a.path, b.dir+b.path) })
	return list
}

// plainDecls returns the declarations of p that aren't generic, or the parts of them
// that aren't.
func (p *pkg) plainDecls() []ast.Node {
	var list []ast.Node
	for _, f := range p.files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if fn, ok := p.info.Defs[d.Name].(*types.Func); ok && (fn.Signature().TypeParams().Len() > 0 || fn.Signature().RecvTypeParams().Len() > 0) {
					continue
				}
				list = append(list, d)
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						if s.TypeParams == nil {
							list = append(list, s)
						}
					case *ast.ValueSpec:
						list = append(list, s)
					}
				}
			}
		}
	}
	return list
}

// code returns everything in p that can be translated: what isn't generic, and the
// instances of what is.
func (p *pkg) code() []ast.Node {
	list := p.plainDecls()
	for _, d := range p.instances {
		list = append(list, d)
	}
	return list
}

// open reports whether t has a type parameter in it, as it has in generic code that
// no types were given to yet.
func open(t types.Type) bool {
	return contains(t, func(t types.Type) bool { _, ok := t.(*types.TypeParam); return ok })
}

// contains reports whether is says yes to t or to a type that is written out in it. The
// fields and methods of a type with a name aren't, only the types in its brackets.
func contains(t types.Type, is func(types.Type) bool) bool {
	t = types.Unalias(t)
	if t == nil {
		return false
	}
	if is(t) {
		return true
	}
	any := func(l *types.Tuple) bool {
		for v := range l.Variables() {
			if contains(v.Type(), is) {
				return true
			}
		}
		return false
	}
	switch u := t.(type) {
	case *types.Named:
		for a := range u.TypeArgs().Types() {
			if contains(a, is) {
				return true
			}
		}
	case *types.Map:
		return contains(u.Key(), is) || contains(u.Elem(), is)
	case interface{ Elem() types.Type }: // a pointer, slice, array or channel
		return contains(u.Elem(), is)
	case *types.Struct:
		for f := range u.Fields() {
			if contains(f.Type(), is) {
				return true
			}
		}
	case *types.Signature:
		return any(u.Params()) || any(u.Results())
	case *types.Interface:
		for m := range u.ExplicitMethods() {
			if contains(m.Type(), is) {
				return true
			}
		}
		for e := range u.EmbeddedTypes() {
			if contains(e, is) {
				return true
			}
		}
	case *types.Union:
		for i := range u.Len() {
			if contains(u.Term(i).Type(), is) {
				return true
			}
		}
	}
	return false
}

// sameFields notes that the fields of two struct types are the same places, see
// Program.first.
func (prog *Program) sameFields(a, b types.Type) {
	s, _ := a.(*types.Struct)
	t, _ := b.(*types.Struct)
	if s == nil || t == nil {
		return
	}
	for i := range t.NumFields() {
		if f, g := prog.field(s.Field(i)), prog.field(t.Field(i)); f != g {
			prog.first[g] = f
		}
	}
}

// instantiate makes the function that the generic function or method of is for the types
// in args.
func (prog *Program) instantiate(of *types.Func, args []types.Type) *instance {
	p := prog.of[of.Pkg()]
	src := p.funcs[of]
	i := &instance{of: of, args: args, p: p}

	// The type parameters get names in the scope of the package that nobody else can have.
	prog.copies++
	own := "·" + strconv.Itoa(prog.copies)
	scope := p.types.Scope()
	c := &copier{prog: prog, p: p, own: own, types: map[types.Object]string{}, args: map[*types.TypeParam]types.Type{}}
	sig := of.Signature()
	recv := slices.Collect(sig.RecvTypeParams().TypeParams())
	params := append(recv, slices.Collect(sig.TypeParams().TypeParams())...)
	var first *ast.Field // the receiver
	if sig.Recv() != nil {
		at := src.Recv.List[0]
		n := receiver(of)
		if len(recv) > 0 {
			t, err := types.Instantiate(prog.context, n.Origin(), args[:len(recv)], false)
			if err != nil {
				i.err = err
			} else {
				n = prog.unique(t.(*types.Named))
			}
		}
		scope.Insert(types.NewTypeName(at.Pos(), p.types, own, n))
		first = &ast.Field{Names: at.Names, Type: &ast.Ident{NamePos: at.Type.Pos(), Name: own}}
		if _, ok := types.Unalias(sig.Recv().Type()).(*types.Pointer); ok {
			first.Type = &ast.StarExpr{Star: at.Type.Pos(), X: first.Type}
		}
		i.name = typeName(n)
		i.name = i.name[strings.Index(i.name, ".")+1:] + "."
	}
	i.name += of.Name()
	if len(params) > len(recv) {
		var names []string
		for _, t := range args[len(recv):] {
			names = append(names, typeName(t))
		}
		i.name += "[" + strings.Join(names, ", ") + "]"
	}
	for k, t := range params {
		c.args[t] = args[k]
		if o := t.Obj(); o.Name() != "_" {
			c.types[o] = o.Name() + "·" + own // a function can have the name of its type parameter
			scope.Insert(types.NewTypeName(o.Pos(), p.types, c.types[o], args[k]))
		}
	}

	i.src = &ast.FuncDecl{
		Name: &ast.Ident{NamePos: src.Name.NamePos, Name: of.Name() + own},
		Type: &ast.FuncType{Func: src.Type.Func, Params: copyOf(c, src.Type.Params), Results: copyOf(c, src.Type.Results)},
		Body: copyOf(c, src.Body),
	}
	if first != nil {
		// Either all parameters have names or none.
		for _, f := range append([]*ast.Field{first}, i.src.Type.Params.List...) {
			if f.Names == nil {
				f.Names = []*ast.Ident{{NamePos: f.Type.Pos(), Name: "_"}}
			}
		}
		i.src.Type.Params.List = append([]*ast.Field{first}, i.src.Type.Params.List...)
	}

	// Go's type checker takes it as one more file of the package, with the same imports.
	at := slices.IndexFunc(p.files, func(f *ast.File) bool { return f.FileStart <= src.Pos() && src.Pos() < f.FileEnd })
	from := p.files[at]
	file := &ast.File{Package: from.Package, Name: from.Name, FileStart: from.FileStart, FileEnd: from.FileEnd, GoVersion: from.GoVersion}
	for _, d := range from.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			file.Decls = append(file.Decls, g)
		}
	}
	file.Decls = append(file.Decls, i.src)

	conf := p.conf
	conf.DisableUnusedImportCheck = true
	conf.Error = func(err error) {
		// For certain types, two cases of a type switch can be the same, and then the first
		// one counts. A value may also be asked for a type that it can't have.
		if e, ok := err.(types.Error); ok && (e.Soft || slices.ContainsFunc([]string{"duplicate case ", "\tprevious case", "impossible type "}, func(s string) bool {
			return strings.HasPrefix(e.Msg, s)
		})) {
			return
		}
		if i.err == nil {
			i.err = err
		}
	}
	info := *p.info
	info.InitOrder = nil // that of the package has to stay
	types.NewChecker(&conf, prog.fset, p.types, &info).Files([]*ast.File{file})
	i.fn = p.info.Defs[i.src.Name].(*types.Func)
	p.funcs[i.fn] = i.src
	ast.Inspect(i.src, func(n ast.Node) bool {
		if s, ok := n.(*ast.TypeSpec); ok {
			prog.inside[p.info.Defs[s.Name]] = i
		}
		return true
	})
	return i
}

// copier makes a copy of generic code for certain types.
type copier struct {
	prog  *Program
	p     *pkg
	own   string                          // the end of names that only this copy has
	types map[types.Object]string         // the names of the type parameters
	args  map[*types.TypeParam]types.Type // and what they stand for
	n     int                             // how many values have a name
}

func copyOf[N any](c *copier, n N) N {
	v := reflect.ValueOf(&n).Elem()
	return c.copy(v).Interface().(N)
}

func (c *copier) copy(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Interface:
		if !v.IsNil() {
			return c.copy(v.Elem())
		}
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		switch x := v.Interface().(type) {
		case *ast.CommentGroup:
			return reflect.Zero(v.Type())
		case *ast.Ident:
			return reflect.ValueOf(c.ident(x))
		case *ast.CallExpr:
			if id := c.value(x); id != nil {
				return reflect.ValueOf(c.after(x.Args[0], id))
			}
		case *ast.RangeStmt:
			// Without a second variable, only the length of an array counts, too.
			if t := c.array(x.X); t != nil && x.Value == nil {
				y := *x
				y.X = nil
				to := copyOf(c, &y)
				to.X = c.after(x.X, nil)
				return reflect.ValueOf(to)
			}
		}
		to := reflect.New(v.Type().Elem())
		for i := range v.Elem().NumField() {
			to.Elem().Field(i).Set(c.copy(v.Elem().Field(i)))
		}
		if x, ok := v.Interface().(*ast.SelectorExpr); ok {
			if s := c.p.info.Selections[x]; s != nil && s.Kind() == types.MethodVal {
				if t, _ := types.Unalias(s.Recv()).(*types.TypeParam); c.args[t] != nil && classOf(c.args[t]) == pointer {
					c.prog.late[to.Interface().(*ast.SelectorExpr)] = true
				}
			}
		}
		return to
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		to := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			to.Index(i).Set(c.copy(v.Index(i)))
		}
		return to
	}
	return v
}

func (c *copier) ident(x *ast.Ident) *ast.Ident {
	to := &ast.Ident{NamePos: x.NamePos, Name: x.Name}
	if name := c.types[c.p.info.Uses[x]]; name != "" {
		to.Name = name
	}
	return to
}

// value returns the name for the value of x if x is a constant only for certain types:
// T(1), or the length of an array whose type is a type parameter. It is nil for others.
func (c *copier) value(x *ast.CallExpr) *ast.Ident {
	info := c.p.info
	if len(x.Args) != 1 || info.Types[x].Value != nil {
		return nil
	}
	param := func(e ast.Expr) types.Type {
		t, _ := types.Unalias(info.TypeOf(e)).(*types.TypeParam)
		return c.args[t]
	}
	var v constant.Value
	var t types.Type
	switch fun := info.Types[x.Fun]; {
	case fun.IsType():
		if t = param(x.Fun); t == nil {
			return nil
		}
		if v = info.Types[x.Args[0]].Value; v != nil && v.Kind() == constant.Float && !isFloat32(info.TypeOf(x.Args[0])) {
			// Without a type of its own, it is a float64 before it is a T.
			f, _ := constant.Float64Val(v)
			v = constant.MakeFloat64(f)
		}
		switch classOf(t) {
		case boolean, integer, floating, imaginary:
		case text:
			if v != nil && v.Kind() == constant.Int { // a character
				r := rune(-1)
				if n, ok := constant.Int64Val(v); ok && int64(rune(n)) == n {
					r = rune(n)
				}
				v = constant.MakeString(string(r))
			}
		default: // such as []byte("text"), which is no constant anyway
			return nil
		}
	case fun.IsBuiltin():
		if id, ok := ast.Unparen(x.Fun).(*ast.Ident); !ok || id.Name != "len" && id.Name != "cap" {
			return nil
		}
		of := param(x.Args[0])
		if of == nil {
			return nil
		}
		u := types.Unalias(of).Underlying()
		if to, ok := u.(*types.Pointer); ok {
			u = types.Unalias(to.Elem()).Underlying()
		}
		if a, ok := u.(*types.Array); ok {
			v, t = constant.MakeInt64(a.Len()), types.Typ[types.Int]
		}
	}
	if v == nil {
		return nil
	}
	c.n++
	o := types.NewVar(x.Pos(), c.p.types, c.own+"·"+strconv.Itoa(c.n), t)
	c.p.types.Scope().Insert(o)
	c.prog.values[o] = v
	return &ast.Ident{NamePos: x.Pos(), Name: o.Name()}
}

// array returns the type of e if that is a type parameter that stands for arrays here,
// or for pointers to some, or nil.
func (c *copier) array(e ast.Expr) *types.TypeParam {
	t, _ := types.Unalias(c.p.info.TypeOf(e)).(*types.TypeParam)
	if c.args[t] == nil {
		return nil
	}
	u := types.Unalias(c.args[t]).Underlying()
	if to, ok := u.(*types.Pointer); ok {
		u = types.Unalias(to.Elem()).Underlying()
	}
	if _, ok := u.(*types.Array); !ok {
		return nil
	}
	return t
}

// after returns id, the value of a call with e, as an expression that also evaluates e.
// Without id, it is the value of e. Go evaluates an array whose type is a type parameter
// also where only its length counts, so list[i].array can stop the program there. For
// other arrays, it doesn't.
func (c *copier) after(e ast.Expr, id *ast.Ident) ast.Expr {
	t := c.array(e)
	if id != nil && t == nil {
		return id
	}
	for x := ast.Unparen(e); ; {
		if s, ok := x.(*ast.SelectorExpr); ok {
			if of := c.p.info.Selections[s]; of != nil && !of.Indirect() {
				x = ast.Unparen(s.X)
				continue
			}
		}
		if _, ok := x.(*ast.Ident); !ok {
			break
		}
		if id == nil { // a variable, or a field of one
			return copyOf(c, e)
		}
		return id
	}
	name := func(end string, t types.Type) *ast.Ident {
		if c.p.types.Scope().Lookup(c.own+end) == nil {
			c.p.types.Scope().Insert(types.NewTypeName(e.Pos(), c.p.types, c.own+end, t))
		}
		return &ast.Ident{NamePos: e.Pos(), Name: c.own + end}
	}
	given := "·" + strconv.Itoa(t.Index()) + t.Obj().Name()
	x := &ast.Ident{NamePos: e.Pos(), Name: "x"}
	out, result := name(given, c.args[t]), ast.Expr(&ast.Ident{NamePos: e.Pos(), Name: "x"})
	if id != nil {
		out, result = name("·int", types.Typ[types.Int]), id
	}
	return &ast.CallExpr{
		Fun: &ast.FuncLit{
			Type: &ast.FuncType{
				Func:    e.Pos(),
				Params:  &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{x}, Type: name(given, c.args[t])}}},
				Results: &ast.FieldList{List: []*ast.Field{{Type: out}}},
			},
			Body: &ast.BlockStmt{Lbrace: e.Pos(), List: []ast.Stmt{&ast.ReturnStmt{Return: e.Pos(), Results: []ast.Expr{result}}}, Rbrace: e.End()},
		},
		Lparen: e.Pos(),
		Args:   []ast.Expr{copyOf(c, e)},
		Rparen: e.End(),
	}
}

// known returns the value of e if that is known when the page is built, or nil. In
// generic code, it can be known without being a constant.
func (f *fn) known(e ast.Expr) constant.Value {
	if v := f.p.info.Types[e].Value; v != nil {
		return v
	}
	if id, ok := ast.Unparen(e).(*ast.Ident); ok {
		return f.b.prog.values[f.p.info.Uses[id]]
	}
	return nil
}
