package emit

import (
	"go/ast"
	"go/types"
	"strings"
)

// A struct and an array belong to one variable, so a pointer to one is the object or the
// Array itself. A pointer to anything else needs something that it can lead to: an object
// with the value in its property $.
//
//	n := 1
//	p := &n
//	*p++
//
// becomes
//
//	let n={$:1};
//	let p=n;
//	p.$=$add(p.$,1);
//
// So a variable that something points to is such an object from the beginning, and all
// others stay as they are. A field and an element stay where they are, too. $ref makes the
// object for them, and always the same one for the same place. So === compares pointers of
// all kinds.

// aim notes that something points to the place e, which has neither a struct nor an array.
func (prog *Program) aim(p *pkg, e ast.Expr) {
	if at := prog.spot(p, e); at != nil {
		prog.aimed[at] = true
	}
}

// pointedTo reports whether something may point to the place e, which has neither a struct
// nor an array.
func (prog *Program) pointedTo(p *pkg, e ast.Expr) bool {
	if _, ok := ast.Unparen(e).(*ast.StarExpr); ok {
		return true
	}
	at := prog.spot(p, e)
	return at != nil && prog.aimed[at]
}

// spot returns what stands for the place e in Program.aimed: a variable, a field, or the
// elements of all slices and arrays with the same type of elements. It is nil for others.
func (prog *Program) spot(p *pkg, e ast.Expr) place {
	variable := func(o types.Object) place {
		v, ok := o.(*types.Var)
		if !ok {
			return nil
		}
		if own, ok := prog.ours(v).(*types.Var); ok {
			v = own
		}
		return v
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return variable(p.info.ObjectOf(x))
	case *ast.SelectorExpr:
		s := p.info.Selections[x]
		if s == nil {
			return variable(p.info.Uses[x.Sel])
		}
		if f, ok := s.Obj().(*types.Var); ok {
			return prog.field(f)
		}
	case *ast.IndexExpr:
		if elem := elemIn(p.info.TypeOf(x.X)); elem != nil {
			return anElement(elem)
		}
	}
	return nil
}

// field returns the field that stands for v and the same one of all types that are the same
// as its struct.
func (prog *Program) field(v *types.Var) *types.Var {
	if f := prog.first[v]; f != nil {
		return f
	}
	return v
}

func anElement(t types.Type) place { return "an element " + types.TypeString(t, nil) }

// elemIn returns the type of the elements of a slice, an array, or an array behind a
// pointer, and nil for other types.
func elemIn(t types.Type) types.Type {
	u := types.Unalias(t).Underlying()
	if p, ok := u.(*types.Pointer); ok {
		u = types.Unalias(p.Elem()).Underlying()
	}
	switch u := u.(type) {
	case *types.Slice:
		return u.Elem()
	case *types.Array:
		return u.Elem()
	}
	return nil
}

// arrayIn returns the type of an array, or of the one that a pointer leads to, or nil.
func arrayIn(t types.Type) *types.Array {
	u := types.Unalias(t).Underlying()
	if p, ok := u.(*types.Pointer); ok {
		u = types.Unalias(p.Elem()).Underlying()
	}
	a, _ := u.(*types.Array)
	return a
}

// values stands for all places with one type of values that something points to. A pointer
// can be converted to one for another type with the same underlying type, so these count as
// one.
func values(t types.Type) place {
	return "values of " + types.TypeString(types.Unalias(t).Underlying(), nil)
}

// boxed reports whether something points to the variable v, so that its value is in $.
func (prog *Program) boxed(v *types.Var) bool { return prog.aimed[v] && !owned(v.Type()) }

// load returns the value of type t that the pointer p leads to. A struct or an array still
// belongs to its variable.
func load(p js, t types.Type) js {
	if owned(t) {
		return p
	}
	return call(p.at(precCall) + ".$")
}

// nonNil translates the pointer p for somebody who may never look at the value that it
// leads to. Go does so in every *p, also in &*p, so that fails if p is nil.
func (f *fn) nonNil(p ast.Expr) js {
	return f.checked(p, f.expr(p))
}

// checked does the same with the code of e, a pointer or an interface.
func (f *fn) checked(e ast.Expr, code js) js {
	if _, name := f.inner(e).(*ast.Ident); (name || f.inner(e) == nil) && code.s == f.expr(e).s {
		return call("(" + code.at(precCall) + ".$," + code.at(precAssign) + ")")
	}
	return call("(p=>" + f.own("(p.$,p)") + ")(" + code.at(precAssign) + ")")
}

// looked translates e for somebody who may never look into a struct or an array: a
// comparison with a value of another type, for example, or %T.
func (f *fn) looked(e ast.Expr) js {
	if owned(f.typeOf(e)) {
		switch x := f.inner(e).(type) {
		case *ast.StarExpr:
			if f.nothing(x) == nil {
				return f.from(spot(x), func() js { return f.nonNil(x.X) })
			}
		case *ast.CallExpr:
			if f.p.info.Types[x.Fun].IsType() && owned(f.typeOf(x.Args[0])) {
				return f.looked(x.Args[0]) // in another type of struct with the same fields
			}
		}
	}
	return f.expr(e)
}

// put makes a place for a value of type t that belongs to nobody yet, and returns a pointer
// to it.
func put(value string, t types.Type) js {
	if owned(t) {
		if strings.HasPrefix(bare(value), yields_) {
			return js{value, precAssign} // new(f()), where f may have to wait
		}
		return call(value)
	}
	return call("{$:" + value + "}")
}

// let returns the declaration of the variable v with its first value.
func (f *fn) let(v *types.Var, value string) string {
	name := f.name(v)
	if f.b.prog.boxed(v) {
		value = put(value, v.Type()).s
	} else {
		value = f.lowest(v, value)
	}
	return "let " + name + "=" + value
}

// address translates &e.
func (f *fn) address(e ast.Expr) js {
	e = ast.Unparen(e)
	t := f.typeOf(e)
	switch x := e.(type) {
	case *ast.CompositeLit:
		if name := f.keptName(x); name != "" {
			return put(name, t)
		}
		return put(f.composite(x, t).at(precAssign), t)
	case *ast.StarExpr:
		return f.nonNil(x.X)
	}
	if owned(t) {
		return f.expr(e)
	}
	switch x := e.(type) {
	case *ast.Ident:
		return f.holder(x, f.p.info.Uses[x])
	case *ast.SelectorExpr:
		s := f.p.info.Selections[x]
		if s == nil {
			return f.holder(x.Sel, f.p.info.Uses[x.Sel])
		}
		in, name := f.field(x, s)
		if name == "" {
			return in
		}
		return call(f.use("$ref") + "(" + in.at(precAssign) + "," + quote(name) + ")")
	case *ast.IndexExpr:
		list, i := f.expr(x.X).at(precAssign), f.expr(x.Index).at(precAssign)
		switch {
		case classOf(f.typeOf(x.X)) == slice:
			return call(f.use("$spot") + "(" + list + "," + i + ")")
		case f.p.info.Types[x.Index].Value != nil:
			return call(f.use("$ref") + "(" + list + "," + i + ")")
		}
		return call(f.use("$aspot") + "(" + list + "," + i + ")")
	}
	return f.unsupported(e, "the address of this")
}

// holder returns the object that has the value of the variable o in $.
func (f *fn) holder(x *ast.Ident, o types.Object) js {
	v, _ := o.(*types.Var)
	if own, ok := f.b.prog.ours(o).(*types.Var); ok {
		v = own
	}
	switch {
	case v == nil:
		return f.unsupported(x, "the address of %s", x.Name)
	case !f.b.prog.boxed(v):
		panic("emit: nobody knew that something points to " + v.Name() + " at " + f.b.prog.where(x.Pos()))
	case v.Pkg() != nil && v.Parent() == v.Pkg().Scope():
		if f.b.prog.standard(v.Pkg()) {
			return f.unsupported(x, "the variable %s.%s", v.Pkg().Name(), v.Name())
		}
		return call(f.ref(f.b.variable(v)))
	}
	return call(f.name(v))
}

// bearer goes from x to what the method of s gets. That is x or something that is embedded
// in it, a pointer to that, or what a pointer there leads to. A struct or an array still
// belongs to its variable.
func (b *builder) bearer(user *decl, x js, s *types.Selection) js {
	want := s.Obj().(*types.Func).Signature().Recv().Type()
	t := s.Recv()
	path := s.Index()[:len(s.Index())-1]
	for n, i := range path {
		if p, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
			t = p.Elem()
		}
		field := types.Unalias(t).Underlying().(*types.Struct).Field(i)
		t = field.Type()
		if n == len(path)-1 && classOf(want) == pointer && classOf(t) != pointer && !owned(t) {
			return call(b.use(user, "$ref") + "(" + x.at(precAssign) + "," + quote(field.Name()) + ")")
		}
		x = call(x.at(precCall) + "." + field.Name())
	}
	if classOf(t) == pointer && classOf(want) != pointer {
		return load(x, want)
	}
	return x
}

func init() {
	addPieces(map[string]string{
		// A pointer to a place k in the object or Array o, and to number i of a slice or an
		// array. There is one for each place, and o itself keeps it: a table on the side, which
		// is what a WeakMap is, takes longer the more there are. A copy of o takes the list of o
		// along, so that the list has to know whose it is.
		"$Ref":   `class $Ref{constructor(o,k){this.o=o;this.k=k}get $(){return this.o[this.k]}set $(v){this.o[this.k]=v}}`,
		"$refs":  `const $refs=Symbol()`,
		"$ref":   `const $ref=(o,k)=>{let m=o[$refs];m&&m.$===o||(m=o[$refs]={__proto__:null,$:o});return m[k]||=new $Ref(o,k)}`,
		"$spot":  `const $spot=(s,i)=>i>=0&&i<s.n?$ref(s.a,s.o+i):$range(i,s.n)`,
		"$aspot": `const $aspot=(a,i)=>i>=0&&i<a.length?$ref(a,i):$range(i,a.length)`,
		// A slice of an array.
		"$part":  `const $part=(a,i,j)=>$cut($list(a),i,j,0,"length")`,
		"$part3": `const $part3=(a,i,j,k)=>$cut3($list(a),i,j,k,0,"length")`,
		// An array with the elements of a slice.
		"$arrayOf": `const $arrayOf=(s,n,dup)=>s.n<n?$fault("cannot convert slice with length "+s.n+" to array or pointer to array with length "+n):$items(new $Slice(s.a,s.o,n,n),dup)`,
	})
}
