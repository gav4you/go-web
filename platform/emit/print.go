package emit

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Go reads the format of fmt.Printf when a program runs, and finds out the types of
// what it prints then. Page code mostly knows both before. So
//
//	fmt.Sprintf("%s has %d points", name, n)
//	fmt.Println("total", sum)
//
// becomes
//
//	name+" has "+n+" points"
//	console.log("total "+sum)
//
// and a page with a few of these has nothing to download that reads formats. For
// everything that is not as simple there are functions in library/fmt: told prints a
// value with its method Error or String, show anything with the verb v, and format one
// value with any verb. If the format itself is only known later, or has something wrong
// in it, Go's own way through it is there, too, in Sprintf.

// The flags of a verb, as format.go in library/fmt has them.
const (
	flagMinus = 1 << iota
	flagPlus
	flagSharp
	flagSpace
	flagZero
	flagPlusV
	flagSharpV
)

// directive is a part of a format: a text, or a verb with what it says.
type directive struct {
	text    string
	verb    rune // or 0
	source  string
	flags   int
	w, p    int // or -1
	operand int
}

// plain reports whether there is nothing but the verb.
func (d directive) plain() bool { return d.flags == 0 && d.w < 0 && d.p < 0 }

// readFormat takes a format apart that has one verb for each of n operands. ok is false
// if it is another one.
func readFormat(format string, n int) (list []directive, ok bool) {
	const flags = "-+# 0" // in the order of their bits
	next := 0
	for format != "" {
		text, rest, found := strings.Cut(format, "%")
		if text != "" {
			list = append(list, directive{text: text})
		}
		if !found {
			break
		}
		d := directive{w: -1, p: -1, operand: next}
		i := 0
		for ; i < len(rest) && strings.IndexByte(flags, rest[i]) >= 0; i++ {
			d.flags |= 1 << strings.IndexByte(flags, rest[i])
		}
		number := func() int {
			from := i
			for i < len(rest) && rest[i] >= '0' && rest[i] <= '9' {
				i++
			}
			n, err := strconv.Atoi(rest[from:i])
			if from == i {
				return -1
			} else if err != nil || n > 1e6 {
				ok = true // too much
			}
			return n
		}
		d.w = number()
		if i+1 < len(rest) && rest[i] == '.' {
			i++
			d.p = max(number(), 0)
		}
		verb, size := utf8.DecodeRuneInString(rest[i:])
		if ok || size == 0 || verb == '[' || verb == '*' {
			return nil, false
		}
		d.verb = verb
		d.source = "%" + rest[:i+size]
		format = rest[i+size:]
		if verb == '%' {
			list = append(list, directive{text: "%"})
			continue
		}
		if verb == 'v' || verb == 'w' {
			d.flags = d.flags&^(flagPlus|flagSharp) | d.flags&(flagPlus|flagSharp)<<4
		}
		list = append(list, d)
		next++
	}
	return list, next == n
}

// operand of a function that prints. code is the value, without a copy if it belongs to
// something else.
type printed struct {
	e    ast.Expr
	t    types.Type
	v    constant.Value // or nil
	none bool           // it is nil, without a type
	code js
}

// piece is a part of the text that is printed. If text is false, it only becomes one
// when it is added to another text.
type piece struct {
	code  js
	text  bool
	known bool // and it is in konst
	konst string
	border
}

func known(s string) piece { return piece{text: true, known: true, konst: s} }

// printing translates a call to a function of package fmt that says at once what is
// printed how. It returns false for others.
func (f *fn) printing(x *ast.CallExpr, callee *types.Func) (js, bool) {
	if x.Ellipsis.IsValid() || f.handsOn(x) {
		return js{}, false
	}
	name, args := callee.Name(), x.Args
	how := "" // if it is one of package log
	if writesLog(callee) {
		if name == "Output" {
			return js{}, false
		}
		how, name = name[:len("Print")], "Print"+name[len("Print"):]
	}
	var writer ast.Expr
	if rest, ok := strings.CutPrefix(name, "Fp"); ok {
		name, writer, args = "P"+rest, args[0], args[1:]
		if f.isConsole(writer) {
			writer = nil
		}
	}
	var list []directive
	switch name {
	case "Sprintf", "Printf", "Errorf":
		format := f.p.info.Types[args[0]].Value
		if format == nil {
			return js{}, false
		}
		args = args[1:]
		var ok bool
		if list, ok = readFormat(constant.StringVal(format), len(args)); !ok {
			return js{}, false
		}
	case "Sprint", "Print", "Sprintln", "Println":
		line := strings.HasSuffix(name, "ln")
		for i, a := range args {
			if i > 0 {
				space, sure := line, line
				if !line {
					space, sure = f.apart(args[i-1], a)
				}
				if !sure {
					return js{}, false
				}
				if space {
					list = append(list, directive{text: " "})
				}
			}
			list = append(list, directive{verb: 'v', source: "%v", w: -1, p: -1, operand: i})
		}
		if line {
			list = append(list, directive{text: "\n"})
		}
	default:
		return js{}, false
	}

	var operands []printed
	for _, a := range args {
		tv := f.p.info.Types[a]
		o := printed{e: a, t: types.Default(tv.Type), v: tv.Value, none: tv.IsNil()}
		if bad := f.b.prog.badType(o.t); bad != "" && !o.none {
			return f.unsupported(a, "%s", bad), true
		}
		operands = append(operands, o)
	}

	// The error that Errorf wraps.
	wraps := -1
	for _, d := range list {
		if d.verb == 'w' {
			if wraps >= 0 || name != "Errorf" || !f.fits(operands[d.operand].t, "error") {
				return js{}, false
			}
			wraps = d.operand
		}
	}

	// Go evaluates and copies all operands before it prints the first one. That matters
	// if a call in one of them can change what another one shows, or a method that prints
	// one, and for an error that is used twice.
	first := wraps >= 0
	quiet := !slices.ContainsFunc(list, func(d directive) bool { return d.verb != 0 && !f.settled(operands[d.operand], d) }) // no method of the page is called
	if how != "" && how != "Panic" && !quiet {
		// Go also looks at the logger and at the clock before it calls a method.
		first = !f.b.logsOnly() || slices.ContainsFunc(args, f.acts)
	}
	talks := make([]bool, len(operands)) // a method of the page can print it, or a part of it
	for i, o := range operands {
		if slices.ContainsFunc(list, func(d directive) bool { return d.verb != 0 && d.operand == i && !f.settled(o, d) }) {
			talks[i] = f.talks(o.t)
			first = first || slices.ContainsFunc(args[i+1:], f.acts) || talks[i] && slices.ContainsFunc(operands[i+1:], func(o printed) bool {
				return !o.none && o.v == nil
			})
		}
	}
	var names, values []string
	param := func(value string) string {
		n := f.temp()
		names, values = append(names, n), append(values, value)
		return n
	}
	to := ""
	switch {
	case writer != nil:
		to = f.value(writer, callee.Signature().Params().At(0).Type())
	case how == "Panic" || how != "" && !f.b.logsOnly():
		to = f.logger(x)
	}
	if to != "" && first {
		to = param(to)
	}
	for i := range operands {
		o := &operands[i]
		switch {
		case o.none:
			o.code = call("null")
		case o.v != nil:
			o.code = f.constant(o.e, o.v, o.t)
		case first:
			o.code = call(param(f.value(o.e, o.t)))
		case talks[i]:
			o.code = f.valueJS(o.e, o.t)
		}
	}

	var pieces []piece
	for _, d := range list {
		p := known(d.text)
		if d.verb != 0 {
			o := operands[d.operand]
			if o.code.s == "" {
				o.code = f.looked(o.e)
			}
			f.b.now = o.e.Pos()
			p = f.verb(o, d)
		}
		if n := len(pieces); p.known && n > 0 && pieces[n-1].known {
			pieces[n-1].konst += p.konst
		} else if !p.known || p.konst != "" {
			pieces = append(pieces, p)
		}
	}
	f.b.quiet[ast.Unparen(x.Fun)] = quiet
	f.b.now = x.Pos()
	unused := f.unused == ast.Expr(x)
	ends := false // it is a line for the console
	line := writer == nil && name[0] == 'P' && unused && (how == "" && !f.b.silences() || how != "" && how != "Panic" && f.b.logsOnly())
	if n := len(pieces); line && n > 0 && pieces[n-1].known {
		pieces[n-1].konst, ends = strings.CutSuffix(pieces[n-1].konst, "\n")
		ends = ends || how != "" // package log adds it
		if pieces[n-1].konst == "" {
			pieces = pieces[:n-1]
		}
	}
	text := f.joined(pieces)

	var code js
	switch {
	case how != "":
		code = f.logLine(x, how, to, text, ends, quiet)
	case writer != nil:
		code = f.calls("fmt.write", to+","+text.at(precAssign))
	case wraps >= 0:
		code = f.calls("fmt.wrap", f.into(operands[wraps].code.s, operands[wraps].t, types.Universe.Lookup("error").Type())+","+text.at(precAssign))
	case name == "Errorf":
		code = f.calls("errors.New", text.at(precAssign))
	case name[0] == 'S':
		code = text
	case ends:
		code = f.writes(text, true)
	case unused && !f.b.silences():
		code = call(f.use("$out") + "(" + text.at(precAssign) + ")")
	default:
		code = f.calls("fmt.printed", text.at(precAssign))
	}
	if first {
		code = f.apply("("+strings.Join(names, ",")+")", f.own(code.at(precAssign)), strings.Join(values, ","))
	}
	return code, true
}

// calls returns a call of a function in the directory library that isn't in the Go code. Some of
// them call methods of the page, which can have to wait.
func (f *fn) calls(name, args string) js {
	fn := f.b.prog.libraryFunction(name)
	return f.await(fn, call(f.ref(f.b.function(fn))+"("+args+")"))
}

// joined adds the pieces of a text.
func (f *fn) joined(pieces []piece) js {
	if len(pieces) == 0 {
		return call(`""`)
	}
	for i := range pieces {
		if p := &pieces[i]; p.known {
			p.code, p.border = f.quoted(p.konst), borderOf(p.konst)
		}
	}
	if !pieces[0].text && (len(pieces) == 1 || !pieces[1].text) {
		pieces = append([]piece{{code: call(`""`)}}, pieces...)
	}
	code, b := pieces[0].code, pieces[0].border
	for _, p := range pieces[1:] {
		code, b = f.cat(code, p.code, b, p.border), b.then(p.border)
	}
	return code
}

// apart reports whether Print puts a space between two operands, and whether that is
// known: it does if none of them is a string.
func (f *fn) apart(x, y ast.Expr) (space, sure bool) {
	kind := func(e ast.Expr) class {
		tv := f.p.info.Types[e]
		if tv.IsNil() {
			return pointer
		}
		return classOf(tv.Type)
	}
	a, b := kind(x), kind(y)
	if a == text || b == text {
		return false, true
	}
	return true, a != dynamic && b != dynamic
}

// acts reports whether evaluating e can change something.
func (f *fn) acts(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && f.kept[e] != "" {
			return false
		}
		if x, ok := n.(*ast.CallExpr); ok && !f.p.info.Types[x.Fun].IsType() && f.p.info.Types[x].Value == nil {
			id, _ := ast.Unparen(x.Fun).(*ast.Ident)
			found = found || !f.p.info.Types[x.Fun].IsBuiltin() || id == nil || id.Name != "len" && id.Name != "min" && id.Name != "max"
		}
		_, literal := n.(*ast.FuncLit)
		return !found && !literal
	})
	return found
}

// fits reports whether values of type t have the methods of an interface type of
// library/fmt, or of error.
func (f *fn) fits(t types.Type, face string) bool {
	o := types.Universe.Lookup(face)
	if o == nil {
		o = f.b.prog.lib["fmt"].types.Scope().Lookup(face)
	}
	return f.b.missing(t, o.Type().Underlying().(*types.Interface)) == ""
}

// tells reports whether values of type t have a method that prints them.
func (f *fn) tells(t types.Type) bool {
	return f.fits(t, "error") || f.fits(t, "Stringer") || f.fits(t, "Formatter")
}

// talks reports whether printing a value of type t can call a method of the page's code.
func (f *fn) talks(t types.Type) bool {
	if !f.b.finds("talks", func(f *fn, n ast.Node) bool {
		d, ok := n.(*ast.FuncDecl)
		return ok && d.Recv != nil && slices.Contains([]string{"Error", "String", "GoString", "Format"}, d.Name.Name)
	}) {
		return false
	}
	seen := map[types.Type]bool{}
	var look func(t types.Type) bool
	look = func(t types.Type) bool {
		t = types.Unalias(t)
		if seen[t] {
			return false
		}
		seen[t] = true
		if types.IsInterface(t) || f.tells(t) || f.fits(t, "GoStringer") {
			return true
		}
		switch u := t.Underlying().(type) {
		case *types.Map:
			return look(u.Key()) || look(u.Elem())
		case interface{ Elem() types.Type }: // a pointer, slice or array
			return look(u.Elem())
		case *types.Struct:
			for f := range u.Fields() {
				if look(f.Type()) {
					return true
				}
			}
		}
		return false
	}
	return look(t)
}

// finds reports whether what is true for a part of the page's code, with the packages
// that it imports. It keeps the answer under a name.
func (b *builder) finds(name string, what func(f *fn, n ast.Node) bool) bool {
	if _, known := b.found[name]; !known {
		seen := map[string]bool{}
		var look func(path string) bool
		look = func(path string) bool {
			p := b.prog.pkgs[path]
			if p == nil || seen[path] {
				return false
			}
			seen[path] = true
			f, found := &fn{b: b, p: p}, false
			for _, file := range p.files {
				ast.Inspect(file, func(n ast.Node) bool {
					found = found || n != nil && what(f, n)
					return !found
				})
			}
			return found || slices.ContainsFunc(p.imports, look)
		}
		b.found[name] = look(b.path)
	}
	return b.found[name]
}

// mentions reports whether the page's code names one of these functions of Go's library.
func (b *builder) mentions(names ...string) bool {
	return b.finds("mentions "+strings.Join(names, " "), func(f *fn, n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return false
		}
		fn, ok := f.p.info.Uses[id].(*types.Func)
		return ok && slices.Contains(names, fn.FullName())
	})
}

// sharp finds formats that print a value as Go code, such as %#v.
var sharp = regexp.MustCompile(`%[-+ 0]*#`)

// facts are functions without a body in the directory library that say what the page's
// code does, or what a type parameter is. They stand alone as the condition of an if, and
// only one side of it becomes a part of the page.
var facts = map[string]func(b *builder, args []types.Type) bool{
	// throws: it panics with something else than a text, an integer, a bool or a value
	// with a method that prints it. If that happens in a method that prints, Go shows
	// the value, and this takes more code.
	"fmt.throws": func(b *builder, args []types.Type) bool {
		return b.finds("throws", func(f *fn, n ast.Node) bool {
			x, ok := n.(*ast.CallExpr)
			if !ok || !f.p.info.Types[x.Fun].IsBuiltin() || len(x.Args) != 1 {
				return false
			}
			id, ok := ast.Unparen(x.Fun).(*ast.Ident)
			if !ok || id.Name != "panic" || f.p.info.Types[x.Args[0]].IsNil() {
				return false
			}
			t := types.Default(f.p.info.TypeOf(x.Args[0]))
			return !slices.Contains([]class{boolean, integer, text}, classOf(t)) && !f.tells(t)
		})
	},
	// formats: it has a method Format. That needs the type fmt.State, or package math/big.
	"fmt.formats": func(b *builder, args []types.Type) bool {
		return b.finds("formats", func(f *fn, n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return false
			}
			o := f.p.info.Uses[id]
			return o != nil && o.Pkg() != nil && (o.Pkg().Path() == "math/big" || o.Pkg().Path() == "fmt" && (o.Name() == "State" || o.Name() == "Formatter"))
		})
	},
	// complexes: it has complex numbers.
	"fmt.complexes": func(b *builder, args []types.Type) bool {
		return b.finds("complexes", func(f *fn, n ast.Node) bool {
			e, ok := n.(ast.Expr)
			t := f.p.info.TypeOf(e)
			return ok && t != nil && classOf(t) == imaginary
		})
	},
	// refuses: it names errors.ErrUnsupported, or has an error that says itself what it is.
	"encoding/json.refuses": func(b *builder, args []types.Type) bool { return b.refuses() },
	// shown: the page can look into a time.ParseError. For that, it has to name its type or
	// to print something with all its fields. JSON has no bytes that belong to no character.
	"time.shown": func(b *builder, args []types.Type) bool {
		return b.finds("shown", func(f *fn, n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				o, ok := f.p.info.Uses[id].(*types.TypeName)
				return ok && o.Pkg() != nil && o.Pkg().Path() == "time" && o.Name() == "ParseError"
			}
			e, ok := n.(ast.Expr)
			v := f.p.info.Types[e].Value
			return ok && v != nil && v.Kind() == constant.String && sharp.MatchString(constant.StringVal(v))
		})
	},
	// odd: the format of a float can be another byte than a letter that stands in the code.
	"strconv.odd": func(b *builder, args []types.Type) bool {
		format, known := map[string]int{"strconv.FormatFloat": 1, "strconv.AppendFloat": 2}, map[*ast.Ident]bool{}
		return b.finds("odd", func(f *fn, n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if fn := named(f.p, x.Fun); fn != nil && format[fn.FullName()] < len(x.Args) {
					v := f.p.info.Types[x.Args[format[fn.FullName()]]].Value
					known[nameIn(x.Fun)] = v != nil && v.Kind() == constant.Int && constant.Compare(v, token.LSS, constant.MakeInt64(utf8.RuneSelf))
				}
			case *ast.Ident:
				fn, _ := f.p.info.Uses[x].(*types.Func)
				return fn != nil && format[fn.FullName()] > 0 && !known[x]
			}
			return false
		})
	},
	// loose: a text can have bytes that are no letter, see loose.go.
	"strings.loose":      func(b *builder, args []types.Type) bool { return b.loose },
	"strconv.loose":      func(b *builder, args []types.Type) bool { return b.loose },
	"unicode/utf8.loose": func(b *builder, args []types.Type) bool { return b.loose },
	"slices.integers":    func(b *builder, args []types.Type) bool { return classOf(args[0]) == integer },
	"slices.texts":       func(b *builder, args []types.Type) bool { return classOf(args[0]) == text },
	"unique.exact":       func(b *builder, args []types.Type) bool { return exact(args[0]) },
}

// fact returns what a function of facts says, if e is a call to one.
func (f *fn) fact(e ast.Expr) (yes, known bool) {
	x, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || f.b.prog.lib[f.p.path] != f.p {
		return false, false
	}
	callee := named(f.p, x.Fun)
	if callee == nil || facts[callee.FullName()] == nil {
		return false, false
	}
	return facts[callee.FullName()](f.b, typeArgs(f.p.info.Instances[nameIn(x.Fun)].TypeArgs)), true
}

// halves reports whether the page's code prints texts that don't end a line. Without
// them, console.log stands where fmt.Println stood, so that a browser names the line of
// the Go code beside what it shows.
func (b *builder) halves() bool {
	lines := map[*ast.Ident]bool{} // names that stand for whole lines
	return b.finds("halves", func(f *fn, n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if f.p.info.Types[x.Fun].IsBuiltin() && nameIn(x.Fun).Name == "print" && !f.p.endsLine(x) {
				return true
			}
			o := named(f.p, x.Fun)
			if o == nil || len(x.Args) == 0 {
				return false
			}
			whole := func(args []ast.Expr) bool {
				if len(args) == 0 || x.Ellipsis.IsValid() {
					return false
				}
				format := f.p.info.Types[args[0]].Value
				return format != nil && endsLine(constant.StringVal(format), len(args)-1)
			}
			switch name := o.FullName(); name {
			case "fmt.Printf":
				lines[nameIn(x.Fun)] = whole(x.Args)
			case "fmt.Fprintf", "fmt.Fprintln", "log.New", "log.SetOutput", "(*log.Logger).SetOutput":
				if id := nameIn(x.Args[0]); id != nil {
					lines[id] = name != "fmt.Fprintf" || whole(x.Args[1:])
				}
			}
		case *ast.Ident:
			o, _ := f.p.info.Uses[x].(*types.Func)
			return !lines[x] && (f.isOf(x, "os.Stdout", "os.Stderr") || o != nil && halfway.MatchString(o.FullName()))
		}
		return false
	})
}

// halfway are the functions that can write a part of a line, or give somebody else the console for that.
var halfway = regexp.MustCompile(`^(fmt\.Printf?|log\.Writer|\(\*log\.Logger\)\.Writer)$`)

// endsLine reports whether what the built-in function print writes in x ends a line for sure.
func (p *pkg) endsLine(x *ast.CallExpr) bool {
	if len(x.Args) == 0 {
		return false
	}
	v := p.info.Types[x.Args[len(x.Args)-1]].Value
	return v != nil && v.Kind() == constant.String && strings.HasSuffix(constant.StringVal(v), "\n")
}

// endsLine reports whether what Printf prints for so many values ends a line. It is not
// enough that the format does: in "100%\n" the end is a verb, and behind the end of
// "done\n" Go names each value that is too many.
func endsLine(format string, values int) bool {
	for reordered := false; ; {
		_, rest, found := strings.Cut(format, "%")
		if !found {
			return strings.HasSuffix(format, "\n") && (reordered || values <= 0)
		}
		format = strings.TrimLeft(rest, "-+# 0123456789.*[]")
		skipped := rest[:len(rest)-len(format)]
		values -= strings.Count(skipped, "*")
		reordered = reordered || strings.Contains(skipped, "[")
		verb, size := utf8.DecodeRuneInString(format)
		if verb != '%' {
			values--
		}
		format = format[size:]
	}
}

// writes prints a line. The text has no end of a line, or if ends is false, it can have one.
func (f *fn) writes(text js, ends bool) js {
	if f.b.halves() {
		if ends {
			text = binary(text, "+", precAdd, call(`"\n"`))
		} else {
			text = call(f.use("$ended") + "(" + text.at(precAssign) + ")")
		}
		return call(f.use("$out") + "(" + text.at(precAssign) + ")")
	}
	line := text.at(precAssign)
	if !ends {
		line = f.use("$unended") + "(" + line + ")"
	}
	if f.b.loose {
		line = f.use("$str") + "(" + line + ")"
	}
	return call("console.log(" + line + ")")
}

// speaks reports whether Go looks for a method that prints a value of type t with the
// verb of d, and t has it.
func (f *fn) speaks(t types.Type, d directive) bool {
	switch {
	case d.verb == 'T' || d.verb == 'p':
		return false
	case f.fits(t, "Formatter"):
		return true
	case d.flags&flagSharpV != 0:
		return f.fits(t, "GoStringer")
	}
	return strings.ContainsRune("vsxXqw", d.verb) && f.tells(t)
}

// settled reports whether what is printed for o depends on nothing but its value: it
// is a string, a number or a bool without a method for that.
func (f *fn) settled(o printed, d directive) bool {
	if o.none || o.v != nil && !f.speaks(o.t, d) {
		return true
	}
	switch classOf(o.t) {
	case boolean, integer, floating, imaginary, text:
		return !f.speaks(o.t, d)
	}
	return false
}

// verbs has the verbs that go with a kind of type.
var verbs = map[class]string{boolean: "tv", integer: "vdboOxXcqU", floating: "vbgGxXfFeE", imaginary: "vbgGxXfFeE", text: "vsxXq"}

// verb translates one operand.
func (f *fn) verb(o printed, d directive) piece {
	c := classOf(o.t)
	word := func(code js) piece { return piece{code: code, text: true, border: anyBorder} }
	letters := func(code js) piece { return piece{code: code, text: true} } // whole ones
	w := func() string { return "," + strconv.Itoa(d.flags) + "," + strconv.Itoa(d.w) }
	p := func() string { return "," + strconv.Itoa(d.p) }
	value := o.code.at(precAssign)
	switch {
	case o.none && (d.verb == 'v' || d.verb == 'T') && d.plain():
		return known("<nil>")
	case d.verb == 'T' && d.plain():
		if id, ok := ast.Unparen(o.e).(*ast.Ident); c != dynamic && (ok && id != nil || o.v != nil) {
			return known(f.b.prog.goName(o.t))
		}
		return letters(f.calls("fmt.nameOf", f.into(value, o.t, anyType)))
	case !o.none && !f.speaks(o.t, d) && strings.ContainsRune(verbs[c], d.verb):
		if o.v != nil {
			if s, ok := constantText(o, d); ok {
				return known(s)
			}
		}
		sharp := d.flags&flagSharpV != 0
		d.flags &^= flagPlusV | flagSharpV
		if sharp { // what %#v means for these types
			switch {
			case c == text:
				d.verb = 'q'
			case c == integer && !kindOf(o.t).signed:
				d.verb = 'x'
				d.flags |= flagSharp
			}
		}
		if s, ok := f.basic(o, d); ok {
			return s
		}
		switch c {
		case boolean:
			return letters(f.calls("fmt.pad", `""+`+o.code.at(precAdd+1)+w()))
		case integer:
			switch d.verb {
			case 'c':
				return letters(f.calls("fmt.pad", f.use("$letter")+"("+value+")"+w()))
			case 'q':
				return letters(f.calls("fmt.quotedLetter", value+w()))
			case 'U':
				return letters(f.calls("fmt.unicode", value+w()+p()))
			}
			return letters(f.calls("fmt.integer", value+","+strconv.Itoa(int(d.verb))+w()+p()))
		case floating:
			return letters(f.calls("fmt.decimal", value+","+floatBits(o.t)+","+floatVerb(&d)+w()+p()))
		case imaginary:
			return letters(f.calls("fmt.pair", value+","+floatBits(halfOf(o.t))+","+floatVerb(&d)+w()+p()))
		case text:
			switch d.verb {
			case 'v', 's':
				if d.p >= 0 {
					value = f.use("$first") + "(" + value + p() + ")"
				}
				return word(f.calls("fmt.pad", value+w()))
			case 'q':
				return word(f.calls("fmt.text", value+w()+p()))
			}
			bytes := f.use("$list") + "(" + f.use("$bytes") + "(" + value + "))"
			return word(f.calls("fmt.hexadecimal", bytes+","+strconv.Itoa(int(d.verb))+w()+p()))
		}
	}
	box := "null"
	if !o.none {
		box = f.into(value, o.t, anyType)
	}
	verb := "," + strconv.Itoa(int(d.verb))
	switch {
	case d.plain() && strings.ContainsRune("vsw", d.verb) && f.tells(o.t):
		return word(f.calls("fmt.told", box+verb))
	case d.verb == 'v' && d.w < 0 && d.p < 0 && d.flags&^flagPlusV == 0:
		names := ",null"
		if d.flags != 0 {
			names = "," + f.use("$fieldName")
		}
		return word(f.calls("fmt.show", box+verb+names))
	}
	return word(f.calls("fmt.format", box+verb+w()+p()))
}

var anyType = types.NewInterfaceType(nil, nil)

// basic translates what is short enough to stand on its own.
func (f *fn) basic(o printed, d directive) (piece, bool) {
	value := o.code.at(precAssign)
	letters := func(code js) (piece, bool) { return piece{code: code, text: true}, true } // whole ones
	flags := d.flags &^ flagMinus                                                         // one that only counts together with a width
	switch c := classOf(o.t); {
	case c == floating && d.p >= 0 && (d.verb == 'f' || d.verb == 'F') && flags == 0:
		code := f.calls("strconv.decimal", value+","+strconv.Itoa(d.p))
		if d.w >= 0 {
			code = f.calls("fmt.pad", code.at(precAssign)+","+strconv.Itoa(d.flags)+","+strconv.Itoa(d.w))
		}
		return letters(code)
	case flags != 0 || d.p >= 0:
		return piece{}, false
	case c == integer && d.w >= 0 && (d.verb == 'v' || d.verb == 'd'):
		return letters(f.calls("fmt.pad", `""+`+o.code.at(precAdd+1)+","+strconv.Itoa(d.flags)+","+strconv.Itoa(d.w)))
	case d.w >= 0:
		return piece{}, false
	case c == boolean, c == integer && (d.verb == 'v' || d.verb == 'd'):
		return piece{code: o.code}, true
	case c == integer && d.verb == 'c':
		return letters(call(f.use("$letter") + "(" + value + ")"))
	case c == integer:
		base := map[rune]string{'x': "16", 'o': "8", 'b': "2"}[d.verb]
		if base == "" {
			return piece{}, false
		}
		return letters(call("(" + o.code.s + ").toString(" + base + ")"))
	case c == text && (d.verb == 'v' || d.verb == 's'):
		return piece{code: o.code, text: true, border: f.border(o.e)}, true
	case c == text && d.verb == 'q':
		return letters(f.calls("strconv.Quote", value))
	case c == floating && d.verb == 'v':
		if isFloat32(o.t) {
			value = f.use("$f32") + "(" + value + ")"
		}
		return letters(call(f.use("$float") + "(" + value + ")"))
	case c == imaginary && d.verb == 'v':
		return letters(call(f.b.twofoldText(f.d, o.t, value)))
	}
	return piece{}, false
}

func floatBits(t types.Type) string {
	if isFloat32(t) {
		return "32"
	}
	return "64"
}

// floatVerb gives the verb of strconv.FormatFloat, and sets the precision that a verb
// has when the format doesn't say one.
func floatVerb(d *directive) string {
	verb := d.verb
	switch verb {
	case 'v':
		verb = 'g'
	case 'F':
		verb = 'f'
	}
	if d.p < 0 && strings.ContainsRune("feE", verb) {
		d.p = 6
	}
	return strconv.Itoa(int(verb))
}

// constantText prints a constant when the page is built.
func constantText(o printed, d directive) (string, bool) {
	var v any
	switch classOf(o.t) {
	case boolean:
		v = constant.BoolVal(o.v)
	case text:
		v = constant.StringVal(o.v)
	case integer:
		n := constant.ToInt(o.v)
		if kindOf(o.t).signed {
			v, _ = constant.Int64Val(n)
		} else {
			v, _ = constant.Uint64Val(n)
		}
	case floating:
		if isFloat32(o.t) {
			v, _ = constant.Float32Val(constant.ToFloat(o.v))
		} else {
			v, _ = constant.Float64Val(constant.ToFloat(o.v))
		}
	case imaginary:
		re, im := constant.Real(o.v), constant.Imag(o.v)
		if isComplex64(o.t) {
			x, _ := constant.Float32Val(re)
			y, _ := constant.Float32Val(im)
			v = complex(x, y)
		} else {
			x, _ := constant.Float64Val(re)
			y, _ := constant.Float64Val(im)
			v = complex(x, y)
		}
	default:
		return "", false
	}
	return fmt.Sprintf(d.source, v), true
}

// formatting translates calls of strconv that name their format or their base, so that a page
// only gets the part of FormatFloat or ParseInt that it needs.
func (f *fn) formatting(x *ast.CallExpr, callee *types.Func) (js, bool) {
	if f.handsOn(x) {
		return js{}, false
	}
	arg := func() js { return f.valueJS(x.Args[0], callee.Signature().Params().At(0).Type()) }
	number := func(i int) (int, bool) {
		v := f.p.info.Types[x.Args[i]].Value
		if v == nil {
			return 0, false
		}
		n, exact := constant.Int64Val(constant.ToInt(v))
		return int(n), exact
	}
	switch callee.FullName() {
	case "strconv.FormatBool":
		return binary(call(`""`), "+", precAdd, arg()), true
	case "strconv.FormatInt", "strconv.FormatUint":
		base, ok := number(1)
		if !ok || base < 2 || base > 36 {
			return js{}, false
		}
		if base == 10 {
			return binary(call(`""`), "+", precAdd, arg()), true
		}
		return call("(" + arg().s + ").toString(" + strconv.Itoa(base) + ")"), true
	case "strconv.ParseInt":
		base, ok1 := number(1)
		bits, ok2 := number(2)
		if !ok1 || !ok2 || base != 10 || bits != 0 && bits != 64 {
			return js{}, false
		}
		return call(f.use("$Atoi") + "(" + arg().at(precAssign) + `,"ParseInt")`), true
	case "strconv.FormatFloat":
		verb, ok1 := number(1)
		digits, ok2 := number(2)
		bits, ok3 := number(3)
		if !ok1 || !ok2 || !ok3 || verb != 'f' || bits != 32 && bits != 64 {
			return js{}, false
		}
		value := arg().at(precAssign)
		if bits == 32 {
			value = "Math.fround(" + value + ")"
		}
		if digits < 0 {
			return f.calls("strconv.plain", value+","+strconv.Itoa(bits)), true
		}
		return f.calls("strconv.decimal", value+","+strconv.Itoa(digits)), true
	}
	return js{}, false
}
