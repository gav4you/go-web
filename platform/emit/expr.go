package emit

import (
	"encoding/json"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
)

// The precedence levels of JavaScript that are needed to leave out brackets.
const (
	precAssign  = 2
	precCond    = 3
	precOr      = 4
	precAnd     = 5
	precBitOr   = 6
	precBitXor  = 7
	precBitAnd  = 8
	precEqual   = 9
	precCompare = 10
	precShift   = 11
	precAdd     = 12
	precMul     = 13
	precUnary   = 15
	precCall    = 20
)

// js is a JavaScript expression and how tightly its outermost operator binds.
type js struct {
	s    string
	prec int
}

func call(s string) js { return js{s, precCall} }

// at returns the expression for a place that needs at least this precedence.
func (e js) at(prec int) string {
	if e.prec < prec {
		return "(" + e.s + ")"
	}
	return e.s
}

func binary(x js, op string, prec int, y js) js {
	l, r := x.at(prec), y.at(prec+1)
	if (op == "+" || op == "-") && strings.HasPrefix(bare(r), op) {
		r = " " + r
	}
	return js{l + op + r, prec}
}

// fn translates the body of one function.
type fn struct {
	b        *builder
	p        *pkg
	d        *decl
	names    map[types.Object]string
	taken    map[string]bool
	next     int
	out      strings.Builder
	indent   int
	sigs     []*types.Signature  // the functions around the current code, innermost last
	starts   []token.Pos         // where they begin, and the bodies of loops over functions, too, see outer
	direct   *ast.FuncLit        // is called where it stands
	called   *ast.FuncLit        // has only one call, which is direct, or that of a go or defer
	flows    []flow              // the functions around the current code, and bodies of loops over functions, see pause.go
	around   []*frame            // the loops and switches around it, and nil where a function begins
	named    [][]*types.Var      // their named results
	closures bool                // there is a function literal
	lent     map[*types.Var]bool // variables whose struct still belongs to a list or map
	kept     map[ast.Expr]string // expressions that were evaluated before their turn
	copied   map[ast.Expr]bool   // those of them whose struct or array is a copy
	entries  map[ast.Expr]string // entries of maps that are there before their value, see insert
	looks    map[string]string   // numbers for the texts that are looked into, see look
	at       token.Pos           // the code that is being translated, see from
	unused   ast.Expr            // a call whose results nobody needs
	first    []string            // what the parameters need at the beginning of a body, see param
	ends     []ending            // what the functions around the current code need for defer and recover
	raws     map[string]raw      // the integers that wrap has brought into the range of their type, see sums.go
	spares   [][]string          // the variables for a moment that the functions around the current code have, see spare
	begins   []int               // where the bodies of these functions begin in out
	whole    bool                // the code around has asked already whether all numbers are small, see together
	shared   map[*types.Var]bool // variables that something else than their name can lead to, see exposed
	code     []body              // the start-up code that is being translated, or nil for all of d
	heads    []ast.Expr          // the keys of kept that ahead added, see inTurn
	waiting  []ast.Expr          // the keys of kept in their order, see complete
	asked    map[ast.Expr]bool   // those of them that someone has asked for
	did      map[ast.Expr]bool   // the calls and function literals that are translated, see once
	logs     map[ast.Expr]string // where a call of package log stands, see logging
}

func newFn(b *builder, p *pkg, d *decl) *fn {
	return &fn{b: b, p: p, d: d, names: map[types.Object]string{}, taken: map[string]bool{}, lent: map[*types.Var]bool{}, kept: map[ast.Expr]string{}, copied: map[ast.Expr]bool{}, entries: map[ast.Expr]string{}, asked: map[ast.Expr]bool{}, did: map[ast.Expr]bool{}, looks: map[string]string{}, raws: map[string]raw{}}
}

func (f *fn) unsupported(n ast.Node, format string, args ...any) js {
	f.b.fail(n.Pos(), "page code can't use "+format, args...)
	return js{"null", precCall}
}

// refuse reports what page code can't use in e, or n if there is nothing.
func (f *fn) refuse(e ast.Expr, n ast.Node, format string, args ...any) js {
	said := len(f.b.errs)
	if f.expr(e); len(f.b.errs) == said {
		return f.unsupported(n, format, args...)
	}
	return js{"null", precCall}
}

func (f *fn) use(name string) string {
	if name == "" {
		return ""
	}
	return f.b.use(f.d, name)
}

func (f *fn) ref(d *decl) string {
	n := f.loops()
	if d == f.d {
		n++ // it calls itself
	}
	f.d.loops[d] = max(f.d.loops[d], n)
	return f.b.ref(f.d, d)
}

func (f *fn) typeOf(e ast.Expr) types.Type { return f.p.info.TypeOf(e) }

// reserved holds the names that JavaScript keeps for itself and the browser's
// own names that translated code uses.
var reserved = map[string]bool{}

func init() {
	for _, n := range strings.Fields(`do if in of as is let new try var for get set
		await async break case catch class const continue debugger default delete else
		enum export extends false finally function implements import instanceof
		interface null package private protected public return static super switch
		this throw true typeof void while with yield arguments eval undefined NaN
		Infinity Array BigInt Error JSON Map Math Number Object RegExp String Symbol
		TextDecoder TextEncoder Uint8Array console`) {
		reserved[n] = true
	}
}

// short returns the nth short name.
func short(n int, letters string) string {
	s := ""
	for {
		s = string(letters[n%len(letters)]) + s
		n = n/len(letters) - 1
		if n < 0 {
			return s
		}
	}
}

const lowercase = "abcdefghijklmnopqrstuvwxyz"

// temp returns a new local name.
func (f *fn) temp() string {
	for {
		n := short(f.next, lowercase)
		if f.b.readable {
			n = "t" + strconv.Itoa(f.next+1)
		}
		f.next++
		if !reserved[n] && !f.taken[n] {
			f.taken[n] = true
			return n
		}
	}
}

// local returns the code for the value of a local variable, also to change it.
func (f *fn) local(v *types.Var) string {
	if f.b.prog.boxed(v) {
		return f.name(v) + ".$"
	}
	return f.name(v)
}

// name returns the name of a local variable or a label. No two of a function share a
// name, so the code needs no extra scopes.
func (f *fn) name(o types.Object) string {
	n := f.names[o]
	if n != "" {
		return n
	}
	if f.b.readable {
		n = o.Name()
		for i := 2; reserved[n] || f.taken[n]; i++ {
			n = o.Name() + strconv.Itoa(i)
		}
		f.taken[n] = true
	} else {
		n = f.temp()
	}
	f.names[o] = n
	return n
}

// constant writes a constant of type t.
func (f *fn) constant(e ast.Expr, v constant.Value, t types.Type) js {
	switch classOf(t) {
	case boolean:
		return call(strconv.FormatBool(constant.BoolVal(v)))
	case text:
		return f.quoted(constant.StringVal(v))
	case integer:
		code := constant.ToInt(v).ExactString()
		const most = 1<<53 - 1
		if n, exact := constant.Int64Val(constant.ToInt(v)); !exact || n > most || n < -most {
			code += "n" // a BigInt, see runtime.go
		}
		if code[0] == '-' {
			return js{code, precUnary}
		}
		return call(code)
	case floating:
		x, _ := constant.Float64Val(constant.ToFloat(v))
		if isFloat32(t) {
			y, _ := constant.Float32Val(constant.ToFloat(v))
			x = float64(y)
		}
		if math.IsInf(x, 0) {
			return f.unsupported(e, "the constant %s", v)
		}
		if x < 0 {
			return js{number(x), precUnary}
		}
		return call(number(x))
	case imaginary:
		part := func(v constant.Value) string { return f.constant(e, v, halfOf(t)).at(precAssign) }
		return call(f.use("$complex") + "(" + part(constant.Real(v)) + "," + part(constant.Imag(v)) + ")")
	}
	return f.unsupported(e, "a constant of type %s", typeName(t))
}

// value translates e for a place of type t, where the result belongs to that
// place: structs and arrays that already belong to another variable are copied.
func (f *fn) value(e ast.Expr, t types.Type) string { return f.valueJS(e, t).at(precAssign) }

func (f *fn) valueJS(e ast.Expr, t types.Type) js {
	tv := f.p.info.Types[e]
	if classOf(t) == dynamic {
		return f.boxed(e, true)
	}
	if tv.IsNil() {
		if classOf(t) == noClass {
			return f.unsupported(e, "nil as a %s", typeName(t))
		}
		return call(f.b.zero(f.d, t))
	}
	if tv.Value != nil {
		if classOf(t) == noClass {
			return f.unsupported(e, "a constant as %s", typeName(t))
		}
		return f.constant(e, tv.Value, t)
	}
	if classOf(t) == noClass {
		return f.unsupported(e, "%s", f.b.prog.badType(t))
	}
	if owned(t) && !f.fresh(e) && (!f.b.prog.still(t) || f.throughPointer(e)) {
		return f.from(spot(e), func() js { return call(f.b.copying(f.d, t, f.expr(e).at(precCall))) })
	}
	return f.expr(e)
}

// fresh reports whether the struct or array that e gives belongs to nobody yet.
func (f *fn) fresh(e ast.Expr) bool {
	if f.copied[e] {
		return true
	}
	switch x := e.(type) {
	case *ast.ParenExpr:
		return f.fresh(x.X)
	case *ast.CompositeLit:
		return true
	case *ast.CallExpr:
		if f.p.info.Types[x.Fun].IsType() {
			return f.fresh(x.Args[0]) || classOf(f.typeOf(x.Args[0])) == slice
		}
		return true
	case *ast.StarExpr:
		return f.nothing(x) != nil
	}
	return false
}

// nothing returns T if x is *new(T), as generic code writes the zero value of a type.
func (f *fn) nothing(x *ast.StarExpr) types.Type {
	if c, ok := ast.Unparen(x.X).(*ast.CallExpr); ok && f.p.info.Types[c.Fun].IsBuiltin() && f.p.info.Types[c.Args[0]].IsType() {
		return f.typeOf(x) // no other one gives a pointer to a type
	}
	return nil
}

// inner returns e without the brackets around it, for those who translate it in a shorter
// way together with what it is for. It is nil if the value of e has a name already: then
// what e is made of can be different by now.
func (f *fn) inner(e ast.Expr) ast.Expr {
	for {
		if f.kept[e] != "" {
			return nil
		}
		x, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = x.X
	}
}

// expr translates e. The result may still belong to another variable.
func (f *fn) expr(e ast.Expr) js {
	if tv := f.p.info.Types[e]; tv.Value != nil {
		return f.constant(e, tv.Value, tv.Type)
	}
	if name := f.keptName(e); name != "" {
		return call(name)
	}
	f.b.now = e.Pos()
	switch x := e.(type) {
	case *ast.ParenExpr:
		return f.expr(x.X)
	case *ast.Ident:
		return f.ident(x, f.p.info.Uses[x])
	}
	return f.from(spot(e), func() js { return f.operation(e) })
}

// operation translates an expression that does something.
func (f *fn) operation(e ast.Expr) js {
	switch x := e.(type) {
	case *ast.CompositeLit:
		return f.composite(x, f.typeOf(x))
	case *ast.FuncLit:
		return f.literal(x)
	case *ast.SelectorExpr:
		return f.selector(x)
	case *ast.IndexExpr:
		return f.index(x)
	case *ast.SliceExpr:
		return f.slicing(x)
	case *ast.StarExpr:
		if t := f.nothing(x); t != nil {
			return call(f.b.zero(f.d, t))
		}
		return load(f.expr(x.X), f.typeOf(x))
	case *ast.UnaryExpr:
		return f.unary(x)
	case *ast.BinaryExpr:
		return f.binary(x)
	case *ast.CallExpr:
		return f.call(x)
	case *ast.TypeAssertExpr:
		return f.assertion(x)
	}
	return f.unsupported(e, "this expression (%T)", e)
}

func (f *fn) ident(x *ast.Ident, o types.Object) js {
	switch o := o.(type) {
	case *types.Var:
		if v := f.b.prog.values[o]; v != nil {
			return f.constant(x, v, o.Type())
		}
		if o.Pkg() != nil && o.Parent() == o.Pkg().Scope() {
			if own, ok := f.b.prog.ours(o).(*types.Var); ok {
				o = own
			}
			if f.b.prog.standard(o.Pkg()) {
				return f.unsupported(x, "the variable %s.%s%s", o.Pkg().Name(), o.Name(), hintFor(o))
			}
			code := call(f.ref(f.b.variable(o)))
			if f.b.prog.boxed(o) {
				code = load(code, o.Type())
			}
			return code
		}
		return f.got(o)
	case *types.Func:
		return f.funcValue(x, o)
	}
	return f.unsupported(x, "%s here", x.Name)
}

// funcValue translates the name of a function that is not called on the spot.
func (f *fn) funcValue(x ast.Expr, o *types.Func) js {
	own := f.b.prog.callee(f.p, x)
	if own == nil {
		return f.standardValue(x, o)
	}
	f.replacer(o, nil)
	fun, to := f.refTo(own)
	f.b.follow(valueOf(f.typeOf(x)), to)
	return fun
}

func (f *fn) composite(x *ast.CompositeLit, t types.Type) js {
	if p, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
		return put(f.composite(x, p.Elem()).at(precAssign), p.Elem()) // &T left out inside another literal
	}
	if bad := f.b.prog.badType(t); bad != "" {
		return f.unsupported(x, "%s", bad)
	}
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Struct:
		own := types.Unalias(f.b.prog.canon(t)).Underlying().(*types.Struct)
		if slices.ContainsFunc(x.Elts, func(el ast.Expr) bool {
			kv, ok := el.(*ast.KeyValueExpr)
			return ok && fieldIndex(u, kv.Key.(*ast.Ident).Name) < 0
		}) {
			return f.inside(x, t)
		}
		set := map[string]string{}
		var order []string
		for i, el := range x.Elts {
			var field *types.Var
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				field = f.p.info.Uses[kv.Key.(*ast.Ident)].(*types.Var)
				el = kv.Value
			} else {
				field = u.Field(i)
			}
			if field.Name() == "_" {
				if !f.fixed(el) {
					return f.unsupported(el, "a value for a field called _ that is not a constant")
				}
				continue
			}
			if fieldIndex(own, field.Name()) < 0 {
				return f.unsupported(el, "the field %s of %s", field.Name(), typeName(t))
			}
			set[field.Name()] = f.value(el, field.Type())
			order = append(order, field.Name())
		}
		u = own
		// Fields keep the order of the type, so that a printed value looks the
		// same as in Go. Values are evaluated in the order of the source.
		inOrder, last := true, -1
		for _, name := range order {
			i := fieldIndex(u, name)
			inOrder = inOrder && i > last
			last = i
		}
		if inOrder && 2*len(order) >= u.NumFields() {
			var parts []string
			for i := range u.NumFields() {
				name := u.Field(i).Name()
				if name == "_" {
					continue
				}
				v, ok := set[name]
				if !ok {
					v = f.b.zero(f.d, u.Field(i).Type())
				}
				parts = append(parts, name+":"+v)
			}
			return call("{" + strings.Join(parts, ",") + "}")
		}
		if len(order) == 0 {
			return call(f.b.zero(f.d, t))
		}
		parts := []string{"..." + f.b.zero(f.d, t)}
		for _, name := range order {
			parts = append(parts, name+":"+set[name])
		}
		return call("{" + strings.Join(parts, ",") + "}")
	case *types.Slice:
		return call(f.use("$list") + "(" + f.elements(x, u.Elem(), -1) + ")")
	case *types.Array:
		return call(f.elements(x, u.Elem(), int(u.Len())))
	case *types.Map:
		// A key that is not constant may be there twice. Go leaves open which one
		// wins, and its compiler lets the later one, but starts with the constants, see static.
		var parts, later []string
		begin, end := "[", "]"
		if slices.ContainsFunc(x.Elts, func(el ast.Expr) bool { return f.risky(el.(*ast.KeyValueExpr).Key) }) {
			begin, end = ".set(", ")" // it can fail between two entries
		}
		for _, el := range x.Elts {
			kv := el.(*ast.KeyValueExpr)
			part := begin + f.element(kv.Key, u.Key()) + "," + f.element(kv.Value, u.Elem()) + end
			if f.static(kv.Key, u.Key()) && f.static(kv.Value, u.Elem()) {
				parts = append(parts, part)
			} else {
				later = append(later, part)
			}
		}
		parts = append(parts, later...)
		if len(parts) == 0 {
			return call(f.b.newMap(f.d, t, ""))
		} else if end == ")" {
			if m := ""; len(parts) > 500 { // Chrome runs out of stack for some thousands in a chain
				m = f.temp()
				return f.apply(m, "("+m+strings.Join(parts, ","+m)+","+m+")", f.b.newMap(f.d, t, ""))
			}
			return call(f.b.newMap(f.d, t, "") + strings.Join(parts, ""))
		}
		return call(f.b.newMap(f.d, t, "["+strings.Join(parts, ",")+"]"))
	}
	return f.unsupported(x, "a literal of type %s", typeName(t))
}

// inside translates the literal of a struct that gives values to fields of structs that
// are embedded in it, as Go 1.27 allows: Line{name: "a"} for Line{Object: Object{name: "a"}}.
func (f *fn) inside(x *ast.CompositeLit, t types.Type) js {
	type place struct {
		t      types.Type
		value  string
		fields map[string]*place
	}
	top := &place{t: t}
	var names, values []string // unless they are constants, for the order of the source
	for _, el := range x.Elts {
		kv := el.(*ast.KeyValueExpr)
		_, path, _ := types.LookupFieldOrMethod(t, false, f.p.types, kv.Key.(*ast.Ident).Name)
		at := top
		for _, i := range path {
			field := types.Unalias(at.t).Underlying().(*types.Struct).Field(i)
			if own, ok := types.Unalias(f.b.prog.canon(at.t)).Underlying().(*types.Struct); !ok || fieldIndex(own, field.Name()) < 0 {
				return f.unsupported(el, "the field %s of %s", field.Name(), typeName(at.t))
			}
			if at.fields == nil {
				at.fields = map[string]*place{}
			}
			if at.fields[field.Name()] == nil {
				at.fields[field.Name()] = &place{t: field.Type()}
			}
			at = at.fields[field.Name()]
		}
		if bad := f.b.prog.badType(at.t); bad != "" {
			return f.unsupported(el, "%s", bad)
		}
		at.value = f.value(kv.Value, at.t)
		if !f.fixed(kv.Value) {
			name := "$" + strconv.Itoa(len(names))
			names, values = append(names, name), append(values, at.value)
			at.value = name
		}
	}
	var write func(p *place) string
	write = func(p *place) string {
		if p.fields == nil {
			return p.value
		}
		u := types.Unalias(f.b.prog.canon(p.t)).Underlying().(*types.Struct)
		var parts []string
		for i := range u.NumFields() {
			if v := p.fields[u.Field(i).Name()]; v != nil {
				parts = append(parts, u.Field(i).Name()+":"+write(v))
			}
		}
		if len(parts) < u.NumFields() {
			parts = append([]string{"..." + f.b.zero(f.d, p.t)}, parts...)
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	code := write(top)
	if len(names) == 0 {
		return call(code)
	}
	return call("((" + strings.Join(names, ",") + ")=>(" + code + "))(" + strings.Join(values, ",") + ")")
}

// fixed reports whether an expression is made of constants, as a struct or an
// array can be.
func (f *fn) fixed(e ast.Expr) bool {
	e = ast.Unparen(e)
	if tv := f.p.info.Types[e]; tv.Value != nil || tv.IsNil() {
		return true
	}
	x, ok := e.(*ast.CompositeLit)
	if !ok {
		return false
	}
	switch classOf(f.typeOf(x)) {
	case object, array:
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				el = kv.Value
			}
			if !f.fixed(el) {
				return false
			}
		}
		return true
	}
	return false
}

// static reports whether a part of an entry in the literal of a map, which goes to a place of type t,
// is a constant for Go's compiler, too: what becomes an interface isn't, except for nil.
func (f *fn) static(e ast.Expr, t types.Type) bool {
	if f.p.info.Types[e].IsNil() {
		return true
	}
	if !f.fixed(e) || classOf(t) == dynamic {
		return false
	}
	x, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		return true
	}
	for i, el := range x.Elts {
		var part types.Type
		kv, named := el.(*ast.KeyValueExpr)
		if named {
			el = kv.Value
		}
		switch u := types.Unalias(t).Underlying().(type) {
		case *types.Array:
			part = u.Elem()
		case *types.Struct:
			if named {
				part = f.typeOf(kv.Key) // of a field, perhaps of one in something embedded
			} else {
				part = u.Field(i).Type()
			}
		}
		if !f.static(el, part) {
			return false
		}
	}
	return true
}

func fieldIndex(s *types.Struct, name string) int {
	for i := range s.NumFields() {
		if s.Field(i).Name() == name {
			return i
		}
	}
	return -1
}

// element translates an element of a literal, whose type may be left out.
func (f *fn) element(e ast.Expr, t types.Type) string {
	if lit, ok := e.(*ast.CompositeLit); ok && lit.Type == nil && f.kept[e] == "" {
		return f.composite(lit, t).at(precAssign)
	}
	return f.value(e, t)
}

// elements translates the elements of a slice or array literal to an Array.
func (f *fn) elements(x *ast.CompositeLit, elem types.Type, size int) string {
	var list []string
	var places []int // where the elements go, in the order of the source
	at, calls := 0, 0
	for _, el := range x.Elts {
		if kv, ok := el.(*ast.KeyValueExpr); ok {
			n, _ := constant.Int64Val(constant.ToInt(f.p.info.Types[kv.Key].Value))
			at = int(n)
			el = kv.Value
			const most = 1 << 16
			if at > most {
				f.unsupported(kv, "a literal with more than %d elements left out", most)
				return "[]"
			}
		}
		for len(list) <= at {
			list = append(list, "")
		}
		list[at] = f.element(el, elem)
		places = append(places, at)
		if f.acting(el) {
			calls++
		}
		at++
	}
	// Go evaluates them in the order of the source, whatever the indexes say. One call is
	// enough, because it can change what the others read.
	var names, values []string
	if calls > 0 && !slices.IsSorted(places) {
		for _, at := range places {
			names = append(names, f.temp())
			values = append(values, list[at])
			list[at] = names[len(names)-1]
		}
	}
	if size > len(list)+8 && len(list) == 0 {
		return f.b.zero(f.d, types.NewArray(elem, int64(size)))
	}
	for len(list) < size {
		list = append(list, "")
	}
	for i, s := range list {
		if s == "" {
			list[i] = f.b.zero(f.d, elem)
		}
	}
	code := "[" + strings.Join(list, ",") + "]"
	if names != nil {
		code = f.own("(("+strings.Join(names, ",")+")=>") + code + f.own(")(") + strings.Join(values, ",") + ")"
	}
	return code
}

func (f *fn) literal(x *ast.FuncLit) js {
	f.once(x)
	sig := f.typeOf(x).(*types.Signature)
	f.closures = true
	if f.called == x {
		f.called = nil
	} else {
		f.b.follow(valueOf(sig), x)
	}
	outer := f.out.String()
	f.out.Reset()
	f.flows = append(f.flows, x)
	params := f.enter(sig, x.Type, x.Body)
	if f.direct == x {
		f.starts[len(f.starts)-1] = token.NoPos
	}
	f.block(x.Body.List)
	f.leave()
	f.flows = f.flows[:len(f.flows)-1]
	body := "{" + f.out.String() + f.margin() + "}"
	f.out.Reset()
	f.out.WriteString(outer)
	if f.b.pauses(x) {
		return call("function*(" + params + ")" + generator(body) + f.here())
	}
	return js{"(" + params + ")=>" + body + f.here(), precAssign}
}

func (f *fn) selector(x *ast.SelectorExpr) js {
	s := f.p.info.Selections[x]
	if s == nil {
		return f.ident(x.Sel, f.p.info.Uses[x.Sel])
	}
	switch s.Kind() {
	case types.FieldVal:
		in, name := f.field(x, s)
		if name == "" {
			return in
		}
		return f.readAs(call(in.at(precCall)+"."+name), f.typeOf(x))
	case types.MethodVal:
		// The receiver is evaluated once, when the method value is made. Each call gets
		// a copy of its own.
		if through(f.p, x) != nil {
			return f.dynamicValue(x, s)
		}
		m := f.b.prog.callee(f.p, x)
		if m == nil {
			return f.unsupported(x, "the method %s as a value", x.Sel.Name)
		}
		f.asks(m, nil)
		f.b.follow(valueOf(f.typeOf(x)), m)
		r, recv := call("r"), ""
		if f.b.prog.late[x] {
			recv = f.expr(x.X).at(precAssign)
			r = f.b.bearer(f.d, f.b.held(f.d, r, s), s)
		} else {
			recv = f.receiver(x, s)
		}
		copied := f.b.copying(f.d, s.Obj().(*types.Func).Signature().Recv().Type(), r.at(precCall))
		return call("(r=>(...a)=>" + f.own(f.ref(f.b.function(m))+"("+copied+",...a)") + ")(" + recv + ")")
	}
	if through(f.p, x) != nil {
		return f.dynamicValue(x, s)
	}
	m := f.b.prog.callee(f.p, x)
	if m == nil {
		return f.unsupported(x, "the method %s as a value", x.Sel.Name)
	}
	f.asks(m, nil)
	f.b.follow(valueOf(f.typeOf(x)), m)
	// T.m gets the receiver as its first argument. The method may belong to a struct
	// that is embedded in it, and one with a value receiver needs a copy of what a
	// pointer points to.
	want := s.Obj().(*types.Func).Signature().Recv().Type()
	if len(s.Index()) == 1 && (classOf(s.Recv()) != pointer || classOf(want) == pointer) {
		return call(f.ref(f.b.function(m)))
	}
	r := f.b.bearer(f.d, f.b.held(f.d, call("r"), s), s)
	recv := r.at(precAssign)
	if owned(want) {
		recv = f.b.copying(f.d, want, r.at(precCall))
	}
	return js{"(r,...a)=>" + f.own(f.ref(f.b.function(m))+"("+recv+",...a)"), precAssign}
}

// field gives the struct that has the field x.f, which can be one inside of x, and the
// name of the field. The name is "" if page code can't use it.
func (f *fn) field(x *ast.SelectorExpr, s *types.Selection) (in js, name string) {
	code := f.expr(x.X)
	t := s.Recv()
	for _, i := range s.Index() {
		if p, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
			t = p.Elem()
		}
		st, ok := types.Unalias(t).Underlying().(*types.Struct)
		if !ok {
			return f.unsupported(x, "this field"), ""
		}
		if n, ok := types.Unalias(f.b.prog.canon(t)).(*types.Named); ok && f.b.prog.standard(n.Obj().Pkg()) {
			return f.unsupported(x, "the standard library type %s", typeName(t)), ""
		} else if ok && fieldIndex(n.Underlying().(*types.Struct), st.Field(i).Name()) < 0 {
			return f.unsupported(x, "the field %s of %s", st.Field(i).Name(), typeName(t)), ""
		}
		if name != "" {
			code = call(code.at(precCall) + "." + name)
		}
		name = st.Field(i).Name()
		t = st.Field(i).Type()
	}
	return code, name
}

// receiver translates x in the method call x.m().
func (f *fn) receiver(x *ast.SelectorExpr, s *types.Selection) string {
	if name := f.keptName(x); name != "" {
		return name
	}
	want := s.Obj().(*types.Func).Signature().Recv().Type()
	own := len(s.Index()) == 1 // and not of something that is embedded in x
	if own && classOf(want) == pointer && classOf(s.Recv()) != pointer {
		return f.address(x.X).at(precAssign)
	}
	code := f.expr(x.X)
	if f.b.prog.late[x] {
		code = f.b.held(f.d, code, s)
	}
	code = f.b.bearer(f.d, code, s)
	if !owned(want) || own && classOf(s.Recv()) != pointer && (f.fresh(x.X) || f.b.prog.still(want) && !f.throughPointer(x.X)) {
		return code.at(precAssign)
	}
	return f.b.copying(f.d, want, code.at(precCall))
}

func (f *fn) index(x *ast.IndexExpr) js { return f.readAs(f.elementAt(x), f.typeOf(x)) }

func (f *fn) elementAt(x *ast.IndexExpr) js {
	t := f.typeOf(x.X)
	switch classOf(t) {
	case slice:
		if o, ok := f.slot(x, ""); ok {
			return call("(" + o.first + o.ask + "?" + o.quick + ":" + f.accessor("$at", t) + "(" + o.args + "))")
		}
		return call(f.accessor("$at", t) + "(" + f.expr(x.X).at(precAssign) + "," + f.expr(x.Index).at(precAssign) + ")")
	case array, pointer: // to an array
		if f.reaches(x) {
			return call(f.array(x).at(precCall) + "[" + f.expr(x.Index).s + "]")
		}
		if o, ok := f.slot(x, ""); ok {
			return call("(" + o.first + o.ask + "?" + o.quick + ":" + f.accessor("$aat", t) + "(" + o.args + "))")
		}
		return call(f.accessor("$aat", t) + "(" + f.array(x).at(precAssign) + "," + f.expr(x.Index).at(precAssign) + ")")
	case text:
		return call(f.use("$byte") + "(" + f.look(x.X) + "," + f.expr(x.Index).at(precAssign) + ")")
	case table:
		return call(f.use("$get") + "(" + f.sought(x.X, x.Index) + "," + f.b.zero(f.d, inner(t)) + ")")
	}
	return f.unsupported(x, "an index into %s", f.b.prog.described(t))
}

// array translates the array or the pointer to one in the index x. If it can fail to find
// out which element is meant, Go has looked whether the pointer leads to an array before.
func (f *fn) array(x *ast.IndexExpr) js {
	switch {
	case !f.acting(x.Index):
	case classOf(f.typeOf(x.X)) == pointer:
		return f.nonNil(x.X)
	default:
		return f.looked(x.X)
	}
	return f.expr(x.X)
}

// look translates a text whose bytes are needed, for $utf8. The same text in the
// same function gets the same number, and others get another one, up to a limit.
func (f *fn) look(e ast.Expr) string {
	name := types.ExprString(ast.Unparen(e))
	if f.looks[name] == "" {
		f.looks[name] = strconv.Itoa(f.b.looks % 32)
		f.b.looks++
	}
	return f.expr(e).at(precAssign) + "," + f.looks[name]
}

// appended returns what append adds in the call x, and what else $append has to know.
func (f *fn) appended(x *ast.CallExpr) (list, rest string) {
	t := f.typeOf(x)
	elem := elemOf(t)
	switch {
	case !x.Ellipsis.IsValid():
		var parts []string
		for _, a := range x.Args[1:] {
			parts = append(parts, f.value(a, elem))
		}
		list = "[" + strings.Join(parts, ",") + "]"
	case classOf(f.typeOf(x.Args[1])) == text:
		list = f.bytesOf(x.Args[1], f.typeOf(x.Args[1]))
	default:
		list = f.use("$items") + "(" + f.value(x.Args[1], t) + f.b.duplicate(f.d, elem) + ")"
	}
	rest = "," + f.b.size(elem) + f.b.duplicate(f.d, elem)
	if f.b.pointed(elem) {
		rest += "," + f.b.setting(f.d, elem)
	}
	return list, rest
}

func (f *fn) slicing(x *ast.SliceExpr) js {
	name, from, zero := "$cut", "", ""
	switch t := f.typeOf(x.X); classOf(t) {
	case slice:
		from = f.expr(x.X).at(precAssign)
		// Between the length and the capacity, elements can be missing in the Array.
		if x.High != nil && !isZero(f.p.info.Types[x.High].Value) {
			zero = f.b.zero(f.d, elemOf(t))
			if owned(elemOf(t)) {
				zero = "()=>" + zero
			}
			// Go's own packages know what they do with the room that a list has.
			if !x.Slice3 && f.b.prog.lib[f.p.path] == f.p {
				name = "$stretch"
			}
		}
	case text:
		name, from = "$sub", f.look(x.X)
	case array, pointer: // to an array
		from = f.expr(x.X).at(precAssign)
		if x.Low == nil && x.High == nil {
			return call(f.use("$list") + "(" + from + ")")
		}
		name = "$part"
	default:
		return f.unsupported(x, "a slice of %s", typeName(f.typeOf(x.X)))
	}
	list := []string{from, "0"}
	if x.Low != nil {
		list[1] = f.expr(x.Low).at(precAssign)
	}
	if x.High != nil {
		list = append(list, f.expr(x.High).at(precAssign))
	}
	if x.Slice3 {
		name += "3"
		list = append(list, f.expr(x.Max).at(precAssign))
	}
	if zero != "" {
		list = append(list, zero)
	}
	return call(f.use(name) + "(" + strings.Join(list, ",") + ")")
}

func isZero(v constant.Value) bool { return v != nil && constant.Sign(v) == 0 }

func (f *fn) unary(x *ast.UnaryExpr) js {
	t := f.typeOf(x)
	switch x.Op {
	case token.AND:
		if bad := f.b.prog.badType(t); bad != "" {
			return f.unsupported(x, "%s", bad)
		}
		return f.address(x.X)
	case token.NOT:
		return js{"!" + f.expr(x.X).at(precUnary), precUnary}
	case token.ADD:
		return f.expr(x.X)
	case token.SUB:
		switch classOf(t) {
		case floating:
			v := f.expr(x.X).at(precUnary)
			if strings.HasPrefix(bare(v), "-") {
				v = " " + v
			}
			return js{"-" + v, precUnary}
		case imaginary:
			return call(f.use("$cneg") + "(" + f.expr(x.X).at(precAssign) + ")")
		}
		return f.arith(x, token.SUB, t, call("0"), f.expr(x.X), nil)
	case token.XOR:
		return f.arith(x, token.SUB, t, js{"-1", precUnary}, f.expr(x.X), nil)
	}
	return f.unsupported(x, "the operator %s", x.Op)
}

// wrap brings the exact result of an operation on integers with at most 32 bits
// into the range of their type.
func wrap(v js, k intKind) js {
	switch {
	case k.bits == 32 && k.signed:
		return binary(v, "|", precBitOr, call("0"))
	case k.bits == 32:
		return binary(v, ">>>", precShift, call("0"))
	case k.signed:
		n := call(strconv.Itoa(32 - k.bits))
		return binary(binary(v, "<<", precShift, n), ">>", precShift, n)
	}
	return binary(v, "&", precBitAnd, call(strconv.Itoa(1<<k.bits-1)))
}

// wide calls a piece of the runtime that calculates with 64 bits.
func (f *fn) wide(name string, k intKind, operands ...js) js {
	var list []string
	for _, x := range operands {
		list = append(list, x.at(precAssign))
	}
	if !k.signed {
		list = append(list, "1")
	}
	return call(f.use(name) + "(" + strings.Join(list, ",") + ")")
}

var wideOps = map[token.Token]string{
	token.ADD: "$add", token.SUB: "$dif", token.MUL: "$mul", token.QUO: "$div", token.REM: "$mod",
	token.AND: "$and", token.OR: "$or", token.XOR: "$xor", token.AND_NOT: "$clr", token.SHL: "$shl", token.SHR: "$shr",
}

var comparisons = map[token.Token]string{token.EQL: "===", token.NEQ: "!==", token.LSS: "<", token.LEQ: "<=", token.GTR: ">", token.GEQ: ">="}

func (f *fn) binary(x *ast.BinaryExpr) js {
	switch x.Op {
	case token.LAND:
		return binary(f.expr(x.X), "&&", precAnd, f.inTurn(x.Y, f.expr))
	case token.LOR:
		return binary(f.expr(x.X), "||", precOr, f.inTurn(x.Y, f.expr))
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return f.compare(x)
	case token.SHL, token.SHR:
		return f.together(x, func() js { return f.arith(x, x.Op, f.typeOf(x), f.expr(x.X), f.count(x.Y), f.known(x.Y)) })
	}
	t := f.typeOf(x)
	if classOf(t) == text {
		l, r := f.valueJS(x.X, t), f.valueJS(x.Y, t)
		if !f.b.loose {
			return binary(l, "+", precAdd, r) // border looks at everything in x.X
		}
		return f.cat(l, r, f.border(x.X), f.border(x.Y))
	}
	return f.together(x, func() js { return f.arith(x, x.Op, t, f.valueJS(x.X, t), f.valueJS(x.Y, t), f.known(x.Y)) })
}

// count translates the number of places of a shift. As a constant it can be written as 1+0i, too.
func (f *fn) count(e ast.Expr) js {
	if v := f.known(e); v != nil {
		return f.constant(e, v, types.Typ[types.Uint])
	}
	return f.expr(e)
}

// arith translates an arithmetic operation on operands of type t. konst is the
// value of the right operand if it is known.
func (f *fn) arith(n ast.Node, op token.Token, t types.Type, l, r js, konst constant.Value) js {
	switch classOf(t) {
	case text:
		return f.cat(l, r, anyBorder, anyBorder)
	case floating:
		prec := precMul
		if op == token.ADD || op == token.SUB {
			prec = precAdd
		}
		v := binary(l, op.String(), prec, r)
		if isFloat32(t) {
			return call("Math.fround(" + v.s + ")")
		}
		return v
	case imaginary:
		return f.twofold(op, t, l, r)
	case integer:
	default:
		return f.unsupported(n, "the operator %s on %s", op, typeName(t))
	}
	k := kindOf(t)
	if v, ok := f.sum(n, op, k, l, r); ok {
		return v
	}
	if k.wide() {
		return f.step(op, k, l, r)
	}
	nonzero := konst != nil && constant.Sign(konst) != 0
	args := func(name string) js {
		return call(f.use(name) + "(" + l.at(precAssign) + "," + r.at(precAssign) + ")")
	}
	switch op {
	case token.ADD:
		return wrap(binary(l, "+", precAdd, r), k)
	case token.SUB:
		return wrap(binary(l, "-", precAdd, r), k)
	case token.MUL:
		if k.bits == 32 {
			v := call("Math.imul(" + l.at(precAssign) + "," + r.at(precAssign) + ")")
			if k.signed {
				return v
			}
			return wrap(v, k)
		}
		return wrap(binary(l, "*", precMul, r), k)
	case token.QUO:
		if nonzero {
			v := js{"Math.trunc(" + binary(l, "/", precMul, r).s + ")+0", precAdd}
			if constant.Sign(konst) > 0 {
				return v
			}
			return wrap(v, k)
		}
		return wrap(args("$div"), k)
	case token.REM:
		if nonzero {
			return js{binary(l, "%", precMul, r).s + "+0", precAdd}
		}
		return args("$mod")
	case token.AND, token.OR, token.XOR, token.AND_NOT:
		var v js
		switch op {
		case token.AND:
			v = binary(l, "&", precBitAnd, r)
		case token.OR:
			v = binary(l, "|", precBitOr, r)
		case token.XOR:
			v = binary(l, "^", precBitXor, r)
		default:
			v = binary(l, "&", precBitAnd, js{"~" + r.at(precUnary), precUnary})
		}
		if k.signed {
			return v
		}
		return wrap(v, k)
	case token.SHL:
		if c, ok := small(konst); ok && c < int64(k.bits) {
			return wrap(binary(l, "<<", precShift, r), k)
		}
		return wrap(args("$lsh"), k)
	case token.SHR:
		if c, ok := small(konst); !ok || c > 31 {
			return args("$shr")
		}
		if k.signed {
			return binary(l, ">>", precShift, r)
		}
		return binary(l, ">>>", precShift, r)
	}
	return f.unsupported(n, "the operator %s", op)
}

// small returns the value of a known number of bits. In generic code, it can be negative,
// and then the page has to stop there.
func small(v constant.Value) (int64, bool) {
	if v == nil {
		return 0, false
	}
	n, ok := constant.Int64Val(constant.ToInt(v))
	return n, ok && n >= 0
}

var one = constant.MakeInt64(1)

// lenOf returns the text t if e is len(t) and not a constant.
func (f *fn) lenOf(e ast.Expr) ast.Expr {
	x, ok := f.inner(e).(*ast.CallExpr)
	if !ok || !f.p.info.Types[x.Fun].IsBuiltin() || f.p.info.Types[x].Value != nil {
		return nil
	}
	if id, ok := ast.Unparen(x.Fun).(*ast.Ident); !ok || id.Name != "len" || classOf(f.typeOf(x.Args[0])) != text {
		return nil
	}
	return x.Args[0]
}

func (f *fn) compare(x *ast.BinaryExpr) js {
	op := comparisons[x.Op]
	lt, rt := f.p.info.Types[x.X], f.p.info.Types[x.Y]
	if lt.IsNil() || rt.IsNil() {
		e, t := x.X, lt.Type
		if lt.IsNil() {
			e, t = x.Y, rt.Type
		}
		if classOf(t) == noClass {
			return f.unsupported(x, "%s", f.b.prog.badType(t))
		}
		return binary(f.expr(e), op, precEqual, call(f.b.zero(f.d, t)))
	}
	if classOf(lt.Type) == dynamic || classOf(rt.Type) == dynamic {
		v := f.use("$same") + "(" + f.boxed(x.X, false).at(precAssign) + "," + f.boxed(x.Y, false).at(precAssign) + ")"
		if x.Op == token.NEQ {
			return js{"!" + v, precUnary}
		}
		return call(v)
	}
	// The operands have the same type, or one is a constant that takes the type
	// of the other.
	t := lt.Type
	if lt.Value != nil && rt.Value == nil {
		t = rt.Type
	}
	if a, b := f.fromBytes(x.X), f.fromBytes(x.Y); (a != nil || b != nil) && (x.Op == token.EQL || x.Op == token.NEQ) {
		// There is no need to make texts out of bytes for that.
		list := func(e, bytes ast.Expr) string {
			if bytes != nil {
				return f.expr(bytes).at(precAssign)
			}
			return f.use("$list") + "(" + f.bytesOf(e, t) + ")"
		}
		v := f.use("$alike") + "(" + list(x.X, a) + "," + list(x.Y, b) + ")"
		if x.Op == token.NEQ {
			return js{"!" + v, precUnary}
		}
		return call(v)
	}
	var l js // translated only once, because the names in f.kept for what is in a function literal are only good once
	if e := f.lenOf(x.X); e != nil && rt.Value != nil && constant.Sign(rt.Value) == 0 {
		l = call(f.expr(e).at(precCall) + ".length") // whether a text is empty needs no look at its letters
	} else if owned(t) && f.acting(x.Y) {
		l = f.looked(x.X)
	} else {
		l = f.operand(x.X, t)
	}
	r := f.operand(x.Y, t)
	switch c := classOf(t); {
	case c == text && x.Op != token.EQL && x.Op != token.NEQ:
		less := "$less"
		if x.Op == token.GTR || x.Op == token.LEQ {
			less = "$more" // a > b is b < a, but a comes first
		}
		v := call(f.use(less) + "(" + l.at(precAssign) + "," + r.at(precAssign) + ")")
		if x.Op == token.LEQ || x.Op == token.GEQ {
			return js{"!" + v.s, precUnary}
		}
		return v
	case c == object || c == array || c == imaginary:
		v := f.b.comparing(f.d, t, l.at(precAssign), r.at(precAssign))
		if x.Op == token.NEQ {
			return js{"!" + v, precUnary}
		}
		return call(v)
	case c == noClass || !types.Comparable(t):
		return f.unsupported(x, "%s between values of type %s", x.Op, typeName(t))
	}
	prec := precCompare
	if x.Op == token.EQL || x.Op == token.NEQ {
		prec = precEqual
	}
	return binary(l, op, prec, r)
}

func (f *fn) operand(e ast.Expr, t types.Type) js {
	if v := f.p.info.Types[e].Value; v != nil {
		return f.constant(e, v, t)
	}
	return f.expr(e)
}

// hasCall reports whether evaluating e calls a function.
func (f *fn) hasCall(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && f.kept[e] != "" {
			return false
		}
		if x, ok := n.(*ast.CallExpr); ok && !f.p.info.Types[x.Fun].IsType() && f.p.info.Types[x].Value == nil {
			found = true
		}
		_, literal := n.(*ast.FuncLit)
		return !found && !literal
	})
	return found
}

// convert translates the conversion t(e).
func (f *fn) convert(x *ast.CallExpr, t types.Type) js {
	e := x.Args[0]
	from := f.typeOf(e)
	if f.p.info.Types[e].IsNil() || classOf(t) == dynamic {
		return f.valueJS(e, t)
	}
	to, src := classOf(t), classOf(from)
	switch {
	case to == noClass || src == noClass:
		return f.unsupported(x, "a conversion from %s to %s", typeName(from), typeName(t))
	case to == integer && src == integer:
		return f.resize(e, f.expr(e), kindOf(from), kindOf(t))
	case to == integer && src == floating:
		k := kindOf(t)
		if k.wide() {
			return f.wide("$whole", k, f.expr(e))
		}
		a, b := intRange(k)
		return call(f.use("$fit") + "(Math.trunc(" + f.expr(e).s + ")," + a + "," + b + ")")
	case to == floating && src == integer && !f.ranges().of(e).exact():
		if isFloat32(t) {
			return call(f.use("$single") + "(" + f.expr(e).s + ")")
		}
		return f.together(e, func() js { return call("Number(" + f.expr(e).s + ")") })
	case to == floating && (src == integer || src == floating):
		if isFloat32(t) && !(src == floating && isFloat32(from)) {
			return call("Math.fround(" + f.expr(e).s + ")")
		}
		return f.expr(e)
	case to == imaginary && src == imaginary && !isComplex64(from):
		return f.rounded(t, f.expr(e))
	case to == text && src == integer:
		return call(f.use("$rune") + "(" + f.expr(e).s + ")")
	case to == text && src == slice:
		if isByte(elemOf(from)) {
			return f.textOf(e)
		}
		return call(f.use("$items") + "(" + f.expr(e).s + ").map(" + f.use("$rune") + `).join("")`)
	case to == slice && src == text:
		list, size := "", ",1)"
		if isByte(elemOf(t)) {
			list = f.bytesOf(e, from)
		} else {
			list, size = "[..."+f.operand(e, from).at(precAssign)+"].map(x=>"+f.point("x")+")", ",4)"
		}
		if f.p.info.Types[e].Value != nil {
			return call(f.use("$list") + "(" + list + ")") // Go leaves no room after a constant
		}
		return call(f.use("$wide") + "(" + list + size)
	case to == array && src == slice:
		a := arrayIn(t)
		return call(f.use("$arrayOf") + "(" + f.expr(e).at(precAssign) + "," + strconv.FormatInt(a.Len(), 10) + f.b.duplicate(f.d, a.Elem()) + ")")
	case to == pointer && src == slice:
		return f.unsupported(x, "a conversion from %s to %s: a browser has no array that is a part of a slice", typeName(from), typeName(t))
	case to == src && types.ConvertibleTo(from, t):
		return f.expr(e)
	}
	return f.unsupported(x, "a conversion from %s to %s", typeName(from), typeName(t))
}

// bytesOf returns an Array with the bytes of the text e. Nobody has to make a text out of a
// part of another one for that, which can begin or end inside of a letter.
func (f *fn) bytesOf(e ast.Expr, t types.Type) string {
	if x, ok := f.inner(e).(*ast.SliceExpr); ok {
		return f.use("$slab") + "(" + f.partOf(x) + ")"
	}
	return f.use("$bytes") + "(" + f.operand(e, t).s + ")"
}

// partOf returns the arguments that say which part of which text x is.
func (f *fn) partOf(x *ast.SliceExpr) string {
	list := f.look(x.X) + ","
	if x.Low != nil {
		list += f.expr(x.Low).at(precAssign)
	} else {
		list += "0"
	}
	if x.High != nil {
		list += "," + f.expr(x.High).at(precAssign)
	}
	return list
}

// fromBytes returns b if e is string(b) and b is a list of bytes.
func (f *fn) fromBytes(e ast.Expr) ast.Expr {
	x, ok := f.inner(e).(*ast.CallExpr)
	if !ok || !f.p.info.Types[x.Fun].IsType() || classOf(f.typeOf(x)) != text {
		return nil
	}
	if t := f.typeOf(x.Args[0]); classOf(t) != slice || !isByte(elemOf(t)) {
		return nil
	}
	return x.Args[0]
}

func elemOf(t types.Type) types.Type { return types.Unalias(t).Underlying().(*types.Slice).Elem() }

func pointee(t types.Type) types.Type { return types.Unalias(t).Underlying().(*types.Pointer).Elem() }

func isByte(t types.Type) bool {
	b, ok := types.Unalias(t).Underlying().(*types.Basic)
	return ok && b.Kind() == types.Uint8
}

func (f *fn) call(x *ast.CallExpr) js {
	if tv := f.p.info.Types[x.Fun]; tv.IsType() {
		return f.convert(x, tv.Type)
	}
	f.once(x)
	if f.p.info.Types[x.Fun].IsBuiltin() {
		return f.builtin(x)
	}
	f.logging(x)
	if callee := f.fromLibrary(x); callee != nil {
		if callee.FullName() == "cmp.Or" {
			if code, ok := f.either(x); ok {
				return code
			}
		}
		f.replacer(callee, x)
		if !f.handsOn(x) {
			sig := callee.Signature()
			if code, ok := f.inline(callee, x.Args, func(i int) js { return f.valueJS(x.Args[i], sig.Params().At(i).Type()) }); ok {
				return code
			}
		}
		return f.standard(x, callee)
	}
	f.bytewise(x)
	if fn := named(f.p, x.Fun); writesLog(fn) && through(f.p, x.Fun) == nil && f.p.info.Selections[ast.Unparen(x.Fun).(*ast.SelectorExpr)].Kind() == types.MethodVal {
		if code, ok := f.printing(x, fn); ok {
			return code
		}
	}
	if code, ok := f.layout(x); ok {
		return code
	}
	if code, ok := f.streamed(x); ok {
		return code
	}
	fun, args, to := f.parts(x, false)
	return f.await(to, call(fun.at(precCall)+"("+args+")"))
}

// fromLibrary returns the function of the standard library that x calls, or nil if it is
// one of the page, a method or a value.
func (f *fn) fromLibrary(x *ast.CallExpr) *types.Func {
	var name *ast.Ident
	switch y := ast.Unparen(x.Fun).(type) {
	case *ast.Ident:
		name = y
	case *ast.SelectorExpr:
		if f.p.info.Selections[y] != nil {
			return nil
		}
		name = y.Sel
	default:
		return nil
	}
	if callee, _ := f.p.info.Uses[name].(*types.Func); callee != nil && f.b.prog.standard(callee.Pkg()) {
		return callee
	}
	return nil
}

// parts returns the function that x calls, its arguments, and the flow of the function. If the
// call is a deferred one, they stand in a list for $run, and there an interface has to have a
// value already.
func (f *fn) parts(x *ast.CallExpr, waits bool) (fun js, args string, to flow) {
	sig, _ := f.typeOf(x.Fun).Underlying().(*types.Signature)
	var callee *types.Func
	recv := ""
	switch y := ast.Unparen(x.Fun).(type) {
	case *ast.Ident:
		callee, _ = f.p.info.Uses[y].(*types.Func)
	case *ast.SelectorExpr:
		callee, _ = f.p.info.Uses[y.Sel].(*types.Func)
		if s := f.p.info.Selections[y]; s != nil && s.Kind() == types.MethodVal {
			if m := through(f.p, y); m != nil {
				if waits {
					return f.dynamicValue(y, s), f.args(x, sig), methodOf(m)
				}
				return call(f.speaker(y, s).at(precCall) + "." + f.b.method(f.d, m)), f.args(x, sig), methodOf(m)
			}
			own := f.b.prog.callee(f.p, y)
			if own == nil {
				return f.refuse(y.X, x, "%s", callee.FullName()), "", nil // as in time.Now().String()
			}
			if waits && f.b.prog.late[y] {
				return f.selector(y), f.args(x, sig), own
			}
			recv = f.receiver(y, s)
		} else if s != nil && s.Kind() == types.MethodExpr {
			callee = nil
		}
	}
	if callee == nil {
		fun := ast.Unparen(x.Fun)
		to = valueOf(sig)
		if lit, ok := fun.(*ast.FuncLit); ok && f.kept[fun] == "" {
			f.called, to = lit, lit
			if !waits {
				f.direct = lit
			}
		}
		return f.expr(fun), f.args(x, sig), to
	}
	callee = f.b.prog.callee(f.p, ast.Unparen(x.Fun))
	f.asks(callee, x.Args)
	args = f.args(x, sig)
	if recv != "" && args != "" {
		recv += ","
	}
	fun, to = f.refTo(callee)
	return fun, recv + args, to
}

// asks notes the operation of a call of Browser.Do. For the other functions of
// a Browser, it refuses what can't be meant, as far as the source shows it: an
// action that the page doesn't have, a time limit in seconds, or an attribute with
// another name. args is nil if the call is somewhere else.
func (f *fn) asks(callee *types.Func, args []ast.Expr) {
	ask := strings.TrimPrefix(callee.FullName(), "(*"+WebPath+".Browser).")
	if args == nil {
		switch ask {
		case "Put", "Post", "PostForm", "Send", "Stream":
			f.d.sends = true
		case "Do":
			f.b.ops[""] = true
		}
		return
	}
	if p := f.b.prog.pkgs[callee.Pkg().Path()]; p != nil && p.script != "" && p.types.Path() != WebPath {
		f.asksAdapter(callee, args)
		return
	}
	switch ask {
	case "Fetch", "Refetch", "Put", "Post", "PostForm", "ReadText", "Cancel", "Fire", "After", "NextFrame", "Match", "Measure", "Listen", "ListenAlways", "WhenVisible", "WhenHidden", "Copy", "Work":
		name := f.p.info.Types[args[0]].Value
		if name != nil && !f.b.actions[constant.StringVal(name)] {
			f.b.fail(args[0].Pos(), "the page has no action %s", name)
		}
		if name != nil && slices.Contains([]string{"Fire", "After", "NextFrame", "Match", "Measure", "WhenVisible", "WhenHidden", "Copy", "Work"}, ask) {
			f.d.fires = append(f.d.fires, constant.StringVal(name))
		}
		if ask == "Work" {
			if name := f.p.info.Types[args[1]].Value; name != nil && !f.b.jobs[constant.StringVal(name)] {
				f.b.fail(args[1].Pos(), "the page has no job %s", name)
			}
			return
		}
		sends := ask == "Put" || strings.HasPrefix(ask, "Post")
		if sends {
			f.d.sends = true
		}
		if ask == "Put" || ask == "Post" {
			if body := f.p.info.Types[args[2]].Value; body != nil && constant.StringVal(body) != "" && !json.Valid([]byte(constant.StringVal(body))) {
				f.b.fail(args[2].Pos(), "%s sends JSON, and this isn't JSON. PostForm sends the fields of a form", ask)
			}
		}
		if condition := f.p.info.Types[args[len(args)-1]].Value; ask == "Match" && condition != nil {
			if wrong := wrongCondition(constant.StringVal(condition)); wrong != "" {
				f.b.fail(args[1].Pos(), "%s", wrong)
			}
		}
		if strings.HasPrefix(ask, "Listen") {
			if address := f.p.info.Types[args[1]].Value; address != nil {
				if scheme, _, _ := strings.Cut(strings.ToLower(constant.StringVal(address)), ":"); scheme == "ws" || scheme == "wss" {
					f.b.fail(args[1].Pos(), "%s hears server-sent events, which come with http or https. It opens no WebSocket", ask)
				}
			}
		}
		if last := args[len(args)-1]; sends || strings.HasSuffix(strings.ToLower(ask), "fetch") {
			f.waits(last)
		}
		return
	case "Send", "Stream":
		f.request(args[0])
		return
	case "SetHTML", "AddHTML", "AddHTMLFirst":
		if _, ok := ast.Unparen(args[1]).(*ast.CompositeLit); ok {
			f.b.fail(args[1].Pos(), "%s takes the event with a reply, because only the browser knows that this is HTML from your server. SetText shows a text that page code makes", ask)
		}
		return
	case "PushAddress", "ReplaceAddress", "OpenPage":
		if ask == "PushAddress" && !f.b.hears["popstate"] {
			f.b.fail(args[0].Pos(), `after PushAddress, Back only changes the address. An action for "popstate" has to show what belongs to it. ReplaceAddress needs none`)
		}
		if address := f.p.info.Types[args[0]].Value; address != nil && elsewhere(constant.StringVal(address)) {
			if ask == "OpenPage" {
				f.b.fail(args[0].Pos(), "OpenPage only opens pages of this website, and OpenWebsite those of others")
			} else {
				f.b.fail(args[0].Pos(), `%s only changes what stands behind the name of this website, such as "/shop?size=L"`, ask)
			}
		}
		return
	case "SetCookie":
		if name := f.p.info.Types[args[0]].Value; name != nil && !isToken(constant.StringVal(name)) {
			f.b.fail(args[0].Pos(), "a cookie can't be called %s: its name has letters, digits and signs such as - and _", name)
		}
		return
	case "SetAttr", "RemoveAttr":
		name := f.p.info.Types[args[1]].Value
		if name == nil {
			return
		}
		attr := strings.ToLower(constant.StringVal(name))
		if right := attributes[attr]; right != "" {
			f.b.fail(args[1].Pos(), "the attribute is called %q, and not %s", right, name)
		}
		if len(args) > 2 && slices.Contains(switches, attr) {
			if v := f.p.info.Types[args[2]].Value; v != nil && constant.StringVal(v) == "false" {
				f.b.fail(args[2].Pos(), "%s is on as soon as it is there, whatever it says. RemoveAttr switches it off", name)
			}
		}
		return
	case "Do":
	default:
		return
	}
	op := ""
	if len(args) == 1 {
		if lit, ok := ast.Unparen(args[0]).(*ast.CompositeLit); ok {
			for _, el := range lit.Elts {
				if kv, ok := el.(*ast.KeyValueExpr); ok && kv.Key.(*ast.Ident).Name == "Op" {
					if v := f.p.info.Types[kv.Value].Value; v != nil {
						op = constant.StringVal(v)
					}
				}
			}
		}
	}
	f.b.ops[op] = true
}

// asksAdapter does the same for the functions of a package with an adapter of its own. A
// parameter that is called action gets the name of one.
func (f *fn) asksAdapter(callee *types.Func, args []ast.Expr) {
	params := callee.Signature().Params()
	for i, arg := range args {
		value := f.p.info.Types[arg].Value
		if value == nil || value.Kind() != constant.String {
			continue
		}
		is := constant.StringVal(value)
		if i < params.Len() && params.At(i).Name() == "action" {
			if !f.b.actions[is] {
				f.b.fail(arg.Pos(), "the page has no action %q", is)
			}
			f.d.fires = append(f.d.fires, is)
		}
		if callee.Pkg().Path() != WebPath+"/canvas" {
			continue
		}
		if words := canvasWords[callee.Name()]; words != "" && !slices.Contains(strings.Fields(words), is) {
			f.b.fail(arg.Pos(), "%s can't be %q, but one of %s", callee.Name(), is, strings.ReplaceAll(words, " ", ", "))
		}
		if callee.Name() == "File" && i == 3 && !slices.Contains([]string{".png", ".jpg", ".jpeg", ".webp"}, strings.ToLower(path.Ext(is))) {
			f.b.fail(arg.Pos(), `a canvas can become a file that ends in ".png", ".jpg" or ".webp", and not %q`, is)
		}
	}
}

// canvasWords has all words that some methods of a canvas.Drawing know. A browser leaves
// out a step with another one, and doesn't say so.
var canvasWords = map[string]string{
	"GlobalCompositeOperation": "source-over source-in source-out source-atop destination-over destination-in destination-out destination-atop lighter copy xor multiply screen overlay darken lighten color-dodge color-burn hard-light soft-light difference exclusion hue saturation color luminosity",
	"LineCap":                  "butt round square",
	"LineJoin":                 "miter round bevel",
	"TextAlign":                "start end left right center",
	"TextBaseline":             "alphabetic top hanging middle ideographic bottom",
}

// waits refuses a time limit that is meant in seconds.
func (f *fn) waits(limit ast.Expr) {
	if ms := f.p.info.Types[limit].Value; ms != nil && constant.Compare(ms, token.LSS, constant.MakeInt64(100)) {
		f.b.fail(limit.Pos(), "the time limit is in milliseconds, and no answer comes from a server within %s. 5 seconds are 5000", ms)
	}
}

// request refuses a web.Request that no browser sends as it is meant, as far as it
// stands in the call.
func (f *fn) request(x ast.Expr) {
	f.d.sends = true
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok {
		return
	}
	fields := map[string]ast.Expr{}
	for i, el := range lit.Elts {
		if kv, ok := el.(*ast.KeyValueExpr); ok {
			fields[kv.Key.(*ast.Ident).Name] = kv.Value
		} else {
			fields[structOf(f.typeOf(lit)).Field(i).Name()] = el
		}
	}
	// text returns a field that is a constant.
	text := func(name string) (string, bool) {
		if e := fields[name]; e == nil {
			return "", true
		} else if v := f.p.info.Types[e].Value; v != nil {
			return constant.StringVal(v), true
		}
		return "", false
	}
	if action, ok := text("Action"); ok && !f.b.actions[action] {
		if action == "" {
			f.b.fail(lit.Pos(), "this request needs an Action, which gets the reply")
		} else {
			f.b.fail(fields["Action"].Pos(), "the page has no action %q", action)
		}
	}
	if ms := fields["Timeout"]; ms != nil && !isZero(f.p.info.Types[ms].Value) {
		f.waits(ms)
	}
	method, known := text("Method")
	gets := method == "GET" || method == "HEAD"
	if known && method != "" {
		if up := strings.ToUpper(method); up != method {
			f.b.fail(fields["Method"].Pos(), "methods have capital letters: %q", up)
		} else if near := nearest(strings.ToLower(method), methods); !slices.Contains(methods, strings.ToLower(method)) && near != "" {
			f.b.fail(fields["Method"].Pos(), "no server knows the method %q.%s", method, perhaps(strings.ToUpper(near)))
		}
	}
	some := func(names ...string) string {
		for _, name := range names {
			if fields[name] != nil {
				return name
			}
		}
		return ""
	}
	if what := some("Body", "Files", "BodyFile"); gets && what != "" {
		f.b.fail(fields[what].Pos(), "a browser sends no %s with the method %s. A Form becomes a part of the address then", what, method)
	}
	if known && (gets || method == "" && some("Body", "Form", "Files", "BodyFile") == "") {
		f.d.sends = false
	}
	if what := some("Form", "Files", "BodyFile"); fields["Body"] != nil && what != "" {
		f.b.fail(fields[what].Pos(), "a request has either a Body or %s", what)
	} else if what := some("Form", "Files"); fields["BodyFile"] != nil && what != "" {
		f.b.fail(fields[what].Pos(), "a request has either a BodyFile or %s", what)
	}
	kind := false
	if header, ok := ast.Unparen(fields["Header"]).(*ast.CompositeLit); ok {
		for _, el := range header.Elts {
			kv := el.(*ast.KeyValueExpr)
			v := f.p.info.Types[kv.Key].Value
			if v == nil {
				kind = true // it can be any
				continue
			}
			name := constant.StringVal(v)
			low := strings.ToLower(name)
			switch {
			case low == "content-type":
				kind = true
				if fields["Files"] != nil {
					f.b.fail(kv.Pos(), "leave the Content-Type to the browser: only it knows what stands between the files")
				}
			case !isToken(name):
				f.b.fail(kv.Key.Pos(), "a header can't be called %s", v)
			case slices.Contains(forbidden, low) || strings.HasPrefix(low, "sec-") || strings.HasPrefix(low, "proxy-"):
				f.b.fail(kv.Key.Pos(), "browsers don't let a page set the header %s, and leave it out", name)
			}
		}
	} else if fields["Header"] != nil {
		kind = true
	}
	if body, ok := text("Body"); ok && body != "" && !kind && !json.Valid([]byte(body)) {
		f.b.fail(fields["Body"].Pos(), `this Body isn't JSON. For another text, say what it is, such as Header: web.Header{"Content-Type": "text/plain"}`)
	}
}

// args translates the arguments of a call to a function with signature sig.
func (f *fn) args(x *ast.CallExpr, sig *types.Signature) string {
	params := sig.Params()
	if f.handsOn(x) {
		return "..." + f.logged(x, f.tuple(x.Args[0], params, sig.Variadic()).at(precAssign))
	}
	var list []string
	fixed := params.Len()
	if sig.Variadic() {
		fixed--
	}
	for i, a := range x.Args {
		if i >= fixed {
			break
		}
		list = append(list, f.value(a, params.At(i).Type()))
	}
	if sig.Variadic() {
		last := params.At(fixed).Type()
		if x.Ellipsis.IsValid() {
			list = append(list, f.value(x.Args[fixed], last))
		} else if len(x.Args) == fixed {
			list = append(list, f.b.zero(f.d, last))
		} else {
			var rest []string
			for _, a := range x.Args[fixed:] {
				rest = append(rest, f.value(a, elemOf(last)))
			}
			list = append(list, f.use("$list")+"(["+strings.Join(rest, ",")+"])")
		}
	}
	if n := len(list) - 1; n >= 0 {
		list[n] = f.logged(x, list[n])
	}
	return strings.Join(list, ",")
}

// handsOn reports whether x gives a function all results of another call, as in f(g()).
func (f *fn) handsOn(x *ast.CallExpr) bool {
	return len(x.Args) == 1 && isTuple(f.typeOf(x.Args[0]))
}

func isTuple(t types.Type) bool {
	_, ok := t.(*types.Tuple)
	return ok
}

// duplicate returns a function that copies elements of type t, as one more
// argument, or "" if they can be shared because nothing changes them in place.
func (b *builder) duplicate(d *decl, t types.Type) string {
	if !owned(t) || classOf(t) == object && !b.sharedStruct(t) {
		return ""
	}
	return ",x=>" + b.copying(d, t, "x")
}

// size gives the size of a t in bytes for $room, below zero if a pointer is a
// part of it.
func (b *builder) size(t types.Type) string {
	n := b.prog.sizes.Sizeof(t)
	if hasPointer(t) {
		n = -n
	}
	return strconv.FormatInt(n, 10)
}

func hasPointer(t types.Type) bool {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.String
	case *types.Array:
		return u.Len() > 0 && hasPointer(u.Elem())
	case *types.Struct:
		for v := range u.Fields() {
			if hasPointer(v.Type()) {
				return true
			}
		}
		return false
	}
	return true
}

func (f *fn) builtin(x *ast.CallExpr) js {
	name := ""
	switch y := ast.Unparen(x.Fun).(type) {
	case *ast.Ident:
		name = y.Name
	case *ast.SelectorExpr:
		name = "unsafe." + y.Sel.Name
	}
	arg := func(i int) js { return f.expr(x.Args[i]) }
	switch name {
	case "len", "cap":
		if a := arrayIn(f.typeOf(x.Args[0])); a != nil { // that a call gives, or it would be a constant
			return call("(" + f.looked(x.Args[0]).at(precAssign) + "," + strconv.FormatInt(a.Len(), 10) + ")")
		}
		if name == "cap" {
			if classOf(f.typeOf(x.Args[0])) == channel {
				return js{"(" + arg(0).at(precCall) + "?.n??0)", precCall}
			}
			if f.b.prog.lib[f.p.path] == f.p {
				return call(arg(0).at(precCall) + ".c")
			}
			return call(f.use("$cap") + "(" + arg(0).at(precAssign) + ")")
		}
		switch classOf(f.typeOf(x.Args[0])) {
		case channel:
			return js{"(" + arg(0).at(precCall) + "?.m??0)", precCall}
		case text:
			return call(f.use("$len") + "(" + f.look(x.Args[0]) + ")")
		case slice:
			return call(arg(0).at(precCall) + ".n")
		case table:
			return js{"(" + arg(0).at(precCall) + "?.size??0)", precCall}
		}
	case "append":
		t := f.typeOf(x)
		s := f.value(x.Args[0], t)
		if len(x.Args) == 1 {
			return js{s, precAssign}
		}
		list, rest := f.appended(x)
		return call(f.use("$append") + "(" + s + "," + list + rest + ")")
	case "copy":
		if classOf(f.typeOf(x.Args[1])) == text {
			from := arg(0).at(precAssign) + ","
			if e, ok := f.inner(x.Args[1]).(*ast.SliceExpr); ok {
				return call(f.use("$pour") + "(" + from + f.partOf(e) + ")")
			}
			return call(f.use("$pour") + "(" + from + f.look(x.Args[1]) + ",0)")
		}
		elem := elemOf(f.typeOf(x.Args[0]))
		if f.b.pointed(elem) {
			return call(f.use("$move") + "(" + arg(0).at(precAssign) + "," + arg(1).at(precAssign) + "," + f.b.setting(f.d, elem) + ")")
		}
		return call(f.use("$copy") + "(" + arg(0).at(precAssign) + "," + arg(1).at(precAssign) + f.b.duplicate(f.d, elem) + ")")
	case "make":
		t := f.typeOf(x)
		switch classOf(t) {
		case channel:
			n := "0"
			if len(x.Args) > 1 {
				n = arg(1).at(precAssign)
			}
			elem, more := types.Unalias(t).Underlying().(*types.Chan).Elem(), ""
			if n := f.b.prog.sizes.Sizeof(elem); n != 8 {
				more = "," + strconv.FormatInt(n, 10)
			}
			return call(f.use("$chan") + "(" + n + ",()=>" + f.b.zero(f.d, elem) + more + ")")
		case table:
			if len(x.Args) > 1 && !f.p.idle(x.Args[1]) {
				return call("(" + arg(1).at(precAssign) + "," + f.b.newMap(f.d, t, "") + ")")
			}
			return call(f.b.newMap(f.d, t, ""))
		case slice:
			last := ",()=>" + f.b.zero(f.d, elemOf(t))
			if f.b.prog.sizes.Sizeof(elemOf(t)) == 0 {
				last += ",1/0" // there is always room for nothing
			}
			last += ")"
			n := arg(1).at(precAssign)
			c := n
			if len(x.Args) > 2 {
				c = arg(2).at(precAssign)
			} else if f.p.info.Types[x.Args[1]].Value == nil {
				v := f.temp()
				return call("(" + v + "=>" + f.own(f.use("$make")+"("+v+","+v+last) + ")(" + n + ")")
			}
			return call(f.use("$make") + "(" + n + "," + c + last)
		}
	case "close":
		return call(f.use("$shut") + "(" + arg(0).at(precAssign) + ")")
	case "new":
		t := pointee(f.typeOf(x))
		if bad := f.b.prog.badType(t); bad != "" {
			return f.unsupported(x, "%s", bad)
		}
		if f.p.info.Types[x.Args[0]].IsType() {
			return put(f.b.zero(f.d, t), t)
		}
		v := f.value(x.Args[0], t)
		if _, ok := ast.Unparen(x.Args[0]).(*ast.CompositeLit); !ok && classOf(t) == object && f.b.prog.still(t) {
			v = f.b.structHelper(f.d, t, "copy") + "(" + v + ")" // see still: this place gets a pointer
		}
		return put(v, t)
	case "clear":
		t := f.typeOf(x.Args[0])
		// Some maps have keys that page code can't have, and then it is refused already.
		if _, ok := types.Unalias(t).Underlying().(*types.Map); ok {
			return call(arg(0).at(precCall) + "?.clear()")
		}
		more := ""
		if f.b.pointed(elemOf(t)) {
			more = "," + f.b.setting(f.d, elemOf(t))
		}
		return call(f.use("$wipe") + "(" + arg(0).at(precAssign) + ",()=>" + f.b.zero(f.d, elemOf(t)) + more + ")")
	case "delete":
		m := types.Unalias(f.typeOf(x.Args[0])).Underlying().(*types.Map)
		if !f.p.idle(x.Args[1]) || f.risky(x.Args[1]) || !simpleKey(m.Key()) { // without a map, JavaScript doesn't even look at what is behind ?.
			return call(f.use("$remove") + "(" + f.sought(x.Args[0], x.Args[1]) + ")")
		}
		return call(arg(0).at(precCall) + "?.delete(" + f.value(x.Args[1], m.Key()) + ")")
	case "min", "max":
		t := f.typeOf(x)
		if c := classOf(t); c == integer || c == floating {
			var list []string
			for _, a := range x.Args {
				list = append(list, f.operand(a, t).at(precAssign))
			}
			if c == integer && kindOf(t).wide() {
				if s := f.ranges().of(x); !s.exact() || !f.exact(x.Args) {
					v := list[0]
					for _, w := range list[1:] {
						v = f.use(map[string]string{"min": "$least", "max": "$most"}[name]) + "(" + v + "," + w + ")"
					}
					return call(v)
				}
			}
			return call("Math." + name + "(" + strings.Join(list, ",") + ")")
		} else if c == text {
			var list []string
			for _, a := range x.Args {
				list = append(list, f.operand(a, t).at(precAssign))
			}
			return call(f.use("$"+name) + "([" + strings.Join(list, ",") + "])")
		}
	case "complex":
		half := halfOf(f.typeOf(x))
		return call(f.use("$complex") + "(" + f.operand(x.Args[0], half).at(precAssign) + "," + f.operand(x.Args[1], half).at(precAssign) + ")")
	case "real":
		return call(arg(0).at(precCall) + ".r")
	case "imag":
		return call(arg(0).at(precCall) + ".i")
	case "println", "print":
		// Of several texts, a browser would replace %s and the like in the first one.
		var pieces []piece
		for i, a := range x.Args {
			t := f.typeOf(a)
			part := piece{code: f.operand(a, t)}
			switch c := classOf(t); {
			case c == text:
				part.text, part.border = true, f.border(a)
			case c == floating:
				if isFloat32(t) {
					part.code = call(f.use("$f32") + "(" + part.code.at(precAssign) + ")")
				}
				part.code = call(f.use("$float") + "(" + part.code.at(precAssign) + ")")
			case c == imaginary:
				part.code = call(f.b.twofoldText(f.d, t, part.code.at(precAssign)))
			case c == pointer || c == function || c == table || c == channel:
				part.text, part.code = true, call(f.use("$hex")+"("+part.code.at(precAssign)+")")
			case c == dynamic:
				part.text, part.code = true, call(f.use("$twoHex")+"("+part.code.at(precAssign)+")")
			case c == slice:
				part.text, part.code = true, call(f.use("$listHex")+"("+part.code.at(precAssign)+")")
			case c != integer && c != boolean:
				return f.unsupported(a, "%s for %s: fmt.Println shows everything", name, typeName(t))
			}
			if i > 0 && name == "println" {
				pieces = append(pieces, known(" "))
			}
			pieces = append(pieces, part)
		}
		if name == "print" {
			if !f.p.endsLine(x) {
				return call(f.use("$out") + "(" + f.joined(pieces).at(precAssign) + ")")
			}
			last := x.Args[len(x.Args)-1]
			pieces[len(pieces)-1] = known(strings.TrimSuffix(constant.StringVal(f.known(last)), "\n"))
		}
		return f.writes(f.joined(pieces), true)
	case "recover":
		// For Go, the body of a loop over a function is a function that is called by another.
		if p := f.end().caught; p != "" && f.over(-1) == nil {
			return call(f.use("$recover") + "(" + p + ")")
		}
		return call("null")
	case "panic":
		if t := f.typeOf(x.Args[0]); types.Identical(t, types.Typ[types.String]) || types.Identical(t, types.Typ[types.UntypedString]) {
			return call(f.use("$panic") + "(" + f.operand(x.Args[0], types.Typ[types.String]).at(precAssign) + ")")
		}
		throw := "$throw"
		if f.b.waits() {
			throw = "$throws"
		}
		return call(f.use(throw) + "(" + f.boxed(x.Args[0], true).at(precAssign) + ")")
	}
	return f.unsupported(x, "%s here", name)
}

// standard translates a call to a function of the standard library.
func (f *fn) standard(x *ast.CallExpr, callee *types.Func) js {
	sig := f.typeOf(x.Fun).Underlying().(*types.Signature)
	switch callee.Pkg().Path() {
	case "fmt", "log":
		if callee.Pkg().Path() == "log" && !writesLog(callee) {
			break
		}
		if code, ok := f.printing(x, callee); ok {
			return code
		}
	case "strconv":
		if code, ok := f.formatting(x, callee); ok {
			return code
		}
	case "errors":
		if code, ok := f.finding(x, callee); ok {
			return code
		}
	case "time":
		if code, ok := f.zone(x, callee); ok {
			return code
		}
		if code, ok := f.parse(x, callee); ok {
			return code
		}
	case "encoding/json":
		if code, ok := f.typed(x, callee); ok {
			return code
		}
	}
	if own := f.b.prog.callee(f.p, x.Fun); own != nil {
		fun, to := f.refTo(own)
		return f.await(to, call(fun.s+"("+f.args(x, sig)+")"))
	}
	if f.handsOn(x) {
		return f.unsupported(x, "several results as the arguments of %s", callee.FullName())
	}
	return f.library(x, callee)
}

// standardValue refuses a function of the standard library that page code can't have as a value.
func (f *fn) standardValue(x ast.Node, callee *types.Func) js {
	return f.library(x, callee)
}

// inline translates the call of a library function for which a browser has something that
// fits in its place. arg gives its arguments, and args has them as they stand in Go.
func (f *fn) inline(callee *types.Func, args []ast.Expr, arg func(i int) js) (js, bool) {
	name := callee.FullName()
	switch name {
	case "strings.Contains", "strings.HasPrefix", "strings.HasSuffix":
		if f.edgy(args[1]) {
			return js{}, false
		}
	}
	switch name {
	case "strconv.Itoa":
		return binary(call(`""`), "+", precAdd, arg(0)), true
	case "strings.Contains":
		return call(arg(0).at(precCall) + ".includes(" + arg(1).at(precAssign) + ")"), true
	case "strings.HasPrefix":
		return call(arg(0).at(precCall) + ".startsWith(" + arg(1).at(precAssign) + ")"), true
	case "strings.HasSuffix":
		return call(arg(0).at(precCall) + ".endsWith(" + arg(1).at(precAssign) + ")"), true
	case "strings.Clone":
		return arg(0), true
	case "unicode/utf8.RuneCountInString":
		return call("[..." + arg(0).at(precAssign) + "].length"), true
	case "math.Sqrt", "math.Abs", "math.Floor", "math.Ceil", "math.Trunc":
		return call("Math." + strings.ToLower(callee.Name()) + "(" + arg(0).at(precAssign) + ")"), true
	case "math.IsNaN":
		return call("Number.isNaN(" + arg(0).at(precAssign) + ")"), true
	case "math.NaN":
		return js{"NaN", precCall}, true
	case "math.Mod":
		return binary(arg(0), "%", precMul, arg(1)), true
	case "math/bits.RotateLeft32":
		return f.rotated(args, arg)
	}
	return js{}, false
}

// library refuses a function of Go's packages that page code can't have, with a hint what does
// the same.
func (f *fn) library(x ast.Node, callee *types.Func) js {
	return f.unsupported(x, "%s%s", callee.FullName(), hintFor(callee))
}

// hintFor says what a page has in place of something in Go's packages, for the end of a message.
func hintFor(o types.Object) string {
	const input = ": a page has no standard input. What a visitor types comes with an Event"
	switch name := o.Name(); o.Pkg().Path() {
	case "fmt":
		if strings.HasPrefix(name, "Scan") {
			return input
		}
		return ": packages strconv and strings take texts apart"
	case "io/ioutil":
		if name == "ReadAll" || name == "NopCloser" || name == "Discard" {
			return ": it's in package io"
		}
		return noFiles
	case "log/slog":
		return ": package log and fmt.Println write to the browser's console"
	case "net/http":
		return ": use Browser.Fetch or Browser.Put"
	case "os":
		if name == "Stdin" {
			return input
		}
		return noFiles
	case "time":
		if name == "LoadLocation" {
			return " with a name that isn't constant: what Go knows about a time zone becomes part of the page"
		}
	}
	return ""
}

const noFiles = ": a page has no files and no processes. Browser.Fetch asks the server, and //go:embed makes a file a part of the page"
