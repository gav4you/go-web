package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strconv"
)

// Before anything is translated, everything that code does with channels becomes a call of
// a function in library/runtime/chan.go, which is a piece of the runtime:
//
//	x := <-c              x := receive(c)
//	x, ok := <-c          x, ok := received(c)
//	c <- x                send(c, x)
//	select {              switch choose("rs", c, d, x) {
//	case y := <-c:        case 0:
//		…             	y := taken()
//		                  	…
//	case d <- x:          case 1:
//		…                 	…
//	}                     }
//
// The first argument of choose says of each case whether it receives or sends. With a default,
// it is poll, which doesn't wait. A loop over a channel becomes an ordinary one:
//
//	for x := range c {    for from := c; ; {
//		…             	x, more := received(from)
//	}                     	if !more {
//	                      		break
//	                      	}
//	                      	…
//	                      }
//
// So the rest of the translator only has to know that these calls may have to wait, see
// pause.go, and in which order Go works out their arguments, see turn.go.

func init() {
	addPieces(map[string]string{
		// A channel has room for n values of s bytes, and z gives the zero value. The values that nobody
		// has received yet are in the ring b: m of them from h on. s and r are the lists of
		// those who wait to send and to receive.
		"$chan": `const $chan=(n,z,s=8)=>n<0||n>=2**48/s?$fault("makechan: size out of range",1):{n,k:Number(n),z,b:[],h:0,m:0,s:{},r:{}}`,
		// A list has a first element f and a last one l. q is the list in which an element is.
		// on is for the timers of turns.go: it hears of each change.
		"$join": `const $join=(q,w)=>{w.q=q;w.n=null;(w.p=q.l)?q.l.n=w:q.f=w;q.l=w;q.on?.()}`,
		"$quit": `const $quit=w=>{const q=w.q;if(q){w.p?w.p.n=w.n:q.f=w.n;w.n?w.n.p=w.p:q.l=w.p;w.q=null;q.on?.()}}`,
		// Someone who waits is an object with the goroutine g and what it sends in v. A select
		// waits in several lists, with the same object s everywhere: s.w is the one that was
		// taken first. $pick takes the next one out of a list.
		"$pick": `const $pick=q=>{for(let w;w=q.f;){$quit(w);const s=w.s;if(!s)return w;if(!s.w)return s.w=w}}`,
		// $pull receives a value, and $push sends one, if nobody has to wait for that. What a
		// receiver gets comes in a list, with false for the zero value of a closed channel. t is
		// there if the channel belongs to a timer, see turns.go.
		"$pull": `const $pull=c=>{let v=c.t?.();if(v)return[v,true];const w=$pick(c.s);if(c.m){v=c.b[c.h];c.b[c.h]=w?w.v:0;c.h=(c.h+1)%c.k;w||c.m--}else if(w)v=w.v;else return c.x?[c.z(),false]:null;w&&$wake(w.g);return[v,true]}`,
		"$push": `const $push=(c,v)=>{c.x&&$fault("send on closed channel",1);const w=$pick(c.r);if(w){w.v=[v,true];$wake(w.g)}else if(c.m<c.n)c.b[(c.h+c.m++)%c.k]=v;else return;return 1}`,
		// nil is a channel for which everybody waits for good.
		"$received": `function*$received(c){c||(yield);const r=$pull(c);if(r)return r;const w={g:$pool.me};$join(c.r,w);yield;return w.v}`,
		"$receive":  `function*$receive(c){return(yield*$received(c))[0]}`,
		"$send":     `function*$send(c,v){c||(yield);if(!$push(c,v)){const w={g:$pool.me,v};$join(c.s,w);yield;w.x&&$fault("send on closed channel",1)}}`,
		// Go wakes the one that waited last first.
		"$shut": `const $shut=c=>{c||$fault("close of nil channel",1);c.x&&$fault("close of closed channel",1);c.x=1;const l=[];let w;for(;w=$pick(c.r);l.push(w))w.v=[c.z(),false];for(;w=$pick(c.s);l.push(w))w.x=1;for(;w=l.pop();)$wake(w.g)}`,
		// $offers puts the cases of a select into a list, in any order and without those that
		// have no channel. $ready does the first of them for which nobody has to wait, and
		// returns its number or -1. What it has received is in $pool.v then.
		"$offers":    `const $offers=(k,a)=>{const l=[];[...k].forEach((x,i)=>{const w={i,c:a.shift(),g:$pool.me,o:x=="s"};if(w.o)w.v=a.shift();w.c&&l.splice(Math.random()*(l.length+1),0,w)});return l}`,
		"$ready":     `const $ready=l=>{for(const w of l)if(w.o?$push(w.c,w.v):$pool.v=$pull(w.c))return w.i;return-1}`,
		"$poll":      `const $poll=(k,...a)=>$ready($offers(k,a))`,
		"$choose":    `function*$choose(k,...a){const l=$offers(k,a),i=$ready(l),s={};if(i>=0)return i;for(const w of l){w.s=s;$join(w.o?w.c.s:w.c.r,w)}yield;l.forEach($quit);const w=s.w;w.x&&$fault("send on closed channel",1);w.o||($pool.v=w.v);return w.i}`,
		"$takenBoth": `const $takenBoth=()=>$pool.v`,
		"$taken":     `const $taken=()=>$pool.v[0]`,
		"$forever":   `function*$forever(){yield}`,
	})
}

// aValue, nothing are what the type checker notes about an expression with a value and about a
// call without results.
var aValue, nothing = checked("func() int { return 0 }()"), checked("func() {}()")

func checked(code string) types.TypeAndValue {
	tv, err := types.Eval(token.NewFileSet(), nil, token.NoPos, code)
	if err != nil {
		panic(err)
	}
	return tv
}

// rewrite replaces everything in a syntax tree by what change makes of it, the inner parts first.
func rewrite(v reflect.Value, change func(n ast.Node) ast.Node) {
	switch v.Kind() {
	case reflect.Interface:
		n, ok := v.Interface().(ast.Node)
		if !ok {
			return
		}
		rewrite(v.Elem(), change)
		if to := change(n); to != n {
			v.Set(reflect.ValueOf(to))
		}
	case reflect.Pointer:
		if _, ok := v.Interface().(ast.Node); ok && !v.IsNil() {
			rewrite(v.Elem(), change)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			rewrite(v.Field(i), change)
		}
	case reflect.Slice:
		for i := range v.Len() {
			rewrite(v.Index(i), change)
		}
	}
}

// talk does so for all code of p.
func (prog *Program) talk(p *pkg) {
	change := func(n ast.Node) ast.Node {
		switch x := n.(type) {
		case *ast.UnaryExpr:
			if x.Op == token.ARROW {
				t := p.info.TypeOf(x)
				name := "receive"
				if isTuple(t) {
					name = "received"
				}
				return prog.toRuntime(p, name, x.Pos(), x.End(), t, x.X)
			}
		case *ast.SendStmt:
			call := prog.toRuntime(p, "send", x.Pos(), x.End(), nil, x.Chan, x.Value)
			// The value gets the type of the elements.
			sig := p.info.TypeOf(call.Fun).(*types.Signature)
			elem := types.Unalias(p.info.TypeOf(x.Chan)).Underlying().(*types.Chan).Elem()
			prog.takes(p, call, sig.Params().At(0).Type(), elem)
			return &ast.ExprStmt{X: call}
		case *ast.SelectStmt:
			return prog.chosen(p, x)
		case *ast.RangeStmt:
			if c, ok := types.Unalias(p.info.TypeOf(x.X)).Underlying().(*types.Chan); ok {
				return prog.rounds(p, x, c.Elem())
			}
		case *ast.CallExpr:
			return p.unpacked(x)
		case *ast.DeferStmt:
			x.Call = p.unpacked(x.Call)
		case *ast.GoStmt:
			x.Call = p.unpacked(x.Call)
		}
		return n
	}
	for _, n := range p.code() {
		rewrite(reflect.ValueOf(n), change)
	}
	for _, in := range p.info.InitOrder {
		rewrite(reflect.ValueOf(&in.Rhs).Elem(), change)
	}
}

// toRuntime returns a call of a function in library/runtime/chan.go. It has no result if t is nil.
func (prog *Program) toRuntime(p *pkg, name string, from, to token.Pos, t types.Type, args ...ast.Expr) *ast.CallExpr {
	id := &ast.Ident{NamePos: from, Name: name}
	x := &ast.CallExpr{Fun: id, Lparen: from, Args: args, Rparen: to - 1}
	p.info.Uses[id] = prog.libraryFunction("runtime." + name)
	tv := aValue
	if t == nil {
		tv = nothing
	} else {
		tv.Type = t
	}
	p.info.Types[x] = tv
	var params []types.Type
	for _, a := range args {
		params = append(params, p.info.TypeOf(a))
	}
	prog.takes(p, x, params...)
	return x
}

// takes says of which types the arguments of a call are.
func (prog *Program) takes(p *pkg, x *ast.CallExpr, of ...types.Type) {
	list := func(of []types.Type) *types.Tuple {
		var vars []*types.Var
		for _, t := range of {
			vars = append(vars, types.NewParam(token.NoPos, nil, "", t))
		}
		return types.NewTuple(vars...)
	}
	var results *types.Tuple
	if t := p.info.TypeOf(x); isTuple(t) {
		results = t.(*types.Tuple)
	} else if !p.info.Types[x].IsVoid() {
		results = list([]types.Type{t})
	}
	tv := aValue
	tv.Type = types.NewSignatureType(nil, nil, nil, list(of), results, false)
	p.info.Types[x.Fun] = tv
}

// literalOf returns the literal of a constant.
func (p *pkg) literalOf(at token.Pos, kind token.Token, code string, t types.BasicKind) ast.Expr {
	x := &ast.BasicLit{ValuePos: at, Kind: kind, Value: code}
	tv := checked(code)
	tv.Type = types.Typ[t]
	p.info.Types[x] = tv
	return x
}

// chosen returns the switch for a select. What its cases receive and send has become calls
// already.
func (prog *Program) chosen(p *pkg, x *ast.SelectStmt) ast.Stmt {
	at := x.Pos()
	if len(x.Body.List) == 0 {
		return &ast.ExprStmt{X: prog.toRuntime(p, "forever", at, x.End(), nil)}
	}
	kinds, name := "", "choose"
	args := []ast.Expr{nil}
	of := []types.Type{types.Typ[types.String]}
	body := &ast.BlockStmt{Lbrace: x.Body.Lbrace, Rbrace: x.Body.Rbrace}
	for _, c := range x.Body.List {
		c := c.(*ast.CommClause)
		clause := &ast.CaseClause{Case: c.Case, Colon: c.Colon, Body: c.Body}
		body.List = append(body.List, clause)
		if c.Comm == nil {
			name = "poll"
			continue
		}
		clause.List = []ast.Expr{p.literalOf(c.Comm.Pos(), token.INT, strconv.Itoa(len(kinds)), types.Int)}
		var call *ast.CallExpr
		switch comm := c.Comm.(type) {
		case *ast.ExprStmt:
			call = ast.Unparen(comm.X).(*ast.CallExpr)
		case *ast.AssignStmt:
			call = ast.Unparen(comm.Rhs[0]).(*ast.CallExpr)
			clause.Body = append(prog.takesOver(p, comm, call), c.Body...)
		}
		kind := "r"
		if named(p, call.Fun).Name() == "send" {
			kind = "s"
		}
		kinds += kind
		args = append(args, call.Args...)
		for v := range p.info.TypeOf(call.Fun).(*types.Signature).Params().Variables() {
			of = append(of, v.Type())
		}
	}
	args[0] = p.literalOf(at, token.STRING, strconv.Quote(kinds), types.String)
	tag := prog.toRuntime(p, name, at, at+1, types.Typ[types.Int], args...)
	prog.takes(p, tag, of...)
	return &ast.SwitchStmt{Switch: at, Tag: tag, Body: body}
}

// local makes a variable of type t that isn't in the Go code. It returns its declaration and a
// function that makes expressions with it.
func (p *pkg) local(at token.Pos, name string, t types.Type) (decl *ast.Ident, use func() ast.Expr) {
	v := types.NewVar(at, p.types, name, t)
	decl = &ast.Ident{NamePos: at, Name: name}
	p.info.Defs[decl] = v
	return decl, func() ast.Expr { return p.use(at, v) }
}

// use returns an expression for the variable v that isn't in the Go code.
func (p *pkg) use(at token.Pos, v *types.Var) ast.Expr {
	x := &ast.Ident{NamePos: at, Name: v.Name()}
	p.info.Uses[x] = v
	tv := aValue
	tv.Type = v.Type()
	p.info.Types[x] = tv
	return x
}

// rounds returns the loop for one over a channel with elements of type elem.
func (prog *Program) rounds(p *pkg, x *ast.RangeStmt, elem types.Type) ast.Stmt {
	at := x.For
	from, channel := p.local(at, "from", p.info.TypeOf(x.X))
	more, isMore := p.local(at, "more", types.Typ[types.Bool])
	pair := types.NewTuple(types.NewParam(token.NoPos, nil, "", elem), types.NewParam(token.NoPos, nil, "", types.Typ[types.Bool]))
	next := &ast.AssignStmt{TokPos: at, Tok: token.DEFINE, Rhs: []ast.Expr{prog.toRuntime(p, "received", at, at+1, pair, channel())}}
	var first []ast.Stmt // of a round
	switch {
	case x.Key == nil || blank(x.Key):
		next.Lhs = []ast.Expr{&ast.Ident{NamePos: at, Name: "_"}, more}
	case x.Tok == token.DEFINE:
		next.Lhs = []ast.Expr{x.Key, more}
	default:
		got, value := p.local(at, "got", elem)
		next.Lhs = []ast.Expr{got, more}
		first = append(first, &ast.AssignStmt{Lhs: []ast.Expr{x.Key}, TokPos: x.TokPos, Tok: token.ASSIGN, Rhs: []ast.Expr{value()}})
	}
	none := &ast.UnaryExpr{OpPos: at, Op: token.NOT, X: isMore()}
	tv := aValue
	tv.Type = types.Typ[types.Bool]
	p.info.Types[none] = tv
	end := &ast.IfStmt{If: at, Cond: none, Body: &ast.BlockStmt{Lbrace: at, List: []ast.Stmt{&ast.BranchStmt{TokPos: at, Tok: token.BREAK}}, Rbrace: at}}
	return &ast.ForStmt{
		For:  at,
		Init: &ast.AssignStmt{Lhs: []ast.Expr{from}, TokPos: at, Tok: token.DEFINE, Rhs: []ast.Expr{x.X}},
		Body: &ast.BlockStmt{Lbrace: x.Body.Lbrace, List: append(append([]ast.Stmt{next, end}, first...), x.Body), Rbrace: x.Body.Rbrace},
	}
}

// takesOver returns the statements that give what a case of a select has received to the places
// in x. Go looks for these places when the case was chosen, for both before it changes one.
func (prog *Program) takesOver(p *pkg, x *ast.AssignStmt, received *ast.CallExpr) []ast.Stmt {
	t := p.info.TypeOf(received)
	name := "taken"
	if isTuple(t) {
		name = "takenBoth"
	}
	taken := prog.toRuntime(p, name, received.Pos(), received.End(), t)
	if x.Tok == token.DEFINE {
		return []ast.Stmt{&ast.AssignStmt{Lhs: x.Lhs, TokPos: x.TokPos, Tok: x.Tok, Rhs: []ast.Expr{taken}}}
	}
	of := []types.Type{t}
	if list, ok := t.(*types.Tuple); ok {
		of = []types.Type{list.At(0).Type(), list.At(1).Type()}
	}
	first := &ast.AssignStmt{TokPos: x.TokPos, Tok: token.DEFINE, Rhs: []ast.Expr{taken}}
	places := &ast.AssignStmt{TokPos: x.TokPos, Tok: token.ASSIGN}
	for i, l := range x.Lhs {
		first.Lhs = append(first.Lhs, &ast.Ident{NamePos: x.TokPos, Name: "_"})
		if blank(l) {
			continue
		}
		got, value := p.local(x.TokPos, "got", of[i])
		first.Lhs[i] = got
		places.Lhs = append(places.Lhs, l)
		places.Rhs = append(places.Rhs, value())
	}
	if places.Lhs == nil {
		return nil
	}
	return []ast.Stmt{first, places}
}

// talks returns the name of the function in library/runtime/chan.go that x calls, or "".
func (p *pkg) talks(x *ast.CallExpr) string {
	if id, ok := x.Fun.(*ast.Ident); ok {
		if fn, ok := p.info.Uses[id].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == "runtime" {
			return fn.Name()
		}
	}
	return ""
}
