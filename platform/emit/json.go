package emit

import (
	"cmp"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Reading and writing JSON is translated for the types that a page uses, as encoding/json of
// Go 1.27 does it. Each type gets a reader or a writer that is put together from the pieces in
// jsonread.go and jsonwrite.go. Here is what depends on the type: its fields with their tags,
// and the methods with which it reads and writes itself.

// jsonOptions is what the tag of a field says about its JSON.
type jsonOptions struct {
	name           string
	tagged         bool // the name is from the tag
	ignore, strict bool // case:ignore and case:strict
	embed          bool
	omitzero       bool
	omitempty      bool
	quoted         bool // string
	format         string
}

// jsonField is a field of a struct that takes part in JSON. It can be in a struct that is
// embedded there, and then path has the fields that lead to it.
type jsonField struct {
	jsonOptions
	v     *types.Var
	path  []*types.Var
	index []int
	id    int
}

// optionsOf reads the tag of a field. ok is false if the field has no JSON.
func optionsOf(v *types.Var, tag string) (o jsonOptions, ok bool) {
	tag = reflect.StructTag(tag).Get("json")
	if tag == "-" || !v.Exported() && !v.Embedded() {
		return o, false
	}
	o.name = v.Name()
	if tag != "" && tag[0] != ',' {
		n := strings.IndexAny(tag, ",\\'\"`")
		if n < 0 {
			n = len(tag)
		}
		name, good := tag[:n], true
		if n < len(tag) && tag[n] != ',' {
			name, n, good = tagOption(tag, false)
		}
		if good {
			o.name, o.tagged = string([]rune(name)), true
		}
		tag = tag[n:]
	}
	for tag != "" {
		if tag[0] == ',' {
			if tag = tag[1:]; tag == "" {
				break
			}
		}
		option, n, _ := tagOption(tag, false)
		tag = tag[n:]
		value, given := "", false
		if option == "case" || option == "format" {
			if !strings.HasPrefix(tag, ":") {
				continue
			}
			tag = tag[1:]
			if value, n, given = tagOption(tag, option == "format"); !given || value == "" {
				continue
			}
			tag = tag[n:]
		}
		switch option {
		case "case":
			o.ignore = o.ignore || value == "ignore"
			o.strict = o.strict || value == "strict"
		case "embed":
			o.embed = true
		case "omitzero":
			o.omitzero = true
		case "omitempty":
			o.omitempty = true
		case "string":
			o.quoted = true
		case "format":
			o.format = value
		}
	}
	return o, true
}

// tagOption takes the first option of a tag, or the value of one, and says how long it is.
// good is false if it isn't written as it should be. Then all up to the next comma counts.
func tagOption(tag string, quotes bool) (option string, n int, good bool) {
	end := strings.IndexByte(tag, ',')
	if end < 0 {
		end = len(tag)
	}
	r, _ := utf8.DecodeRuneInString(tag)
	switch {
	case r == '_' || unicode.IsLetter(r):
		n = len(tag) - len(strings.TrimLeftFunc(tag, func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }))
		return tag[:n], n, true
	case r == '\'' && quotes:
		text := `"`
		for n = 1; n < len(tag); n++ {
			switch c := tag[n]; {
			case c == '\\' && n+1 < len(tag):
				n++
				if tag[n] != '\'' {
					text += `\`
				}
				text += tag[n : n+1]
			case c == '\'':
				if option, err := strconv.Unquote(text + `"`); err == nil {
					return option, n + 1, true
				}
				return tag[:end], end, false
			case c == '"':
				text += `\"`
			default:
				text += tag[n : n+1]
			}
		}
	}
	return tag[:end], end, false
}

// jsonFields lists the fields of a struct that take part in its JSON, also those of embedded
// structs, with the outer ones first. bad says why page code can't have its JSON.
func (b *builder) jsonFields(t types.Type) (list []jsonField, bad string) {
	type entry struct {
		t     types.Type
		path  []*types.Var
		index []int
		visit bool // its embedded structs count, too
	}
	queue, seen := []entry{{t: t, visit: true}}, map[string]bool{b.typeKey(t): true}
	var all []jsonField
	for n := 0; n < len(queue); n++ {
		e := queue[n]
		if b.prog.fewer(e.t) {
			return nil, fmt.Sprintf("%s, because page code doesn't have its fields", typeName(e.t))
		}
		s := e.t.Underlying().(*types.Struct)
		for i := range s.NumFields() {
			v := s.Field(i)
			o, ok := optionsOf(v, s.Tag(i))
			if !ok {
				continue
			}
			in := types.Unalias(v.Type())
			if p, ok := in.(*types.Pointer); ok {
				in = p.Elem()
			}
			in = types.Unalias(b.prog.canon(in))
			o.embed = o.embed || v.Embedded() && !o.tagged && classOf(in) == object
			f := jsonField{o, v, e.path, append(slices.Clip(e.index), i), len(all)}
			if o.embed && !o.tagged {
				f.jsonOptions = jsonOptions{name: o.name} // the other options don't count
				if classOf(in) == object {
					if key := b.typeKey(in); e.visit {
						queue = append(queue, entry{in, append(slices.Clip(e.path), v), f.index, !seen[key]})
						seen[key] = true
					} else {
						seen[key] = true
					}
					continue
				}
				if !v.Exported() {
					continue
				}
				if m, ok := in.Underlying().(*types.Map); isLibraryType(in, "encoding/json/jsontext", "Value") || ok && classOf(m.Key()) == text && !b.hooked(m.Key()) {
					return nil, fmt.Sprintf("%s: the option embed of %s", typeName(e.t), v.Name())
				}
			}
			if !v.Exported() && (classOf(in) != object || b.hooked(in) || o.omitzero && b.has(in, "IsZero")) {
				continue
			}
			if f.format != "" {
				return nil, fmt.Sprintf("%s: the option format of %s, which is an error in Go 1.27, too", typeName(e.t), v.Name())
			}
			all = append(all, f)
		}
	}
	// Of the fields with one name, the one counts that is less deep than the others or the only
	// one there with a name from a tag. If there is no such one, none counts.
	tagless := func(f jsonField) int {
		if f.tagged {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(all, func(x, y jsonField) int {
		return cmp.Or(strings.Compare(x.name, y.name), cmp.Compare(len(x.index), len(y.index)), cmp.Compare(tagless(x), tagless(y)))
	})
	for i, f := range all {
		if i > 0 && all[i-1].name == f.name {
			continue
		}
		if i+1 == len(all) || all[i+1].name != f.name || len(all[i+1].index) != len(f.index) || all[i+1].tagged != f.tagged {
			list = append(list, f)
		}
	}
	slices.SortFunc(list, func(x, y jsonField) int { return cmp.Compare(x.id, y.id) })
	return list, ""
}

// jsonHooks are the methods with which a type reads and writes itself, and IsZero, each with
// what it takes and returns.
var jsonHooks = func() map[string]*types.Signature {
	err, bytes := types.Universe.Lookup("error").Type(), types.NewSlice(types.Typ[types.Uint8])
	list := func(t ...types.Type) *types.Tuple {
		var vars []*types.Var
		for _, t := range t {
			vars = append(vars, types.NewParam(token.NoPos, nil, "", t))
		}
		return types.NewTuple(vars...)
	}
	made := func(in, out *types.Tuple) *types.Signature {
		return types.NewSignatureType(nil, nil, nil, in, out, false)
	}
	return map[string]*types.Signature{
		"MarshalJSON": made(nil, list(bytes, err)), "UnmarshalJSON": made(list(bytes), list(err)),
		"MarshalText": made(nil, list(bytes, err)), "UnmarshalText": made(list(bytes), list(err)),
		"AppendText": made(list(bytes), list(bytes, err)), "IsZero": made(nil, list(types.Typ[types.Bool])),
	}
}()

// hook looks for such a method. pointer is true if only a pointer to t has it. For pointers
// and interfaces themselves, encoding/json never asks.
func (b *builder) hook(t types.Type, name string) (s *types.Selection, pointer bool) {
	for _, u := range []types.Type{t, types.NewPointer(t)} {
		if s := types.NewMethodSet(u).Lookup(nil, name); s != nil && types.Identical(s.Obj().Type().(*types.Signature), jsonHooks[name]) {
			return s, u != t
		}
	}
	return nil, false
}

func (b *builder) has(t types.Type, names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool { s, _ := b.hook(t, name); return s != nil })
}

// hooked reports whether t has a method that encoding/json calls to read or write it.
func (b *builder) hooked(t types.Type) bool {
	return b.has(t, "MarshalJSON", "UnmarshalJSON", "MarshalText", "UnmarshalText", "AppendText") || streams(t, "MarshalJSONTo") || streams(t, "UnmarshalJSONFrom")
}

// streams reports whether t has a method that wants an Encoder or a Decoder of package
// encoding/json/jsontext, which page code doesn't have.
func streams(t types.Type, name string) bool {
	s := types.NewMethodSet(types.NewPointer(t)).Lookup(nil, name)
	if s == nil {
		return false
	}
	sig := s.Obj().(*types.Func).Signature()
	return sig.Params().Len() == 1 && strings.HasPrefix(types.TypeString(sig.Params().At(0).Type(), nil), "*encoding/json/jsontext.")
}

// isLibraryType reports whether t is a type of Go's library, or the one that stands for it.
func isLibraryType(t types.Type, path, name string) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Name() == name && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == path
}

// isNumber reports whether t is json.Number.
func isNumber(t types.Type) bool { return isLibraryType(t, "encoding/json", "Number") }
func isTime(t types.Type) bool   { return isLibraryType(t, "time", "Time") }

func init() {
	// The writer of the type, for a value that has no address.
	special["$json"] = func(b *builder) *wish {
		return &wish{
			fits: func(t types.Type) bool { return true },
			grant: func(t types.Type, g *decl) string {
				defer func(was bool) { b.inAny = was }(b.inAny)
				b.inAny = true
				return b.writer(g, t, jsonHow{fixed: true})
			},
		}
	}
	// The function that makes the name of a key of this type.
	special["$called"] = func(b *builder) *wish {
		return &wish{
			fits: types.Comparable,
			grant: func(t types.Type, g *decl) string {
				defer func(was bool) { b.inAny = was }(b.inAny)
				b.inAny = true
				return cmp.Or(b.keyWriter(g, t, classOf(t) == pointer), "(f,v)=>v")
			},
		}
	}
	// For a pointer: the reader for what it leads to, the name of that type without its
	// package, 1 if that is a struct or an array, and 1 if it is another pointer.
	special["$reads"] = func(b *builder) *wish {
		return &wish{
			fits: func(t types.Type) bool { return classOf(t) == pointer },
			grant: func(t types.Type, g *decl) string {
				defer func(was bool) { b.inAny = was }(b.inAny)
				b.inAny = true
				e, more := pointee(t), ""
				if owned(e) {
					more = ",1"
				} else if classOf(e) == pointer {
					more = ",0,1"
				}
				return "[" + b.reader(g, e, false) + "," + quote(b.rootName(e)) + more + "]"
			},
		}
	}
}

// noJSON is for a type whose JSON page code can't have. A value in an interface can have such
// a type although nobody ever makes JSON of it. Then the page stops when it happens.
func (b *builder) noJSON(d *decl, format string, args ...any) string {
	what := "page code can't use JSON for " + fmt.Sprintf(format, args...)
	if b.inAny {
		d.noJSON = what
		return "()=>" + b.use(d, "$limit") + "(" + quote(what) + ")"
	}
	b.fail(b.now, "%s", what)
	return "null"
}

// sharedJSON returns the reader or writer that all uses of a type have in common. If the type
// contains itself without a struct on the way, it is called through one more function,
// because it isn't there yet when its own code is evaluated.
func (b *builder) sharedJSON(user *decl, t types.Type, what string, code func(d *decl) string) string {
	key := "json " + what + " " + b.typeKey(t)
	d := b.byKey[key]
	if d == nil {
		d = b.add(helperDecl, structName(t)+"$"+strings.Fields(what)[0])
		b.byKey[key] = d
		d.pos = b.now
		d.code = "const " + b.ref(d, d) + "=" + code(d)
	} else if !b.inAny {
		b.checkJSON(d, map[*decl]bool{})
	}
	if classOf(t) != object && endless(t) {
		return "(...a)=>" + b.ref(user, d) + "(...a)"
	}
	return b.ref(user, d)
}

// checkJSON looks for what noJSON has found in a type while that was only in an interface.
func (b *builder) checkJSON(d *decl, seen map[*decl]bool) {
	if seen[d] || d.kind != helperDecl {
		return
	}
	seen[d] = true
	if d.noJSON != "" {
		b.fail(b.now, "%s", d.noJSON)
	}
	for _, r := range d.refs {
		b.checkJSON(r, seen)
	}
}

// endless reports whether t is a pointer, a slice, an array or a map that contains itself
// without a struct on the way, such as type tree map[string]tree.
func endless(t types.Type) bool {
	seen := map[types.Type]bool{}
	for e := types.Unalias(t); !seen[e]; {
		seen[e] = true
		u, ok := e.Underlying().(interface{ Elem() types.Type })
		if !ok {
			return false
		}
		if e = types.Unalias(u.Elem()); e == types.Unalias(t) {
			return true
		}
	}
	return false
}

// rootName is the name of a type without its package, as an error has it in front of a path.
func (b *builder) rootName(t types.Type) string {
	if _, ok := types.Unalias(t).(*types.Named); !ok {
		return ""
	}
	name, _, _ := strings.Cut(b.prog.goName(t), "[")
	return b.prog.goName(t)[strings.LastIndexByte(name, '.')+1:]
}

// reader returns the code of a reader for values of type t, for use in d. quoted is the
// option string.
func (b *builder) reader(d *decl, t types.Type, quoted bool) string {
	t = types.Unalias(b.prog.canon(t))
	use := func(name string, args ...string) string {
		if len(args) == 0 {
			return b.use(d, name)
		}
		return b.use(d, name) + "(" + strings.Join(args, ",") + ")"
	}
	zero := func(t types.Type) string { return "()=>" + b.zero(d, t) }
	name := quote(b.prog.goName(t))
	if c := classOf(t); c != pointer && c != dynamic {
		if isNumber(t) {
			if quoted {
				return use("$rquoted")
			}
			return use("$rnumber")
		}
		if isTime(t) {
			return use("$rtime")
		}
		if streams(t, "UnmarshalJSONFrom") {
			return b.noJSON(d, "%s, whose method UnmarshalJSONFrom needs package jsontext", typeName(t))
		}
		if b.has(t, "UnmarshalJSON") {
			return b.sharedJSON(d, t, "read", func(d *decl) string {
				return b.use(d, "$rown") + "((h,k,b)=>" + b.supported(d, "UnmarshalJSON", b.onPlace(d, t, "UnmarshalJSON", "h[k]", "b")) + ")"
			})
		}
		if b.has(t, "UnmarshalText") {
			return b.sharedJSON(d, t, "read", func(d *decl) string {
				return b.use(d, "$rsaid") + "(" + name + ",(h,k,b)=>" + b.supported(d, "UnmarshalText", b.onPlace(d, t, "UnmarshalText", "h[k]", "b")) + ")"
			})
		}
	}
	if classOf(t) != object && endless(t) {
		return b.sharedJSON(d, t, "read", func(d *decl) string { return b.readerOf(d, t, name) })
	}
	switch classOf(t) {
	case boolean:
		if quoted {
			return use("$rquote", name, use("$truth"))
		}
		return use("$rbool", name)
	case text:
		if quoted {
			return use("$rquote", name, use("$inner"))
		}
		return use("$rtext", name)
	case integer, floating:
		if quoted {
			return use("$rquote", name, use("$counted", b.numberReader(d, t, true)))
		}
		return use("$rnum", name, b.numberReader(d, t, false))
	case pointer:
		e := pointee(t)
		quoted = quoted && classOf(e) != pointer && classOf(e) != dynamic
		code := ""
		if owned(e) {
			code = use("$rptr", b.reader(d, e, quoted), zero(e))
		} else {
			code = use("$rbox", b.reader(d, e, quoted), zero(e))
		}
		if quoted {
			return use("$rnull", code)
		}
		return code
	case object:
		return b.sharedJSON(d, t, "read", func(d *decl) string { return b.structReader(d, t, name) })
	}
	return b.readerOf(d, t, name)
}

// numberReader returns a function that makes a value of type t of the text of a number, or
// undefined if it doesn't fit. free is set for a number that is written as Go takes it, and
// not only as JSON has it.
func (b *builder) numberReader(d *decl, t types.Type, free bool) string {
	switch {
	case classOf(t) == integer:
		n := strconv.Itoa(kindOf(t).bits)
		if !kindOf(t).signed {
			n = "-" + n
		}
		return b.use(d, "$integer") + "(" + n + ")"
	case isFloat32(t):
		return b.use(d, "$parsed") + "(1)"
	case free:
		return b.use(d, "$parsed") + "()"
	}
	return b.use(d, "$finite")
}

// readerOf returns the reader of a list, an array, a map, a function or a complex number.
func (b *builder) readerOf(d *decl, t types.Type, name string) string {
	if e, ok := t.Underlying().(interface{ Elem() types.Type }); ok && isByte(e.Elem()) {
		b.numbers = true
	}
	switch u := t.Underlying().(type) {
	case *types.Slice:
		e := u.Elem()
		list := b.use(d, "$rlist") + "(" + name + "," + b.reader(d, e, false) + ",()=>" + b.zero(d, e) + "," + b.size(e) + b.duplicate(d, e) + ")"
		if isByte(e) {
			return b.use(d, "$rbytes") + "(" + name + "," + list + ")"
		}
		return list
	case *types.Array:
		e, set := u.Elem(), ""
		if b.pointed(e) {
			set = "," + b.setting(d, e)
		}
		return b.use(d, "$rfix") + "(" + name + "," + b.reader(d, e, false) + ",()=>" + b.zero(d, e) + set + ")"
	case *types.Map:
		key := b.keyReader(d, u.Key())
		if key != "" {
			key = "," + key
		}
		if !simpleKey(u.Key()) {
			key += ",()=>" + b.newMap(d, u, "")
		}
		return b.use(d, "$rmap") + "(" + name + "," + b.reader(d, u.Elem(), false) + ",()=>" + b.zero(d, u.Elem()) + key + ")"
	case *types.Pointer: // type p *p
		return b.use(d, "$rbox") + "(" + b.reader(d, u.Elem(), false) + ",()=>" + b.zero(d, u.Elem()) + ")"
	case *types.Interface:
		if u.NumMethods() > 0 {
			return b.use(d, "$rface") + "(" + name + ")"
		}
		return b.anyReader(d, u)
	}
	if c := classOf(t); c == function || c == channel || c == imaginary {
		return b.use(d, "$rnone") + "(" + name + ")"
	}
	return b.noJSON(d, "%s", typeName(t))
}

// anyReader returns the reader of an interface without methods.
func (b *builder) anyReader(d *decl, t types.Type) string {
	return b.sharedJSON(d, t, "read", func(d *decl) string {
		object, array := types.NewMap(types.Typ[types.String], t), types.NewSlice(t)
		var parts []string
		for _, t := range []types.Type{types.Typ[types.Bool], types.Typ[types.String], types.Typ[types.Float64], object, array} {
			parts = append(parts, b.make(d, t))
		}
		for _, t := range []types.Type{object, array} {
			parts = append(parts, b.readerOf(d, t, quote(b.prog.goName(t))))
		}
		return b.use(d, "$rany") + "(()=>[" + strings.Join(parts, ",") + "])"
	})
}

// keyReader returns a function that makes a key of type t of a name, or "" if the name itself
// is the key.
func (b *builder) keyReader(d *decl, t types.Type) string {
	t = types.Unalias(b.prog.canon(t))
	name, c := quote(b.prog.goName(t)), classOf(t)
	if isTime(t) {
		return b.use(d, "$rkeytime")
	}
	if c != pointer && c != dynamic && !isNumber(t) && b.has(t, "UnmarshalText") {
		return b.use(d, "$rkeyed") + "(()=>" + b.zero(d, t) + ",(h,k,b)=>" + b.supported(d, "UnmarshalText", b.onPlace(d, t, "UnmarshalText", "h[k]", "b")) + ")"
	}
	switch c {
	case text:
		return ""
	case integer, floating:
		return b.use(d, "$rkey") + "(" + name + "," + b.numberReader(d, t, true) + ")"
	case slice:
		if isByte(elemIn(t)) {
			return b.use(d, "$rkeybytes") + "(" + name + ")"
		}
		fallthrough
	case boolean, imaginary, object, array, table, function, channel:
		return b.use(d, "$rkeyless") + "(" + name + ")"
	case pointer:
		e, box := pointee(t), ""
		if !owned(e) {
			box = ",1"
		}
		if endless(t) {
			break
		}
		return b.use(d, "$rkeyptr") + "(" + cmp.Or(b.keyReader(d, e), "0") + box + ")"
	case dynamic:
		if t.Underlying().(*types.Interface).NumMethods() > 0 {
			return b.use(d, "$rkeyface") + "(" + name + ")"
		}
		return "(f,s)=>new " + b.make(d, types.Typ[types.String]) + "(s)"
	}
	return b.noJSON(d, "a map with keys of type %s", typeName(t))
}

// structReader returns the reader of a struct.
func (b *builder) structReader(d *decl, t types.Type, name string) string {
	fields, bad := b.jsonFields(t)
	if bad != "" {
		return b.noJSON(d, "%s", bad)
	}
	ways, parts, fold := &jsonWays{}, []string{"__proto__:null"}, ""
	for _, f := range fields {
		read := ""
		if !f.v.Exported() && classOf(f.v.Type()) == pointer { // embedded, with a name from a tag
			read = b.use(d, "$rshut") + "(" + b.reader(d, pointee(f.v.Type()), false) + ")"
		} else {
			read = b.reader(d, f.v.Type(), f.quoted)
		}
		if len(f.path) > 0 {
			code, hidden := b.wayIn(d, f.path)
			if way := ways.name(code); hidden {
				read = b.use(d, "$rhide") + "(" + way + "," + read + "," + name + ")"
			} else {
				read = b.use(d, "$rvia") + "(" + way + "," + read + ")"
			}
		}
		if f.strict && !f.ignore {
			read += ",1"
		}
		key := quoteKey(f.name)
		if f.name == "__proto__" {
			key = `["__proto__"]`
		}
		parts = append(parts, key+":["+quote(f.v.Name())+","+read+"]")
		if strings.ContainsFunc(f.name, func(r rune) bool { return r > 126 }) {
			fold = ",s=>" + b.use(d, "$recased") + "(s," + b.use(d, "$folded") + ")"
		}
	}
	return b.use(d, "$robj") + "(" + name + ",(" + ways.params() + ")=>({" + strings.Join(parts, ",") + "})" + fold + ")"
}

// jsonWays has the functions that lead from a struct to those that are embedded in it. Each is
// a parameter with a value, so that it stands in the code only once.
type jsonWays struct{ codes []string }

func (w *jsonWays) name(code string) string {
	i := slices.Index(w.codes, code)
	if i < 0 {
		i = len(w.codes)
		w.codes = append(w.codes, code)
	}
	return localName(i)
}

func (w *jsonWays) params() string {
	var list []string
	for i, code := range w.codes {
		list = append(list, localName(i)+"="+code)
	}
	return strings.Join(list, ",")
}

// localName returns the nth name that JavaScript doesn't keep for itself.
func localName(n int) string {
	for i := 0; ; i++ {
		if name := short(i, lowercase); !reserved[name] {
			if n--; n < 0 {
				return name
			}
		}
	}
}

// wayIn returns a function that goes from a struct to one that is embedded in it, and makes
// what pointers lead to on the way. Go can't do so if the name of the type isn't exported.
// hidden is set then, and the function returns something else than an object if one is nil.
func (b *builder) wayIn(d *decl, path []*types.Var) (code string, hidden bool) {
	x, before := "o", ""
	for i, v := range path {
		x += "." + v.Name()
		if classOf(v.Type()) != pointer {
			continue
		}
		last := i == len(path)-1
		switch {
		case v.Exported() && last:
			x += "||=" + b.zero(d, pointee(v.Type()))
		case v.Exported():
			x = "(" + x + "||=" + b.zero(d, pointee(v.Type())) + ")"
		case !last:
			before, x, hidden = before+"(o="+x+")&&", "o", true
		default:
			hidden = true
		}
	}
	if before != "" && strings.Contains(x, "||=") {
		x = "(" + x + ")"
	}
	return "o=>" + before + x, hidden
}

// wayOut returns a function that does so without making anything.
func wayOut(path []*types.Var) string {
	code, dot := "o=>o", "."
	for _, v := range path {
		code += dot + v.Name()
		if dot = "."; classOf(v.Type()) == pointer {
			dot = "?."
		}
	}
	return code
}

// onPlace returns the code that calls a method of the type t, on the value x that is in h[k].
func (b *builder) onPlace(d *decl, t types.Type, name, x, args string) string {
	s, pointer := b.hook(t, name)
	if pointer && !owned(t) {
		x = b.use(d, "$seat") + "(h,k)"
	}
	return b.promoted(d, s, call(x), args)
}

// supported adds a look at the error of a method, if that can be errors.ErrUnsupported.
func (b *builder) supported(d *decl, method, code string) string {
	if !b.refuses() {
		return code
	}
	return b.calls(d, "encoding/json.supported", code+","+quote(method))
}

// jsonHow says how a value is written.
type jsonHow struct {
	quoted bool // the option string
	fixed  bool // the value has no address, so that methods don't count that need it
}

// writer returns the code of a writer for values of type t, for use in d.
func (b *builder) writer(d *decl, t types.Type, how jsonHow) string {
	t = types.Unalias(b.prog.canon(t))
	use := func(name string, args ...string) string {
		if len(args) == 0 {
			return b.use(d, name)
		}
		return b.use(d, name) + "(" + strings.Join(args, ",") + ")"
	}
	quoted := func(code string) string {
		if how.quoted {
			return use("$wquote", code)
		}
		return code
	}
	what := "write"
	if how.fixed = how.fixed && b.wantsAddress(t, map[types.Type]bool{}); how.fixed {
		what = "write fixed"
	}
	if c := classOf(t); c != pointer && c != dynamic {
		if isNumber(t) {
			if how.quoted {
				return use("$wnumber", "1")
			}
			return use("$wnumber", "")
		}
		if isTime(t) {
			return use("$wtime")
		}
		if streams(t, "MarshalJSONTo") {
			return b.noJSON(d, "%s, whose method MarshalJSONTo needs package jsontext", typeName(t))
		}
		for _, name := range []string{"MarshalJSON", "AppendText", "MarshalText"} {
			if s, pointer := b.hook(t, name); s != nil && !(pointer && how.fixed) {
				return b.sharedJSON(d, t, what, func(d *decl) string { return b.ownWriter(d, t, name) })
			}
		}
	}
	if classOf(t) != object && endless(t) {
		return b.sharedJSON(d, t, what, func(d *decl) string { return b.writerOf(d, t, how) })
	}
	switch classOf(t) {
	case boolean, integer:
		return quoted(use("$wbool"))
	case text:
		return quoted(use("$wtext"))
	case floating:
		if isFloat32(t) {
			return quoted(use("$wreal"))
		}
		return quoted(use("$wfloat"))
	case object:
		return b.sharedJSON(d, t, what, func(d *decl) string { return b.structWriter(d, t, how.fixed) })
	}
	return b.writerOf(d, t, how)
}

// writerOf returns the writer of a list, an array, a map, a pointer, a function or a complex
// number.
func (b *builder) writerOf(d *decl, t types.Type, how jsonHow) string {
	code := ""
	switch u := t.Underlying().(type) {
	case *types.Slice:
		if isByte(u.Elem()) && !b.has(u.Elem(), "MarshalJSON", "MarshalText", "AppendText") {
			return b.use(d, "$wbytes")
		}
		code = b.use(d, "$wlist") + "(" + b.writer(d, u.Elem(), jsonHow{}) + ")"
	case *types.Array:
		return b.use(d, "$wfix") + "(" + b.writer(d, u.Elem(), jsonHow{fixed: how.fixed}) + ")"
	case *types.Map:
		key := b.keyWriter(d, u.Key(), false)
		if key == "" && b.asks(u.Elem(), map[string]bool{}) {
			key = "0," + b.use(d, "$wfound")
		}
		if key != "" {
			key = "," + key
		}
		code = b.use(d, "$wmap") + "(" + b.writer(d, u.Elem(), jsonHow{fixed: true}) + key + ")"
	case *types.Pointer:
		e := u.Elem()
		in := b.writer(d, e, jsonHow{quoted: how.quoted && classOf(e) != pointer})
		if owned(e) {
			code = b.use(d, "$wptr") + "(" + in + ")"
		} else {
			code = b.use(d, "$wbox") + "(" + in + ")"
		}
	case *types.Interface:
		return b.faceWriter(d, t)
	default:
		if c := classOf(t); c == function || c == channel || c == imaginary {
			return b.use(d, "$wnone") + "(" + quote(b.prog.goName(t)) + ")"
		}
		return b.noJSON(d, "%s", typeName(t))
	}
	if b.around(t) {
		return b.use(d, "$wloop") + "(" + quote(b.prog.goName(t)) + "," + code + ")"
	}
	return code
}

// faceWriter returns the writer of an interface. A nil pointer in it is null, but if the
// interface itself has a method for JSON, Go calls that with the nil pointer.
func (b *builder) faceWriter(d *decl, t types.Type) string {
	for _, name := range []string{"MarshalJSON", "AppendText", "MarshalText"} {
		if s, _ := b.hook(t, name); s == nil {
			continue
		}
		return b.sharedJSON(d, t, "write", func(d *decl) string {
			// Go forgets all interfaces that have such a method but these three.
			code := "()=>" + b.calls(d, "encoding/json.gone", `"reflect.Value.Type"`)
			if isLibraryType(t, "encoding/json", "Marshaler") || isLibraryType(t, "encoding/json/v2", "Marshaler") || isLibraryType(t, "encoding", "TextMarshaler") || isLibraryType(t, "encoding", "TextAppender") {
				code = b.ownWriter(d, t, name)
			}
			return b.use(d, "$wheld") + "(" + code + ")"
		})
	}
	return b.use(d, "$wany")
}

// around reports whether a pointer, a list or a map can contain itself.
func (b *builder) around(t types.Type) bool {
	key := "around " + b.typeKey(t)
	if yes, known := b.found[key]; known {
		return yes
	}
	seen := map[string]bool{}
	var look func(u types.Type) bool
	look = func(u types.Type) bool {
		u = types.Unalias(b.prog.canon(u))
		key := b.typeKey(u)
		if len(seen) > 0 && types.Identical(u, t) {
			return true
		}
		if seen[key] {
			return false
		}
		seen[key] = true
		if c := classOf(u); c != pointer && c != dynamic {
			for _, name := range []string{"MarshalJSON", "MarshalText", "AppendText"} {
				if s, pointer := b.hook(u, name); s != nil && !pointer {
					return false
				}
			}
		}
		switch x := u.Underlying().(type) {
		case *types.Interface:
			return true
		case *types.Struct:
			list, _ := b.jsonFields(u)
			return slices.ContainsFunc(list, func(f jsonField) bool { return look(f.v.Type()) })
		case interface{ Elem() types.Type }:
			return look(x.Elem())
		}
		return false
	}
	b.found[key] = look(t)
	return b.found[key]
}

// wantsAddress reports whether there is a method for JSON in a value of type t that needs a
// pointer to it. What pointers and lists lead to always has an address, and what is in a map
// or an interface never has.
func (b *builder) wantsAddress(t types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(b.prog.canon(t))
	if seen[t] || classOf(t) == pointer || classOf(t) == dynamic {
		return false
	}
	seen[t] = true
	for _, name := range []string{"MarshalJSON", "AppendText", "MarshalText"} {
		if s, pointer := b.hook(t, name); s != nil {
			return pointer
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Array:
		return b.wantsAddress(u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			if b.wantsAddress(f.Type(), seen) {
				return true
			}
		}
	}
	return false
}

// ownWriter returns the writer of a type that has a method for it.
func (b *builder) ownWriter(d *decl, t types.Type, name string) string {
	if name == "MarshalJSON" {
		return "(f,v,h,k)=>" + b.use(d, "$wraw") + "(f," + b.onPlace(d, t, name, "v", "") + "," + b.addressed(t) + ")"
	}
	return "(f,v,h,k)=>" + b.use(d, "$wtext") + "(f," + b.ownText(d, t, name) + ")"
}

// addressed is how an error calls the type of a value whose method has failed. Go takes the
// value's address first, and it puts a nil pointer that is in an interface into a struct.
func (b *builder) addressed(t types.Type) string {
	name := b.prog.goName(t)
	if classOf(t) == dynamic {
		name = "struct { " + name + " }"
	}
	return quote("*" + name)
}

// ownText returns the text that such a method gives, as code in a function with f, v, h and k.
func (b *builder) ownText(d *decl, t types.Type, name string) string {
	of, args := b.addressed(t), ""
	if s, _ := b.hook(t, name); name == "AppendText" {
		if p := b.prog.of[s.Obj().Pkg()]; classOf(t) == dynamic || p != nil && b.prog.lib[p.path] != p {
			return b.use(d, "$wmore") + "(f,b=>" + b.onPlace(d, t, name, "v", "b") + "," + of + ")"
		}
		args = b.use(d, "$nil") // Go's own types only add something
	}
	return b.use(d, "$wsaid") + "(f," + b.onPlace(d, t, name, "v", args) + "," + of + "," + quote(name) + ")"
}

// keyWriter returns a function that makes the name of a key of type t, or "" if the key is a
// text, which stands for itself. place says that a pointer leads to it. For a pointer, it says
// that the pointer isn't the key itself, but leads on from there or is in an interface.
func (b *builder) keyWriter(d *decl, t types.Type, place bool) string {
	t = types.Unalias(b.prog.canon(t))
	c := classOf(t)
	if c == text {
		if place || isNumber(t) || b.hooked(t) {
			return b.use(d, "$wsame")
		}
		return ""
	}
	if isTime(t) {
		return b.use(d, "$wkeytime")
	}
	if c != pointer && c != dynamic {
		for _, name := range []string{"AppendText", "MarshalText"} {
			if s, pointer := b.hook(t, name); s != nil && (place || !pointer) {
				return "(f,v,h,k)=>" + b.ownText(d, t, name)
			}
		}
	}
	switch c {
	case integer:
		return `(f,k)=>""+k`
	case floating:
		if isFloat32(t) {
			return b.use(d, "$wkeynum") + "(" + b.use(d, "$wreal") + ")"
		}
		return b.use(d, "$wkeynum") + "(" + b.use(d, "$wfloat") + ")"
	case slice:
		if e := elemIn(t); isByte(e) && !b.has(e, "MarshalJSON", "MarshalText", "AppendText") {
			return b.use(d, "$wkeybytes")
		}
		fallthrough
	case boolean, object, array, table:
		return b.use(d, "$wnameless")
	case function, channel, imaginary:
		return b.use(d, "$wnone") + "(" + quote(b.prog.goName(t)) + ")"
	case dynamic:
		return b.faceNamer(d, t)
	case pointer:
		if endless(t) {
			break
		}
		e, empty := pointee(t), b.use(d, "$wnameless")+"(f)"
		if e = types.Unalias(b.prog.canon(e)); classOf(e) != pointer && classOf(e) != dynamic && b.has(e, "MarshalText", "AppendText") && !place {
			empty = `""` // Go has an exception for these
		}
		in := "p"
		if !owned(e) {
			in = `p.$,p,"$"`
		}
		return "(f,p)=>p?(" + b.keyWriter(d, e, true) + ")(f," + in + "):" + empty
	}
	return b.noJSON(d, "a map with keys of type %s", typeName(t))
}

// faceNamer returns the function that makes the name of a key in an interface of type t. The
// same as in faceWriter goes for a nil pointer in it.
func (b *builder) faceNamer(d *decl, t types.Type) string {
	for _, name := range []string{"MarshalJSON", "AppendText", "MarshalText"} {
		if s, _ := b.hook(t, name); s == nil {
			continue
		}
		code := "()=>" + b.calls(d, "encoding/json.gone", `"reflect.Value.Type"`)
		if isLibraryType(t, "encoding", "TextMarshaler") || isLibraryType(t, "encoding", "TextAppender") {
			code = "(f,v,h,k)=>" + b.ownText(d, t, name)
		} else if isLibraryType(t, "encoding/json", "Marshaler") || isLibraryType(t, "encoding/json/v2", "Marshaler") {
			code = b.use(d, "$wnameless")
		}
		return b.use(d, "$wkeyheld") + "(" + code + ")"
	}
	if i, ok := t.(*types.Interface); ok && i.NumMethods() == 0 {
		// Go has a way of its own for any, and that forgets that a name can't be a number.
		return b.use(d, "$wkeyany") + "(" + b.make(d, types.Typ[types.Float64]) + ")"
	}
	return b.use(d, "$wkey")
}

// structWriter returns the writer of a struct.
func (b *builder) structWriter(d *decl, t types.Type, fixed bool) string {
	fields, bad := b.jsonFields(t)
	if bad != "" {
		return b.noJSON(d, "%s", bad)
	}
	slices.SortFunc(fields, func(x, y jsonField) int { return slices.Compare(x.index, y.index) })
	ways := &jsonWays{}
	var parts []string
	for _, f := range fields {
		if a, ok := f.v.Type().Underlying().(*types.Array); ok && a.Len() == 0 && f.omitempty {
			continue
		}
		at := fixed && !slices.ContainsFunc(f.path, func(v *types.Var) bool { return classOf(v.Type()) == pointer })
		write := b.writer(d, f.v.Type(), jsonHow{f.quoted, at})
		name, _ := json.Marshal(f.name)
		label := quote(string(name) + ":")
		if strings.ContainsAny(f.name, "<>&") { // an Encoder may be told to leave them as they are
			label, write = `""`, "(f,v,h,k)=>{"+b.use(d, "$wtext")+"(f,"+quote(f.name)+");f.s+=\":\";("+write+")(f,v,h,k)}"
		}
		part := []string{label, quote(f.v.Name()), write, b.leaves(d, f), ""}
		if len(f.path) > 0 {
			part[4] = ways.name(wayOut(f.path))
		}
		for part[len(part)-1] == "" {
			part = part[:len(part)-1]
		}
		parts = append(parts, "["+strings.Join(part, ",")+"]")
	}
	return b.use(d, "$wobj") + "((" + ways.params() + ")=>[" + strings.Join(parts, ",") + "])"
}

// leaves returns a function that says whether a field is left out, or "" if it never is.
func (b *builder) leaves(d *decl, f jsonField) string {
	t := types.Unalias(b.prog.canon(f.v.Type()))
	var tests []string
	if f.omitzero {
		switch own := b.has(t, "IsZero"); {
		case own && classOf(t) == dynamic:
			s, _ := b.hook(t, "IsZero")
			tests = append(tests, "!v", "v.$===null&&v."+b.special(d, "$kind")+"==8", b.promoted(d, s, call("v"), ""))
		case own && classOf(t) == pointer:
			tests = append(tests, "!v", b.onPlace(d, t, "IsZero", "v", ""))
		case own:
			tests = append(tests, b.onPlace(d, t, "IsZero", "v", ""))
		default:
			tests = append(tests, b.isZero(d, t, "v"))
		}
	}
	if f.omitempty {
		switch classOf(t) {
		case boolean, integer, text, pointer, dynamic:
			tests = append(tests, "!v")
		case floating:
			tests = append(tests, "v===0")
		case slice:
			tests = append(tests, "!v.n")
		case table:
			tests = append(tests, "!v?.size")
		}
	}
	code := strings.Join(slices.Compact(tests), "||")
	switch {
	case code == "":
		return ""
	case strings.Contains(code, "(h,k)"):
		return "(v,h,k)=>" + code
	}
	return "v=>" + code
}

// isZero returns the code that says whether x has the zero value of its type.
func (b *builder) isZero(d *decl, t types.Type, x string) string {
	switch classOf(t) {
	case floating:
		return x + "===0"
	case imaginary:
		return x + ".r===0&&" + x + ".i===0"
	case slice:
		return x + "===" + b.use(d, "$nil")
	case object:
		key := "zero? " + b.typeKey(t)
		h := b.byKey[key]
		if h == nil {
			h = b.add(helperDecl, structName(t)+"$isZero")
			b.byKey[key] = h
			tests := []string{}
			for f := range t.Underlying().(*types.Struct).Fields() {
				if f.Name() != "_" {
					tests = append(tests, b.isZero(h, f.Type(), "o."+f.Name()))
				}
			}
			if len(tests) == 0 {
				tests = []string{"true"}
			}
			h.code = "const " + b.ref(h, h) + "=o=>" + strings.Join(tests, "&&")
		}
		return b.ref(d, h) + "(" + x + ")"
	case array:
		return x + ".every(x=>" + b.isZero(d, t.Underlying().(*types.Array).Elem(), "x") + ")"
	}
	return "!" + x
}

func quoteKey(s string) string {
	if token.IsIdentifier(s) {
		return s
	}
	return quote(s)
}

// withJSON translates the JSON of the call x. code gets a decl that stands for this call alone,
// because its JSON calls methods of the page, and those can change something, see track.go.
func (f *fn) withJSON(x *ast.CallExpr, code func(d *decl) string) js {
	f.b.now = x.Pos()
	d := &decl{where: map[*decl]token.Pos{}}
	s := code(d)
	for _, r := range d.refs {
		f.b.ref(f.d, r)
	}
	f.b.forCall[x] = d
	return call(s)
}

// typed translates a call of a function of encoding/json when it is known which type the
// value has. Otherwise the function finds that out when the page runs.
func (f *fn) typed(x *ast.CallExpr, callee *types.Func) (js, bool) {
	if f.handsOn(x) {
		return js{}, false
	}
	switch callee.FullName() {
	case "encoding/json.Unmarshal":
		return f.unmarshal(x)
	case "encoding/json.Marshal", "encoding/json.MarshalIndent":
		return f.marshal(x)
	}
	return js{}, false
}

// streamed does so for the methods Decode of a Decoder and Encode of an Encoder.
func (f *fn) streamed(x *ast.CallExpr) (js, bool) {
	sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr)
	if !ok || len(x.Args) != 1 || f.handsOn(x) {
		return js{}, false
	}
	s := f.p.info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || classOf(s.Recv()) == dynamic {
		return js{}, false
	}
	switch s.Obj().(*types.Func).FullName() {
	case "(*encoding/json.Decoder).Decode":
		t := f.typeOf(x.Args[0])
		if classOf(t) != pointer || f.b.prog.badType(pointee(t)) != "" {
			return js{}, false
		}
		e := pointee(t)
		if place, key := f.placeOf(x.Args[0], e); place != "" {
			dec := f.receiver(sel, s) // only here, because nothing may be translated twice
			return f.byStream("nextValue", "$rnext", x, func(d *decl, piece string) string {
				return piece + "(" + dec + "," + place + "," + key + "," + f.b.reader(d, e, false) + "," + quote(f.b.rootName(e)) + ")"
			}), true
		}
	case "(*encoding/json.Encoder).Encode":
		t := types.Default(f.typeOf(x.Args[0]))
		if f.p.info.Types[x.Args[0]].IsNil() || classOf(t) == dynamic || f.b.prog.badType(t) != "" {
			return js{}, false
		}
		enc, value := f.receiver(sel, s), f.jsonValue(x.Args[0], t)
		return f.byStream("send", "$wnext", x, func(d *decl, piece string) string {
			return piece + "(" + enc + "," + f.b.writer(d, t, jsonHow{fixed: true}) + "," + value + ")"
		}), true
	}
	return js{}, false
}

// byStream translates such a call x, for which the piece calls the function fun of package json.
// There, a reader or writer of the page can have to wait, for the other end of an io.Pipe.
func (f *fn) byStream(fun, piece string, x *ast.CallExpr, code func(d *decl, piece string) string) js {
	to := f.b.prog.libraryFunction("encoding/json." + fun)
	if f.b.pauses(to) {
		piece += "s"
	}
	return f.await(to, f.withJSON(x, func(d *decl) string { return code(d, f.b.use(d, piece)) }))
}

// unmarshal translates json.Unmarshal(data, p) for a pointer whose type is known.
func (f *fn) unmarshal(x *ast.CallExpr) (js, bool) {
	t := f.typeOf(x.Args[1])
	if classOf(t) != pointer {
		return js{}, false
	}
	e := pointee(t)
	if bad := f.b.prog.badType(e); bad != "" {
		return f.unsupported(x, "%s", bad), true
	}
	read, src := "$readList", ""
	if c, ok := f.inner(x.Args[0]).(*ast.CallExpr); ok && f.p.info.Types[c.Fun].IsType() && classOf(f.typeOf(c.Args[0])) == text {
		read, src = "$read", f.operand(c.Args[0], types.Typ[types.String]).at(precAssign) // []byte(s)
	} else {
		src = f.value(x.Args[0], types.NewSlice(types.Typ[types.Byte])) // or nil
	}
	place, key := f.placeOf(x.Args[1], e)
	if place != "" {
		return f.withJSON(x, func(d *decl) string {
			return f.b.use(d, read) + "(" + src + "," + place + "," + key + "," + f.b.reader(d, e, false) + "," + quote(f.b.rootName(e)) + ")"
		}), true
	}
	p, box := f.expr(x.Args[1]).at(precAssign), ""
	if !owned(e) {
		box = ",1"
	}
	return f.withJSON(x, func(d *decl) string {
		return f.b.use(d, "$readInto") + "(" + f.b.use(d, read) + "," + src + "," + p + "," + f.b.reader(d, e, false) + "," + quote(f.b.rootName(e)) + "," + quote(f.b.prog.goName(t)) + box + ")"
	}), true
}

// placeOf returns the object and the property that &v leads to, if v is a variable or a field.
// Then nobody needs a pointer.
func (f *fn) placeOf(p ast.Expr, t types.Type) (place, key string) {
	u, ok := f.inner(p).(*ast.UnaryExpr)
	if !ok || u.Op != token.AND {
		return "", ""
	}
	if owned(t) {
		return "[" + f.expr(p).at(precAssign) + "]", "0"
	}
	if x, ok := ast.Unparen(u.X).(*ast.SelectorExpr); ok && f.p.info.Selections[x] != nil {
		if in, name := f.field(x, f.p.info.Selections[x]); name != "" {
			return in.at(precAssign), quote(name)
		}
	}
	return f.expr(p).at(precAssign), `"$"`
}

// marshal translates json.Marshal(x) and json.MarshalIndent(x, prefix, indent).
func (f *fn) marshal(x *ast.CallExpr) (js, bool) {
	t := types.Default(f.typeOf(x.Args[0]))
	if f.p.info.Types[x.Args[0]].IsNil() || classOf(t) == dynamic {
		return js{}, false
	}
	if bad := f.b.prog.badType(t); bad != "" {
		return f.unsupported(x, "%s", bad), true
	}
	name, args := "$write", f.jsonValue(x.Args[0], t)
	for _, e := range x.Args[1:] {
		name = "$windent"
		args += "," + f.value(e, types.Typ[types.String])
	}
	return f.withJSON(x, func(d *decl) string {
		return f.b.use(d, name) + "(" + f.b.writer(d, t, jsonHow{fixed: true}) + "," + args + ")"
	}), true
}

// jsonValue translates the value that becomes JSON. A struct or an array needs a copy only if
// there can be a method that is called meanwhile, because that could change the original.
func (f *fn) jsonValue(e ast.Expr, t types.Type) string {
	if owned(t) && f.b.asks(t, map[string]bool{}) {
		return f.value(e, t)
	}
	if owned(t) {
		return f.looked(e).at(precAssign)
	}
	return f.operand(e, t).at(precAssign)
}

// refuses reports whether an error in the page's code can be errors.ErrUnsupported: the code
// names it, or an error says itself what it is.
func (b *builder) refuses() bool {
	return b.finds("refuses", func(f *fn, n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Ident:
			o := f.p.info.Uses[x]
			return o != nil && o.Name() == "ErrUnsupported" && o.Pkg() != nil && o.Pkg().Path() == "errors"
		case *ast.FuncDecl:
			return x.Recv != nil && x.Name.Name == "Is"
		}
		return false
	})
}

// asks reports whether the JSON of a value of type t can call a method.
func (b *builder) asks(t types.Type, seen map[string]bool) bool {
	t = types.Unalias(b.prog.canon(t))
	key := b.typeKey(t)
	if seen[key] {
		return false
	}
	seen[key] = true
	if isTime(t) {
		return false
	}
	if classOf(t) == dynamic || classOf(t) != pointer && (b.hooked(t) || b.has(t, "IsZero")) {
		return true
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		for v := range u.Fields() {
			if b.asks(v.Type(), seen) {
				return true
			}
		}
	case *types.Map:
		return b.asks(u.Key(), seen) || b.asks(u.Elem(), seen)
	case interface{ Elem() types.Type }:
		return b.asks(u.Elem(), seen)
	}
	return false
}
