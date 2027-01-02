package emit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"
)

// Lists of bytes that share their place.
//
// append writes behind the end of a list if there is room. If another list has the same place, that can overwrite one of
// its letters in part:
//
//	room := make([]byte, 0, 9)
//	line := append(room, "é"...)
//	next := append(room, "a"...)
//	s := string(line) // "a\xa9"
//
// So here is a cut letter, although only whole ones went into the lists, see cuts. That can't happen in the place of a list
// that only gets longer, if no other one there does: all others have a beginning of it then, and nobody writes to that again.
// It is so for a variable or a field that always gets the longer list back, as in l = append(l, s...), and that has only lists
// besides that are new. For everything else, shares says that a letter can be cut.
//
// It doesn't look at all that is possible. An old list of structs, for example, keeps their old fields when append moves them to a larger
// place. If it is wrong, a page stops, see $decode.
type sharing struct {
	b    *builder
	p    *pkg
	info *types.Info
	up   []ast.Node // what the current node is in, and the node itself

	grown  map[*types.Var]bool // the variables and fields that get a longer list back
	known  map[*types.Var]bool // the variables of functions that begin with a new list
	shared map[*types.Var]bool // those that can get a list that something else has, too
	last   map[*types.Var]bool // variables whose list gets longer when their function ends
	copied []types.Type        // of the structs and arrays that something copies

	read      []*types.Var        // the variables that JSON is read into, or nil for something else
	addressed map[*types.Var]int  // how often code takes the address of a variable
	filled    map[*types.Var]bool // variables that have or get a value otherwise, maybe only in a field

	gives, begins, yes bool // for buffers, see method
}

// shares reports whether page code can overwrite a part of a list of bytes that something else still has.
func (b *builder) shares() bool {
	s := &sharing{b: b, grown: map[*types.Var]bool{}, known: map[*types.Var]bool{}, shared: map[*types.Var]bool{}, last: map[*types.Var]bool{}, addressed: map[*types.Var]int{}, filled: map[*types.Var]bool{}}
	raw := false // JSON goes into a json.RawMessage, which writes over what that had
	for _, d := range b.decls {
		if d.src != nil && b.prog.lib[d.pkg.path] == d.pkg && d.src.Name.Name == "UnmarshalJSON" && strings.HasPrefix(d.pkg.path, "encoding/json") {
			raw = true
		}
		for _, x := range d.bodies() {
			if b.prog.lib[x.p.path] == x.p {
				continue
			}
			s.p, s.info = x.p, x.p.info
			if d.src != nil {
				s.results(d.src.Type)
			}
			ast.Inspect(x.node, func(n ast.Node) bool {
				if n == nil {
					s.up = s.up[:len(s.up)-1]
					return false
				}
				s.up = append(s.up, n)
				s.look(n)
				return true
			})
		}
	}
	if s.yes || s.gives && s.begins || raw && slices.ContainsFunc(s.read, func(v *types.Var) bool { return v == nil || s.addressed[v] != 1 || s.filled[v] }) {
		return true
	}
	for v := range s.last {
		if s.shared[v] || !s.known[v] {
			return true
		}
	}
	for v := range s.grown {
		if s.shared[v] || !v.IsField() && !s.known[v] || v.IsField() && slices.ContainsFunc(s.copied, func(t types.Type) bool { return s.hasField(t, v) }) {
			return true
		}
	}
	return slices.ContainsFunc(s.copied, func(t types.Type) bool { return s.hasField(t, nil) })
}

// field returns the field that stands for v and for all others that have the same places.
func (s *sharing) field(v *types.Var) *types.Var { return s.b.prog.field(v).Origin() }

// hasField reports whether a value of type t has the field v in itself, or, if v is nil, a bytes.Buffer.
func (s *sharing) hasField(t types.Type, v *types.Var) bool {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Array:
		return s.hasField(u.Elem(), v)
	case *types.Struct:
		if v == nil && types.TypeString(types.Unalias(t), nil) == "bytes.Buffer" {
			return true
		}
		for f := range u.Fields() {
			if v != nil && s.field(f) == v || s.hasField(f.Type(), v) {
				return true
			}
		}
	}
	return false
}

// isBytes reports whether e is a list of bytes.
func (s *sharing) isBytes(e ast.Expr) bool {
	t := s.info.TypeOf(e)
	return t != nil && classOf(t) == slice && hasBytes(t)
}

// place returns the variable or the field that e names, or nil.
func (s *sharing) place(e ast.Expr) *types.Var {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := s.info.ObjectOf(x).(*types.Var)
		return v
	case *ast.SelectorExpr:
		if v, ok := s.info.ObjectOf(x.Sel).(*types.Var); ok {
			return s.field(v)
		}
	}
	return nil
}

// results notes the results of a function that have names. They are nil at first.
func (s *sharing) results(t *ast.FuncType) {
	if t.Results != nil {
		for _, f := range t.Results.List {
			for _, name := range f.Names {
				if v, ok := s.info.Defs[name].(*types.Var); ok {
					s.known[v] = true
				}
			}
		}
	}
}

// adders are the functions that write behind the end of the list that is their first argument.
var adders = regexp.MustCompile(`^(strconv\.Append\w+|fmt\.Append\w*|unicode/utf8\.AppendRune|slices\.(Clip|Grow)|bytes\.NewBuffer|\(.+\)\.Append(Text|Format|To|Encode))$`)

// makers are the functions that give a new list of bytes.
var makers = regexp.MustCompile(`^(encoding/json\.Marshal(Indent)?|io\.ReadAll|slices\.(Clone|Concat)|bytes\.(Clone|Join|Map|Repeat|Replace|ReplaceAll|Title|ToLower|ToTitle|ToUpper|ToValidUTF8)|\((time\.Time|net/netip\.\w+)\)\.Marshal(JSON|Text))$`)

// jsonReaders are the functions that read JSON into the place that their last argument leads to.
var jsonReaders = map[string]bool{"encoding/json.Unmarshal": true, "(*encoding/json.Decoder).Decode": true}

// library returns the name of the function of Go's library that x calls, or "".
func (s *sharing) library(x *ast.CallExpr) string {
	if id := nameIn(x.Fun); id != nil {
		if fn, ok := s.info.Uses[id].(*types.Func); ok && fn.Pkg() != nil && s.b.prog.standard(fn.Pkg()) {
			return fn.Origin().FullName()
		}
	}
	return ""
}

// longer returns the list that the call e makes longer, or nil if it is no such call. A type can be around it.
func (s *sharing) longer(e ast.Expr) ast.Expr {
	x, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(x.Args) == 0 || !s.isBytes(x.Args[0]) {
		return nil
	}
	switch tv := s.info.Types[x.Fun]; {
	case tv.IsType():
		return s.longer(x.Args[0])
	case tv.IsBuiltin() && nameIn(x.Fun).Name == "append", adders.MatchString(s.library(x)):
		if more := s.longer(x.Args[0]); more != nil {
			return more
		}
		return ast.Unparen(x.Args[0])
	}
	return nil
}

// isNew reports whether nothing else has the list e, or it has no room.
func (s *sharing) isNew(e ast.Expr) bool {
	if l := s.longer(e); l != nil {
		return s.isNew(l)
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.CompositeLit:
		return true
	case *ast.SliceExpr:
		v := constant.Value(nil)
		if x.Max != nil {
			v = s.info.Types[x.Max].Value
		}
		return v != nil && constant.Sign(v) == 0
	case *ast.CallExpr:
		switch tv := s.info.Types[x.Fun]; {
		case tv.IsType():
			return classOf(s.info.TypeOf(x.Args[0])) == text || s.isNew(x.Args[0])
		case tv.IsBuiltin():
			return nameIn(x.Fun).Name == "make"
		}
		name := s.library(x)
		return makers.MatchString(name) || adders.MatchString(name) && s.info.Types[x.Args[0]].IsNil()
	}
	return s.info.Types[e].IsNil()
}

// back reports whether the list l gets longer in e, as in l = append(l, s...).
func (s *sharing) back(l, e ast.Expr) bool {
	from := s.longer(e)
	if from == nil || s.place(l) == nil || types.ExprString(ast.Unparen(l)) != types.ExprString(from) {
		return false
	}
	simple := true
	ast.Inspect(from, func(n ast.Node) bool {
		_, call := n.(*ast.CallExpr)
		simple = simple && !call
		return simple
	})
	return simple
}

// gets looks at l = e. If there are more places on the left than calls on the right, i is the place in them.
func (s *sharing) gets(l, e ast.Expr, i int) {
	v := s.place(l)
	if v == nil || !s.isBytes(l) {
		return
	}
	if id, ok := ast.Unparen(l).(*ast.Ident); ok && s.info.Defs[id] != nil {
		s.known[v] = true
	}
	switch {
	case e == nil || i == 0 && s.isNew(e):
	case i == 0 && s.back(l, e):
		s.grown[v] = true
	default:
		s.shared[v] = true
	}
}

// parent returns the node n steps above the current one, or nil.
func (s *sharing) parent(n int) ast.Node {
	if i := len(s.up) - 1 - n; i >= 0 {
		return s.up[i]
	}
	return nil
}

// above returns the node that has e in it, without parentheses and types for lists of bytes around e, and e with these.
func (s *sharing) above(e ast.Expr) (ast.Node, ast.Expr) {
	for i := len(s.up) - 2; i >= 0; i-- {
		switch x := s.up[i].(type) {
		case *ast.ParenExpr:
			e = x
			continue
		case *ast.CallExpr:
			if s.info.Types[x.Fun].IsType() && s.isBytes(x) {
				e = x
				continue
			}
		}
		return s.up[i], e
	}
	return nil, e
}

// inside returns the last function, or loop, in which the current node is, or nil.
func (s *sharing) inside(loops bool) ast.Node {
	for i := len(s.up) - 2; i >= 0; i-- {
		switch x := s.up[i].(type) {
		case *ast.FuncLit:
			return x
		case *ast.ForStmt, *ast.RangeStmt:
			if loops {
				return x
			}
		}
	}
	return nil
}

func (s *sharing) look(n ast.Node) {
	switch x := n.(type) {
	case *ast.FuncLit:
		s.results(x.Type)
	case *ast.AssignStmt:
		for i, l := range x.Lhs {
			s.fill(l)
			if len(x.Lhs) == len(x.Rhs) {
				s.gets(l, x.Rhs[i], 0)
			} else {
				s.gets(l, x.Rhs[0], i)
			}
		}
	case *ast.ValueSpec:
		for i, l := range x.Names {
			switch len(x.Values) {
			case 0:
				s.gets(l, nil, 0)
			case len(x.Names):
				s.fill(l)
				s.gets(l, x.Values[i], 0)
			default:
				s.fill(l)
				s.gets(l, x.Values[0], i)
			}
		}
	case *ast.ForStmt:
		// Each pass has a variable of its own with the list of the last one.
		if init, ok := x.Init.(*ast.AssignStmt); ok && init.Tok == token.DEFINE {
			for _, l := range init.Lhs {
				if v := s.place(l); v != nil {
					s.shared[v] = true
				}
			}
		}
	case *ast.RangeStmt:
		for _, l := range []ast.Expr{x.Key, x.Value} {
			if l == nil {
				continue
			}
			if v := s.place(l); v != nil {
				s.shared[v] = true
				s.copied = append(s.copied, v.Type())
			}
		}
	case *ast.CaseClause:
		if v, ok := s.info.Implicits[x].(*types.Var); ok {
			s.copied = append(s.copied, v.Type())
		}
	case *ast.CompositeLit:
		u, ok := types.Unalias(s.p.literal(x)).Underlying().(*types.Struct)
		for i, e := range x.Elts {
			if !ok {
				break
			}
			f := u.Field(min(i, u.NumFields()-1))
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				f, e = s.info.Uses[kv.Key.(*ast.Ident)].(*types.Var), kv.Value
			}
			if s.isBytes(e) && !s.isNew(e) {
				s.shared[s.field(f)] = true
			}
		}
	case *ast.UnaryExpr:
		if v := s.place(x.X); x.Op == token.AND && v != nil {
			s.shared[v] = true
			s.addressed[v]++
		}
	case *ast.CallExpr:
		s.call(x)
	case *ast.Ident:
		if fn, ok := s.info.Uses[x].(*types.Func); ok {
			s.method(x, fn)
		}
	}
	if e, ok := n.(ast.Expr); ok {
		s.value(e)
	}
}

// fill notes that something is in the variable that l is a part of.
func (s *sharing) fill(l ast.Expr) {
	for {
		switch x := ast.Unparen(l).(type) {
		case *ast.SelectorExpr:
			l = x.X
			continue
		case *ast.IndexExpr:
			l = x.X
			continue
		case *ast.StarExpr:
			l = x.X
			continue
		}
		break
	}
	if v := s.place(l); v != nil {
		s.filled[v] = true
	}
}

// call looks at a call that makes a list longer, and at one that reads JSON.
func (s *sharing) call(x *ast.CallExpr) {
	if jsonReaders[s.library(x)] {
		var v *types.Var
		if to, ok := ast.Unparen(x.Args[len(x.Args)-1]).(*ast.UnaryExpr); ok {
			v = s.place(to.X)
		}
		if v != nil && (v.IsField() || !s.begun(v)) {
			v = nil
		}
		s.read = append(s.read, v)
	}
	l := s.longer(x)
	if l == nil || s.info.Types[x.Fun].IsType() || s.isNew(l) {
		return
	}
	up, e := s.above(x)
	switch up := up.(type) {
	case *ast.CallExpr:
		if s.longer(up) != nil && ast.Unparen(up.Args[0]) == ast.Unparen(e) {
			return // that one is looked at by itself
		}
		if t := s.info.Types[up.Fun]; t.IsType() && classOf(t.Type) == text && s.place(l) != nil {
			s.grown[s.place(l)] = true
			return
		}
	case *ast.AssignStmt:
		i := slices.Index(up.Rhs, e)
		if i >= 0 && s.back(up.Lhs[i], e) {
			return
		}
	case *ast.ReturnStmt:
		if v := s.place(l); v != nil && !v.IsField() && s.begunHere(v) {
			s.last[v] = true
			return
		}
	}
	s.yes = true
}

// begunHere reports whether v is a variable of the function that is looked at, and no other one inside of that has it.
func (s *sharing) begunHere(v *types.Var) bool {
	at := s.up[0]
	if f := s.inside(false); f != nil {
		at = f
	}
	if v.Pos() < at.Pos() || v.Pos() > at.End() {
		return false
	}
	captured := false
	ast.Inspect(at, func(n ast.Node) bool {
		f, ok := n.(*ast.FuncLit)
		if !ok || f == at || v.Pos() >= f.Pos() && v.Pos() < f.End() {
			return true
		}
		ast.Inspect(f, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			captured = captured || ok && s.info.Uses[id] == v
			return true
		})
		return false
	})
	return !captured
}

// begun reports whether the variable v is new whenever the call that is looked at runs: no loop or function begins between them.
func (s *sharing) begun(v *types.Var) bool {
	at := s.inside(true)
	if at == nil {
		at = s.up[0]
	}
	return v.Pos() >= at.Pos() && v.Pos() < at.End()
}

// method looks at the use of a function or a method.
func (s *sharing) method(x *ast.Ident, fn *types.Func) {
	recv := fn.Signature().Recv()
	library := fn.Pkg() != nil && s.b.prog.standard(fn.Pkg())
	up := s.parent(1)
	sel, _ := up.(*ast.SelectorExpr)
	if sel != nil && sel.Sel == x {
		up = s.parent(2)
	} else {
		sel = nil
	}
	c, _ := up.(*ast.CallExpr)
	called := c != nil && nameIn(c.Fun) == x
	switch name := fn.Origin().FullName(); {
	case name == "(*encoding/json/jsontext.Value).UnmarshalJSON", name == "(*encoding/json.RawMessage).UnmarshalJSON", library && adders.MatchString(name) && !called:
		s.yes = true // nobody knows what is there
	case jsonReaders[name] && !called:
		s.read = append(s.read, nil)
	}
	if recv == nil {
		return
	}
	// A buffer begins again in the same place, where the list that it gave is.
	if t := types.TypeString(recv.Type(), nil); t == "*bytes.Buffer" || classOf(recv.Type()) == dynamic {
		switch fn.Name() {
		case "Bytes":
			s.gives = true
		case "Reset":
			s.begins = true
		case "AvailableBuffer":
			s.yes = true
		}
	}
	if sel != nil {
		if v := s.place(sel.X); v != nil {
			switch t := s.info.TypeOf(sel.X); {
			case classOf(recv.Type()) == pointer && classOf(t) != pointer:
				s.shared[v] = true
			case owned(recv.Type()):
				s.copied = append(s.copied, recv.Type())
			}
		}
	}
}

// value looks for a struct or an array that is copied.
func (s *sharing) value(e ast.Expr) {
	switch e.(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr, *ast.TypeAssertExpr:
	default:
		return
	}
	tv, ok := s.info.Types[e]
	if !ok || !tv.IsValue() {
		return
	}
	up, e := s.above(e)
	if l, ok := types.Unalias(tv.Type).Underlying().(interface{ Elem() types.Type }); ok && owned(l.Elem()) && classOf(tv.Type) != pointer {
		// Page code itself copies elements one by one, but append(l, m...), copy and functions such as slices.Clone don't.
		if c, ok := up.(*ast.CallExpr); ok && (s.library(c) != "" || c.Ellipsis.IsValid() || s.info.Types[c.Fun].IsBuiltin() && nameIn(c.Fun).Name == "copy") {
			s.copied = append(s.copied, l.Elem())
		}
	}
	if !owned(tv.Type) {
		return
	}
	switch x := up.(type) {
	case *ast.SelectorExpr, *ast.IndexExpr, *ast.SliceExpr, *ast.UnaryExpr, *ast.RangeStmt:
		return // methods and loops have a look of their own
	case *ast.AssignStmt:
		if slices.Contains(x.Lhs, e) {
			return
		}
	}
	s.copied = append(s.copied, tv.Type)
}
