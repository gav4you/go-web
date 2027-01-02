package emit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// What packages log and os write goes to the browser's console, line by line. Page code mostly
// uses the standard logger, and says at once what it prints. So
//
//	log.Println("total", sum)
//
// becomes
//
//	console.log(log$line("total "+sum))
//
// where log$line adds the date and the time. See printing in print.go, which takes the calls
// apart, and library/log/log.go for the rest.

// The functions without a body in library/os/os.go and library/log/log.go.
func init() {
	addPieces(map[string]string{
		// os.Exit ends the page's code like a limit of the browser: nothing catches it, and no deferred
		// function runs any more. Whoever runs the code without a page finds the number in e.code.
		"$exits": `const $exits=c=>{const e=Error("os.Exit("+c+")");e.$=null;e.code=c;throw e}`,
		// $logs notes where a call of package log stands, as the last thing before it. $caller takes that
		// away again, so that nobody else gets the line.
		"$logged":   `const $logged=["",0]`,
		"$logs":     `const $logs=(x,...p)=>{$logged.splice(0,2,...p);return x}`,
		"$caller":   `const $caller=d=>{const p=$logged.splice(0,2,"",0);return d?p:["",0]}`,
		"$noLine":   `const $noLine=()=>$limit("page code only knows the line of a direct call of package log")`,
		"$noSource": `const $noSource=()=>$limit("page code can't know which line of the source calls package slog, as AddSource asks. The browser's console names the place of each line")`,
		"$lastPart": `const $lastPart=s=>s.slice(s.lastIndexOf("/")+1)`,
		// $ended gives a text a newline at its end if it has none, and $unended takes one away.
		"$ended":   `const $ended=s=>s.endsWith("\n")?s:s+"\n"`,
		"$unended": `const $unended=s=>s.endsWith("\n")?s.slice(0,-1):s`,
		// $hex writes the address of a pointer, a map, a channel or a function, as print does, $twoHex the
		// two of an interface, one for its type and one for its value, and $listHex that of a slice.
		"$hex":     `const $hex=v=>"0x"+$addressOf({$:v}).toString(16)`,
		"$twoHex":  `const $twoHex=x=>x===null?"(0x0,0x0)":"("+$hex(x.constructor)+","+$hex(x.$===null||Object(x.$)===x.$?x.$:x)+")"`,
		"$listHex": `const $listHex=s=>"["+s.n+"/"+$cap(s)+"]"+$hex(s)`,
		// $stamp writes the date and the time for the flags of package log.
		"$stamp": `const $stamp=f=>{const d=new Date,g=(k,n=2,m=0)=>(""+(d["get"+(f&32?"UTC":"")+k]()+m)).padStart(n,"0");return(f&1?g("FullYear",4)+"/"+g("Month",2,1)+"/"+g("Date")+" ":"")+(f&6?g("Hours")+":"+g("Minutes")+":"+g("Seconds")+(f&4?"."+g("Milliseconds",3)+"000":"")+" ":"")}`,
	})
	facts["log.simple"] = func(b *builder, args []types.Type) bool { return b.logsOnly() }
	facts["log.lines"] = func(b *builder, args []types.Type) bool { return b.logsLines() }
	facts["log.discards"] = func(b *builder, args []types.Type) bool {
		return b.finds("log.discards", func(f *fn, n ast.Node) bool { return f.isOf(n, "io.Discard") })
	}
	facts["log.moves"] = func(b *builder, args []types.Type) bool { return b.sets("time.Local") }
	facts["os.closes"] = func(b *builder, args []types.Type) bool { return b.closes() }
}

// isOf reports whether n names one of these package variables.
func (f *fn) isOf(n ast.Node, names ...string) bool {
	id, ok := n.(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := f.p.info.Uses[id].(*types.Var)
	return ok && v.Pkg() != nil && v.Parent() == v.Pkg().Scope() && slices.Contains(names, v.Pkg().Path()+"."+v.Name())
}

// sets reports whether the page's code gives one of these package variables of Go's library
// another value, or can do so through a pointer.
func (b *builder) sets(names ...string) bool {
	return b.finds("sets "+strings.Join(names, " "), func(f *fn, n ast.Node) bool {
		is := func(e ast.Expr) bool { id := nameIn(e); return id != nil && f.isOf(id, names...) }
		switch x := n.(type) {
		case *ast.AssignStmt:
			return slices.ContainsFunc(x.Lhs, is)
		case *ast.RangeStmt:
			return x.Key != nil && is(x.Key) || x.Value != nil && is(x.Value)
		case *ast.UnaryExpr:
			return x.Op == token.AND && is(x.X)
		}
		return false
	})
}

// closes reports whether the page's code can close the console.
func (b *builder) closes() bool {
	return b.finds("closes", func(f *fn, n ast.Node) bool {
		x, ok := n.(*ast.SelectorExpr)
		if !ok || x.Sel.Name != "Close" {
			return false
		}
		fn := named(f.p, x)
		return fn != nil && (fn.FullName() == "(*os.File).Close" || through(f.p, x) != nil)
	})
}

// silences reports whether the page's code can take the console away from fmt.Println.
func (b *builder) silences() bool {
	return b.prog.lib["os"] != nil && (b.closes() || b.sets("os.Stdout"))
}

// isConsole reports whether e is the console, and stays it.
func (f *fn) isConsole(e ast.Expr) bool {
	id := nameIn(e)
	return id != nil && f.isOf(id, "os.Stdout", "os.Stderr") && !f.b.closes() && !f.b.sets("os.Stdout", "os.Stderr")
}

// logsOnly reports whether the page has nothing else of package log than the functions that
// write to its standard logger, and what they write stays in the browser's console.
func (b *builder) logsOnly() bool {
	return !b.closes() && !b.finds("log.others", func(f *fn, n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return false
		}
		o := f.p.info.Uses[id]
		if o == nil || o.Pkg() == nil || o.Pkg().Path() != "log" {
			return o != nil && o.Name() == "SetDefault" && o.Pkg() != nil && o.Pkg().Path() == "log/slog"
		}
		_, constant := o.(*types.Const)
		fn, _ := o.(*types.Func)
		return !constant && (fn == nil || !standardLogs.MatchString(fn.FullName()))
	})
}

var standardLogs = regexp.MustCompile(`^log\.((Print|Fatal|Panic)(f|ln)?|Output|(Set)?(Flags|Prefix))$`)

const lineFlags = 1<<3 | 1<<4 // log.Llongfile | log.Lshortfile

// logsLines reports whether the page's code can ask package log for the lines of its calls.
func (b *builder) logsLines() bool {
	fine := map[*ast.Ident]bool{}
	return b.finds("log.lines", func(f *fn, n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if fn := named(f.p, x.Fun); fn != nil && setsFlags[fn.FullName()] && len(x.Args) > 0 {
				v := f.p.info.Types[x.Args[len(x.Args)-1]].Value
				if v == nil {
					return true
				}
				flags, _ := constant.Int64Val(constant.ToInt(v))
				fine[nameIn(x.Fun)] = flags&lineFlags == 0
			}
		case *ast.Ident:
			fn, ok := f.p.info.Uses[x].(*types.Func)
			return ok && setsFlags[fn.FullName()] && !fine[x]
		}
		return false
	})
}

var setsFlags = map[string]bool{"log.New": true, "log.SetFlags": true, "(*log.Logger).SetFlags": true}

// writers are the functions of package log that write a line.
var writers = regexp.MustCompile(`^(log|\(\*log\.Logger\))\.((Print|Fatal|Panic)(f|ln)?|Output)$`)

// writesLog reports whether fn is one of them.
func writesLog(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "log" && writers.MatchString(fn.FullName())
}

// place returns where x stands, as the last two arguments of a function in library/log, if the
// page can ask package log for this line.
func (f *fn) place(x *ast.CallExpr) string {
	if !f.b.logsLines() {
		return ""
	}
	at := f.b.prog.line(f.p, spot(x))
	return "," + quote(at.file) + "," + strconv.Itoa(at.line)
}

// logging notes where x stands if it writes a line of package log.
func (f *fn) logging(x *ast.CallExpr) {
	if f.b.prog.lib[f.p.path] == f.p || !writesLog(named(f.p, x.Fun)) {
		return
	}
	if at := f.place(x); at != "" {
		if f.logs == nil {
			f.logs = map[ast.Expr]string{}
		}
		f.logs[x] = at
	}
}

// logged gives the last argument of x, which is code, with the place that logging has noted.
func (f *fn) logged(x *ast.CallExpr, code string) string {
	if at := f.logs[x]; at != "" {
		return f.use("$logs") + "(" + code + at + ")"
	}
	return code
}

// logger returns the logger that x writes to, for a function of library/log, or "" if the page
// only has the standard one.
func (f *fn) logger(x *ast.CallExpr) string {
	if s, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && f.p.info.Selections[s] != nil {
		return f.receiver(s, f.p.info.Selections[s])
	}
	return f.ref(f.b.variable(f.b.prog.lib["log"].types.Scope().Lookup("std").(*types.Var)))
}

// logLine translates a call that writes the text of a line for package log. how is Print, Fatal or
// Panic. ends says that the text needs a newline, and otherwise nobody knows. quiet says that
// what is in the text calls no method of the page.
func (f *fn) logLine(x *ast.CallExpr, how, logger string, text js, ends, quiet bool) js {
	at := f.place(x)
	var code js
	switch {
	case how == "Panic":
		return f.calls("log.panics", logger+","+text.at(precAssign)+at)
	case f.b.logsOnly() && quiet:
		code = f.writes(f.calls("log.line", text.at(precAssign)+at), ends)
	case f.b.logsOnly():
		// Go takes the time before it calls the methods.
		code = f.writes(binary(f.calls("log.front", strings.TrimPrefix(at, ",")), "+", precAdd, text), ends)
	case quiet:
		code = f.calls("log.said", logger+","+text.at(precAssign)+at)
	default:
		e := f.temp()
		goes := binary(call(e+"===null"), "||", precOr, f.calls("log.goes", e+","+text.at(precAssign)))
		code = f.apply(e, goes.at(precAssign), f.calls("log.begin", logger+at).at(precAssign))
	}
	if how == "Fatal" {
		code = call("(" + code.at(precAssign) + "," + f.use("$exits") + "(1))")
	}
	return code
}
