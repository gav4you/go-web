package emit

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// A loop can go over a function, which calls the body of the loop for each round:
//
//	for x := range list.All() {
//
// The body is a function of its own in JavaScript, so a statement in there can't just
// leave the loop. Instead, the body returns where to go: nothing for the next round, 0 for
// what follows the loop, another number for a loop or switch further out, and a list with
// the result for the end of the function around. The code behind the loop goes there.

// frame is a loop or a switch around a statement.
type frame struct {
	label string // with a colon, or ""
	loop  bool
	over  *over        // for a loop over a function
	to    types.Object // the label for which there is a block or loop that isn't in the Go code, see goto.go
	on    string       // the variable to set before a jump out of this block
}

// over is what the body of a loop over a function returns apart from nothing and 0.
type over struct {
	jumps   []jump
	returns bool // the result of the function around
}

// jump is a break or continue for the loop or switch that is at this place in fn.around.
type jump struct {
	at  int
	tok token.Token
}

// number is what a body returns for the jump. It is another one for each jump that is
// possible at one place.
func (j jump) number() int {
	if j.tok == token.BREAK {
		return 2*j.at + 1
	}
	return 2*j.at + 2
}

// enclose begins the body of a loop or a switch, and returns a function that ends it.
func (f *fn) enclose(a *frame) func() {
	f.around = append(f.around, a)
	return func() { f.around = f.around[:len(f.around)-1] }
}

// over returns the innermost loop over a function of which the current code is the body.
// It has to be further in than the statement at this place in f.around, and in the same
// function.
func (f *fn) over(than int) *over {
	for i := len(f.around) - 1; i > than && f.around[i] != nil; i-- {
		if o := f.around[i].over; o != nil {
			return o
		}
	}
	return nil
}

func (f *fn) branch(x *ast.BranchStmt) {
	if x.Tok == token.GOTO {
		f.jumpTo(x)
		return
	}
	at := len(f.around) - 1
	named := x.Label != nil
	if named {
		label := f.name(f.p.info.Uses[x.Label]) + ":"
		for f.around[at].label != label {
			at--
		}
	} else {
		for a := f.around[at]; a.to != nil || !a.loop && x.Tok == token.CONTINUE; a = f.around[at] {
			named = named || a.loop // JavaScript would take the loop for a goto
			at--
		}
	}
	f.line(f.jump(jump{at, x.Tok}, named) + ";")
}

// jump returns the statement for a jump from the current code.
func (f *fn) jump(j jump, label bool) string {
	if o := f.over(j.at); o != nil {
		if !slices.Contains(o.jumps, j) {
			o.jumps = append(o.jumps, j)
		}
		return fmt.Sprint("return ", j.number())
	}
	to := f.around[j.at]
	switch {
	case to.over == nil && label:
		return j.tok.String() + " " + strings.TrimSuffix(to.label, ":")
	case to.over == nil:
		return j.tok.String()
	case j.tok == token.BREAK:
		return "return 0"
	}
	return "return"
}

// yields returns the signature of the function that a function of type t calls for each
// round of a loop, or nil.
func yields(t types.Type) *types.Signature {
	if sig, ok := types.Unalias(t).Underlying().(*types.Signature); ok && sig.Params().Len() == 1 {
		yield, _ := types.Unalias(sig.Params().At(0).Type()).Underlying().(*types.Signature)
		return yield
	}
	return nil
}

// rangeOver translates a loop over a function. key and value are its variables, or nil.
func (f *fn) rangeOver(x *ast.RangeStmt, key, value *types.Var, label string) {
	yield := yields(f.typeOf(x.X))
	for v := range yield.Params().Variables() {
		if bad := f.b.prog.badType(v.Type()); bad != "" {
			f.unsupported(x, "%s", bad)
			return
		}
	}
	from := f.expr(x.X).at(precAssign)
	var params []string
	for i, v := range []*types.Var{key, value} {
		switch {
		case i >= yield.Params().Len():
		case v != nil:
			params = append(params, f.given(v))
		case i == 0 && value != nil:
			params = append(params, f.temp())
		}
	}
	before := f.out.String()
	f.out.Reset()
	o := &over{}
	f.flows = append(f.flows, x)
	end := f.enclose(&frame{label: label, loop: true, over: o})
	f.starts = append(f.starts, x.Pos())
	f.indent++
	f.begin()
	f.round(x, [2]*types.Var{key, value}, "")
	f.block(x.Body.List)
	f.indent--
	f.starts = f.starts[:len(f.starts)-1]
	end()
	f.flows = f.flows[:len(f.flows)-1]
	body := "{" + f.out.String() + f.margin() + "}"
	f.out.Reset()
	f.out.WriteString(before)
	all := strings.Join(params, ",")
	if f.b.pauses(x) {
		body = "function*(" + all + ")" + generator(body)
	} else {
		body = "(" + all + ")=>" + body
	}
	iterator, name := valueOf(f.typeOf(x.X)), "$iterate"
	for _, to := range []flow{iterator, x} {
		f.b.follow(f.flow(false), to)
	}
	f.b.follow(valueOf(yield), x)
	switch {
	case f.b.pauses(x):
		name = "$iterates"
	case f.b.pauses(iterator):
		name = "$iterating"
	}
	code := f.use(name) + "(" + from + "," + body + f.here() + ")"
	if name != "$iterate" {
		code = f.stops(call(code)).at(precAssign)
	}
	if len(o.jumps) == 0 && !o.returns {
		f.line(code + ";")
		return
	}

	// next has where to go, and the body of another loop around this one passes that on.
	next := f.temp()
	f.line("let " + next + "=" + code + ";")
	outer := f.over(-1)
	var tests []string
	pass := o.returns
	for _, j := range o.jumps {
		if f.over(j.at) != nil {
			pass = true
			f.jump(j, true)
			continue
		}
		tests = append(tests, fmt.Sprintf("%s===%d)%s;", next, j.number(), f.jump(j, f.around[j.at].label != "")))
	}
	if pass {
		result := ""
		switch sig, e := f.sigs[len(f.sigs)-1], f.end(); {
		case outer != nil:
			outer.returns = outer.returns || o.returns
			result = next
		case sig.Results().Len() == 0:
		case e.result != "":
			result = e.result + "=" + next + "[0]"
		case e.list != "": // it comes from the variables, after the deferred calls
		case sig.Results().At(0).Name() != "":
			result = f.results()
		default:
			result = next + "[0]"
		}
		tests = append(tests, next+")"+together("return", result)+";")
	} else {
		// There is only one possibility left.
		last := &tests[len(tests)-1]
		*last = next + (*last)[strings.IndexByte(*last, ')'):]
	}
	for _, t := range tests {
		f.line("if(" + t)
	}
}
