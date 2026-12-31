package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"math"
	"strconv"
)

// Every other number of the type uint32 is larger than the whole numbers that engines keep in
// 32 bits. Safari's keeps it like a fraction then, and takes ten times as long for the next
// step. But hashes, random numbers and colors seldom need more of a variable than its lowest 32
// bits, and these are the same in a signed number.
//
// So where such a variable belongs to code that runs often, it has some number whose lowest 32
// bits are right, see half. What needs its value gets v>>>0, and sum takes v as it is. An
// operation that gives it a value ends with |0 in place of >>>0.

// half has what such a variable can be: the signed number, or the value itself.
var half = span{word.lo, math.MaxUint32}

// A sign says whether a variable is kept in this way.
type sign struct {
	gets  bool // whether its function gives it a value
	gain  int  // how much of the code around it needs only its bits, less that which needs its value
	loops int  // how many loops are around it
	asked bool // someone has asked, so the answer stays the same
	is    bool
}

// bits finds the variables in d for which that can be worth it.
func (r *ranges) bits(d ast.Decl) {
	var around []ast.Node
	ast.Inspect(d, func(n ast.Node) bool {
		if n == nil {
			around = around[:len(around)-1]
			return true
		}
		if id, ok := n.(*ast.Ident); ok {
			if v, _ := r.p.info.ObjectOf(id).(*types.Var); r.unsigned(v) {
				s := r.signs[v]
				if s == nil {
					s = &sign{}
					r.signs[v] = s
				}
				loops := r.inLoops(around, id)
				gain, gets := r.needs(around, id)
				s.gets = s.gets || gets
				s.loops = max(s.loops, loops)
				s.gain += gain << (3 * min(loops, 5))
			}
		}
		around = append(around, n)
		return true
	})
}

// unsigned reports whether v is a variable of the type uint32 that only its function changes, and
// that can become too large for a signed number.
func (r *ranges) unsigned(v *types.Var) bool {
	if v == nil || v.IsField() || v.Kind() == types.ResultVar || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() ||
		classOf(v.Type()) != integer || kindOf(v.Type()) != (intKind{bits: 32}) || r.b.prog.boxed(v) {
		return false
	}
	c := r.vars[v]
	return c == nil || c.loop == nil && !c.is.in(word)
}

// inLoops returns how many loops in around run e again and again.
func (r *ranges) inLoops(around []ast.Node, e ast.Node) int {
	n := 0
	for i, a := range around {
		in := e
		if i+1 < len(around) {
			in = around[i+1]
		}
		switch a := a.(type) {
		case *ast.ForStmt:
			if in != a.Init {
				n++
			}
		case *ast.RangeStmt:
			if in != a.X {
				n++
			}
		case *ast.FuncLit:
			if r.often[a.Pos()] {
				n++
			}
		}
	}
	return n
}

// needs returns 1 if the code around the variable e needs only its lowest 32 bits, -1 if it needs
// its value, and 0 if it hands it on to another variable of this kind. gets says that e gets a
// new value there.
func (r *ranges) needs(around []ast.Node, e ast.Expr) (gain int, gets bool) {
	handed := func(l ast.Expr) (int, bool) {
		if id, ok := ast.Unparen(l).(*ast.Ident); ok {
			if v, _ := r.p.info.ObjectOf(id).(*types.Var); blank(id) || r.unsigned(v) {
				return 0, false
			}
		}
		return -1, false
	}
	for i := len(around) - 1; i >= 0; i-- {
		switch x := around[i].(type) {
		case *ast.ParenExpr:
			e = x
			continue
		case *ast.UnaryExpr:
			return 1, false
		case *ast.BinaryExpr:
			if bitwise(x.Op) && (e == x.X || !shift(x.Op)) {
				return 1, false
			}
		case *ast.IncDecStmt:
			return 1, true
		case *ast.AssignStmt:
			if op, ok := assignOps[x.Tok]; ok {
				if bitwise(op) && (e == x.Lhs[0] || !shift(op)) {
					return 1, e == x.Lhs[0]
				}
				return -1, e == x.Lhs[0]
			}
			for i, l := range x.Lhs {
				if l == e {
					return 0, true
				}
				if len(x.Rhs) == len(x.Lhs) && x.Rhs[i] == e {
					return handed(l)
				}
			}
		case *ast.ValueSpec:
			for i, name := range x.Names {
				if name == e {
					return 0, true
				}
				if len(x.Values) == len(x.Names) && x.Values[i] == e {
					return handed(name)
				}
			}
		case *ast.RangeStmt:
			if e == x.Key || e == x.Value {
				return 0, true
			}
		case *ast.Field:
			return 0, false // the value of a parameter comes from outside
		case *ast.CallExpr:
			if t := r.p.info.TypeOf(x); r.p.info.Types[x.Fun].IsType() && classOf(t) == integer && kindOf(t).bits <= 32 {
				return 1, false
			}
		}
		break
	}
	return -1, false
}

func shift(op token.Token) bool { return op == token.SHL || op == token.SHR }

// bitwise reports whether the lowest bits of a result need no more than those of the operands. For
// a shift to the right, that is so with 32 bits, as JavaScript begins with the unsigned number.
func bitwise(op token.Token) bool {
	switch op {
	case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT, token.SHL, token.SHR:
		return true
	}
	return false
}

// signed reports whether the local variable v is kept as a signed number, though its type has none.
func (f *fn) signed(v *types.Var) bool {
	s := f.ranges().signs[v]
	if s == nil || !s.gets || s.gain <= 0 {
		return false
	}
	if !s.asked {
		f.wished("", s.loops)
		h := f.b.heat
		s.asked, s.is = true, h != nil && f.d.heat+s.loops >= most && (h.job || !f.b.library(f.d))
	}
	return s.is
}

// got returns the value of the local variable v.
func (f *fn) got(v *types.Var) js {
	name := call(f.local(v))
	if !f.signed(v) {
		return name
	}
	return f.wrap(name, half, kindOf(v.Type()))
}

// lowest returns the code that gives the local variable v this value.
func (f *fn) lowest(v *types.Var, value string) string {
	if !f.signed(v) {
		return value
	}
	if n, err := strconv.ParseUint(value, 10, 32); err == nil {
		return strconv.Itoa(int(int32(n)))
	}
	x, ok := f.raws[value]
	switch {
	case !ok || x.bits < 32:
		x = raw{js: js{value, precAssign}, span: half}
		if nameOnly.MatchString(value) {
			x.prec = precCall
		}
	case x.span == half && nameOnly.MatchString(x.s): // another variable of this kind
		return x.s
	}
	if x.span.in(word) {
		return x.at(precAssign)
	}
	return binary(x.js, "|", precBitOr, call("0")).at(precAssign)
}

// readAs notes that v was read from a list or a field of the type t.
func (f *fn) readAs(v js, t types.Type) js {
	if classOf(t) == integer && kindOf(t) == (intKind{bits: 32}) {
		f.raws[v.s] = raw{js: binary(v, "|", precBitOr, call("0")), span: word, bits: 32, read: true}
	}
	return v
}

// asWord returns v, which is x with its wrap, as a signed number if it was read from a list or a
// field, and that runs often. Then the sum is one of small numbers, too.
func (f *fn) asWord(v js, x raw) raw {
	if o, ok := f.raws[v.s]; ok && o.read && f.hot() {
		return o
	}
	return x
}

// rotated translates bits.RotateLeft32 in place of a call, if that runs often.
func (f *fn) rotated(args []ast.Expr, arg func(i int) js) (js, bool) {
	k := intKind{bits: 32}
	if len(f.spares) == 0 || !f.ranges().of(args[1]).exact() || !f.hot() {
		return js{}, false
	}
	x, by := f.raw(arg(0), k.all(), k).at(precAssign), arg(1).at(precAssign)
	first, n := call(x), call(by)
	if !nameOnly.MatchString(x) {
		x = f.spare(by)
		first = call("(" + x + "=" + first.s + ")")
	}
	// JavaScript takes the lowest 5 bits of the number of places.
	back := js{"-" + by, precUnary}
	if v, ok := f.ranges().constant(args[1]); ok {
		c := int(v) & 31
		n, back = call(strconv.Itoa(c)), call(strconv.Itoa(-c&31))
	} else if !nameOnly.MatchString(by) {
		by = f.spare(x)
		n, back = call("("+by+"="+n.s+")"), js{"-" + by, precUnary}
	}
	return f.wrap(binary(binary(first, "<<", precShift, n), "|", precBitOr, binary(call(x), ">>>", precShift, back)), word, k), true
}
