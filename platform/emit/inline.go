package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Engines put the code of small functions in place of their calls, but only up to a limit,
// and the loop of a calculation is soon beyond it. Firefox also decides about that only once,
// after a few rounds. So where page code runs often, see hot, this file writes what the pieces
// of the runtime do for ordinary numbers in place of the calls.
//
// All of it has the form
//
//	(ask?quick:usual)
//
// The usual code is what stands in places that seldom run. So the quick one only has to be
// right where the answer is yes.

// A name has a value that is there already. Looking at it does nothing, and can't fail. The
// second form stands for a package variable or a function, see ref.
var nameOnly = regexp.MustCompile("^(?:[\\w$]+|\x00[0-9]+\x00)$")

// spare returns a local variable for a moment. Its name doesn't occur in the given code, which
// uses such variables, too.
func (f *fn) spare(code ...string) string {
	names := &f.spares[len(f.spares)-1]
	for _, n := range *names {
		if !slices.ContainsFunc(code, func(c string) bool { return hasName(c, n) }) {
			return n
		}
	}
	n := f.temp()
	*names = append(*names, n)
	return n
}

// hasName reports whether the name n stands in code.
func hasName(code, n string) bool {
	part := func(i int) bool { return i >= 0 && i < len(code) && nameOnly.MatchString(code[i:i+1]) }
	for i := 0; ; i++ {
		at := strings.Index(code[i:], n)
		if at < 0 {
			return false
		}
		if i += at; !part(i-1) && !part(i+len(n)) {
			return true
		}
	}
}

// spared puts the declaration of the spare variables of the function that ends here at its
// beginning.
func (f *fn) spared() {
	last := len(f.spares) - 1
	names, at := f.spares[last], f.begins[last]
	f.spares, f.begins = f.spares[:last], f.begins[:last]
	if len(names) == 0 {
		return
	}
	code := f.out.String()
	f.out.Reset()
	f.out.WriteString(code[:at] + f.margin() + "let " + strings.Join(names, ",") + ";" + code[at:])
}

// easy translates the integer e if that takes no more than the operators of JavaScript, and
// nothing in it can do more than give a number.
func (f *fn) easy(e ast.Expr) (js, bool) {
	r := f.ranges()
	if f.known(e) != nil {
		_, number := r.constant(e)
		return f.expr(e), number
	}
	if name := f.kept[e]; name != "" {
		return call(name), r.of(e).exact()
	}
	t := f.typeOf(e)
	if t == nil || classOf(t) != integer {
		return js{}, false
	}
	k := kindOf(t)
	switch x := e.(type) {
	case *ast.ParenExpr:
		return f.easy(x.X)
	case *ast.Ident, *ast.SelectorExpr:
		if r.of(e).exact() && f.simple(e) {
			return f.expr(e), true
		}
	case *ast.UnaryExpr:
		v, ok := f.easy(x.X)
		switch {
		case !ok:
		case x.Op == token.ADD:
			return v, true
		case x.Op == token.SUB:
			return f.sum(x, token.SUB, k, call("0"), v)
		case x.Op == token.XOR:
			return f.sum(x, token.SUB, k, js{"-1", precUnary}, v)
		}
	case *ast.BinaryExpr:
		l, ok := f.easy(x.X)
		if !ok {
			break
		}
		if x.Op == token.SHL || x.Op == token.SHR {
			if f.known(x.Y) == nil {
				break
			}
			return f.sum(x, x.Op, k, l, f.count(x.Y))
		}
		if v, ok := f.easy(x.Y); ok {
			return f.sum(x, x.Op, k, l, v)
		}
	case *ast.CallExpr:
		fun := f.p.info.Types[x.Fun]
		if len(x.Args) != 1 {
			break
		}
		a := x.Args[0]
		if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && fun.IsBuiltin() && id.Name == "len" {
			if classOf(f.typeOf(a)) == slice && f.simple(a) {
				return call(f.expr(a).at(precCall) + ".n"), true
			}
			break
		}
		if !fun.IsType() || classOf(f.typeOf(a)) != integer {
			break
		}
		if v, ok := f.easy(a); ok && (r.of(a).in(k.all()) || !k.wide()) {
			return f.resize(a, v, kindOf(f.typeOf(a)), k), true
		}
	}
	return js{}, false
}

// simple reports whether e is a variable, or a field of one.
func (f *fn) simple(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return f.kept[x] == "" && f.p.info.Types[x].IsValue()
	case *ast.SelectorExpr:
		s := f.p.info.Selections[x]
		if s == nil {
			return f.p.info.Types[x].IsValue()
		}
		return s.Kind() == types.FieldVal && f.kept[x] == "" && f.simple(x.X)
	}
	return false
}

// A guess is what JavaScript gets for an integer without looking whether there is a place for
// all digits on the way.
type guess struct {
	js
	is  span    // its bounds
	off float64 // if it isn't exact, it's at least this far from 0
}

// guess translates the integer e in this way if it can. asks gets what has to be true for it: that
// variables aren't a BigInt.
func (f *fn) guess(e ast.Expr, asks *[]string) (guess, bool) {
	r := f.ranges()
	if v, ok := f.easy(e); ok {
		return guess{v, r.of(e), math.Inf(1)}, true
	}
	t := f.typeOf(e)
	if t == nil || classOf(t) != integer || !kindOf(t).wide() {
		return guess{}, false
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident, *ast.SelectorExpr:
		if !f.simple(x) && f.kept[e] == "" {
			break
		}
		v := f.expr(x)
		if ask := "typeof " + v.at(precUnary) + `=="number"`; !slices.Contains(*asks, ask) {
			*asks = append(*asks, ask)
		}
		all := r.of(x)
		return guess{v, span{max(all.lo, -safe), min(all.hi, safe)}, math.Inf(1)}, true
	case *ast.BinaryExpr:
		if x.Op != token.ADD && x.Op != token.SUB && x.Op != token.MUL {
			break
		}
		a, ok := f.guess(x.X, asks)
		if !ok {
			break
		}
		b, ok := f.guess(x.Y, asks)
		if !ok {
			break
		}
		prec := precAdd
		if x.Op == token.MUL {
			prec = precMul
		}
		return guess{binary(a.js, x.Op.String(), prec, b.js), exactly(x.Op, a.is, b.is), off(x.Op, a, b)}, true
	}
	return guess{}, false
}

// off returns how far from 0 the result of a step is at least if it isn't exact. That can have
// two reasons.
//
// Both operands are right, and the result has more than 53 bits. Then it lies behind safe.
//
// Or an operand is wrong already. A product with it is at least as large, unless the other one
// is 0. Then it's 0, as it has to be. A sum is at least as large if the other one has the same
// sign. If not, the other one can bring it back by as much as its bounds allow.
func off(op token.Token, a, b guess) float64 {
	far := math.Inf(1)
	if !exactly(op, a.is, b.is).exact() {
		far = safe
	}
	if op == token.SUB {
		b.is = span{-b.is.hi, -b.is.lo}
	}
	same := a.is.lo >= 0 && b.is.lo >= 0 || a.is.hi <= 0 && b.is.hi <= 0
	for _, x := range [][2]guess{{a, b}, {b, a}} {
		n := x[0].off
		if op != token.MUL && !same && !math.IsInf(n, 0) {
			n -= max(-x[1].is.lo, x[1].is.hi)
		}
		far = min(far, n)
	}
	return far
}

// A slot is an element of a slice or an array, as code that runs often looks for it.
type slot struct {
	first string // what has to be there before the question, or ""
	ask   string // whether there is such an element
	quick string // the element, then
	args  string // the list and the index, for the usual way
}

// slot finds the element x. It returns false where that's done as everywhere else. value is the
// code of what is stored there after that, or "".
func (f *fn) slot(x *ast.IndexExpr, value string) (slot, bool) {
	if len(f.spares) == 0 || !f.calm(x.Index) || !f.hot() {
		return slot{}, false
	}
	t, r := f.typeOf(x.X), f.ranges()
	var list js
	if classOf(t) == slice {
		list = f.expr(x.X)
	} else {
		list = f.array(x)
	}
	var asks []string
	g, once := f.guess(x.Index, &asks)
	if _, easy := f.easy(x.Index); easy || f.steps(x.Index) == 0 || g.off <= longest {
		// An index lies below the length of a list. So one that isn't exact is no index.
		once, asks = false, nil
	} else if value != "" && !steadyValue.MatchString(value) && f.acting(x.Index) {
		once, asks = false, nil // it can fail, and has to do that before the value
	}
	was := f.whole
	f.whole = was || once
	at := f.expr(x.Index).at(precAssign)
	f.whole = was

	var o slot
	name := list.at(precAssign)
	if !nameOnly.MatchString(name) {
		n := f.spare(value, at)
		o.first = n + "=" + name + ","
		name = n
	}
	is, i := r.of(x.Index), at
	look := i
	switch {
	case nameOnly.MatchString(at):
	case once:
		is, i = g.is, f.spare(value, name)
		look = "(" + i + "=" + g.at(precAssign) + ")"
	default:
		i = f.spare(value, name)
		o.first += i + "=" + at + ","
		at, look = i, i
	}
	if is.lo < 0 {
		asks = append(asks, look+">=0")
		look = i
	}
	if a := arrayIn(t); a != nil {
		o.quick = name + "[" + i + "]"
		look += "<" + strconv.FormatInt(a.Len(), 10)
	} else {
		o.quick = name + ".a[" + name + ".o+" + i + "]"
		look += "<" + name + ".n"
	}
	o.ask = strings.Join(append(asks, look), "&&")
	o.args = name + "," + at
	return o, true
}

// slotted returns the expression that puts value into the element x, if that runs often. from has
// what value is made of.
func (f *fn) slotted(x *ast.IndexExpr, piece, value string, from []ast.Expr) (string, bool) {
	t := f.typeOf(x.X)
	steady := steadyValue.MatchString(value)
	if !steady && (len(from) == 0 || !f.calm(from...)) {
		return "", false
	}
	o, ok := f.slot(x, value)
	if !ok {
		return "", false
	}
	if !steady { // Go looks at the index when it has the value
		n := f.spare(o.first, o.ask, o.quick)
		o.first += n + "=" + value + ","
		value = n
	}
	return o.first + o.ask + "?" + o.quick + "=" + value + ":" + f.accessor(piece, t) + "(" + o.args + "," + value + ")", true
}

// A value that is there already, or a number.
var steadyValue = regexp.MustCompile("^(?:-?[\\w$]+|-?[0-9]*\\.[0-9]+(?:e-?[0-9]+)?|\x00[0-9]+\x00)$")

// calm reports whether nothing in the expressions calls a function that can change variables.
func (f *fn) calm(list ...ast.Expr) bool {
	calm := true
	for _, e := range list {
		ast.Inspect(e, func(n ast.Node) bool {
			if e, ok := n.(ast.Expr); ok && f.kept[e] != "" {
				return false
			}
			switch x := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.UnaryExpr:
				calm = calm && x.Op != token.ARROW
			case *ast.CallExpr:
				fun, fn := f.p.info.Types[x.Fun], named(f.p, x.Fun)
				calm = calm && (fun.IsType() || fun.IsBuiltin() || fn != nil && f.b.prog.standard(fn.Pkg()) && !f.b.prog.callsBack(fn))
			}
			return calm
		})
	}
	return calm
}

// together translates the integer e, for which usual has the code. In it, each step that can
// need more than 53 bits asks for itself whether it does. For several steps, it's enough to ask once
// whether the variables in e are small.
func (f *fn) together(e ast.Expr, usual func() js) js {
	if f.whole || long(e) || f.steps(e) < 2 {
		return usual()
	}
	ask, quick, ok := f.limited(e)
	if !ok || !f.hot() {
		return usual()
	}
	f.whole = true
	v := usual()
	f.whole = false
	return call("(" + ask + "?" + quick.at(precAssign) + ":" + v.at(precAssign) + ")")
}

// long reports whether e has so many parts that it takes too long to look at them again and again.
func long(e ast.Expr) bool {
	n := 0
	ast.Inspect(e, func(ast.Node) bool {
		n++
		return n <= 100
	})
	return n > 100
}

// steps returns how many steps of e need help.
func (f *fn) steps(e ast.Expr) int {
	if f.known(e) != nil || f.kept[e] != "" || f.typeOf(e) == nil || classOf(f.typeOf(e)) != integer {
		return 0
	}
	n := 0
	switch x := e.(type) {
	case *ast.ParenExpr:
		return f.steps(x.X)
	case *ast.UnaryExpr:
		n = f.steps(x.X)
	case *ast.BinaryExpr:
		n = f.steps(x.X) + f.steps(x.Y)
	case *ast.CallExpr:
		if f.p.info.Types[x.Fun].IsType() {
			return f.steps(x.Args[0])
		}
		return 0
	default:
		return 0
	}
	if _, ok := f.easy(e); !ok && kindOf(f.typeOf(e)).wide() {
		n++
	}
	return n
}

// limited returns the code of e for small values of the variables in it, and the question whether
// they are that small. It looks for the largest bound with which no step needs help.
func (f *fn) limited(e ast.Expr) (ask string, quick js, ok bool) {
	r := f.ranges()
	type variable struct {
		text, code string
		is         span
	}
	var list []variable
	ast.Inspect(e, func(n ast.Node) bool {
		x, ok := n.(ast.Expr)
		if !ok || f.known(x) != nil || f.p.info.Types[x].IsType() {
			return false
		}
		if t := f.typeOf(x); t == nil || classOf(t) != integer || f.kept[x] == "" && !f.simple(x) {
			return true
		}
		v := variable{types.ExprString(x), f.expr(x).at(precCall), r.of(x)}
		if !slices.Contains(list, v) {
			list = append(list, v)
		}
		return false
	})
	defer func(was map[string]raw) { f.raws, r.small = was, nil }(f.raws)
	for _, most := range smalls {
		r.small, f.raws = map[string]span{}, map[string]raw{}
		for _, v := range list {
			r.small[v.text] = span{max(v.is.lo, -most), min(v.is.hi, most)}
		}
		if quick, ok = f.easy(e); !ok {
			continue
		}
		var asks []string
		for _, v := range list {
			if v.is.hi > most {
				asks = append(asks, v.code+"<="+number(most))
			}
			if v.is.lo < -most {
				asks = append(asks, v.code+">=-"+number(most))
			}
		}
		return strings.Join(asks, "&&"), quick, len(asks) > 0
	}
	return "", js{}, false
}

// smalls has the bounds that limited tries. They are short as code.
var smalls = func() (list []float64) {
	for n := 1e15; n >= 1e6; n /= 10 {
		for _, d := range []float64{10, 5, 2} {
			list = append(list, n/10*d)
		}
	}
	return
}()
