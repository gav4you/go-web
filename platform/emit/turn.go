package emit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// Go says in which order the calls of a statement run, but not when the rest of it is done:
// l[i], *p, a/b and all else that can panic. In
//
//	x := l[9] + next()
//
// Go's compiler calls next first, and JavaScript would look for l[9] first. Someone can tell
// the difference when the page goes on: a recover brings it back, or the next event comes. So
// page code does all that can be noticed in the same order as Go's compiler:
//
//	let t=next();let x=$at(l,9)+t;
//
// The compiler goes through a statement twice before it writes the machine code for what is
// left then, see order.go and walk.go in cmd/compile/internal/walk:
//
//   - First it takes out all calls, slices, conversions that make a slice, and a few others.
//     Each of them becomes a statement of its own. This is early here.
//   - Then it does the same with the elements of literals, texts that are put together,
//     comparisons of interfaces, and what goes into an interface. This is walk.
//   - What is left is done in the order of the source, but the right side of an assignment
//     comes before its left side. This is late.
//
// Go doesn't say either when a value is read that a call in the same statement changes, as in
// s.Count + next(s). Its compiler reads most of them when all calls are done, and copies a few
// of them early. Such a read has its turn here, too, so that page code sees the same value.
//
// All this is about a compiler that puts no function in the place of its call. When it does,
// Go can name another one of two mistakes in the arguments of this call.

// turn is something that has to be done in its turn.
type turn struct {
	e  ast.Expr
	as as
}

// as says what an expression is needed for.
type as int

const (
	asValue   as = iota // its value
	asPointer           // to look whether this pointer leads to something
	asBearer            // the selector x.m, to call m: what the method gets
	asKey               // the key of an entry in a literal: whether it can be one
	asPlace             // the struct or array in which a place is, but not what is in it
	asTarget            // the place that something is assigned to
)

// part is an expression in another one.
type part struct {
	e  ast.Expr
	to types.Type // the type of the place that its value is for, or nil
	as as
}

// turns finds the order for one statement.
type turns struct {
	f    *fn
	list []turn                  // in the order of Go
	done map[ast.Expr]bool       // what has had its turn in this list, or has none
	at   map[turn]int            // the order in which page code does it by itself
	keys map[ast.Expr]types.Type // the types of keys that Go may refuse, by the keys
	// conditions has what counts says about a || b and a && b. It asks twice about each side, so
	// a long one would never end without this.
	conditions map[ast.Expr]bool
}

// effect says who can tell when something has its turn.
type effect int

const (
	looks effect = iota // those that change what it reads
	fails               // it can stop with a panic, so also others that can fail
	acts                // it calls or changes something, so everybody
)

// followers are the places in page code of what comes later in Go: the first one of each kind.
type followers [acts + 1]int

const nowhere = 1 << 62

// wait reports whether something with this place in page code has its turn before those that
// could tell if it hadn't.
func (l *followers) wait(e effect, place int) bool {
	switch e {
	case looks:
		return place < l[acts]
	case fails:
		return place < min(l[fails], l[acts])
	}
	return place < min(l[looks], l[fails], l[acts])
}

func (l *followers) add(e effect, place int) { l[e] = min(l[e], place) }

// ahead returns the statements that do first what page code would do too late. do goes
// through a statement in both orders. If all is set, everything in the list is done first.
func (f *fn) ahead(all bool, do func(t *turns)) []string {
	t := &turns{f: f, done: map[ast.Expr]bool{}, at: map[turn]int{}, keys: map[ast.Expr]types.Type{}}
	do(t)
	n := len(t.list)
	later := followers{nowhere, nowhere, nowhere}
	if all {
		later.add(acts, -1) // whoever needs the list may do anything next
	}
	for ; !all && n > 0; n-- {
		x := t.list[n-1]
		if e, place := t.effect(x), t.place(x); later.wait(e, place) {
			later.add(e, place)
		} else {
			break
		}
	}
	// What belongs to another one of them can stay in its code if that is the right order. So
	// can everything that only reads, if nothing changes this until page code reads it.
	var heads []turn
	copies := map[turn]bool{} // something can change it between this and its use
	acting := all || later[acts] < nowhere
	for i := n - 1; i >= 0; {
		head := t.list[i]
		i--
		e, place := t.effect(head), t.place(head)
		if e == looks && later.wait(looks, place) {
			continue
		}
		heads = append(heads, head)
		copies[head] = acting && head.as == asValue && owned(f.typeOf(head.e))
		own := followers{nowhere, nowhere, nowhere}
		own.add(e, place)
		for ; i >= 0 && inside(t.list[i].e, head.e); i-- {
			if e, place := t.effect(t.list[i]), t.place(t.list[i]); own.wait(e, place) {
				own.add(e, place)
			} else {
				break
			}
		}
		if own[acts] < nowhere {
			acting = true
			later.add(acts, -1) // it is done before everything that isn't ahead
		}
	}
	var code []string
	for _, x := range slices.Backward(heads) {
		value := f.turned(x, copies[x])
		name := f.temp()
		f.keepAs(x.e, name)
		f.copied[x.e] = copies[x]
		f.heads = append(f.heads, x.e)
		code = append(code, "let "+name+"="+value)
		if x.as == asKey {
			to := t.keys[x.e]
			code = append(code, f.b.identity(f.d, to)+"("+f.element(x.e, to)+")")
		}
	}
	return code
}

func (t *turns) place(x turn) int {
	if x.as >= asPlace {
		x.as = asValue // each expression is there only once
	}
	n, ok := t.at[x]
	if !ok {
		panic("emit: nobody knew that " + types.ExprString(x.e) + " has a turn at " + t.f.b.prog.where(x.e.Pos()))
	}
	return n
}

// effect returns who can tell when x has its turn.
func (t *turns) effect(x turn) effect {
	info := t.f.p.info
	if x.as == asPointer || x.as == asKey {
		return fails
	} else if !t.counts(x.e, x.as) {
		return looks
	}
	switch y := t.in(x.e).(type) {
	case *ast.BinaryExpr:
		if y.Op == token.LAND || y.Op == token.LOR {
			if t.acting(y.Y) {
				return acts
			}
			return looks
		}
	case *ast.CallExpr:
		tv := info.Types[y.Fun]
		if tv.IsType() {
			return fails
		} else if tv.IsBuiltin() {
			switch ownName(y) {
			case "cap", "new":
				return looks
			case "make":
				return fails
			}
		}
		return acts
	}
	return fails
}

func inside(e, in ast.Expr) bool { return e.Pos() >= in.Pos() && e.End() <= in.End() }

// turned returns the code for something that is done before its place in the code. A struct
// or an array still belongs to its variable, and is copied where it is needed, or here if a call
// or an assignment comes before that.
func (f *fn) turned(x turn, copies bool) string {
	switch x.as {
	case asPointer:
		return f.nonNil(x.e).at(precAssign)
	case asBearer:
		y := x.e.(*ast.SelectorExpr)
		s := f.p.info.Selections[y]
		return f.from(spot(y), func() js {
			if through(f.p, y) != nil {
				return f.checked(y.X, f.b.bearer(f.d, f.expr(y.X), s))
			}
			return js{f.receiver(y, s), precAssign}
		}).at(precAssign)
	}
	if copies {
		return f.value(x.e, f.typeOf(x.e))
	}
	return f.looked(x.e).at(precAssign)
}

// before returns what has to come before the statement that needs the value of e.
func (f *fn) before(e ast.Expr) []string {
	return f.ahead(false, func(t *turns) {
		t.step(part{e: e})
		t.read(part{e: e})
	})
}

// beforeFirst does the same for e, the first value of a package variable.
func (f *fn) beforeFirst(e ast.Expr) []string {
	return f.ahead(false, func(t *turns) {
		t.oneByOne(part{e: e})
		t.read(part{e: e})
	})
}

// rest does the same for o when all calls in it are done.
func (f *fn) rest(o part) []string {
	return f.ahead(false, func(t *turns) {
		t.finish(o)
		t.read(o)
	})
}

// lines writes statements, one per line.
func (f *fn) lines(list []string) {
	for _, code := range list {
		f.line(f.start(code) + ";")
	}
}

// inTurn translates e for a place where no statement can stand.
func (f *fn) inTurn(e ast.Expr, translate func(e ast.Expr) js) js {
	others := len(f.heads)
	first := f.before(e)
	code := translate(e)
	if len(first) == 0 {
		return code
	}
	for _, e := range f.heads[others:] {
		delete(f.kept, e) // the names are only good in there
		delete(f.copied, e)
	}
	f.heads = f.heads[:others]
	return f.apply("()", "{"+strings.Join(first, ";")+";"+together("return", code.s)+"}", "")
}

// acting reports whether something in e has a turn that isn't over yet.
func (f *fn) acting(e ast.Expr) bool { return (&turns{f: f}).acting(e) }

func (t *turns) acting(e ast.Expr) bool {
	if t.conditions == nil {
		t.conditions = map[ast.Expr]bool{}
	}
	return (&turns{f: t.f, conditions: t.conditions}).any(part{e: e})
}

func (t *turns) any(o part) bool {
	e := t.open(o.e)
	return e != nil && (slices.ContainsFunc(t.operands(e), t.any) || t.counts(e, o.as))
}

// open returns e without the brackets around it, or nil if there is nothing left to do.
func (t *turns) open(e ast.Expr) ast.Expr {
	if e == nil {
		return nil
	}
	e = t.f.inner(e)
	if e == nil || t.done[e] {
		return nil
	}
	if tv := t.f.p.info.Types[e]; tv.Value != nil || tv.IsType() || tv.IsNil() || tv.IsBuiltin() {
		return nil
	}
	return e
}

func (t *turns) typeOf(e ast.Expr) types.Type { return t.f.p.info.TypeOf(e) }
func (t *turns) kind(e ast.Expr) class        { return classOf(t.typeOf(e)) }

// place returns the place in &place, or in place.m() if m gets its address, and e for all
// others.
func (t *turns) in(e ast.Expr) ast.Expr {
	switch x := e.(type) {
	case *ast.UnaryExpr:
		if _, literal := ast.Unparen(x.X).(*ast.CompositeLit); x.Op == token.AND && !literal {
			return ast.Unparen(x.X)
		}
	case *ast.SelectorExpr:
		if onPointer(t.f.p, x) && len(t.f.p.info.Selections[x].Index()) == 1 {
			return ast.Unparen(x.X)
		}
	}
	return e
}

// operands returns what has to be there before e can be done, in the order in which page
// code evaluates it. For a place, that is what leads to it.
func (t *turns) operands(e ast.Expr) []part {
	info := t.f.p.info
	switch x := t.in(e).(type) {
	case *ast.SelectorExpr:
		if s := info.Selections[x]; s != nil && s.Kind() == types.FieldVal {
			return []part{t.base(x.X)}
		} else if s != nil && s.Kind() == types.MethodVal {
			if lies(t.f.p, x) {
				return []part{t.base(x.X)}
			}
			return []part{{e: x.X}}
		}
	case *ast.IndexExpr:
		switch u := types.Unalias(t.typeOf(x.X)).Underlying().(type) {
		case *types.Signature: // F[int]
			return nil
		case *types.Map:
			return []part{{e: x.X}, {e: x.Index, to: u.Key()}}
		}
		return []part{t.base(x.X), {e: x.Index}}
	case *ast.SliceExpr:
		return []part{t.base(x.X), {e: x.Low}, {e: x.High}, {e: x.Max}}
	case *ast.StarExpr:
		if t.f.nothing(x) == nil {
			return []part{{e: x.X}}
		}
	case *ast.UnaryExpr:
		return []part{{e: x.X}}
	case *ast.BinaryExpr:
		if x.Op == token.LAND || x.Op == token.LOR {
			return []part{{e: x.X}} // what is in the right side has turns of its own
		}
		to := t.common(x)
		return []part{{e: x.X, to: to}, {e: x.Y, to: to}}
	case *ast.TypeAssertExpr:
		return []part{{e: x.X}}
	case *ast.CompositeLit:
		return t.elements(x)
	case *ast.CallExpr:
		if tv := info.Types[x.Fun]; tv.IsType() {
			if y := t.f.sliced(x); y != nil {
				return t.operands(y)
			}
			return []part{{e: x.Args[0], to: tv.Type}}
		} else if tv.IsBuiltin() {
			return t.arguments(x)
		}
		fun, args, _ := t.parts(x)
		if fun.e == nil {
			return args
		}
		return append([]part{fun}, args...)
	}
	return nil
}

// lies reports whether x.m is a method that gets a pointer to x, or to something that is embedded
// in x and not behind a pointer. Then nobody reads x.
func lies(p *pkg, x *ast.SelectorExpr) bool {
	if !onPointer(p, x) {
		return false
	}
	s := p.info.Selections[x]
	at := s.Recv()
	for _, i := range s.Index()[:len(s.Index())-1] {
		at = types.Unalias(at).Underlying().(*types.Struct).Field(i).Type()
		if _, ok := types.Unalias(at).Underlying().(*types.Pointer); ok {
			return false
		}
	}
	return true
}

// base returns the operand that a place is a part of. If that is a struct or an array, only its
// own place counts.
func (t *turns) base(e ast.Expr) part {
	if owned(t.typeOf(e)) {
		return part{e: e, as: asPlace}
	}
	return part{e: e}
}

// sliced returns s[i:j] if x is []byte(s[i:j]), which page code does in one step.
func (f *fn) sliced(x *ast.CallExpr) *ast.SliceExpr {
	if t := f.typeOf(x); classOf(t) != slice || !isByte(elemOf(t)) || classOf(f.typeOf(x.Args[0])) != text {
		return nil
	}
	y, _ := f.inner(x.Args[0]).(*ast.SliceExpr)
	return y
}

// common returns the type of the interface that both sides of a comparison become, or nil.
func (t *turns) common(x *ast.BinaryExpr) types.Type {
	info := t.f.p.info
	if comparisons[x.Op] == "" || info.Types[x.X].IsNil() || info.Types[x.Y].IsNil() {
		return nil
	}
	a, b := t.typeOf(x.X), t.typeOf(x.Y)
	switch {
	case types.IsInterface(b) && types.AssignableTo(a, b):
		return b
	case types.IsInterface(a) && types.AssignableTo(b, a):
		return a
	}
	return nil
}

// elements returns the elements of a literal.
func (t *turns) elements(x *ast.CompositeLit) []part {
	var list []part
	switch u := t.f.p.literal(x).(type) {
	case *types.Struct:
		for i, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				list = append(list, part{e: kv.Value, to: t.f.p.info.Uses[kv.Key.(*ast.Ident)].Type()})
			} else {
				list = append(list, part{e: el, to: u.Field(i).Type()})
			}
		}
	case *types.Map:
		for _, el := range x.Elts {
			kv := el.(*ast.KeyValueExpr)
			list = append(list, part{e: kv.Key, to: u.Key()}, part{e: kv.Value, to: u.Elem()})
		}
	case interface{ Elem() types.Type }: // a slice or an array
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				el = kv.Value
			}
			list = append(list, part{e: el, to: u.Elem()})
		}
	}
	return list
}

// ownName returns the name of the function that x calls, which Go has built in.
func ownName(x *ast.CallExpr) string {
	if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
		return id.Name
	}
	return "" // of package unsafe
}

// arguments returns the arguments of a function that Go has built in.
func (t *turns) arguments(x *ast.CallExpr) []part {
	var list []part
	for i, a := range x.Args {
		o := part{e: a}
		switch name := ownName(x); {
		case name == "panic":
			o.to = types.Universe.Lookup("any").Type()
		case name == "append" && i > 0 && !x.Ellipsis.IsValid():
			o.to = elemOf(t.typeOf(x))
		case name == "delete" && i == 1:
			o.to = types.Unalias(t.typeOf(x.Args[0])).Underlying().(*types.Map).Key()
		}
		list = append(list, o)
	}
	return list
}

// parts returns what the call x needs: a function that isn't known by its name, or the
// interface with the method, and the arguments. The first of these is the receiver of a
// method that is known. The arguments from number list on become a list.
func (t *turns) parts(x *ast.CallExpr) (fun part, args []part, list int) {
	info := t.f.p.info
	y := ast.Unparen(x.Fun)
	if sel, ok := y.(*ast.SelectorExpr); ok && info.Selections[sel] != nil && info.Selections[sel].Kind() == types.MethodVal {
		o := part{e: sel, as: asBearer}
		switch {
		case through(t.f.p, sel) != nil:
			fun = o
		case t.f.b.prog.late[sel]: // then m gets x as it is
			fun, args = o, append(args, part{e: sel.X})
		default:
			args = append(args, o)
		}
	} else if named(t.f.p, y) == nil {
		fun = part{e: y}
	}
	sig, _ := t.typeOf(x.Fun).Underlying().(*types.Signature)
	list = -1
	for i, a := range x.Args {
		o := part{e: a}
		if last := sig.Params().Len() - 1; isTuple(t.typeOf(a)) {
			// f(g()) gets the results as they come.
		} else if sig.Variadic() && i >= last && !x.Ellipsis.IsValid() {
			o.to = elemOf(sig.Params().At(last).Type())
			if list < 0 {
				list = len(args)
			}
		} else {
			o.to = sig.Params().At(i).Type()
		}
		args = append(args, o)
	}
	if list < 0 {
		list = len(args)
	}
	return fun, args, list
}

// counts reports whether e has a turn when its operands are there: it can fail, or it calls
// something. For &place it is about the place.
func (t *turns) counts(e ast.Expr, as as) bool {
	info := t.f.p.info
	switch x := t.in(e).(type) {
	case *ast.SelectorExpr:
		s := info.Selections[x]
		switch {
		case s == nil || s.Kind() == types.MethodExpr:
			return false
		case s.Kind() == types.FieldVal:
			return s.Indirect()
		}
		return through(t.f.p, x) != nil || follows(s) && (as == asBearer || !t.f.b.prog.late[x])
	case *ast.IndexExpr:
		switch t.kind(x.X) {
		case slice, text, pointer:
			return true
		case array:
			return info.Types[x.Index].Value == nil
		case table:
			return t.f.risky(x.Index)
		}
	case *ast.CompositeLit:
		_, keys := t.f.p.literal(x).(*types.Map)
		return keys && slices.ContainsFunc(x.Elts, func(el ast.Expr) bool { return t.f.risky(el.(*ast.KeyValueExpr).Key) })
	case *ast.SliceExpr:
		return t.kind(x.X) == pointer || x.Low != nil && !isZero(info.Types[x.Low].Value) || x.High != nil || x.Max != nil
	case *ast.StarExpr:
		return t.f.nothing(x) == nil
	case *ast.BinaryExpr:
		switch x.Op {
		case token.LAND, token.LOR:
			acts, asked := t.conditions[x]
			if !asked {
				acts = t.acting(x.Y) || !t.still(x.X) || !t.still(x.Y)
				t.conditions[x] = acts
			}
			return acts
		case token.QUO, token.REM:
			return t.kind(x) == integer && info.Types[x.Y].Value == nil
		case token.SHL, token.SHR:
			if v := info.Types[x.Y].Value; v != nil {
				return constant.Sign(v) < 0 // in generic code
			}
			return t.kind(x.Y) == integer && kindOf(t.typeOf(x.Y)).signed
		case token.EQL, token.NEQ:
			return !info.Types[x.X].IsNil() && !info.Types[x.Y].IsNil() && !(canCompare(t.typeOf(x.X)) && canCompare(t.typeOf(x.Y)))
		}
	case *ast.TypeAssertExpr:
		return true
	case *ast.CallExpr:
		if tv := info.Types[x.Fun]; tv.IsType() {
			if y := t.f.sliced(x); y != nil {
				return t.counts(y, asValue)
			}
			return classOf(tv.Type) == array && t.kind(x.Args[0]) == slice
		} else if tv.IsBuiltin() {
			switch ownName(x) {
			case "", "complex", "imag", "len", "max", "min", "real":
				return false
			case "cap":
				return !t.still(x.Args[0])
			case "new":
				return !info.Types[x.Args[0]].IsType() && !t.still(x.Args[0])
			case "make":
				return (t.kind(x) == slice || t.kind(x) == channel) && slices.ContainsFunc(x.Args[1:], func(a ast.Expr) bool { return info.Types[a].Value == nil })
			}
			return true
		}
		return !t.quiet(x)
	}
	return false
}

// reads reports whether e is a value that comes from a place which a call can change, or a
// place in which a call can put another struct or array.
func (t *turns) reads(e ast.Expr, as as) bool {
	switch as {
	case asPlace:
		return t.moves(e) && !t.f.inPlace(e, t.typeOf(e))
	case asValue:
	default:
		return false
	}
	switch x := e.(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr:
		return t.moves(e)
	case *ast.CallExpr:
		if tv := t.f.p.info.Types[x.Fun]; tv.IsType() { // a text, or an array, gets all elements
			to := classOf(tv.Type)
			return t.kind(x.Args[0]) == slice && (to == text || to == array)
		} else if tv.IsBuiltin() && ownName(x) == "len" {
			return t.kind(x.Args[0]) == table || t.kind(x.Args[0]) == channel
		}
	}
	return false
}

// moves reports whether a call can change what is in the place e.
func (t *turns) moves(e ast.Expr) bool {
	info := t.f.p.info
	switch x := t.f.inner(e).(type) {
	case *ast.Ident:
		v, _ := info.Uses[x].(*types.Var)
		return v != nil && t.f.moved(v)
	case *ast.SelectorExpr:
		s := info.Selections[x]
		if s == nil {
			v, _ := info.Uses[x.Sel].(*types.Var)
			return v != nil && t.f.moved(v)
		}
		return s.Kind() == types.FieldVal && (s.Indirect() || t.moves(x.X))
	case *ast.IndexExpr:
		switch t.kind(x.X) {
		case array:
			return t.moves(x.X)
		case slice, pointer, table:
			return true
		}
	case *ast.StarExpr:
		return t.f.nothing(x) == nil
	}
	return false // nobody else has it, or it has its value
}

// moved reports whether a call can give the variable v another value.
func (f *fn) moved(v *types.Var) bool {
	if v.Pkg() != nil && v.Parent() == v.Pkg().Scope() {
		return f.b.prog.varies(v)
	}
	return f.exposed(v)
}

// varies reports whether the package variable v can get another value after its first one:
// something assigns to it or to a part of it, or has a pointer to it.
func (prog *Program) varies(v *types.Var) bool {
	if prog.varied == nil {
		prog.varied = map[*types.Var]bool{}
		o := &tracker{open: prog.varied}
		for _, p := range prog.all() {
			set := func(e ast.Expr) {
				if e != nil {
					prog.varied[root(p, e)] = true
				}
			}
			for _, file := range p.files {
				o.pointers(body{p, file})
				ast.Inspect(file, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.AssignStmt:
						for _, l := range n.Lhs {
							set(l)
						}
					case *ast.IncDecStmt:
						set(n.X)
					case *ast.RangeStmt:
						set(n.Key)
						set(n.Value)
					}
					return true
				})
			}
		}
	}
	return prog.varied[v]
}

// follows reports whether the way to the receiver of a method goes through a pointer.
func follows(s *types.Selection) bool {
	at := s.Recv()
	for _, i := range s.Index()[:len(s.Index())-1] {
		if _, ok := types.Unalias(at).Underlying().(*types.Pointer); ok {
			return true
		}
		at = types.Unalias(at).Underlying().(*types.Struct).Field(i).Type()
	}
	_, has := types.Unalias(at).Underlying().(*types.Pointer)
	_, wants := types.Unalias(s.Obj().(*types.Func).Signature().Recv().Type()).(*types.Pointer)
	return has && !wants
}

// quiet reports whether x is a call that nobody can notice, so that it doesn't matter when it
// runs: it only makes a value from others that stay as they are.
func (t *turns) quiet(x *ast.CallExpr) bool {
	fn := named(t.f.p, x.Fun)
	if fn == nil || fn.Signature().Recv() != nil || x.Ellipsis.IsValid() {
		return false
	}
	switch name := fn.FullName(); {
	case name == "os.Getenv" || name == "os.LookupEnv" || name == "time.Now":
		return false // it depends on when they run
	case harmless[name]:
	case quiet[name] && name != "errors.Join":
		for _, a := range x.Args {
			if t := t.typeOf(a); !basic(t) || types.NewMethodSet(t).Len() > 0 {
				return false
			}
		}
	default:
		return false
	}
	return !slices.ContainsFunc(x.Args, func(a ast.Expr) bool { return !t.still(a) })
}

// still reports whether e is a number, a text or a bool that is the same at the end of its
// statement, whatever is called until then. If e has a turn of its own, this is about the
// value that it has then.
func (t *turns) still(e ast.Expr) bool {
	tv := t.f.p.info.Types[e]
	if e = t.f.inner(e); e == nil || tv.Value != nil {
		return true
	}
	switch classOf(tv.Type) {
	case boolean, integer, floating, imaginary, text:
	default:
		return false
	}
	if t.counts(e, asValue) {
		return true
	}
	switch x := e.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		v := root(t.f.p, x)
		return v != nil && !t.f.exposed(v)
	case *ast.UnaryExpr:
		return t.still(x.X)
	case *ast.BinaryExpr:
		if x.Op == token.LAND || x.Op == token.LOR {
			return true // counts has just looked at both sides
		}
		return t.still(x.X) && t.still(x.Y)
	case *ast.CallExpr:
		if tv := t.f.p.info.Types[x.Fun]; tv.IsType() {
			return t.still(x.Args[0])
		} else if !tv.IsBuiltin() {
			return true // it is quiet
		}
	}
	return false
}

// exposed reports whether something else than its name can lead to the variable v, so that a
// call can change it: a pointer, or a function literal that is there while v changes. For
// Go's compiler, such a variable is in memory.
func (f *fn) exposed(v *types.Var) bool {
	if v.Pkg() == nil || v.Parent() == v.Pkg().Scope() {
		return true
	}
	if f.shared == nil {
		f.shared = map[*types.Var]bool{}
		o := &tracker{b: f.b, open: f.shared}
		c := copies{
			seen: map[*types.Var]bool{}, leaks: map[*types.Var]bool{}, changed: map[*types.Var]bool{},
			loops: map[*types.Var]int{}, again: map[types.Object]bool{},
		}
		all := f.code
		if all == nil {
			all = f.d.bodies()
		}
		for _, x := range all {
			o.pointers(x)
			c.p, c.info = x.p, x.p.info
			ast.Inspect(x.node, func(n ast.Node) bool {
				if x, ok := n.(*ast.BranchStmt); ok && x.Tok == token.GOTO && c.info.Uses[x.Label].Pos() < x.Pos() {
					c.again[c.info.Uses[x.Label]] = true
				}
				return true
			})
			ast.Walk(leaks{info: c.info, around: x.node, found: c.leaks}, x.node)
			ast.Walk(c, x.node)
		}
		for v := range c.seen {
			if c.changed[v] || v.Kind() == types.ResultVar || f.b.prog.sizes.Sizeof(v.Type()) > 128 {
				f.shared[v] = true
			}
		}
	}
	return f.shared[v]
}

// copies finds the variables that change while a function literal leads to them. Go gives the
// literal a copy of all others. They can change before the first literal that uses them, if no
// loop begins between the variable and this literal. See flowClosure and reassigned in Go's
// cmd/compile/internal/escape. Here, it walks through the code in the same order.
type copies struct {
	p       *pkg
	info    *types.Info
	depth   int                 // in how many loops of its function the code is
	seen    map[*types.Var]bool // variables that a literal uses
	leaks   map[*types.Var]bool // see the type leaks
	changed map[*types.Var]bool
	loops   map[*types.Var]int    // the depth of a variable, if it isn't 0
	again   map[types.Object]bool // labels that a goto goes back to
}

func (c copies) Visit(n ast.Node) ast.Visitor {
	inner := c
	inner.depth++
	switch n := n.(type) {
	case *ast.FuncLit:
		c.use(n)
		c.depth = 0
	case *ast.BlockStmt:
		c.each(n.List)
		return nil
	case *ast.CaseClause:
		if v, ok := c.info.Implicits[n].(*types.Var); ok {
			c.loops[v] = c.depth
		}
		for _, e := range n.List {
			ast.Walk(c, e)
		}
		c.each(n.Body)
		return nil
	case *ast.CommClause:
		if n.Comm != nil {
			ast.Walk(c, n.Comm)
		}
		c.each(n.Body)
		return nil
	case *ast.ForStmt:
		own := false
		if n.Init != nil {
			ast.Walk(c, n.Init)
			if x, ok := n.Init.(*ast.AssignStmt); ok {
				own = c.ofRound(x.Lhs)
			}
		}
		// With variables of its own, a round begins with what stands last.
		if n.Post != nil && own {
			ast.Walk(inner, n.Post)
		}
		if n.Cond != nil {
			ast.Walk(inner, n.Cond)
		}
		if n.Post != nil && !own {
			ast.Walk(inner, n.Post)
		}
		ast.Walk(inner, n.Body)
		return nil
	case *ast.RangeStmt:
		ast.Walk(c, n.X)
		to := []ast.Expr{n.Key, n.Value}
		if classOf(c.info.TypeOf(n.X)) == function { // it calls the body
			c.use(n.Body)
			inner.depth = 0
			if n.Tok == token.ASSIGN {
				for _, l := range to {
					if l != nil {
						c.use(l)
					}
				}
			}
		}
		if inner.depth > 0 {
			c.set(to)
			c.ofRound(to)
			for _, l := range to {
				if l != nil {
					c.changed[root(c.p, l)] = true // also a new one
				}
			}
		} else {
			inner.set(to)
		}
		ast.Walk(inner, n.Body)
		return nil
	case *ast.AssignStmt:
		for _, e := range n.Lhs {
			ast.Walk(c, e)
		}
		for _, e := range n.Rhs {
			ast.Walk(c, e)
		}
		c.set(n.Lhs)
		return nil
	case *ast.IncDecStmt:
		ast.Walk(c, n.X)
		c.set([]ast.Expr{n.X})
		return nil
	case *ast.ValueSpec:
		for _, id := range n.Names {
			c.declare([]ast.Expr{id})
		}
	}
	return c
}

// each walks through the statements of a block, and returns the depth at its end. A label that
// a goto goes back to begins a loop, which only ends with the statement around it.
func (c copies) each(list []ast.Stmt) int {
	for _, x := range list {
		for {
			at, ok := x.(*ast.LabeledStmt)
			if !ok {
				break
			}
			if c.again[c.info.Defs[at.Label]] {
				c.depth++
			}
			x = at.Stmt
		}
		if b, ok := x.(*ast.BlockStmt); ok {
			c.depth = c.each(b.List)
		} else {
			ast.Walk(c, x)
		}
	}
	return c.depth
}

// declare notes the depth of the new variables in a list.
func (c copies) declare(list []ast.Expr) {
	for _, e := range list {
		if id, ok := e.(*ast.Ident); ok {
			if v, ok := c.info.Defs[id].(*types.Var); ok {
				c.loops[v] = c.depth
			}
		}
	}
}

// ofRound notes which of the variables of a loop belong to one round, and says whether there are any.
func (c copies) ofRound(list []ast.Expr) (some bool) {
	for _, e := range list {
		if id, ok := e.(*ast.Ident); ok {
			if v, ok := c.info.Defs[id].(*types.Var); ok && c.leaks[v] {
				c.loops[v] = c.depth + 1
				some = true
			}
		}
	}
	return some
}

// set notes that something gets a value.
func (c copies) set(list []ast.Expr) {
	c.declare(list)
	for _, e := range list {
		if e == nil {
			continue
		}
		if id, ok := e.(*ast.Ident); ok && c.info.Defs[id] != nil {
			continue
		}
		c.changed[root(c.p, e)] = true
	}
}

// use notes the variables that a function literal, or something like it, takes from around it.
func (c copies) use(lit ast.Node) {
	ast.Inspect(lit, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			v, _ := c.info.Uses[id].(*types.Var)
			if v != nil && !v.IsField() && !declaredIn(v, lit) && !c.seen[v] {
				c.seen[v] = true
				if c.loops[v] == c.depth {
					delete(c.changed, v)
				}
			}
		}
		return true
	})
}

// leaks finds the variables that function literals use in the same function, but not those that
// only a return statement hands out. Go's compiler gives each round of a loop variables of its
// own only if they are among these. See cmd/compile/internal/loopvar.
type leaks struct {
	info     *types.Info
	around   ast.Node // the function that the code is in, or the body of a loop over a function
	over     bool     // it's such a body, which only notes what the function will return
	returned bool     // the code is part of a return statement
	found    map[*types.Var]bool
}

func (l leaks) Visit(n ast.Node) ast.Visitor {
	switch n := n.(type) {
	case *ast.ReturnStmt:
		l.returned = !l.over
	case *ast.FuncLit:
		l.enter(n)
		l.around, l.over, l.returned = n, false, false
	case *ast.RangeStmt:
		if classOf(l.info.TypeOf(n.X)) == function {
			ast.Walk(l, n.X)
			for _, e := range []ast.Node{n.Key, n.Value, n.Body} {
				if e != nil {
					l.enter(e)
				}
			}
			l.around, l.over = n.Body, true
			ast.Walk(l, n.Body)
			return nil
		}
	}
	return l
}

// enter notes what a literal takes from around it.
func (l leaks) enter(lit ast.Node) {
	if l.returned {
		return
	}
	ast.Inspect(lit, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			v, _ := l.info.Uses[id].(*types.Var)
			if v != nil && declaredIn(v, l.around) && !declaredIn(v, lit) {
				l.found[v] = true
			}
		}
		return true
	})
}

// declaredIn reports whether v is declared in the code of n.
func declaredIn(v *types.Var, n ast.Node) bool { return v.Pos() >= n.Pos() && v.Pos() < n.End() }

// read notes the order in which page code does what is in o.
func (t *turns) read(o part) {
	if o.e == nil {
		return
	}
	e := t.f.inner(o.e)
	if e == nil {
		return
	}
	if tv := t.f.p.info.Types[e]; tv.Value != nil || tv.IsType() || tv.IsNil() || tv.IsBuiltin() {
		return
	}
	t.readParts(e)
	if t.counts(e, o.as) || t.reads(e, o.as) {
		t.note(turn{e, o.as})
	}
}

func (t *turns) readParts(e ast.Expr) {
	list := t.operands(e)
	for i, o := range list {
		t.read(o)
		if i == 0 {
			if p := t.looked(e); p != nil {
				t.note(turn{p, asPointer})
			}
		}
		if i%2 == 1 && t.keys[list[i-1].e] != nil { // the entry is in the map now
			t.note(turn{list[i-1].e, asKey})
		}
	}
}

func (t *turns) note(x turn) {
	if x.as >= asPlace {
		x.as = asValue // each expression is there only once
	}
	if _, ok := t.at[x]; !ok {
		t.at[x] = len(t.at)
	}
}

// looked returns p if e is p[i], where p is a pointer to an array and i has a turn: Go looks
// at the pointer first.
func (t *turns) looked(e ast.Expr) ast.Expr {
	if x, ok := t.in(e).(*ast.IndexExpr); ok && t.kind(x.X) == pointer && t.f.acting(x.Index) {
		return ast.Unparen(x.X)
	}
	return nil
}

// add gives e its turn in the order of Go.
func (t *turns) add(e ast.Expr, as as) {
	if t.counts(e, as) || t.reads(e, as) {
		t.list = append(t.list, turn{e, as})
	}
	t.done[e] = true
}

// late does what is left of o, as machine code does.
func (t *turns) late(o part) {
	if e := t.open(o.e); e != nil {
		t.lateParts(e)
		t.add(e, o.as)
	}
}

func (t *turns) lateParts(e ast.Expr) {
	p := t.looked(e)
	for i, o := range t.operands(e) {
		t.late(o)
		if i == 0 && p != nil {
			t.list = append(t.list, turn{p, asPointer})
		}
	}
}

// finish does all that is left of o.
func (t *turns) finish(o part) {
	t.walk(o)
	t.late(o)
}

// step does all of o.
func (t *turns) step(o part) {
	t.early(o)
	t.finish(o)
}

// oneByOne does the first value of a package variable. Go works out the elements of a struct,
// an array or a list one after the other there, as if each of them had a statement of its own:
//
//	var sizes = []int{list[0], double(list)}
//
// Everywhere else it calls double first. See StaticAssign in cmd/compile/internal/staticinit.
func (t *turns) oneByOne(o part) {
	switch x := ast.Unparen(o.e).(type) {
	case *ast.CompositeLit:
		if _, keys := t.f.p.literal(x).(*types.Map); !keys {
			each(t.elements(x), t.oneByOne)
			return
		}
	case *ast.UnaryExpr:
		if lit, ok := ast.Unparen(x.X).(*ast.CompositeLit); ok && x.Op == token.AND {
			t.oneByOne(part{e: lit})
			return
		}
	case *ast.CallExpr:
		if tv := t.f.p.info.Types[x.Fun]; tv.IsType() && (types.IsInterface(tv.Type) || classOf(tv.Type) == t.kind(x.Args[0])) {
			t.oneByOne(part{e: x.Args[0]}) // the same value with another type
			return
		}
	}
	t.step(o)
}

func each(list []part, do func(o part)) {
	for _, o := range list {
		do(o)
	}
}

// converts reports whether o becomes the value of an interface.
func (t *turns) converts(o part) bool {
	return o.to != nil && types.IsInterface(o.to) && !types.IsInterface(t.typeOf(o.e))
}

// becomes reports whether o becomes a value of another type. For Go's compiler that is a new
// value, also if it is the same one for page code.
func (t *turns) becomes(o part) bool {
	return o.to != nil && !types.Identical(o.to, t.typeOf(o.e))
}

// early does what Go's compiler takes out of o first.
func (t *turns) early(o part) {
	e := t.open(o.e)
	if e == nil {
		return
	}
	list := t.operands(e)
	switch x := e.(type) {
	case *ast.CompositeLit:
		m, ok := t.f.p.literal(x).(*types.Map)
		if !ok {
			each(list, t.early)
			break
		}
		// It adds one entry after the other.
		for i := 0; i < len(list); i += 2 {
			key, value := list[i], list[i+1]
			t.earlyKey(m, key)
			t.step(value)
			t.finish(key)
			if t.f.risky(key.e) {
				t.keys[key.e] = m.Key()
				t.list = append(t.list, turn{key.e, asKey})
			}
		}
		t.add(e, asValue)
	case *ast.SliceExpr:
		t.slice(list)
		t.finish(part{e: e})
	case *ast.BinaryExpr:
		each(list, t.early)
		switch {
		case x.Op == token.LAND || x.Op == token.LOR:
			t.finish(list[0])
			t.add(e, asValue)
		case comparisons[x.Op] != "" && list[0].to == nil && owned(t.typeOf(x.X)):
			t.fix(x.X)
			t.fix(x.Y)
		}
	case *ast.TypeAssertExpr:
		each(list, t.early)
		if !direct(t.typeOf(x.Type)) && !t.f.b.prog.vague[x] {
			t.finish(part{e: e})
		}
	case *ast.IndexExpr:
		m, ok := types.Unalias(t.typeOf(x.X)).Underlying().(*types.Map)
		if !ok {
			each(list, t.early)
			break
		}
		t.early(list[0])
		t.earlyKey(m, list[1])
		if t.ofBytes(x.Index) {
			t.finish(part{e: e})
		}
	case *ast.CallExpr:
		t.call(x, list)
	default:
		each(list, t.early)
	}
	if t.converts(o) && t.byAddress(t.typeOf(e)) {
		t.fix(e)
	}
}

// slice does the same for x[i:j:k] with these operands.
func (t *turns) slice(list []part) {
	t.early(list[0])
	for _, o := range list[1:] {
		t.early(o)
		t.keep(o)
	}
}

// keep evaluates o if Go needs it in a variable, and it isn't one.
func (t *turns) keep(o part) {
	if o.e == nil {
		return
	}
	if !t.becomes(o) {
		switch x := ast.Unparen(o.e).(type) {
		case *ast.Ident:
			return
		case *ast.SelectorExpr:
			if t.f.p.info.Selections[x] == nil {
				return
			}
		}
	}
	t.finish(o)
}

// earlyKey does the same for the key of a map.
func (t *turns) earlyKey(m *types.Map, key part) {
	t.early(key)
	if t.packed(m) || t.slow(m) && t.becomes(key) {
		t.finish(part{e: key.e})
	} else if t.slow(m) {
		t.fix(key.e)
	}
}

// ofBytes reports whether the key e is string(bytes), or the literal of a struct or an array
// with one in it. Go reads the map at once then, so that it doesn't have to copy the bytes.
func (t *turns) ofBytes(e ast.Expr) bool {
	x, ok := t.f.inner(e).(*ast.CompositeLit)
	if !ok {
		return t.f.fromBytes(e) != nil
	}
	return slices.ContainsFunc(t.elements(x), func(o part) bool { return !t.converts(o) && t.ofBytes(o.e) })
}

// fix evaluates e, unless it has an address already.
func (t *turns) fix(e ast.Expr) {
	if !t.placed(e) {
		t.finish(part{e: e})
	}
}

// placed reports whether e has an address.
func (t *turns) placed(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident, *ast.StarExpr:
		return true
	case *ast.SelectorExpr:
		s := t.f.p.info.Selections[x]
		return s == nil || s.Kind() == types.FieldVal && (s.Indirect() || t.placed(x.X))
	case *ast.IndexExpr:
		switch t.kind(x.X) {
		case slice, pointer:
			return true
		case array:
			return t.placed(x.X)
		}
	}
	return false
}

// walk does what Go's compiler takes out of o when all calls are done.
func (t *turns) walk(o part) {
	e := t.open(o.e)
	if e == nil {
		return
	}
	list := t.operands(e)
	switch x := e.(type) {
	case *ast.CompositeLit:
		each(list, t.finish)
		t.done[e] = true
	case *ast.SelectorExpr:
		if s := t.f.p.info.Selections[x]; s != nil && s.Kind() == types.MethodVal && o.as == asValue {
			each(list, t.finish)
			t.add(e, asValue)
			break
		}
		each(list, t.walk)
	case *ast.BinaryExpr:
		t.operator(x, list)
	case *ast.IndexExpr:
		each(list, t.walk)
		if t.kind(x.X) == table {
			t.passed(list)
		}
	case *ast.CallExpr: // all but conversions are done
		each(list, t.walk)
		if t.kind(x) == text && t.kind(x.Args[0]) != text {
			t.passed(list)
		}
	default:
		each(list, t.walk)
	}
	if o.to == nil || !types.IsInterface(o.to) {
		return
	}
	if from := t.typeOf(e); types.IsInterface(from) && !types.Identical(types.Unalias(o.to).Underlying(), types.Unalias(from).Underlying()) || !types.IsInterface(from) && !direct(from) {
		t.late(part{e: e, as: o.as})
	}
}

// operator does the same for an operator with two operands.
func (t *turns) operator(x *ast.BinaryExpr, list []part) {
	info := t.f.p.info
	compares := comparisons[x.Op] != ""
	switch a, b := t.kind(x.X), t.kind(x.Y); {
	case x.Op == token.ADD && a == text:
		var all []part // of a+b+c
		var flat func(e ast.Expr)
		flat = func(e ast.Expr) {
			if y, ok := t.open(e).(*ast.BinaryExpr); ok && y.Op == token.ADD {
				t.done[y] = true
				flat(y.X)
				flat(y.Y)
				return
			}
			all = append(all, part{e: e})
		}
		flat(x)
		each(all, t.walk)
		each(all, t.late)
	case !compares || info.Types[x.X].IsNil() || info.Types[x.Y].IsNil():
		each(list, t.walk)
	case a == dynamic || b == dynamic:
		t.finish(list[1])
		t.finish(list[0])
	case a == text:
		known, other := info.Types[x.X].Value, list[1]
		if known == nil {
			known, other = info.Types[x.Y].Value, list[0]
		}
		same := x.Op == token.EQL || x.Op == token.NEQ
		switch {
		case known != nil && constant.StringVal(known) == "":
			t.walk(other)
		case known != nil && same && len(constant.StringVal(known)) <= 16:
			t.safe(other)
			t.walk(other)
		case same:
			each(list, t.finish)
		default:
			each(list, t.walk)
			each(list, t.late)
		}
	case a == object || a == array:
		each(list, t.walk)
		if t.byPart(t.typeOf(x.X)) {
			each(list, t.safe)
		}
		switch t.begins(t.typeOf(x.X)) {
		case atOnce:
			each(list, t.late)
		case backwards:
			t.late(list[1])
			t.late(list[0])
		}
	default:
		each(list, t.walk)
	}
}

// safe evaluates what is in o, so that Go can name it twice. An index, a field and what a
// pointer leads to are only looked for when they are needed.
func (t *turns) safe(o part) {
	e := t.open(o.e)
	if e == nil {
		return
	}
	if !t.becomes(o) {
		switch x := e.(type) {
		case *ast.Ident:
			return
		case *ast.StarExpr:
			t.safe(part{e: x.X})
			return
		case *ast.SelectorExpr:
			if s := t.f.p.info.Selections[x]; s == nil {
				return
			} else if s.Kind() == types.FieldVal {
				t.safe(part{e: x.X})
				return
			}
		case *ast.IndexExpr:
			if t.kind(x.X) != table {
				t.safe(part{e: x.X})
				t.safe(part{e: x.Index})
				return
			}
		}
	}
	t.finish(o)
}

// call does a call or a conversion with these operands.
func (t *turns) call(x *ast.CallExpr, list []part) {
	if tv := t.f.p.info.Types[x.Fun]; tv.IsType() {
		if t.f.sliced(x) != nil {
			t.slice(list)
			t.finish(part{e: x})
			return
		}
		each(list, t.early)
		if classOf(tv.Type) == slice && t.kind(x.Args[0]) == text {
			t.finish(part{e: x})
		}
		return
	} else if tv.IsBuiltin() {
		t.builtin(x, list)
		t.add(x, asValue)
		return
	}
	fun, args, rest := t.parts(x)
	switch t.f.p.talks(x) {
	case "send":
		each(args, t.early)
		if value := args[1]; t.becomes(value) || !t.placed(value.e) {
			t.finish(value) // Go sends what is at an address, and this has none
		}
	case "choose", "poll":
		each(args, t.step)
	}
	t.step(t.called(fun))
	t.early(fun)
	each(args, t.early)
	t.walk(fun)
	each(args[:rest], t.walk)
	each(args[rest:], t.finish)
	t.passed(args)
	t.late(fun)
	each(args, t.late)
	t.add(x, asValue)
}

// called returns what Go finishes before it looks at the arguments of a call: the function or the
// interface with the method, if something in there is called itself, also len and others that Go
// has built in, but not new. The receiver of a method that is known is an argument like others.
func (t *turns) called(fun part) part {
	of := fun
	if fun.as == asBearer {
		sel := fun.e.(*ast.SelectorExpr)
		if t.f.b.prog.late[sel] {
			return part{}
		}
		of = part{e: sel.X} // it can still be nil
	}
	found := false
	if of.e != nil {
		ast.Inspect(of.e, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				info := t.f.p.info
				if info.Types[n].Value != nil {
					return false
				}
				of := info.Types[n.Fun]
				found = found || !of.IsType() && !(of.IsBuiltin() && ownName(n) == "new")
			}
			return !found
		})
	}
	if !found {
		return part{}
	}
	return of
}

// builtin does the arguments of a function that Go has built in.
func (t *turns) builtin(x *ast.CallExpr, list []part) {
	name := ownName(x)
	if len(list) == 1 && (name == "copy" || name == "delete") {
		return // one call that gives all arguments: page code can't have this
	}
	switch name {
	case "append":
		each(list, t.early)
		for _, o := range list {
			if at, ok := t.open(o.e).(*ast.IndexExpr); ok && t.kind(at.X) == table && !t.becomes(o) {
				each(t.operands(at), t.safe) // Go only reads the map when it has the other values
			} else {
				t.safe(o)
			}
			t.walk(o)
		}
		if !x.Ellipsis.IsValid() {
			each(list[1:], t.finish)
		}
	case "copy":
		each(list, t.early)
		if hasPointer(elemOf(t.typeOf(x.Args[0]))) {
			each(list, t.finish)
		}
	case "make":
		each(list, t.early)
		each(list, t.safe)
	case "delete":
		t.early(list[0])
		t.earlyKey(types.Unalias(t.typeOf(x.Args[0])).Underlying().(*types.Map), list[1])
	case "print", "println":
		each(list, t.early)
		each(list, t.finish)
	default:
		each(list, t.early)
	}
	each(list, t.walk)
	each(list, t.late)
}

// passed evaluates those of the arguments of a call that Go keeps in variables before it.
func (t *turns) passed(args []part) {
	for _, o := range args {
		if t.mayCall(o) {
			t.late(o)
		}
	}
}

// mayCall reports whether Go evaluates the argument o of a call before all others that only
// calculate: something in it can fail, or needs a function, as reading a map and string(97)
// do. A shift doesn't count.
func (t *turns) mayCall(o part) bool {
	e := t.open(o.e)
	if e == nil {
		return false
	}
	switch x := e.(type) {
	case *ast.IndexExpr:
		if t.kind(x.X) == table {
			return true
		}
	case *ast.CallExpr:
		if t.f.p.info.Types[x.Fun].IsType() && t.kind(x) == text && t.kind(x.Args[0]) != text {
			return true
		}
	case *ast.BinaryExpr:
		switch x.Op {
		case token.SHL, token.SHR:
			return slices.ContainsFunc(t.operands(e), t.mayCall)
		case token.QUO, token.REM:
			return true
		case token.ADD, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			if t.kind(x.X) == text {
				return true
			}
		}
	}
	return slices.ContainsFunc(t.operands(e), t.mayCall) || t.counts(e, o.as)
}

// earlyPlace does what Go's compiler takes out of the left side l of an assignment first.
func (t *turns) earlyPlace(l ast.Expr) {
	if blank(l) {
		return
	}
	l = ast.Unparen(l)
	list := t.operands(l)
	if x, ok := l.(*ast.IndexExpr); ok && t.kind(x.X) == table {
		t.early(list[0])
		t.earlyKey(types.Unalias(t.typeOf(x.X)).Underlying().(*types.Map), list[1])
		return
	}
	each(list, t.early)
}

// readPlace notes the order in which page code finds the place l.
func (t *turns) readPlace(l ast.Expr) {
	if !blank(l) {
		t.readParts(ast.Unparen(l))
	}
}

// together does l1, l2 := r1, r2 if there are no other variables on the left than new ones.
func (t *turns) together(lhs []ast.Expr, right []part) {
	each(right, t.early)
	var before written
	for i, o := range right {
		if i > 0 && before.affects(t.f, o.e, t.done) {
			t.finish(o)
		}
		t.f.wrote(lhs[i], &before)
	}
	each(right, t.finish)
	each(right, t.read)
}

// results does return r1, r2 for these results.
func (t *turns) results(list []ast.Expr, results *types.Tuple) {
	if len(list) < results.Len() {
		t.several(list[0])
		return
	}
	var right []part
	for i, r := range list {
		right = append(right, part{e: r, to: results.At(i).Type()})
	}
	each(right, t.early)
	var before written
	for i, o := range right {
		v := results.At(i)
		if t.f.target(o.e) == v {
			continue
		}
		if i > 0 && before.affects(t.f, o.e, t.done) {
			t.finish(o)
		}
		before.add(t.f, v)
	}
	each(right, t.finish)
	each(right, t.read)
}

// several does an expression that gives several values: a call, or reading a map or an
// interface with ok.
func (t *turns) several(e ast.Expr) {
	e = t.open(e)
	var list []part
	switch x := e.(type) {
	case nil:
		return
	case *ast.IndexExpr:
		list = t.operands(x)
		t.earlyPlace(x)
		each(list, t.walk)
		each(list, t.late)
	case *ast.TypeAssertExpr:
		list = t.operands(x)
		each(list, t.step)
	default:
		list = []part{{e: e}}
		each(list, t.step)
	}
	each(list, t.read)
}

// deferred does what a defer statement does at once with the call x.
func (t *turns) deferred(x *ast.CallExpr) {
	if t.f.p.info.Types[x.Fun].IsBuiltin() {
		list := t.arguments(x)
		each(list, t.early)
		each(list, t.finish)
		each(list, t.read)
		return
	}
	fun, args, _ := t.parts(x)
	list := args
	if fun.as == asBearer {
		// Go looks whether there is a value in the interface when it has the arguments.
		list = append([]part{{e: fun.e.(*ast.SelectorExpr).X}}, args...)
	} else if fun.e != nil {
		list = append([]part{fun}, args...)
	}
	t.step(t.called(fun))
	each(list, t.early)
	each(list, t.finish)
	if fun.as == asBearer && !t.f.b.prog.late[fun.e.(*ast.SelectorExpr)] {
		t.add(fun.e, asBearer)
	}
	t.read(fun)
	each(args, t.read)
}

// assign does l = r. r is nil if its value is ready.
func (t *turns) assign(l, r ast.Expr) {
	if blank(l) {
		t.step(part{e: r})
		t.read(part{e: r})
		return
	}
	l = ast.Unparen(l)
	right := part{e: r, to: t.typeOf(l)}
	if again := t.grown(l, r); again != nil {
		// Go looks for the entry of a map only once in m[k] = append(m[k], ...).
		x := l.(*ast.IndexExpr)
		old := ast.Unparen(again.Args[0])
		more := t.arguments(again)[1:]
		single := t.f.singly(l) && len(more) > 0 // so does page code, see assignOne
		if t.entry(l); !single {
			t.entry(old)
		}
		each(more, t.early)
		each(more, t.finish)
		each(t.operands(l), t.finish)
		if !single {
			t.step(part{e: old})
		}
		t.add(again, asValue)
		t.done[x] = true
	} else {
		t.sides(l, right, false)
	}

	// Page code looks at some places before it evaluates the right side.
	if t.looksAt(l) {
		t.read(part{e: l, as: asTarget})
		t.read(right)
		return
	}
	t.readParts(l)
	t.read(right)
	if t.counts(l, asValue) {
		t.note(turn{l, asValue})
	}
}

// entry evaluates m and k in m[k], so that Go can name them twice. A variable can stay one, but
// not a key that Go makes a uint64, a uint32 or a string of.
func (t *turns) entry(e ast.Expr) {
	list := t.operands(e)
	each(list, t.early)
	t.keep(list[0])
	m := types.Unalias(t.typeOf(e.(*ast.IndexExpr).X)).Underlying().(*types.Map)
	same := false
	switch types.Unalias(m.Key()) {
	case types.Typ[types.String], types.Typ[types.Uint32], types.Typ[types.Uint64]:
		same = !t.f.b.prog.vague[e]
	}
	if same || t.slow(m) && !t.packed(m) {
		t.keep(list[1])
	} else {
		t.finish(list[1])
	}
}

// grown returns the call of append if l = r is m[k] = append(m[k], ...).
func (t *turns) grown(l, r ast.Expr) *ast.CallExpr {
	x, ok := l.(*ast.IndexExpr)
	if !ok || t.kind(x.X) != table {
		return nil
	}
	c, ok := t.open(r).(*ast.CallExpr)
	if !ok || !t.f.p.info.Types[c.Fun].IsBuiltin() || ownName(c) != "append" || !t.same(l, c.Args[0]) {
		return nil
	}
	return c
}

// same reports whether a and b say the same, without a call. See ir.SameSafeExpr in Go's
// compiler.
func (t *turns) same(a, b ast.Expr) bool {
	a, b = t.unchanged(a), t.unchanged(b)
	info := t.f.p.info
	if !types.Identical(t.typeOf(a), t.typeOf(b)) {
		return false
	}
	if v, w := info.Types[a].Value, info.Types[b].Value; v != nil || w != nil {
		return v != nil && w != nil && constant.Compare(v, token.EQL, w)
	}
	switch x := a.(type) {
	case *ast.Ident:
		y, ok := b.(*ast.Ident)
		return ok && info.ObjectOf(x) == info.ObjectOf(y)
	case *ast.UnaryExpr:
		y, ok := b.(*ast.UnaryExpr)
		return ok && x.Op == y.Op && x.Op != token.AND && t.same(x.X, y.X)
	case *ast.BinaryExpr:
		y, ok := b.(*ast.BinaryExpr)
		if !ok || x.Op != y.Op || !slices.Contains([]class{integer, floating, imaginary}, t.kind(x)) {
			return false
		}
		return t.same(x.X, y.X) && t.same(x.Y, y.Y)
	case *ast.CallExpr:
		y, ok := b.(*ast.CallExpr)
		if !ok || !info.Types[x.Fun].IsType() || !info.Types[y.Fun].IsType() {
			return false
		}
		c := t.kind(x)
		return (c == integer || c == floating || c == imaginary || c == boolean) && t.same(x.Args[0], y.Args[0])
	case *ast.SelectorExpr:
		y, ok := b.(*ast.SelectorExpr)
		if !ok || info.Uses[x.Sel] != info.Uses[y.Sel] {
			return false
		}
		s := info.Selections[x]
		return s == nil || s.Kind() == types.FieldVal && t.same(x.X, y.X)
	case *ast.StarExpr:
		y, ok := b.(*ast.StarExpr)
		return ok && t.same(x.X, y.X)
	case *ast.IndexExpr:
		y, ok := b.(*ast.IndexExpr)
		return ok && t.same(x.X, y.X) && t.same(x.Index, y.Index)
	}
	return false
}

// unchanged returns e without brackets and without conversions that keep the value as it is.
func (t *turns) unchanged(e ast.Expr) ast.Expr {
	for {
		e = ast.Unparen(e)
		x, ok := e.(*ast.CallExpr)
		if !ok || !t.f.p.info.Types[x.Fun].IsType() || t.f.p.info.Types[e].Value != nil {
			return e
		}
		from, to := t.typeOf(x.Args[0]), t.typeOf(e)
		if a, b := t.kind(x.Args[0]), t.kind(e); a == integer && b == integer {
			if a, b := kindOf(from), kindOf(to); a.bits != b.bits || a.signed != b.signed {
				return e
			}
		} else if !types.Identical(types.Unalias(from).Underlying(), types.Unalias(to).Underlying()) {
			return e
		}
		e = x.Args[0]
	}
}

// sides does an assignment to l. If it reads l, too, as l += r does, then reads is set.
func (t *turns) sides(l ast.Expr, right part, reads bool) {
	list := t.operands(l)
	t.earlyPlace(l)
	if x, ok := l.(*ast.IndexExpr); ok && t.kind(x.X) == table {
		t.step(right)
		each(list, t.walk)
		each(list, t.late)
		if reads {
			t.late(part{e: l})
		}
		return
	}
	t.early(right)
	each(list, t.walk)
	each(list, t.safe)
	t.walk(right)
	if reads {
		t.late(part{e: l})
		t.late(right)
		return
	}
	t.late(right)
	t.lateParts(l)
	t.add(l, asTarget)
}

// looksAt reports whether page code finds out before the right side of an assignment is
// evaluated whether there is a place l.
func (t *turns) looksAt(l ast.Expr) bool {
	switch x := l.(type) {
	case *ast.Ident, *ast.StarExpr:
		return false
	case *ast.SelectorExpr:
		s := t.f.p.info.Selections[x]
		if s == nil {
			return false
		}
		at := s.Recv()
		for _, i := range s.Index()[:len(s.Index())-1] {
			if _, ok := types.Unalias(at).Underlying().(*types.Pointer); ok {
				return true
			}
			at = types.Unalias(at).Underlying().(*types.Struct).Field(i).Type()
		}
	}
	return t.f.inPlace(l, t.typeOf(l))
}

// update does l op= r. r is nil for l++.
func (t *turns) update(l ast.Expr, op token.Token, r ast.Expr) {
	l = ast.Unparen(l)
	right := part{e: r}
	if op != token.SHL && op != token.SHR {
		right.to = t.typeOf(l)
	}
	if x, ok := l.(*ast.IndexExpr); ok && t.kind(x.X) == table && (op == token.QUO || op == token.REM) {
		list := t.operands(l)
		t.early(list[0])
		t.earlyKey(types.Unalias(t.typeOf(x.X)).Underlying().(*types.Map), list[1])
		t.early(right)
		each(list, t.finish)
		t.add(l, asValue)
		t.finish(right)
	} else {
		t.sides(l, right, true)
	}
	t.f.leads(l, nil, func(e ast.Expr) { t.read(part{e: e}) }) // see hold
	t.read(part{e: l})
	t.read(right)
}

// The rest is about how Go keeps values.

// direct reports whether an interface has a value of type t itself, and not its address.
func direct(t types.Type) bool {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Pointer, *types.Map, *types.Chan, *types.Signature:
		return true
	case *types.Struct:
		return u.NumFields() == 1 && direct(u.Field(0).Type())
	case *types.Array:
		return u.Len() == 1 && direct(u.Elem())
	}
	return false
}

// byAddress reports whether the function that makes the value of an interface gets the address
// of a value with the type from.
func (t *turns) byAddress(from types.Type) bool {
	size, align := t.f.b.prog.sizes.Sizeof(from), t.f.b.prog.sizes.Alignof(from)
	if size == 2 && align == 2 || (size == 4 || size == 8) && align == size && !hasPointer(from) {
		return false
	}
	for {
		switch u := types.Unalias(from).Underlying().(type) {
		case *types.Struct:
			if u.NumFields() == 1 {
				from = u.Field(0).Type()
				continue
			}
		case *types.Array:
			if u.Len() == 1 {
				from = u.Elem()
				continue
			}
		case *types.Slice:
			return false
		case *types.Basic:
			return u.Info()&types.IsString == 0
		}
		return true
	}
}

// packed reports whether Go makes a number or a text of a key of the map m that is a struct or
// an array. Then it copies the key first.
func (t *turns) packed(m *types.Map) bool {
	key := m.Key()
	for {
		switch u := types.Unalias(key).Underlying().(type) {
		case *types.Struct:
			if u.NumFields() == 1 && u.Field(0).Name() != "_" {
				key = u.Field(0).Type()
				continue
			}
		case *types.Array:
			if u.Len() == 1 {
				key = u.Elem()
				continue
			}
		case *types.Basic:
			if key == m.Key() {
				return false
			} else if u.Info()&types.IsString != 0 {
				return t.f.b.prog.sizes.Sizeof(m.Elem()) <= 128
			}
		default:
			if key == m.Key() {
				return false
			}
		}
		size := t.f.b.prog.sizes.Sizeof(key)
		return (size == 4 || size == 8) && t.memory(key) && t.f.b.prog.sizes.Sizeof(m.Elem()) <= 128
	}
}

// slow reports whether the functions for the map m get the address of a key.
func (t *turns) slow(m *types.Map) bool {
	sizes := t.f.b.prog.sizes
	if sizes.Sizeof(m.Elem()) > 128 {
		return true
	}
	switch u := types.Unalias(m.Key()).Underlying().(type) {
	case *types.Pointer, *types.Chan:
		return false
	case *types.Basic:
		if size := sizes.Sizeof(u); u.Info()&types.IsInteger != 0 {
			return size != 4 && size != 8
		}
		return u.Info()&types.IsString == 0
	}
	return true
}

// byPart reports whether Go compares two structs or arrays of this type part by part, and
// not with a function.
func (t *turns) byPart(of types.Type) bool {
	sizes := t.f.b.prog.sizes
	switch u := types.Unalias(of).Underlying().(type) {
	case *types.Array:
		b, simple := types.Unalias(u.Elem()).Underlying().(*types.Basic)
		return u.Len() <= 1 || simple && b.Info()&types.IsString == 0 && (u.Len() <= 4 || sizes.Sizeof(u) <= 16)
	case *types.Struct:
		fields := slices.Collect(u.Fields())
		at := sizes.Offsetsof(fields)
		end := func(i int) int64 { return at[i] + sizes.Sizeof(fields[i].Type()) }
		words := int64(0)
		for i := 0; i < len(fields); {
			first := i
			i++
			if fields[first].Name() == "_" {
				continue
			}
			for i < len(fields) && fields[i].Name() != "_" && end(i-1) == at[i] && t.memory(fields[i].Type()) {
				i++ // it reads them together
			}
			words += (end(i-1) - at[first] + 7) / 8
		}
		return words <= 4
	}
	return true
}

// beginning says when Go's compiler looks at the operands of a comparison.
type beginning int

const (
	whenNeeded beginning = iota // when it needs them, like all else that is late
	atOnce                      // before that
	backwards                   // the same, but the right one first
)

// begins says this for two structs or arrays, or for a part of them. When Go compares them
// part by part, the first part counts. See walk/compare.go in Go's compiler.
func (t *turns) begins(of types.Type) beginning {
	if !t.byPart(of) {
		return atOnce
	}
	switch u := types.Unalias(of).Underlying().(type) {
	case *types.Interface:
		return backwards
	case *types.Basic:
		if u.Info()&types.IsString != 0 {
			return atOnce
		}
	case *types.Array:
		if u.Len() > 0 {
			return t.begins(u.Elem())
		}
		return atOnce
	case *types.Struct:
		for f := range u.Fields() {
			switch {
			case f.Name() == "_":
			case classOf(f.Type()) == text: // it compares the lengths first
				return whenNeeded
			default:
				return t.begins(f.Type())
			}
		}
		return atOnce
	}
	return whenNeeded
}

// memory reports whether two values of this type are equal if all their bytes are.
func (t *turns) memory(of types.Type) bool {
	switch u := types.Unalias(of).Underlying().(type) {
	case *types.Basic:
		return u.Info()&(types.IsInteger|types.IsBoolean) != 0
	case *types.Pointer, *types.Chan:
		return true
	case *types.Array:
		return u.Len() == 0 || t.memory(u.Elem())
	case *types.Struct:
		sizes := t.f.b.prog.sizes
		size := int64(0)
		for f := range u.Fields() {
			if f.Name() == "_" || !t.memory(f.Type()) {
				return false
			}
			size += sizes.Sizeof(f.Type())
		}
		return u.NumFields() == 1 || size == sizes.Sizeof(u) // nothing is unused
	}
	return false
}
