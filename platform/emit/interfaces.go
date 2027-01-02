package emit

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// An interface holds a value together with its type. In JavaScript that is an
// object with the value in its property $, of a class that stands for the type. nil
// is null. With C as the class of Circle,
//
//	var s Shape = Circle{R: 2}
//	s.Area()
//	c, ok := s.(Circle)
//
// becomes
//
//	let s=new C({R:2});
//	s.Area();
//	let [c,ok]=$has(s,C,{R:0});
//
// Nobody can change what an interface holds. So a struct is copied on its way into
// an interface, and once more when it gets a variable of its own on its way out.
//
// What code asks of a value whose type it doesn't know is a wish: a method, the name
// of the type, whether two values are equal. What a type has for a wish is a grant,
// such as
//
//	C.prototype.Area=function(){return shapes$Circle$Area(this.$)}
//
// A module gets a grant only when there are both the wish and values of the type in
// interfaces. So a method costs nothing if the page never calls it through an
// interface, and neither does a type that the page only looks for.

// wish is what code asks of a value in an interface. The property name of a class has
// the answer.
type wish struct {
	name   string
	method *types.Func      // the method that is called, or nil
	all    *types.Interface // the methods that the type must have, or nil
	lacks  bool             // for all: the class says which one is missing
	every  bool             // a class without values has an answer, too
	fits   func(t types.Type) bool
	grant  func(t types.Type, g *decl) string // the code of the answer that type t gives
}

// class returns the class for values of type t in interfaces.
func (b *builder) class(t types.Type) *decl {
	t = b.prog.canon(types.Unalias(t))
	for _, c := range b.classes {
		if types.Identical(c.t, t) {
			return c
		}
	}
	name := b.prog.goName(t)
	c := b.add(classDecl, "in$"+notName.ReplaceAllString(name, "$"))
	c.t, c.pos, c.title = t, b.now, name+" in an interface"
	c.code = "const " + b.ref(c, c) + "=" + b.use(c, "$type") + "()"
	b.classes = append(b.classes, c)
	for _, w := range b.wishes {
		if w.wish.every {
			b.pair(c, w)
		}
	}
	return c
}

// make returns a reference to the class of t for the code of user, which makes a value
// of it.
func (b *builder) make(user *decl, t types.Type) string {
	c := b.class(t)
	i := slices.IndexFunc(b.made, func(m *decl) bool { return m.class == c })
	if i < 0 {
		m := b.add(madeDecl, c.name+"$made")
		m.t, m.pos, m.class, m.title = c.t, b.now, c, c.title
		b.ref(m, c)
		i = len(b.made)
		b.made = append(b.made, m)
		for _, w := range b.wishes {
			if !w.wish.every {
				b.pair(m, w)
			}
		}
	}
	b.ref(user, b.made[i])
	return b.ref(user, c)
}

var notName = regexp.MustCompile(`[^\pL\pN_]+`)

// ask makes the code of user need the answers to a wish, and returns the name of the
// property that has them. same finds the wish if somebody had it before.
func (b *builder) ask(user *decl, same func(w *wish) bool, make func() *wish) string {
	i := slices.IndexFunc(b.wishes, func(d *decl) bool { return same(d.wish) })
	if i < 0 {
		w := make()
		d := b.add(wishDecl, "wish$"+w.name)
		d.wish, d.pos = w, b.now
		i = len(b.wishes)
		b.wishes = append(b.wishes, d)
		list := b.made
		if w.every {
			list = b.classes
		}
		for _, c := range list {
			b.pair(c, d)
		}
	}
	b.ref(user, b.wishes[i])
	return b.wishes[i].wish.name
}

// pair adds what a type has for a wish. d is its class, or stands for its values.
func (b *builder) pair(d, w *decl) {
	if !w.wish.fits(d.t) {
		return
	}
	c := d
	if d.class != nil {
		c = d.class
	}
	g := b.add(grantDecl, c.name+"$"+w.wish.name)
	g.t, g.both, g.pos = d.t, [2]*decl{d, w}, d.pos
	g.title = b.prog.goName(d.t) + "." + strings.TrimPrefix(w.wish.name, "$") + " in an interface"
	d.pairs = append(d.pairs, g)
	w.pairs = append(w.pairs, g)
	defer func(at token.Pos) { b.now = at }(b.now)
	b.now = d.pos // what is wrong with the type is said where a value of it is put into an interface
	d.where[g], w.where[g] = d.pos, d.pos
	g.code = b.ref(g, c) + ".prototype." + w.wish.name + "=" + w.wish.grant(d.t, g)
}

// method asks for a method that is called through an interface.
func (b *builder) method(user *decl, m *types.Func) string {
	return b.ask(user, func(w *wish) bool { return w.method != nil && b.sameMethod(w.method, m) }, func() *wish {
		name := m.Name()
		if !m.Exported() { // two packages can each have one of their own
			name += "$" + strconv.Itoa(len(b.wishes))
		}
		find := func(t types.Type) *types.Selection {
			s := types.NewMethodSet(t).Lookup(m.Pkg(), m.Name())
			if s != nil && !b.sameSignature(s.Obj().(*types.Func), m) {
				return nil
			}
			return s
		}
		return &wish{name: name, method: m,
			fits: func(t types.Type) bool { return find(t) != nil },
			grant: func(t types.Type, g *decl) string {
				s := find(t)
				var params []string
				for i := range m.Signature().Params().Len() {
					params = append(params, short(i, lowercase))
				}
				if b.prog.catches(m.Name()) {
					params = append(params, short(len(params), lowercase)) // the panic, see defer.go
				}
				list := strings.Join(params, ",")
				code, to := b.promotes(g, s, call("this.$"), list)
				b.follow(methodOf(m), to)
				return "function(" + list + "){return " + code + "}"
			},
		}
	})
}

// promoted returns the code that calls the method of s on the value x, with the
// arguments in args. The method may belong to something that is embedded in x. Nothing in it
// can wait.
func (b *builder) promoted(user *decl, s *types.Selection, x js, args string) string {
	code, to := b.promotes(user, s, x, args)
	return b.atOnce(user, to, code)
}

// promotes returns the same for code that hands on what the method gives, and its flow.
func (b *builder) promotes(user *decl, s *types.Selection, x js, args string) (code string, to flow) {
	m := s.Obj().(*types.Func)
	x = b.bearer(user, b.held(user, x, s), s)
	want := m.Signature().Recv().Type()
	if types.IsInterface(want) {
		return x.at(precCall) + "." + b.method(user, m) + "(" + args + ")", methodOf(m)
	}
	own := b.prog.function(m, nil)
	if own == nil {
		b.fail(b.now, "page code can't use %s, and an interface with this value gives it to code that calls it%s", m.FullName(), advice(m))
		return "null", nil
	}
	m = own
	newFn(b, nil, user).asks(m, nil)
	recv := x.at(precAssign)
	if owned(want) {
		recv = b.copying(user, want, x.at(precCall))
	}
	if args != "" {
		args = "," + args
	}
	return b.ref(user, b.function(m)) + "(" + recv + args + ")", own
}

// held translates the receiver x for the method of s, which is in an interface or written as
// (*T).m. If it is a nil pointer and the method takes a value, Go names the method.
func (b *builder) held(user *decl, x js, s *types.Selection) js {
	m := s.Obj().(*types.Func)
	if len(s.Index()) > 1 || classOf(s.Recv()) != pointer || classOf(m.Signature().Recv().Type()) == pointer {
		return x
	}
	of := types.Unalias(pointee(s.Recv())).(*types.Named)
	path, name := escaped(of.Obj().Pkg().Path()), of.Obj().Name()
	if of.Obj().Pkg().Name() == "main" {
		path = "main"
	}
	if of.TypeArgs().Len() > 0 {
		name += "[...]"
	}
	return call(b.use(user, "$held") + "(" + x.at(precAssign) + "," + quote(path) + "," + quote(name) + "," + quote(m.Name()) + ")")
}

// sameMethod reports whether two methods of interfaces are one: they have the same
// name, the same package if they are not exported, and the same signature.
func (b *builder) sameMethod(m, n *types.Func) bool { return m.Id() == n.Id() && b.sameSignature(m, n) }

func (b *builder) sameSignature(m, n *types.Func) bool {
	s, t := m.Signature(), n.Signature()
	same := func(x, y *types.Tuple) bool {
		if x.Len() != y.Len() {
			return false
		}
		for i := range x.Len() {
			if !types.Identical(b.prog.canon(x.At(i).Type()), b.prog.canon(y.At(i).Type())) {
				return false
			}
		}
		return true
	}
	return s.TypeParams().Len() == t.TypeParams().Len() && s.Variadic() == t.Variadic() && same(s.Params(), t.Params()) && same(s.Results(), t.Results())
}

// missing returns the first method of i that values of type t don't have, or "". The
// order is the one in which Go looks for them.
func (b *builder) missing(t types.Type, i *types.Interface) string {
	set := types.NewMethodSet(t)
	for _, m := range inOrder(i) {
		if s := set.Lookup(m.Pkg(), m.Name()); s == nil || !b.sameSignature(s.Obj().(*types.Func), m) {
			return m.Name()
		}
	}
	return ""
}

// inOrder returns the methods of an interface as Go keeps them: the exported ones
// first, by name.
func inOrder(i *types.Interface) []*types.Func {
	list := slices.Collect(i.Methods())
	slices.SortFunc(list, func(m, n *types.Func) int {
		if m.Exported() != n.Exported() {
			if m.Exported() {
				return -1
			}
			return 1
		}
		if m.Name() != n.Name() {
			return strings.Compare(m.Name(), n.Name())
		}
		return strings.Compare(m.Pkg().Path(), n.Pkg().Path())
	})
	return list
}

// implements asks whether a value has all methods of i. The property is 1 then. If
// lacks is set, it is the name of a missing method otherwise.
func (b *builder) implements(user *decl, i *types.Interface, lacks bool) string {
	name := "$is" + strconv.Itoa(len(b.wishes))
	for _, w := range b.wishes { // both wishes use one property
		if w.wish.all != nil && types.Identical(w.wish.all, i) {
			name = w.wish.name
			break
		}
	}
	add := func(lacks bool) {
		b.ask(user, func(w *wish) bool { return w.all != nil && w.lacks == lacks && types.Identical(w.all, i) }, func() *wish {
			return &wish{name: name, all: i, lacks: lacks,
				fits: func(t types.Type) bool { return (b.missing(t, i) != "") == lacks },
				grant: func(t types.Type, g *decl) string {
					if lacks {
						return quote(b.missing(t, i))
					}
					return "1"
				},
			}
		})
	}
	add(false)
	if lacks {
		add(true)
	}
	return name
}

// special has the wishes that are no methods. Pieces of the runtime name them, too.
var special map[string]func(b *builder) *wish

func init() {
	special = map[string]func(b *builder) *wish{
		// The name of the type as Go writes it. x.(T) asks T for it, too.
		"$name": func(b *builder) *wish {
			return &wish{every: true,
				fits:  func(t types.Type) bool { return true },
				grant: func(t types.Type, g *decl) string { return quote(b.prog.goName(t)) },
			}
		},
		// Where the type comes from, if the program has two with the same name.
		"$path": func(b *builder) *wish {
			return &wish{every: true,
				fits:  b.prog.namesakes,
				grant: func(t types.Type, g *decl) string { return quote(pathOf(t)) },
			}
		},
		// How to compare with another value of the type, if === can't do it.
		"$eq": func(b *builder) *wish {
			return &wish{
				fits: func(t types.Type) bool { return !types.Comparable(t) || owned(t) || classOf(t) == imaginary },
				grant: func(t types.Type, g *decl) string {
					if !types.Comparable(t) {
						return "()=>" + b.use(g, "$fault") + "(" + quote("comparing uncomparable type "+b.prog.goName(t)) + ")"
					}
					return "function(x){return " + b.comparing(g, t, "this.$", "x") + "}"
				},
			}
		},
		// Set if == can't compare two values of the type.
		"$odd": func(b *builder) *wish {
			return &wish{
				fits:  func(t types.Type) bool { return !types.Comparable(t) },
				grant: func(t types.Type, g *decl) string { return "1" },
			}
		},
		// What Go writes about a value when a program panics with it. Of one that is no
		// error, Stringer or basic value, that is only its address, so the type has to do.
		"$say": func(b *builder) *wish {
			return &wish{
				fits: func(t types.Type) bool { return true },
				grant: func(t types.Type, g *decl) string {
					set := types.NewMethodSet(t)
					for _, name := range []string{"Error", "String"} {
						if s := set.Lookup(nil, name); s != nil {
							if sig := s.Obj().(*types.Func).Signature(); sig.TypeParams().Len() == 0 && sig.Params().Len() == 0 && sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
								return "function(){return " + b.promoted(g, s, call("this.$"), "") + "}"
							}
						}
					}
					name := b.prog.goName(t)
					value := "this.$"
					switch classOf(t) {
					case floating:
						if types.Unalias(t).Underlying().(*types.Basic).Kind() == types.Float32 {
							value = b.use(g, "$f32") + "(this.$)"
						}
						value = b.use(g, "$float") + "(" + value + ")"
					case imaginary: // it has brackets of its own
						if _, ok := types.Unalias(t).(*types.Basic); ok {
							name = ""
						}
						return "function(){return " + quote(name) + "+" + b.twofoldText(g, t, "this.$") + "}"
					case text:
						value = "'\"'+this.$+'\"'"
					case boolean, integer:
					default:
						return "()=>" + quote("("+name+")")
					}
					if _, ok := types.Unalias(t).(*types.Basic); ok {
						if classOf(t) == text {
							value = "this.$"
						}
						return `function(){return""+` + value + "}"
					}
					return "function(){return " + quote(name+"(") + "+" + value + `+")"}`
				},
			}
		},
		// What sort.Slice needs: a function that swaps two elements of a slice.
		"$swap": func(b *builder) *wish {
			return &wish{
				fits: func(t types.Type) bool { return classOf(t) == slice },
				grant: func(t types.Type, g *decl) string {
					e := elemOf(t)
					if b.pointed(e) {
						set := b.setting(g, e)
						return "function(){const{a,o}=this.$;return(i,j)=>{const x=a[o+i],y=a[o+j],z=" + b.copying(g, e, "x") + ";" + set + "(x,y);" + set + "(y,z)}}"
					}
					return "function(){const{a,o}=this.$;return(i,j)=>{const x=a[o+i];a[o+i]=a[o+j];a[o+j]=x}}"
				},
			}
		},
		// What errors.As does with a pointer and an error: it sets what the pointer leads
		// to, if the error fits there. 1 says that no error ever does.
		"$aim": func(b *builder) *wish {
			return &wish{
				fits: func(t types.Type) bool { return classOf(t) == pointer },
				grant: func(t types.Type, g *decl) string {
					to := pointee(t)
					switch {
					case !isError(to):
						return "1"
					case owned(to):
						return "function(e){return " + b.is(g, "e", to).at(precAnd) + "&&(" + b.setting(g, to) + "(this.$,e.$),true)}"
					case classOf(to) == dynamic:
						return "function(e){return " + b.is(g, "e", to).at(precAnd) + "&&(this.$.$=e,true)}"
					}
					return "function(e){return " + b.is(g, "e", to).at(precAnd) + "&&(this.$.$=e.$,true)}"
				},
			}
		},
	}
}

// What package fmt asks for, see library/fmt/show.go.
func init() {
	// The kind of the type, as one of the numbers there.
	special["$kind"] = func(b *builder) *wish {
		return &wish{
			fits:  func(t types.Type) bool { return true },
			grant: func(t types.Type, g *decl) string { return strconv.Itoa(kindNumber(t)) },
		}
	}
	// The parts of a value, each in an interface. Of a map that are its keys and elements,
	// one after the other, and of a pointer that is what it points to, if that has parts.
	// Of any other pointer, Go only prints the address. The parts of a struct, an array or a
	// slice come one by one, as they are then. A map is copied before, as in Go.
	special["$parts"] = func(b *builder) *wish {
		return &wish{
			fits: func(t types.Type) bool {
				switch classOf(t) {
				case object, array, slice, table, pointer:
					return true
				}
				return false
			},
			grant: func(t types.Type, g *decl) string {
				if b.prog.shortened(t) {
					return "()=>" + b.use(g, "$limit") + "(" + quote("page code can't print the fields of "+b.prog.goName(t)) + ")"
				}
				part := func(t types.Type, v string) string {
					if classOf(t) == dynamic {
						return v
					}
					return "new " + b.make(g, t) + "(" + v + ")"
				}
				switch u := types.Unalias(t).Underlying().(type) {
				case *types.Struct:
					var parts []string
					for f := range u.Fields() {
						v := "v." + f.Name()
						if f.Name() == "_" {
							v = b.zero(g, f.Type())
						}
						parts = append(parts, "yield "+part(f.Type(), v))
					}
					return "function*(){const v=this.$;" + strings.Join(parts, ";") + "}"
				case *types.Array:
					return "function*(){for(const x of this.$)yield " + part(u.Elem(), "x") + "}"
				case *types.Slice:
					return "function*(){const s=this.$;for(let i=0;i<s.n;i++)yield " + part(u.Elem(), "s.a[s.o+i]") + "}"
				case *types.Map:
					if !simpleKey(u.Key()) {
						return "function(){return[...this.$||[]].map(([k,x])=>[" + part(u.Key(), "k") + "," + part(u.Elem(), "x") + "]).sort((a,b)=>" + b.use(g, "$inTurn") + "(a[0],b[0])).flat()}"
					}
					list := b.use(g, "$entries") + "(this.$"
					if classOf(u.Key()) == text {
						list += "," + b.use(g, "$less")
					}
					return "function(){return " + list + ").flatMap(([k,x])=>[" + part(u.Key(), "k") + "," + part(u.Elem(), "x") + "])}"
				case *types.Pointer:
					switch classOf(u.Elem()) {
					case object, array, slice, table:
						return "function(){return[" + part(u.Elem(), load(call("this.$"), u.Elem()).s) + "]}"
					}
					return "()=>[]"
				}
				return "null"
			},
		}
	}
	// What another package could do with the fields of a struct, as one digit for each.
	special["$hide"] = func(b *builder) *wish {
		return &wish{
			fits:  func(t types.Type) bool { return strings.Trim(hidden(t), "0") != "" },
			grant: func(t types.Type, g *decl) string { return quote(hidden(t)) },
		}
	}
	// The names of the fields of a struct.
	special["$labels"] = func(b *builder) *wish {
		return &wish{
			fits: func(t types.Type) bool { return classOf(t) == object },
			grant: func(t types.Type, g *decl) string {
				var names []string
				for f := range types.Unalias(t).Underlying().(*types.Struct).Fields() {
					names = append(names, quote(f.Name()))
				}
				return "[" + strings.Join(names, ",") + "]"
			},
		}
	}
	// The names of the interface types in a type, or 0 for another type: one for each field of a
	// struct, two for the keys and the values of a map, and otherwise that of the elements.
	special["$faces"] = func(b *builder) *wish {
		names := func(t types.Type) (list []string, some bool) {
			add := func(t types.Type) {
				if classOf(t) != dynamic {
					list = append(list, "0")
					return
				}
				list, some = append(list, quote(b.prog.goName(t))), true
			}
			switch u := types.Unalias(t).Underlying().(type) {
			case *types.Struct:
				for f := range u.Fields() {
					add(f.Type())
				}
			case *types.Map:
				add(u.Key())
				add(u.Elem())
			case *types.Chan: // fmt never prints what is in a channel
			case interface{ Elem() types.Type }:
				add(u.Elem())
			}
			return list, some
		}
		return &wish{
			fits: func(t types.Type) bool { _, some := names(t); return some },
			grant: func(t types.Type, g *decl) string {
				list, _ := names(t)
				return "[" + strings.Join(list, ",") + "]"
			},
		}
	}
}

// kindNumber gives the number that show.go in library/fmt has for the kind of a type.
func kindNumber(t types.Type) int {
	bytes := func(e types.Type) bool { return isByte(e) }
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Basic:
		switch classOf(t) {
		case boolean:
			return 1
		case integer:
			if kindOf(t).signed {
				return 2
			}
			return 3
		case floating:
			if isFloat32(t) {
				return 4
			}
			return 5
		case imaginary:
			if isComplex64(t) {
				return 15
			}
			return 16
		}
		return 6
	case *types.Signature, *types.Chan:
		return 7
	case *types.Pointer:
		return 8
	case *types.Struct:
		return 9
	case *types.Array:
		if bytes(u.Elem()) {
			return 13
		}
		return 10
	case *types.Slice:
		if bytes(u.Elem()) {
			return 14
		}
		return 11
	}
	return 12
}

// hidden says for each field of a struct whether another package could use it: 0 for
// yes, 2 for no, and 1 if it could only use what is inside, as in an embedded field.
func hidden(t types.Type) string {
	s, ok := types.Unalias(t).Underlying().(*types.Struct)
	if !ok {
		return ""
	}
	digits := ""
	for f := range s.Fields() {
		switch {
		case f.Exported():
			digits += "0"
		case f.Embedded() && classOf(f.Type()) == object:
			digits += "1"
		default:
			digits += "2"
		}
	}
	return digits
}

// special asks for one of the wishes above.
func (b *builder) special(user *decl, name string) string {
	return b.ask(user, func(w *wish) bool { return w.name == name }, func() *wish {
		w := special[name](b)
		w.name = name
		return w
	})
}

// goName gives the name of a type as Go writes it when a program runs.
func (prog *Program) goName(t types.Type) string { return prog.nameOf(t, false) }

// inBrackets gives the names of type arguments as Go writes them behind the name of a
// type. Only there, it says where each type is from, so that no two are the same. For a
// type inside a generic function, those of the function come first.
func (prog *Program) inBrackets(of *instance, args []types.Type) string {
	list := func(args []types.Type) string {
		var names []string
		for _, t := range args {
			names = append(names, prog.nameOf(t, true))
		}
		return strings.Join(names, ",")
	}
	switch {
	case of == nil:
		return "[" + list(args) + "]"
	case len(args) == 0:
		return "[" + list(of.args) + "]"
	}
	return "[" + list(of.args) + ";" + list(args) + "]"
}

func (prog *Program) nameOf(t types.Type, whole bool) string {
	from := func(p *types.Package) string {
		switch {
		case !whole:
			return p.Name() + "."
		case p.Name() == "main":
			return "main."
		}
		return escaped(p.Path()) + "."
	}
	list := func(x *types.Tuple, variadic bool) string {
		var names []string
		for v := range x.Variables() {
			names = append(names, prog.nameOf(v.Type(), whole))
		}
		if n := len(names); variadic {
			names[n-1] = "..." + strings.TrimPrefix(names[n-1], "[]")
		}
		return strings.Join(names, ", ")
	}
	signature := func(s *types.Signature) string {
		text := "(" + list(s.Params(), s.Variadic()) + ")"
		if n := s.Results().Len(); n == 1 {
			text += " " + prog.nameOf(s.Results().At(0).Type(), whole)
		} else if n > 1 {
			text += " (" + list(s.Results(), false) + ")"
		}
		return text
	}
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		p, name := t.Obj().Pkg(), t.Obj().Name()
		switch {
		case p == nil:
			return name
		case p.Path() == "runtime" && name == "unhashableTypeError": // Go has it in a package of its own
			p = types.NewPackage("internal/runtime/maps", "maps")
		}
		if of, args := prog.inside[t.Obj()], typeArgs(t.TypeArgs()); of != nil || len(args) > 0 {
			name += prog.inBrackets(of, args)
		}
		if n := prog.local(t.Obj()); whole && n > 0 {
			name += "·" + strconv.Itoa(n)
		}
		return from(p) + name
	case *types.Basic:
		if t.Kind() == types.UnsafePointer {
			return "unsafe.Pointer"
		}
		return types.Typ[t.Kind()].Name() // uint8, also for byte
	case *types.Pointer:
		return "*" + prog.nameOf(t.Elem(), whole)
	case *types.Slice:
		return "[]" + prog.nameOf(t.Elem(), whole)
	case *types.Array:
		return "[" + strconv.FormatInt(t.Len(), 10) + "]" + prog.nameOf(t.Elem(), whole)
	case *types.Map:
		return "map[" + prog.nameOf(t.Key(), whole) + "]" + prog.nameOf(t.Elem(), whole)
	case *types.Chan:
		elem := prog.nameOf(t.Elem(), whole)
		switch t.Dir() {
		case types.SendOnly:
			return "chan<- " + elem
		case types.RecvOnly:
			return "<-chan " + elem
		}
		if strings.HasPrefix(elem, "<-") {
			elem = "(" + elem + ")"
		}
		return "chan " + elem
	case *types.Signature:
		return "func" + signature(t)
	case *types.Struct:
		var parts []string
		for i := range t.NumFields() {
			f := t.Field(i)
			part := prog.nameOf(f.Type(), whole)
			if !f.Embedded() {
				part = f.Name() + " " + part
				if whole && !f.Exported() {
					part = from(f.Pkg()) + part
				}
			}
			if tag := t.Tag(i); tag != "" {
				part += " " + strconv.Quote(tag)
			}
			parts = append(parts, part)
		}
		return within("struct {", parts)
	case *types.Interface:
		var parts []string
		for _, m := range inOrder(t) {
			name := m.Name()
			if !m.Exported() {
				name = from(m.Pkg()) + name
			}
			parts = append(parts, name+signature(m.Signature()))
		}
		return within("interface {", parts)
	}
	return typeName(t)
}

// namesakes reports whether the program can have another type with the name of t: one that is
// in a function or in a package of the same name, or one without a name that has a hidden
// field and is in another package.
func (prog *Program) namesakes(t types.Type) bool {
	if prog.names == nil {
		prog.names = map[string]int{}
		for _, p := range prog.all() {
			for _, o := range p.info.Defs {
				if o, ok := o.(*types.TypeName); ok && !o.IsAlias() {
					prog.names[p.types.Name()+"."+o.Name()]++
				}
			}
			here := map[string]bool{}
			for e, tv := range p.info.Types {
				if _, ok := e.(*ast.StructType); ok && hides(tv.Type) {
					here[prog.goName(tv.Type)] = true
				}
			}
			for name := range here {
				prog.names[name]++
			}
		}
	}
	return contains(t, func(t types.Type) bool {
		switch u := t.(type) {
		case *types.Named:
			return u.Obj().Pkg() != nil && prog.names[u.Obj().Pkg().Name()+"."+u.Obj().Name()] > 1
		case *types.Struct:
			return hides(u) && prog.names[prog.goName(u)] > 1
		}
		return false
	})
}

// hides reports whether the struct type t has a field that other packages can't see. Then
// one that they write in the same way is another type.
func hides(t types.Type) bool {
	return slices.ContainsFunc(slices.Collect(t.Underlying().(*types.Struct).Fields()), func(f *types.Var) bool { return !f.Exported() })
}

// pathOf returns the package that Go's runtime knows for the type t: of a pointer only if it
// has methods, and of a struct without a name only if a field isn't exported.
func pathOf(t types.Type) string {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok && types.NewMethodSet(t).Len() > 0 {
		t = types.Unalias(p.Elem())
	}
	switch u := t.(type) {
	case *types.Named:
		if p := u.Obj().Pkg(); p != nil {
			return p.Path()
		}
	case *types.Struct:
		if types.NewMethodSet(t).Len() == 0 {
			for f := range u.Fields() {
				if !f.Exported() {
					return f.Pkg().Path()
				}
			}
		}
	}
	return ""
}

// local returns the number that Go gives to a type inside a function: it counts those of
// the package. It is 0 for others.
func (prog *Program) local(o *types.TypeName) int {
	p := prog.of[o.Pkg()]
	if p == nil || o.Parent() == o.Pkg().Scope() {
		return 0
	}
	list := prog.locals[p]
	if list == nil {
		list = map[token.Pos]int{}
		prog.locals[p] = list
		for _, f := range p.files {
			for _, d := range f.Decls {
				if d, ok := d.(*ast.GenDecl); ok && d.Tok == token.TYPE {
					continue
				}
				ast.Inspect(d, func(n ast.Node) bool {
					if s, ok := n.(*ast.TypeSpec); ok && !s.Assign.IsValid() {
						list[s.Name.Pos()] = len(list) + 1
					}
					return true
				})
			}
		}
	}
	return list[o.Pos()]
}

// escaped writes the path of a package as Go's linker does.
func escaped(path string) string {
	var b strings.Builder
	last := strings.LastIndexByte(path, '/')
	for i := range len(path) {
		if c := path[i]; c <= ' ' || c == '.' && i > last || c == '%' || c == '"' || c >= 0x7f {
			fmt.Fprintf(&b, "%%%02x", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func within(open string, parts []string) string {
	if len(parts) == 0 {
		return open + "}"
	}
	return open + " " + strings.Join(parts, "; ") + " }"
}

// box puts a value of type t into an interface.
func (f *fn) box(value string, t types.Type) js {
	return call("new " + f.b.make(f.d, t) + "(" + value + ")")
}

// boxed translates e for an interface, if it isn't one already. own says that the
// interface outlives this expression, so that it needs a value of its own.
func (f *fn) boxed(e ast.Expr, own bool) js {
	tv := f.p.info.Types[e]
	if tv.IsNil() {
		return call("null")
	}
	t := types.Default(tv.Type)
	if classOf(t) == dynamic {
		return f.expr(e)
	}
	if bad := f.b.prog.badType(t); bad != "" {
		return f.unsupported(e, "%s", bad)
	}
	var value string
	if own || tv.Value != nil {
		value = f.value(e, t)
	} else {
		value = f.looked(e).at(precAssign)
	}
	f.b.now = e.Pos()
	return f.box(value, t)
}

// into returns the code of a value with the type from for a place of type to.
func (f *fn) into(value string, from, to types.Type) string {
	if classOf(to) != dynamic || classOf(from) == dynamic {
		return value
	}
	from = types.Default(from) // the ok of v, ok = m[k] has no type of its own
	if bad := f.b.prog.badType(from); bad != "" {
		f.b.fail(f.at, "page code can't use %s", bad)
		return "null"
	}
	return f.box(value, from).s
}

// tuple translates a call with several results. They are for places of the types in
// want. If variadic is set, the last of these stands for any number of results.
func (f *fn) tuple(e ast.Expr, want *types.Tuple, variadic bool) js {
	have := f.typeOf(e).(*types.Tuple)
	code := f.expr(e)
	var names, values, rest []string
	changed := variadic
	for i := range have.Len() {
		name := f.temp()
		names = append(names, name)
		from := have.At(i).Type()
		if last := want.Len() - 1; variadic && i >= last {
			rest = append(rest, f.into(name, from, elemOf(want.At(last).Type())))
			continue
		}
		value := f.into(name, from, want.At(i).Type())
		changed = changed || value != name
		values = append(values, value)
	}
	if !changed {
		return code
	}
	if variadic {
		values = append(values, f.use("$list")+"(["+strings.Join(rest, ",")+"])")
	}
	return call("((" + "[" + strings.Join(names, ",") + "])=>" + f.own("["+strings.Join(values, ",")+"]") + ")(" + code.s + ")")
}

// through returns the method that a call or a selector finds in an interface, or nil.
func through(p *pkg, e ast.Expr) *types.Func {
	if fn := named(p, e); fn != nil && fn.Signature().Recv() != nil && types.IsInterface(fn.Signature().Recv().Type()) {
		return fn
	}
	return nil
}

// dynamicValue translates x.m, where m is a method of an interface, which x is or has
// embedded.
func (f *fn) dynamicValue(x *ast.SelectorExpr, s *types.Selection) js {
	m := s.Obj().(*types.Func)
	f.b.follow(valueOf(f.typeOf(x)), methodOf(m))
	if s.Kind() == types.MethodExpr {
		return js{"(r,...a)=>" + f.own(f.b.bearer(f.d, call("r"), s).at(precCall)+"."+f.b.method(f.d, m)+"(...a)"), precAssign}
	}
	bind := "$bind"
	if f.b.prog.leads[x] {
		bind = "$lead"
	}
	return call(f.use(bind) + "(" + f.speaker(x, s).at(precAssign) + "," + quote(f.b.method(f.d, m)) + ")")
}

// speaker translates the interface with the method that the selector x finds.
func (f *fn) speaker(x *ast.SelectorExpr, s *types.Selection) js {
	if name := f.keptName(x); name != "" {
		return call(name)
	}
	return f.b.bearer(f.d, f.expr(x.X), s)
}

// assertion translates x.(T).
func (f *fn) assertion(x *ast.TypeAssertExpr) js {
	if f.b.prog.sure[x] {
		return f.content(x.X)
	}
	v, t := f.expr(x.X).at(precAssign), f.typeOf(x)
	if tuple, ok := t.(*types.Tuple); ok {
		t = tuple.At(0).Type()
	}
	if bad := f.b.prog.badType(t); bad != "" {
		return f.unsupported(x, "%s", bad)
	}
	f.b.now = x.Pos()
	i, ok := types.Unalias(t).Underlying().(*types.Interface)
	if !ok {
		to := "$to"
		if f.b.prog.namesakes(t) {
			to = "$toOne"
		}
		return call(f.use(to) + "(" + v + "," + f.ref(f.b.class(t)) + "," + quote(f.b.prog.goName(f.typeOf(x.X))) + ")")
	}
	if i.Empty() {
		return call(f.use("$some") + "(" + v + "," + quote(f.b.prog.goName(t)) + ")")
	}
	return call(f.use("$into") + "(" + v + "," + quote(f.b.implements(f.d, i, true)) + "," + quote(f.b.prog.goName(t)) + ")")
}

// content returns what is in the interface e, if somebody knows its type.
func (f *fn) content(e ast.Expr) js {
	of := e
	for {
		x, ok := f.inner(of).(*ast.CallExpr)
		if !ok || !f.p.info.Types[x.Fun].IsType() {
			return call(f.expr(e).at(precCall) + ".$")
		}
		if of = x.Args[0]; !types.IsInterface(f.typeOf(of)) {
			return f.expr(of) // it doesn't have to go into an interface first
		}
	}
}

// assertion2 translates x.(T) with ok.
func (f *fn) assertion2(x *ast.TypeAssertExpr) string {
	v, t := f.expr(x.X).at(precAssign), f.typeOf(x.Type)
	if bad := f.b.prog.badType(t); bad != "" {
		return f.unsupported(x, "%s", bad).s
	}
	f.b.now = x.Pos()
	i, ok := types.Unalias(t).Underlying().(*types.Interface)
	if !ok {
		return f.use("$has") + "(" + v + "," + f.ref(f.b.class(t)) + "," + f.b.zero(f.d, t) + ")"
	}
	name := ""
	if !i.Empty() {
		name = "," + quote(f.b.implements(f.d, i, false))
	}
	return f.use("$fits") + "(" + v + name + ")"
}

// isError reports whether errors.As can look for a t, which is an error or an interface.
func isError(t types.Type) bool {
	return types.IsInterface(t) || types.Implements(t, types.Universe.Lookup("error").Type().Underlying().(*types.Interface))
}

// asks reports whether code of p has a method As(any) bool, which errors.As calls.
func (p *pkg) asks() bool {
	for fn := range p.funcs {
		sig := fn.Signature()
		if fn.Name() == "As" && sig.Recv() != nil && sig.Params().Len() == 1 && sig.Results().Len() == 1 && !sig.Variadic() &&
			types.Identical(sig.Params().At(0).Type(), types.Universe.Lookup("any").Type()) && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
			return true
		}
	}
	return false
}

// simpleAs returns the variable x of errors.As(err, &x) if that needs no pointer: x or the
// variable that it is a field of is there in any case, and no error has a method As.
func (prog *Program) simpleAs(p *pkg, x *ast.CallExpr) ast.Expr {
	if fn := named(p, x.Fun); prog.asks || fn == nil || fn.FullName() != "errors.As" || len(x.Args) != 2 {
		return nil
	}
	addr, ok := ast.Unparen(x.Args[1]).(*ast.UnaryExpr)
	if !ok || addr.Op != token.AND {
		return nil
	}
	for e := addr.X; ; {
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			return addr.X
		case *ast.SelectorExpr:
			s := p.info.Selections[x]
			if s == nil {
				return addr.X
			}
			if s.Indirect() {
				return nil
			}
			e = x.X
		default:
			return nil
		}
	}
}

// finding translates errors.As and errors.AsType in a short way that is enough for most
// pages. The other calls get what stands in library/errors.
func (f *fn) finding(x *ast.CallExpr, callee *types.Func) (js, bool) {
	switch callee.Name() {
	case "AsType":
		if !f.b.prog.asks {
			return f.asType(x, f.typeOf(x.Fun).Underlying().(*types.Signature).Results().At(0).Type()), true
		}
	case "As":
		if len(x.Args) != 2 {
			break // errors.As(f())
		}
		switch t := f.typeOf(x.Args[1]); {
		case f.p.info.Types[x.Args[1]].IsNil(), types.IsInterface(t):
		case classOf(t) != pointer:
			return f.unsupported(x, "this: Go would panic, because %s is not a pointer", typeName(t)), true
		case !isError(pointee(t)):
			return f.unsupported(x, "this: Go would panic, because %s is not an error", typeName(pointee(t))), true
		}
		if to := f.b.prog.simpleAs(f.p, x); to != nil {
			t, v := f.typeOf(to), f.temp()
			found, value := f.found(x, t), v
			if classOf(t) != dynamic {
				value = f.b.given(f.d, t, v+".$")
			}
			return f.apply(v, f.own(v+"?("+f.store(to, value)+",true):false"), found), true
		}
	}
	return js{}, false
}

// asType translates errors.AsType[T](err), which gives a T and whether there is one.
func (f *fn) asType(x *ast.CallExpr, t types.Type) js {
	found := f.found(x, t)
	if classOf(t) == dynamic {
		return call(f.use("$fits") + "(" + found + ")")
	}
	code := f.use("$has") + "(" + found + "," + f.ref(f.b.class(t)) + "," + f.b.zero(f.d, t) + ")"
	if owned(t) && !f.b.prog.still(t) {
		code = "(([a,b])=>" + f.own("["+f.b.given(f.d, t, "a")+",b]") + ")(" + code + ")"
	}
	return call(code)
}

// found returns the code that looks for an error of type t in the first argument of x.
func (f *fn) found(x *ast.CallExpr, t types.Type) string {
	if bad := f.b.prog.badType(t); bad != "" {
		return f.unsupported(x, "%s", bad).s
	}
	from := f.value(x.Args[0], types.Universe.Lookup("error").Type())
	f.b.now = x.Pos()
	find := f.b.prog.libraryFunction("errors.find")
	code := f.ref(f.b.function(find)) + "(" + from + ",e=>" + f.own(f.is("e", t).at(precAssign)) + ")"
	return f.await(find, call(code)).at(precAssign)
}

func (f *fn) is(v string, t types.Type) js { return f.b.is(f.d, v, t) }

// is returns the test whether the value in the variable v has the type t.
func (b *builder) is(user *decl, v string, t types.Type) js {
	i, ok := types.Unalias(t).Underlying().(*types.Interface)
	switch {
	case !ok:
		return js{v + " instanceof " + b.ref(user, b.class(t)), precCompare}
	case i.Empty():
		return js{v + "!==null", precEqual}
	}
	return js{v + "?." + b.implements(user, i, false) + "===1", precEqual}
}

// typeSwitch translates switch v := x.(type).
func (f *fn) typeSwitch(x *ast.TypeSwitchStmt, label string) {
	if x.Init != nil {
		f.initStmt(x.Init)
	}
	var assert ast.Expr
	switch s := x.Assign.(type) {
	case *ast.ExprStmt:
		assert = s.X
	case *ast.AssignStmt:
		assert = s.Rhs[0]
	}
	from := ast.Unparen(assert).(*ast.TypeAssertExpr).X
	// Page code has types that it can't put into an interface. A clause for nothing but
	// these never runs, so it is left out. A package that a server uses, too, often has
	// one, such as for a time.Time.
	never := func(e ast.Expr) bool {
		return !f.p.info.Types[e].IsNil() && f.b.prog.badType(f.typeOf(e)) != ""
	}
	body := &ast.BlockStmt{}
	for _, s := range x.Body.List {
		c := s.(*ast.CaseClause)
		if c.List == nil || slices.ContainsFunc(c.List, func(e ast.Expr) bool { return !never(e) }) {
			body.List = append(body.List, c)
		}
	}
	f.lines(f.before(from))
	if len(body.List) == 0 {
		f.line(f.start(f.expr(from).s) + ";")
		return
	}
	v := f.temp()
	f.line("let " + v + "=" + f.expr(from).at(precAssign) + ";")
	test := func(e ast.Expr) js {
		switch {
		case never(e):
			return js{}
		case f.p.info.Types[e].IsNil():
			return js{v + "===null", precEqual}
		}
		f.b.now = e.Pos()
		return f.is(v, f.typeOf(e))
	}
	f.cases(body, label, "", test, func(c *ast.CaseClause) {
		o, _ := f.p.info.Implicits[c].(*types.Var)
		if o == nil || !f.mentions(c, o) {
			return
		}
		code := v
		if classOf(o.Type()) != dynamic {
			code += ".$"
			if owned(o.Type()) {
				if classOf(o.Type()) != object || f.b.sharedStruct(o.Type()) || slices.ContainsFunc(c.Body, func(s ast.Stmt) bool { return f.modifies(s, o) }) {
					code = f.b.given(f.d, o.Type(), code)
				} else {
					f.lent[o] = true // nothing changes it, so it needs no copy here
				}
			}
		}
		f.line(f.let(o, code) + ";")
	})
}

// mentions reports whether the clause c uses its variable v.
func (f *fn) mentions(c *ast.CaseClause, v *types.Var) bool {
	used := false
	for _, s := range c.Body {
		ast.Inspect(s, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			used = used || ok && f.p.info.Uses[id] == v
			return !used
		})
	}
	return used
}
