package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// In Go, a goroutine that has to wait just stops where it is, and others go on. JavaScript has
// only one thing that can do this: a generator stops at a yield, and whoever runs it can let it
// go on from there later. So a function that may have to wait becomes a generator, and so does
// everything that waits for the end of such a function:
//
//	func work(in, out chan int) {          function*work(a,b){
//		for {                          	for(;;){
//			out <- half(<-in)      		yield*$send(b,half(yield*$receive(a)));
//		}                              	}
//	}                                      }
//
// All others stay as they are, half for example, because a generator costs more. Which ones
// can wait shows only when everything is translated. So a page in which something can wait is
// translated once more, with what is known then, until nothing new comes.

// A flow is code that as a whole can wait or can't: a function (*types.Func), a function
// without a name (*ast.FuncLit), the body of a loop over a function (*ast.RangeStmt), or a call
// that is made later (*ast.CallExpr), see later. A text stands for all functions of one
// signature that are values, or for all methods with one name and signature that are called
// through interfaces. nil is start-up code, which can't.
type flow any

func init() {
	addPieces(map[string]string{
		// $may makes a generator of what a function gave that may be one.
		"$may":  `const $may=(p=>r=>p.isPrototypeOf(r)?r:new $Done(r))(Object.getPrototypeOf(function*(){}).prototype)`,
		"$Done": `class $Done{constructor(v){this.value=v}get done(){return true}next(){return this}[Symbol.iterator](){return this}}`,
		"$now":  `const $now=r=>{const s=$may(r).next();return s.done?s.value:$limit("page code can't wait for another goroutine here")}`,
	})
	slowly("$run", "const $run=d=>{", "function*$runs(d){", "f(...a,p)", "yield*$may(f(...a,p))")
	slowly("$iterate", "const $iterate=(f,body)=>{", "function*$iterates(f,body){", "f((a,b)=>{", "yield*$may(f(function*(a,b){",
		"body(a,b)", "yield*body(a,b)", "return state>0});", "return state>0}));")
	// Here only the function f waits, and the body of the loop never does. f may not know that
	// others with such a body can wait, and takes what the body returns for a bool.
	runtime["$iterating"] = edited("$iterate", "const $iterate=(f,body)=>{", "function*$iterating(f,body){", "f((a,b)=>{", "yield*$may(f((a,b)=>{", "return state>0});", "return state>0}));")
	slowly("$partsOf", "const $partsOf=x=>f=>{", "const $partsOfs=x=>function*(f){", "f(i++,y)", "(yield*$may(f(i++,y)))")
	slowly("$try", "const $try=(f,again)=>{", "function*$trys(f,again){", "f()", "yield*$may(f())")
	slowly("$rnext", "const $rnext=(d,h,k,r,t)=>{", "function*$rnexts(d,h,k,r,t){", "$go", "yield*$go")
	slowly("$wnext", "const $wnext=(c,w,v)=>{", "function*$wnexts(c,w,v){", "||$go{encoding/json.send}(c,b)", "||(yield*$go{encoding/json.send}(c,b))")
}

// valueOf is the flow of all functions with this signature that are used as values.
func valueOf(t types.Type) flow { return "func " + shape(types.Unalias(t).Underlying()) }

// methodOf is that of all methods of this name and signature that interfaces call.
func methodOf(m *types.Func) flow { return "method " + m.Id() + shape(m.Signature()) }

// follow notes that the code of user goes on only when that of to has ended.
func (b *builder) follow(user, to flow) {
	if user == nil {
		return
	}
	if b.follows[user] == nil {
		b.follows[user] = map[flow]bool{}
	}
	b.follows[user][to] = true
}

// pauses reports whether a flow can wait, as far as the last translation has shown.
func (b *builder) pauses(x flow) bool { return x != nil && (b.paused[x] || b.starts(x)) }

// starts reports whether x is a function of the runtime that waits.
func (b *builder) starts(x flow) bool {
	fn, ok := x.(*types.Func)
	if !ok || b.prog.piece(fn) == "" {
		return b.halts(x)
	}
	return strings.HasPrefix(runtime[b.prog.piece(fn)], "function*")
}

// halts reports whether a test wants the goroutine to stop at the beginning of the function x.
// The locks rely on it that nothing comes in between while one of their functions runs.
func (b *builder) halts(x flow) bool {
	if b.pause == nil {
		return false
	}
	var at token.Position
	var is string
	switch x := x.(type) {
	case *types.Func:
		if b.prog.compares(x) {
			return false
		}
		at, is = b.prog.fset.Position(x.Pos()), types.TypeString(x.Signature(), nil)
	case *ast.FuncLit:
		at, is = b.prog.fset.Position(x.Pos()), types.ExprString(x.Type)
	default:
		return false
	}
	return !uninterrupted.MatchString(at.Filename+" "+is) && b.pause(at)
}

// Pieces of the runtime such as $quoted call functions of the directory library that they get.
// They don't wait for them, because these never have to wait, and neither do those that they
// call: strconv.Quote and errors.New.
var uninterrupted = regexp.MustCompile(`^/library/((sync|internal/sync|runtime)/|strconv/quote\.go |\S+ func\((r rune\) bool|text string\) (any|string|error)|name string\) error)$)`)

// halt writes that at the beginning of the current function.
func (f *fn) halt() {
	if f.b.halts(f.flow(true)) {
		f.line(f.stops(call(f.use("$pause")+"()")).s + ";")
	}
}

// piece returns the name of the piece of the runtime that a function of the directory library
// stands for, or "" if it has a body in Go.
func (prog *Program) piece(fn *types.Func) string {
	p := prog.of[fn.Pkg()]
	if p == nil {
		return ""
	}
	if src := p.funcs[fn]; src == nil || !outside(src.Body) || !prog.embedded(src.Pos()) {
		return ""
	}
	if made := prog.made[fn]; made != nil {
		fn = made.of
	}
	return "$" + fn.Name()
}

// waiting returns all flows that can wait, now that everything is translated, and whether
// some were not known before.
func (b *builder) waiting() (all map[flow]bool, more bool) {
	all = map[flow]bool{}
	users := map[flow][]flow{}
	var list []flow
	for user, to := range b.follows {
		for x := range to {
			users[x] = append(users[x], user)
			if b.starts(x) && !all[x] {
				all[x] = true
				list = append(list, x)
			}
		}
	}
	for i := 0; i < len(list); i++ {
		for _, x := range users[list[i]] {
			if !all[x] {
				all[x] = true
				list = append(list, x)
			}
		}
	}
	for x := range all {
		more = more || !b.paused[x]
	}
	for x := range b.paused { // so that it comes to an end
		all[x] = true
	}
	return all, more
}

// flow returns that of the current code. If whole is set, it is the one of the function, also
// in the body of a loop over another one.
func (f *fn) flow(whole bool) flow {
	for i := len(f.flows) - 1; i >= 0; i-- {
		if _, body := f.flows[i].(*ast.RangeStmt); !body || !whole {
			return f.flows[i]
		}
	}
	return nil
}

// await returns the code for a call of to, which may have to wait. The current code goes on
// when it has ended.
func (f *fn) await(to flow, code js) js {
	user := f.flow(false)
	f.b.follow(user, to)
	if !f.b.pauses(to) {
		return code
	}
	if _, many := to.(string); many && f.b.pauses(user) { // not all of them are generators
		code = call(f.use("$may") + "(" + code.at(precAssign) + ")")
	}
	return f.stops(code)
}

// stops returns the code that runs a generator, and stops the current code whenever that has
// to wait.
func (f *fn) stops(code js) js {
	if !f.b.pauses(f.flow(false)) {
		return call(f.use("$now") + "(" + code.at(precAssign) + ")")
	}
	return js{yields_ + "*" + code.at(precAssign), precAssign}
}

// atOnce does this where nothing can wait: in start-up code, and in functions that JavaScript
// calls. The page stops if something has to.
func (b *builder) atOnce(user *decl, to flow, code string) string {
	if !b.pauses(to) {
		return code
	}
	return b.use(user, "$now") + "(" + code + ")"
}

// calls does that for a call of a function in the directory library.
func (b *builder) calls(user *decl, name, args string) string {
	fn := b.prog.libraryFunction(name)
	return b.atOnce(user, fn, b.ref(user, b.function(fn))+"("+args+")")
}

// atOnceIn does it for the calls of functions in the directory library that the code of a piece
// of the runtime has.
func (b *builder) atOnceIn(code string) string {
	for from := 0; ; {
		i := strings.Index(code[from:], "$go{")
		if i < 0 {
			return code
		}
		i += from
		n := strings.IndexByte(code[i:], '}')
		fn := b.prog.libraryFunction(code[i+4 : i+n])
		if b.pauses(fn) && !strings.HasSuffix(code[:i], "yield*") {
			end := behind(code, i+n+1)
			code = code[:i] + "$now(" + code[i:end] + ")" + code[end:]
			i += len("$now(")
		}
		from = i + n
	}
}

// behind returns the place behind the text or the brackets that begin at i in this JavaScript.
func behind(code string, i int) int {
	begin := code[i]
	text := strings.IndexByte("\"'`", begin) >= 0
	for i++; i < len(code); {
		switch c := code[i]; {
		case c == '\\':
			i += 2
		case text && c == begin, !text && (c == ')' || c == ']' || c == '}'):
			return i + 1
		case begin == '`' && strings.HasPrefix(code[i:], "${"):
			i = behind(code, i+1)
		case !text && strings.IndexByte("([{\"'`", c) >= 0:
			i = behind(code, i)
		default:
			i++
		}
	}
	panic("emit: this has no end: " + code)
}

// refTo returns the name of a function without a receiver for a call, and the flow of that. A
// piece of the runtime that calls functions which it gets has a second form for those that can
// wait, see slowly. $partsOf gives a function that calls others.
func (f *fn) refTo(fn *types.Func) (js, flow) {
	name, to := f.b.prog.piece(fn), flow(fn)
	if !slow[name] {
		return call(f.ref(f.b.function(fn))), to
	}
	wait := false
	each := func(sig *types.Signature, do func(x flow)) {
		for v := range sig.Params().Variables() {
			if classOf(v.Type()) == function {
				do(valueOf(v.Type()))
				wait = wait || f.b.pauses(valueOf(v.Type()))
			}
		}
	}
	waits := strings.HasPrefix(runtime[name+"s"], "function*")
	each(fn.Signature(), func(x flow) {
		if waits {
			to = x
		}
	})
	for v := range fn.Signature().Results().Variables() {
		if sig, ok := types.Unalias(v.Type()).Underlying().(*types.Signature); ok {
			each(sig, func(x flow) { f.b.follow(valueOf(sig), x) })
		}
	}
	if wait {
		name += "s"
	}
	return call(f.ref(f.b.piece(name))), to
}

// yields_ stands for a yield in the code of a function that isn't complete. So it shows whether
// one is inside of a function that the translator puts around a part of the code.
const yields_ = "\x02"

// apply returns the code that calls a function without a name on the spot. A single parameter
// needs no brackets. The body is an expression, or has braces around it.
func (f *fn) apply(params, body, args string) js {
	if !strings.Contains(body, yields_) {
		return call(f.own("("+params+"=>") + body + f.own(")("+args+")"))
	}
	if !strings.HasPrefix(params, "(") {
		params = "(" + params + ")"
	}
	return js{yields_ + "*" + f.own("(function*"+params) + generator(body) + f.own(")("+args+")"), precAssign}
}

// generator returns the body of a generator for that of an arrow function.
func generator(body string) string {
	body = running(body)
	if !strings.HasPrefix(bare(body), "{") {
		body = "{return " + body + "}"
	}
	return body
}

// running returns the complete body of a generator. Behind each yield* in it stands a call. A
// yield* takes everything that follows, so nothing else may stand there without brackets.
func running(body string) string {
	parts := strings.Split(body, yields_)
	for i, at := 1, len(parts[0]); i < len(parts); i++ {
		at += len(yields_)
		if !onlyCall(body, at+len("*")) {
			panic("emit: a yield* needs brackets here: " + body[at:min(at+200, len(body))])
		}
		at += len(parts[i])
	}
	return strings.Join(parts, "yield")
}

// onlyCall reports whether the expression that begins at i in this JavaScript is just a call.
func onlyCall(code string, i int) bool {
	called := false
	for from := i; i < len(code); {
		switch c := code[i]; {
		case c == 0 || c == 1: // a name or a mark, which begins and ends with this byte
			i += strings.IndexByte(code[i+1:], c) + 2
			called = called && c == 1
		case strings.HasPrefix(code[i:], "function*("):
			i = behind(code, behind(code, i+len("function*")))
		case c == '(' || c == '[' || c == '"' || c == '`':
			called = c == '(' && bare(code[from:i]) != ""
			i = behind(code, i)
		case c == '.' || c == '_' || c == '$' || '0' <= c && c <= '9' || 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || c >= 0x80:
			called = false
			i++
		default:
			return called && strings.IndexByte(",;:)]}\n", c) >= 0
		}
	}
	return called
}

// shape returns a text for t that is the same for identical types. Two types that are declared
// in two functions have the same one if they have the same name.
func shape(t types.Type) string {
	list := func(t *types.Tuple) string {
		var parts []string
		for v := range t.Variables() {
			parts = append(parts, shape(v.Type()))
		}
		return "(" + strings.Join(parts, ",") + ")"
	}
	switch t := types.Unalias(t).(type) {
	case *types.Basic:
		return types.Typ[t.Kind()].Name() // byte is uint8
	case *types.Named:
		name := t.Obj().Name()
		if t.Obj().Pkg() != nil {
			name = strconv.Quote(t.Obj().Pkg().Path()) + "." + name
		}
		var args []string
		for a := range t.TypeArgs().Types() {
			args = append(args, shape(a))
		}
		return name + "[" + strings.Join(args, ",") + "]"
	case *types.Pointer:
		return "*" + shape(t.Elem())
	case *types.Slice:
		return "[]" + shape(t.Elem())
	case *types.Array:
		return "[" + strconv.FormatInt(t.Len(), 10) + "]" + shape(t.Elem())
	case *types.Map:
		return "map[" + shape(t.Key()) + "]" + shape(t.Elem())
	case *types.Chan:
		return "chan" + strconv.Itoa(int(t.Dir())) + " " + shape(t.Elem())
	case *types.Struct:
		var parts []string
		for v := range t.Fields() {
			parts = append(parts, v.Id()+" "+shape(v.Type()))
		}
		return "struct{" + strings.Join(parts, ";") + "}"
	case *types.Signature:
		last := ""
		if t.Variadic() {
			last = "..."
		}
		return "func" + list(t.Params()) + last + list(t.Results())
	case *types.Interface:
		var parts []string
		for m := range t.Methods() {
			parts = append(parts, m.Id()+shape(m.Signature()))
		}
		slices.Sort(parts)
		return "interface{" + strings.Join(parts, ";") + "}"
	}
	return t.String()
}

// slow has the names of the pieces that have a second form for functions that can wait.
var slow = map[string]bool{}

// slowly adds a second form of a piece that calls functions of the page. It is the one for
// functions that can wait, and its name has an s at the end. Of the texts, the second of each
// two takes the place of the first.
func slowly(name string, edits ...string) {
	runtime[name+"s"] = edited(name, edits...)
	slow[name] = true
}

func edited(name string, edits ...string) string { return replaced(name, runtime[name], edits) }

// replaced returns the code of a piece with the second of each two texts in the place of the
// first, which has to be there once.
func replaced(name, code string, edits []string) string {
	for i := 0; i < len(edits); i += 2 {
		if strings.Count(code, edits[i]) != 1 {
			panic("emit: " + name + " has no " + edits[i])
		}
		code = strings.Replace(code, edits[i], edits[i+1], 1)
	}
	return code
}
