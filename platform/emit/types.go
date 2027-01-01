package emit

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"unicode/utf8"
)

// class says how values of a type are kept in JavaScript.
type class uint8

const (
	noClass   class = iota
	boolean         // true or false
	integer         // a number without a fraction, never -0
	floating        // a number
	imaginary       // a complex number, see complex.go
	text            // a string, see loose.go for one with bytes that are no letter
	object          // a struct: an object that belongs to one variable
	array           // [N]T: an Array that belongs to one variable
	slice           // []T: a $Slice, which shares its elements like in Go
	table           // map[K]V: a Map or null, see keys.go for the keys that JavaScript can't find
	pointer         // *T: null, a struct or an array itself, or an object that has another value in its property $, see pointers.go
	function        // a function or null
	channel         // chan T: null, or an object that everybody shares who has the channel, see channels.go
	dynamic         // an interface: null, or an object that has a value with its type, see interfaces.go
)

func classOf(t types.Type) class {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Basic:
		switch info := u.Info(); {
		case info&types.IsBoolean != 0:
			return boolean
		case info&types.IsInteger != 0:
			return integer
		case info&types.IsFloat != 0:
			return floating
		case info&types.IsComplex != 0:
			return imaginary
		case info&types.IsString != 0:
			return text
		}
	case *types.Struct:
		return object
	case *types.Array:
		return array
	case *types.Slice:
		return slice
	case *types.Map:
		if classOf(u.Key()) != noClass {
			return table
		}
	case *types.Pointer:
		return pointer
	case *types.Signature:
		return function
	case *types.Chan:
		return channel
	case *types.Interface:
		return dynamic
	}
	return noClass
}

// owned reports whether a value of type t is copied when it is assigned.
func owned(t types.Type) bool {
	c := classOf(t)
	return c == object || c == array
}

// intKind describes an integer type. Wide types have 64 bits. Not all of their
// values fit a number in JavaScript, see runtime.go.
type intKind struct {
	bits   int
	signed bool
}

func (k intKind) wide() bool { return k.bits == 64 }

func kindOf(t types.Type) intKind {
	switch types.Unalias(t).Underlying().(*types.Basic).Kind() {
	case types.Int8:
		return intKind{8, true}
	case types.Int16:
		return intKind{16, true}
	case types.Int32, types.UntypedRune:
		return intKind{32, true}
	case types.Uint8:
		return intKind{8, false}
	case types.Uint16:
		return intKind{16, false}
	case types.Uint32:
		return intKind{32, false}
	case types.Uint, types.Uint64, types.Uintptr:
		return intKind{64, false}
	}
	return intKind{64, true}
}

// intRange returns the smallest and the largest integer of a type.
func intRange(k intKind) (string, string) {
	low, high := int64(0), uint64(1)<<k.bits-1
	if k.signed {
		high >>= 1
		low = -int64(high) - 1
	}
	n := ""
	if k.wide() {
		n = "n"
	}
	return strconv.FormatInt(low, 10) + n, strconv.FormatUint(high, 10) + n
}

func isFloat32(t types.Type) bool {
	b, ok := types.Unalias(t).Underlying().(*types.Basic)
	return ok && b.Kind() == types.Float32
}

// typeName is the name of a type in messages.
func typeName(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Name() })
}

// described returns the name of t, or what page code can't use in it.
func (prog *Program) described(t types.Type) string {
	if bad := prog.badType(t); bad != "" {
		return bad
	}
	return typeName(t)
}

// badType names the part of t that page code can't use, or "" if all of it can
// be used.
func (prog *Program) badType(t types.Type) string {
	return prog.badTypeIn(t, map[types.Type]bool{})
}

func (prog *Program) badTypeIn(t types.Type, seen map[types.Type]bool) string {
	t = types.Unalias(prog.canon(t))
	if seen[t] {
		return ""
	}
	seen[t] = true
	switch classOf(t) {
	case noClass:
		switch u := t.Underlying().(type) {
		case *types.Map:
			return prog.badTypeIn(u.Key(), seen)
		case *types.Basic:
			if u.Kind() == types.UntypedNil {
				return ""
			}
		}
		return typeName(t)
	case object:
		if n, ok := t.(*types.Named); ok && prog.standard(n.Obj().Pkg()) {
			return "the standard library type " + typeName(t) + advice(n.Obj())
		}
		s := t.Underlying().(*types.Struct)
		for i := range s.NumFields() {
			if s.Field(i).Name() == "__proto__" {
				return "a field called __proto__, which every JavaScript object has already"
			}
			if bad := prog.badTypeIn(s.Field(i).Type(), seen); bad != "" {
				return bad
			}
		}
	case array:
		a := t.Underlying().(*types.Array)
		if a.Len() > 1.1e8 { // see $make
			return fmt.Sprintf("an array with %d elements, because a browser can't have such a long list", a.Len())
		}
		return prog.badTypeIn(a.Elem(), seen)
	case slice:
		return prog.badTypeIn(t.Underlying().(*types.Slice).Elem(), seen)
	case table:
		m := t.Underlying().(*types.Map)
		if bad := prog.badTypeIn(m.Key(), seen); bad != "" {
			return bad
		}
		return prog.badTypeIn(m.Elem(), seen)
	case pointer:
		return prog.badTypeIn(t.Underlying().(*types.Pointer).Elem(), seen)
	case channel:
		return prog.badTypeIn(t.Underlying().(*types.Chan).Elem(), seen)
	}
	return ""
}

// standard reports whether p is part of the standard library, which the translator
// only knows by its types.
func (prog *Program) standard(p *types.Package) bool { return prog.of[p] == nil }

// findShared marks the struct types whose values can be changed through more
// than one name: when the address of a variable, field or element is taken, or
// when a field of an element is assigned, or when JSON is read into it. Values of
// other struct types can be replaced instead of being changed in place. It does the
// same for array types that something points to, or a slice looks into. And it notes
// the places with other values that something points to, see pointers.go.
func (prog *Program) findShared(p *pkg) {
	var fill func(t types.Type)
	fill = func(t types.Type) {
		if n, ok := types.Unalias(t).(*types.Named); ok {
			n = prog.unique(n)
			if prog.filled[n] {
				return
			}
			prog.filled[n] = true
			if classOf(n) == object {
				prog.shared[n] = true
			}
		}
		switch u := types.Unalias(t).Underlying().(type) {
		case *types.Pointer:
			fill(u.Elem())
		case *types.Slice:
			fill(u.Elem())
		case *types.Array:
			fill(u.Elem())
		case *types.Map:
			fill(u.Elem())
		case *types.Struct:
			for f := range u.Fields() {
				fill(f.Type())
			}
		case *types.Interface: // JSON goes on in what a pointer leads to that is in it
			prog.fillAll = true
		}
	}
	// x.f can be in a struct that is embedded in x, and then that one counts, too.
	embedded := func(s *types.Selection) {
		for _, f := range between(s) {
			if n, ok := types.Unalias(f.Type()).(*types.Named); ok && classOf(n) == object {
				prog.shared[prog.unique(n)] = true
			}
		}
	}
	// mark does so for e and what it is a part of. If something points to e, arrays count.
	mark := func(e ast.Expr, pointed bool) {
		if pointed && !owned(p.info.TypeOf(e)) {
			prog.aim(p, e)
		}
		for {
			e = ast.Unparen(e)
			if n, ok := types.Unalias(p.info.TypeOf(e)).(*types.Named); ok && classOf(n) == object {
				prog.shared[prog.unique(n)] = true
			}
			if t := p.info.TypeOf(e); pointed && classOf(t) == array {
				prog.arrays[arrayKey(t)] = true
			}
			switch x := e.(type) {
			case *ast.SelectorExpr:
				s := p.info.Selections[x]
				if s == nil {
					return
				}
				embedded(s)
				if classOf(p.info.TypeOf(x.X)) == pointer {
					return
				}
				e = x.X
			case *ast.IndexExpr:
				if classOf(p.info.TypeOf(x.X)) != array {
					return
				}
				e = x.X
			default:
				return
			}
		}
	}
	changed := func(e ast.Expr) {
		// xs[i].f = v changes an element in place.
		for {
			e = ast.Unparen(e)
			switch x := e.(type) {
			case *ast.SelectorExpr:
				if p.info.Selections[x] == nil || classOf(p.info.TypeOf(x.X)) == pointer {
					return
				}
				if _, ok := ast.Unparen(x.X).(*ast.IndexExpr); ok {
					mark(x.X, false)
				}
				e = x.X
			case *ast.IndexExpr:
				e = x.X
			default:
				return
			}
		}
	}
	simple := map[ast.Expr]bool{} // see simpleAs
	called := map[*ast.Ident]bool{}
	for _, n := range p.code() {
		ast.Inspect(n, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.UnaryExpr:
				if x.Op == token.AND && !simple[x.X] {
					if _, ok := ast.Unparen(x.X).(*ast.CompositeLit); !ok {
						mark(x.X, true)
					}
				}
			case *ast.SliceExpr:
				if t := p.info.TypeOf(x.X); classOf(t) == array {
					mark(x.X, true)
					prog.sliced[shape(t.Underlying().(*types.Array).Elem())] = true
				} else if classOf(t) == pointer {
					prog.sliced[shape(pointee(t).Underlying().(*types.Array).Elem())] = true
				}
			case *ast.SelectorExpr:
				// x.M() with a pointer receiver takes the address of x, or of what is
				// embedded in it.
				if s := p.info.Selections[x]; s != nil && s.Kind() != types.FieldVal {
					recv := s.Obj().(*types.Func).Signature().Recv().Type()
					if classOf(recv) == pointer {
						embedded(s)
						if in := between(s); len(in) > 0 {
							switch f := in[len(in)-1]; {
							case classOf(f.Type()) == array:
								prog.arrays[arrayKey(f.Type())] = true
							case classOf(f.Type()) != object:
								prog.aimed[prog.field(f)] = true
							}
						}
						if t := p.info.TypeOf(x.X); classOf(t) != pointer {
							mark(x.X, true)
						}
					}
				}
			case *ast.CallExpr:
				if to := prog.simpleAs(p, x); to != nil {
					simple[to] = true
					changed(to)
				}
				if id := nameIn(x.Fun); id != nil && readsJSON(p.info.Uses[id]) {
					called[id] = true
					switch t := p.info.TypeOf(x.Args[len(x.Args)-1]).(type) {
					case *types.Tuple: // of a function with several results
						fill(t.At(t.Len() - 1).Type())
					default:
						fill(t)
					}
				}
			case *ast.Ident:
				if readsJSON(p.info.Uses[x]) && !called[x] {
					prog.fillAll = true
				}
			case *ast.AssignStmt:
				for _, l := range x.Lhs {
					changed(l)
				}
			case *ast.IncDecStmt:
				changed(x.X)
			case *ast.RangeStmt:
				if x.Tok == token.ASSIGN {
					changed(x.Key)
					if x.Value != nil {
						changed(x.Value)
					}
				}
			}
			return true
		})
	}
}

// readsJSON reports whether o is a function that reads JSON into what its last argument, a
// pointer, leads to. The method Decode of an interface can be the one of a json.Decoder.
func readsJSON(o types.Object) bool {
	fn, ok := o.(*types.Func)
	if !ok || fn.FullName() == "encoding/json.Unmarshal" || fn.FullName() == "(*encoding/json.Decoder).Decode" {
		return ok
	}
	sig := fn.Signature()
	return fn.Name() == "Decode" && sig.Recv() != nil && types.IsInterface(sig.Recv().Type()) && sig.Params().Len() == 1 && !sig.Variadic() &&
		types.Identical(sig.Params().At(0).Type(), types.Universe.Lookup("any").Type())
}

// fillPointed marks all types that a pointer in the code of p leads to, for JSON that can go on
// in any of them.
func (prog *Program) fillPointed(p *pkg) {
	seen := map[types.Type]bool{}
	var fill func(t types.Type)
	fill = func(t types.Type) {
		if t = types.Unalias(t); seen[t] {
			return
		}
		seen[t] = true
		if n, ok := t.(*types.Named); ok && classOf(n) == object {
			prog.shared[prog.unique(n)] = true
		}
		switch u := t.Underlying().(type) {
		case *types.Map:
			fill(u.Elem())
		case *types.Struct:
			for f := range u.Fields() {
				fill(f.Type())
			}
		case interface{ Elem() types.Type }:
			fill(u.Elem())
		}
	}
	for _, tv := range p.info.Types {
		if tv.Type != nil && !open(tv.Type) && classOf(tv.Type) == pointer {
			fill(tv.Type)
		}
	}
}

// lend notes that something may point to the field f if it is embedded and has methods that
// need a pointer to it. Code that calls one through an interface has nothing else that says
// so, see promoted.
func (prog *Program) lend(f *types.Var) {
	t := f.Type()
	if !f.Embedded() || types.NewMethodSet(types.NewPointer(t)).Len() <= types.NewMethodSet(t).Len() {
		return
	}
	switch classOf(t) {
	case object:
		if n, ok := types.Unalias(t).(*types.Named); ok {
			prog.shared[prog.unique(n)] = true
		}
	case array:
		prog.arrays[arrayKey(t)] = true
	default:
		prog.aimed[prog.field(f)] = true
	}
}

// arrayKey stands for an array type and all others that a pointer to it can be converted
// to.
func arrayKey(t types.Type) string { return shape(types.Unalias(t).Underlying()) }

// sharedStruct reports whether values of the struct type t have to be changed
// in place.
func (b *builder) sharedStruct(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || b.prog.shared[b.prog.unique(n)] {
		return true
	}
	p := b.prog.of[n.Obj().Pkg()]
	return p == nil || b.prog.lib[p.path] == p // nobody looked at the code of the library
}

// pointed reports whether something may point into a value of type t, so that
// assigning to a t has to change the existing value.
func (b *builder) pointed(t types.Type) bool {
	switch classOf(t) {
	case object:
		return b.sharedStruct(t)
	case array:
		return b.prog.arrays[arrayKey(t)] || b.pointed(types.Unalias(t).Underlying().(*types.Array).Elem())
	}
	return false
}

// setting returns a reference to a function (a, b) that copies the struct or
// array b into the existing a.
func (b *builder) setting(d *decl, t types.Type) string {
	if classOf(t) == object {
		return b.structHelper(d, t, "set")
	}
	key := "set " + b.typeKey(t)
	h := b.byKey[key]
	if h == nil {
		h = b.add(helperDecl, "array$set")
		b.byKey[key] = h
		elem := types.Unalias(t).Underlying().(*types.Array).Elem()
		one := "a[i]=" + b.given(h, elem, "b[i]")
		if b.pointed(elem) {
			one = b.setting(h, elem) + "(a[i],b[i])"
		}
		h.code = "function " + b.ref(h, h) + "(a,b){for(let i=a.length&b.length;i--;)" + one + "}"
	}
	return b.ref(d, h)
}

// structName gives a readable name for the helpers of a struct type.
func structName(t types.Type) string {
	if n, ok := types.Unalias(t).(*types.Named); ok {
		if p := n.Obj().Pkg(); p != nil {
			return p.Name() + "$" + n.Obj().Name()
		}
		return n.Obj().Name()
	}
	return "struct"
}

// zero returns the zero value of a type.
func (b *builder) zero(d *decl, t types.Type) string {
	switch classOf(t) {
	case boolean:
		return "false"
	case integer, floating:
		return "0"
	case imaginary:
		return b.use(d, "$complex") + "(0,0)"
	case text:
		return `""`
	case slice:
		return b.use(d, "$nil")
	case object:
		return b.structHelper(d, t, "zero") + "()"
	case array:
		a := types.Unalias(t).Underlying().(*types.Array)
		if owned(a.Elem()) {
			return fmt.Sprintf("%s(%d,()=>%s)", b.use(d, "$fill"), a.Len(), b.zero(d, a.Elem()))
		}
		return fmt.Sprintf("Array(%d).fill(%s)", a.Len(), b.zero(d, a.Elem()))
	}
	return "null"
}

// copying returns code that copies the value in the expression v. If nobody can tell a copy
// from v, it is v, but fails for a nil pointer.
func (b *builder) copying(d *decl, t types.Type, v string) string {
	switch classOf(t) {
	case object:
		if b.prog.still(t) {
			return b.use(d, "$there") + "(" + v + ")"
		}
		return b.structHelper(d, t, "copy") + "(" + v + ")"
	case array:
		elem := types.Unalias(t).Underlying().(*types.Array).Elem()
		if owned(elem) && !b.prog.still(elem) {
			return v + ".map(x=>" + b.copying(d, elem, "x") + ")"
		}
		return v + ".slice()"
	}
	return v
}

// comparing returns code that compares two values with ==, or "" if the type
// can't be compared in page code.
func (b *builder) comparing(d *decl, t types.Type, x, y string) string {
	switch classOf(t) {
	case boolean, integer, floating, text, pointer, channel:
		return x + "===" + y
	case imaginary:
		return b.use(d, "$csame") + "(" + x + "," + y + ")"
	case dynamic:
		return b.use(d, "$same") + "(" + x + "," + y + ")"
	case object:
		return b.structHelper(d, t, "equal") + "(" + x + "," + y + ")"
	case array:
		elem := types.Unalias(t).Underlying().(*types.Array).Elem()
		key := "equal " + b.typeKey(t.Underlying())
		h := b.byKey[key]
		if h == nil {
			h = b.add(helperDecl, "array$equal")
			b.byKey[key] = h
			h.code = "function " + b.ref(h, h) + "(a,b){return a.every((x,i)=>" + b.comparing(h, elem, "x", "b[i]") + ")}"
			if types.Unalias(t).Underlying().(*types.Array).Len() == 0 {
				h.code = "function " + b.ref(h, h) + "(a,b){return a.$,b.$,true}"
			}
		}
		return b.ref(d, h) + "(" + x + "," + y + ")"
	}
	return ""
}

// structHelper returns a reference to a function that works on values of the
// struct type t: zero, copy, equal, or set, which copies into an existing one.
func (b *builder) structHelper(user *decl, t types.Type, what string) string {
	t = b.prog.canon(t)
	s := types.Unalias(t).Underlying().(*types.Struct)
	key := what + " " + b.typeKey(s)
	if what == "set" || what == "zero" {
		// The key has to tell apart types that differ in what is shared.
		key += " " + b.typeKey(t)
	}
	d := b.byKey[key]
	if d == nil {
		d = b.add(helperDecl, structName(t)+"$"+what)
		b.byKey[key] = d
		var parts []string
		first := "$" // a field, if there is one: reading it fails on a nil pointer
		for i := range s.NumFields() {
			f := s.Field(i)
			name := f.Name()
			if name == "_" {
				continue
			}
			if first == "$" {
				first = name
			}
			switch what {
			case "zero":
				parts = append(parts, name+":"+b.zero(d, f.Type()))
			case "copy":
				if owned(f.Type()) && !b.prog.still(f.Type()) {
					parts = append(parts, name+":"+b.copying(d, f.Type(), "o."+name))
				}
			case "equal":
				parts = append(parts, b.comparing(d, f.Type(), "a."+name, "b."+name))
			case "set":
				if b.pointed(f.Type()) {
					parts = append(parts, b.setting(d, f.Type())+"(a."+name+",b."+name+")")
				} else {
					parts = append(parts, "a."+name+"="+b.given(d, f.Type(), "b."+name))
				}
			}
		}
		self := b.ref(d, d)
		switch what {
		case "zero":
			d.code = "function " + self + "(){return{" + strings.Join(parts, ",") + "}}"
		case "copy":
			if first == "$" {
				d.code = "function " + self + "(o){return o.$,{}}"
				break
			}
			if len(parts) == 0 {
				parts = []string{first + ":o." + first}
			}
			d.code = "function " + self + "(o){return{...o," + strings.Join(parts, ",") + "}}"
		case "equal":
			if len(parts) == 0 {
				parts = []string{"(a.$,b.$,true)"}
			}
			d.code = "function " + self + "(a,b){return " + strings.Join(parts, "&&") + "}"
		case "set":
			if len(parts) == 0 {
				parts = []string{"a.$,b.$"}
			}
			d.code = "function " + self + "(a,b){" + strings.Join(parts, ";") + "}"
		}
	}
	return b.ref(user, d)
}

// quote writes s as a JavaScript string. For bytes that are no letter, see loose.go.
func quote(s string) string {
	double, single := strings.Count(s, `"`), strings.Count(s, "'")
	q := byte('"')
	if double > single {
		q = '\''
	}
	var b strings.Builder
	b.WriteByte(q)
	for i, r := range s {
		if r == utf8.RuneError && !strings.HasPrefix(s[i:], "\ufffd") {
			fmt.Fprintf(&b, `\udc%02x`, s[i])
			continue
		}
		switch {
		case r == rune(q) || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r == '\u2028' || r == '\u2029' || r == '\ufeff':
			fmt.Fprintf(&b, `\u%04x`, r)
		case r > 0xffff:
			// Old versions of Firefox count it as one character and other browsers as two.
			// Then the columns after it would lead to the wrong line of Go.
			fmt.Fprintf(&b, `\u{%x}`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte(q)
	return b.String()
}

// number writes a floating-point constant.
func number(v float64) string {
	s := strconv.FormatFloat(v, 'g', -1, 64)
	s = strings.Replace(s, "e+0", "e", 1)
	s = strings.Replace(s, "e+", "e", 1)
	s = strings.Replace(s, "e-0", "e-", 1)
	if strings.HasPrefix(s, "0.") {
		s = s[1:]
	}
	return s
}
