package emit

import (
	"go/ast"
	"go/token"
	"math"
	"slices"
	"strconv"
)

// This file translates calculations with integers to what JavaScript can do by itself,
// where the bounds of the numbers allow that, see ranges.go. The rest is in arith.

// raw is an integer as it is before wrap has brought it into the range of its type. Its
// lowest bits are right, and it lies within span. Most operations need no more of their
// operands, so a+b+c gets one wrap at its end.
type raw struct {
	js
	span
	bits int // how many of the lowest bits are right

	// It is a value that nothing has calculated yet, with |0 behind it.
	read bool
}

// word is what the operators of JavaScript for bits give.
var word = span{-1 << 31, 1<<31 - 1}

// raw returns the integer v of the type k as it was before its wrap, if it has one. s has
// its bounds.
func (f *fn) raw(v js, s span, k intKind) raw {
	if o, ok := f.raws[v.s]; ok && o.bits >= k.bits && !o.read {
		return o
	}
	return raw{js: v, span: s, bits: 64}
}

// wrap brings v, which lies in s, into the range of the type k.
func (f *fn) wrap(v js, s span, k intKind) js {
	w := wrap(v, k)
	f.raws[w.s] = raw{js: v, span: s, bits: k.bits}
	return w
}

// sum translates an operation on integers of the type k. It returns false if JavaScript
// needs more help for that.
func (f *fn) sum(n ast.Node, op token.Token, k intKind, l, r js) (js, bool) {
	a, b := f.spans(n)
	s := exactly(op, a, b)
	known := a.exact() && b.exact()
	fits := known && s.exact() && s.in(k.all())
	x, y := f.raw(l, a, k), f.raw(r, b, k)
	zero := call("0")
	switch op {
	case token.ADD, token.SUB, token.MUL:
		prec := precAdd
		if op == token.MUL {
			prec = precMul
		}
		if fits {
			v := binary(l, op.String(), prec, r)
			if op == token.MUL && (a.lo < 0 || b.lo < 0) { // which can give -0
				v = binary(v, "+", precAdd, zero)
			}
			return v, true
		}
		if op == token.MUL && k.bits == 32 {
			v := call("Math.imul(" + x.at(precAssign) + "," + y.at(precAssign) + ")")
			if k.signed {
				return v, true
			}
			return f.wrap(v, word, k), true
		}
		if op != token.MUL {
			x, y = f.asWord(l, x), f.asWord(r, y)
		}
		if s = exactly(op, x.span, y.span); !k.wide() && s.exact() {
			return f.wrap(binary(x.js, op.String(), prec, y.js), s, k), true
		}
	case token.QUO:
		if !known || b.has(0) || !s.in(k.all()) {
			break
		}
		v := binary(l, "/", precMul, r)
		if s.in(word) {
			return binary(v, "|", precBitOr, zero), true
		}
		v = call("Math.trunc(" + v.s + ")")
		if a.lo < 0 || b.lo < 0 {
			v = binary(v, "+", precAdd, zero)
		}
		return v, true
	case token.REM:
		// In browsers, % takes long for numbers with more than 32 bits, see $mod.
		if !known || b.has(0) || a.hi == math.MaxUint32 && k.wide() {
			break
		}
		v := binary(l, "%", precMul, r)
		if a.lo < 0 {
			v = binary(v, "+", precAdd, zero)
		}
		return v, true
	case token.AND, token.OR, token.XOR, token.AND_NOT:
		if k.wide() && !(a.in(word) && b.in(word)) {
			// A mask leaves only bits that JavaScript looks at.
			if op != token.AND || !known || !(a.within(0, word.hi) || b.within(0, word.hi)) {
				break
			}
		}
		if k.bits == 32 {
			l, r = x.js, y.js
		}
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
		if k.bits != 32 || k.signed || s.hi <= word.hi {
			return v, true
		}
		return f.wrap(v, word, k), true
	case token.SHL:
		switch {
		case !b.within(0, 31):
		case fits && a.in(word) && s.in(word):
			return binary(l, "<<", precShift, r), true
		case !k.wide():
			v := binary(x.js, "<<", precShift, r)
			if k.bits == 32 && k.signed {
				return v, true
			}
			return f.wrap(v, word, k), true
		}
		if fits && b.lo == b.hi && b.lo >= 0 {
			return binary(l, "*", precMul, call(strconv.FormatFloat(math.Ldexp(1, int(b.lo)), 'f', -1, 64))), true
		}
	case token.SHR:
		if k.bits != 32 {
			x.js = l
		}
		switch {
		case !b.within(0, 31):
		case a.in(word) && k.signed:
			return binary(x.js, ">>", precShift, r), true
		case a.within(0, math.MaxUint32):
			return binary(x.js, ">>>", precShift, r), true
		}
		if known && b.lo == b.hi && b.lo >= 0 && b.lo < 64 {
			return call("Math.floor(" + binary(l, "/", precMul, call(strconv.FormatFloat(math.Ldexp(1, int(b.lo)), 'f', -1, 64))).s + ")"), true
		}
	}
	return js{}, false
}

// exact reports whether all of these integers are numbers in JavaScript, and never a BigInt.
func (f *fn) exact(list []ast.Expr) bool {
	return !slices.ContainsFunc(list, func(e ast.Expr) bool { return !f.ranges().of(e).exact() })
}

// reaches reports whether the array in x has an element for each index that x can have.
func (f *fn) reaches(x *ast.IndexExpr) bool {
	return f.ranges().of(x.Index).within(0, float64(arrayIn(f.typeOf(x.X)).Len()-1))
}

// spans returns the bounds of the two operands of n, an operation as arith gets it.
func (f *fn) spans(n ast.Node) (a, b span) {
	r := f.ranges()
	switch x := n.(type) {
	case *ast.BinaryExpr:
		return r.of(x.X), r.of(x.Y)
	case *ast.UnaryExpr:
		return before(x.Op), r.of(x.X)
	case *ast.AssignStmt:
		return r.of(x.Lhs[0]), r.of(x.Rhs[0])
	case *ast.IncDecStmt:
		return r.of(x.X), span{1, 1}
	}
	return anything, anything
}

// resize returns the conversion of the integer e of the type a to the type b. v is e.
func (f *fn) resize(e ast.Expr, v js, a, b intKind) js {
	s := f.ranges().of(e)
	switch {
	case s.in(b.all()) && s.exact():
		return v
	case b.wide():
		if a.signed == b.signed {
			return v
		}
		return f.wide("$as", b, v)
	case a.wide() && !s.exact():
		return wrap(call(f.use("$low")+"("+v.s+")"), b)
	}
	o := f.raw(v, s, b)
	return f.wrap(o.js, o.span, b)
}
