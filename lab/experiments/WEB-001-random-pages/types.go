package main

import (
	"fmt"
	"slices"
	"strings"
)

type kind int

const (
	boolean kind = iota
	integer
	float
	text
	failure // error
	structure
	array
	slice
	table // a map
	pointer
	function
)

// A typ is a type that a random page uses. There is only one of each, so that they can be compared.
type typ struct {
	kind    kind
	name    string // how Go writes it
	bits    int    // of a number
	signed  bool
	size    int     // of an array
	key     *typ    // of a map
	elem    *typ    // of an array, a slice, a map or a pointer
	fields  []field // of a struct
	in, out []*typ  // of a function
	base    *typ    // of L0 in "type L0 []int" this is []int
}

type field struct {
	name     string
	t        *typ
	embedded bool
	key      string // in JSON
}

// hidden says whether JSON leaves the field out.
func (f field) hidden() bool { return f.blank() || f.name[0] >= 'a' || f.key == "-" }

// blank says whether the field has no name, so that nobody can read it.
func (f field) blank() bool { return f.name == "_" }

func (f field) tag() string {
	if f.key == f.name {
		return ""
	}
	if strings.HasPrefix(f.key, "Key") {
		return " `json:\"" + f.key + ",omitempty\"`"
	}
	return " `json:\"" + f.key + "\"`"
}

func (t *typ) basic() bool { return t.kind <= text }

// under is the type behind the names.
func (t *typ) under() *typ {
	for t.base != nil {
		t = t.base
	}
	return t
}

// empty says whether its values need no memory. Go doesn't say whether two pointers to such are equal.
func (t *typ) empty() bool {
	switch t.kind {
	case array:
		return t.size == 0 || t.elem.empty()
	case structure:
		return !slices.ContainsFunc(t.fields, func(f field) bool { return !f.t.empty() })
	}
	return false
}

// comparable says whether == works.
func (t *typ) comparable() bool {
	switch t.kind {
	case slice, table, function:
		return false
	case array:
		return t.elem.comparable()
	case structure:
		for _, f := range t.fields {
			if !f.t.comparable() {
				return false
			}
		}
	}
	return true
}

// inJSON says whether Go Web can write it as JSON. It may be a part of the types in outside, and of itself.
func (t *typ) inJSON(outside ...*typ) bool {
	if slices.Contains(outside, t) {
		return true
	}
	outside = append(outside[:len(outside):len(outside)], t)
	switch t.kind {
	case failure, function:
		return false
	case float:
		return t.bits == 64
	case table:
		return t.key.kind != boolean && t.elem.inJSON(outside...)
	case array, pointer:
		return t.elem.inJSON(outside...)
	case slice:
		return !(t.elem.kind == integer && t.elem.bits == 8 && !t.elem.signed) && t.elem.inJSON(outside...)
	case structure:
		for _, f := range t.fields {
			if f.embedded || !f.hidden() && !f.t.inJSON(outside...) {
				return false
			}
		}
	}
	return true
}

// nilable says whether nil is one of its values.
func (t *typ) nilable() bool { return t.kind == failure || t.kind >= slice }

// zero is its zero value.
func (t *typ) zero() string {
	switch {
	case t.nilable():
		return "nil"
	case t.kind == boolean:
		return "false"
	case t.kind == text:
		return `""`
	case t.basic():
		return "0"
	}
	return t.name + "{}"
}

// type returns the type with this name, and makes it when it is needed for the first time.
func (g *gen) typ(name string, t typ) *typ {
	if g.byName[name] == nil {
		t.name = name
		g.byName[name] = &t
		if t.kind == function {
			g.values = append(g.values, &t)
		}
	}
	return g.byName[name]
}

func (g *gen) sliceOf(t *typ) *typ   { return g.typ("[]"+t.name, typ{kind: slice, elem: t}) }
func (g *gen) pointerTo(t *typ) *typ { return g.typ("*"+t.name, typ{kind: pointer, elem: t}) }
func (g *gen) mapOf(k, t *typ) *typ {
	return g.typ("map["+k.name+"]"+t.name, typ{kind: table, key: k, elem: t})
}

// arrayOf returns the type of an array, now and then with none, one or many elements instead of n.
func (g *gen) arrayOf(n int, t *typ) *typ {
	if g.chance(12) {
		n = []int{0, 1, 1, 17}[g.n(4)]
	}
	return g.typ(fmt.Sprintf("[%d]%s", n, t.name), typ{kind: array, size: n, elem: t})
}
func (g *gen) funcOf(in, out []*typ) *typ {
	return g.typ("func("+names(in)+") "+outs(out), typ{kind: function, in: in, out: out})
}

func names(list []*typ) string {
	var all []string
	for _, t := range list {
		all = append(all, t.name)
	}
	return strings.Join(all, ", ")
}

func outs(out []*typ) string {
	if len(out) == 1 {
		return out[0].name
	}
	return "(" + names(out) + ")"
}

var basics = []typ{
	{kind: boolean, name: "bool"}, {kind: text, name: "string"}, {kind: failure, name: "error"},
	{kind: integer, name: "int", bits: 64, signed: true}, {kind: integer, name: "int8", bits: 8, signed: true},
	{kind: integer, name: "int16", bits: 16, signed: true}, {kind: integer, name: "int32", bits: 32, signed: true},
	{kind: integer, name: "int64", bits: 64, signed: true}, {kind: integer, name: "uint", bits: 64},
	{kind: integer, name: "uint8", bits: 8}, {kind: integer, name: "uint16", bits: 16},
	{kind: integer, name: "uint32", bits: 32}, {kind: integer, name: "uint64", bits: 64},
	{kind: float, name: "float64", bits: 64}, {kind: float, name: "float32", bits: 32},
}

// makeTypes declares the types of the page: some with other names, structs, and lists of all these.
func (g *gen) makeTypes() {
	for _, t := range basics {
		g.types = append(g.types, g.typ(t.name, t))
	}
	g.int, g.string, g.bool = g.byName["int"], g.byName["string"], g.byName["bool"]
	for i := range g.n(3) {
		t := *g.types[g.n(len(basics))]
		if t.kind != failure {
			name := fmt.Sprint("N", i)
			fmt.Fprintf(&g.top, "type %s %s\n\n", name, t.name)
			n := g.typ(name, t)
			g.types = append(g.types, n)
			g.named = append(g.named, n)
		}
	}
	for range g.n(3) {
		g.types = append(g.types, g.nameless())
	}
	if g.chance(20) {
		// A type that is made of itself.
		t := &typ{name: "R0", kind: slice}
		if g.chance(50) {
			t.kind, t.key = table, g.string
		}
		t.elem = t
		g.byName[t.name] = t
		fmt.Fprintf(&g.top, "type R0 %sR0\n\n", map[kind]string{slice: "[]", table: "map[string]"}[t.kind])
		g.types = append(g.types, t)
		g.named = append(g.named, t)
	}
	var made []*typ
	for i := range 2 + g.n(3) {
		if g.chance(40) {
			g.rename(fmt.Sprint("L", i))
		}
		t := g.typ(fmt.Sprint("T", i), typ{kind: structure})
		letters := "ABCDE"
		for j := range 1 + g.n(4) {
			f := field{name: fmt.Sprintf("%c%d", letters[j], i), t: g.anyType()}
			for j == 0 && f.t.empty() {
				f.t = g.anyType()
			}
			if j > 0 && g.chance(8) {
				t.fields = append(t.fields, field{name: "_", key: "_", t: g.typ(basics[g.n(len(basics))].name, typ{})})
				continue
			}
			if name := g.one("hidden", "name", "constructor", "length", "toString", "valueOf", "then"); g.chance(8) && !t.has(name) {
				f.name = name
			}
			switch g.n(12) {
			case 0:
				f.t = g.pointerTo(t)
			case 1:
				f.t = g.sliceOf(t)
			case 2, 3:
				if s := g.byName[fmt.Sprint("T", i-1)]; s != nil && !t.has(s.name) {
					f = field{name: s.name, t: s, embedded: true}
					if g.chance(30) {
						f.t = g.pointerTo(s)
					}
				}
			}
			f.key = f.name
			if !f.embedded && g.chance(25) {
				f.key = g.one("key"+fmt.Sprint(j), "Key"+fmt.Sprint(j), "x_"+fmt.Sprint(j), "a-z"+fmt.Sprint(j), fmt.Sprint(j)+"Z", "-")
			}
			t.fields = append(t.fields, f)
		}
		made = append(made, t)
		g.structs = append(g.structs, t)
		g.named = append(g.named, t, t)
		g.types = append(g.types, t, t, t) // more often than numbers
	}
	for _, t := range made {
		if u := made[g.n(len(made))]; g.chance(25) {
			// Now two of them can need each other.
			f := field{name: "Link", key: "Link", t: g.pointerTo(u)}
			if g.chance(40) {
				f.t = g.sliceOf(u)
			}
			t.fields = append(t.fields, f)
		}
		fmt.Fprintf(&g.top, "type %s struct {\n", t.name)
		for _, f := range t.fields {
			if f.embedded {
				fmt.Fprintf(&g.top, "\t%s\n", f.t.name)
			} else {
				fmt.Fprintf(&g.top, "\t%s %s%s\n", f.name, f.t.name, f.tag())
			}
		}
		g.top.WriteString("}\n\n")
	}
}

// nameless returns the type of a struct without a name. A map to struct{} is a set.
func (g *gen) nameless() *typ {
	t := typ{kind: structure}
	var list []string
	for i := range g.n(3) {
		f := field{name: string("XYZ"[i]), t: g.types[g.n(len(g.types))]}
		f.key = f.name
		t.fields = append(t.fields, f)
		list = append(list, f.name+" "+f.t.name)
	}
	return g.typ("struct{"+strings.Join(list, "; ")+"}", t)
}

// rename gives a list, a map, a struct or the type of a function another name.
func (g *gen) rename(name string) {
	u := g.anyType()
	if u.kind < structure || u.kind == pointer {
		return
	}
	fmt.Fprintf(&g.top, "type %s %s\n\n", name, u.name)
	t := *u
	t.base = u
	n := g.typ(name, t)
	if n.kind == structure && !n.empty() {
		g.structs = append(g.structs, n)
	}
	g.named = append(g.named, n)
	g.types = append(g.types, n, n)
}

// visible returns the fields of a struct that have a name.
func (t *typ) visible() []field {
	return slices.DeleteFunc(slices.Clone(t.fields), field.blank)
}

func (t *typ) has(name string) bool {
	for _, f := range t.fields {
		if f.name == name {
			return true
		}
	}
	return false
}

// anyType returns one of the types, or something made of them.
func (g *gen) anyType() *typ { return g.made(1) }

// made returns a type that is made of others, and depth says how often these can be made of others, too.
func (g *gen) made(depth int) *typ {
	t := g.types[g.n(len(g.types))]
	if len(g.structs) > 0 && g.chance(10) {
		t = g.pointerTo(g.structs[g.n(len(g.structs))])
	} else if depth > 0 && g.chance(10) {
		t = g.made(depth - 1)
	}
	switch g.n(11) {
	case 0, 1:
		return g.sliceOf(t)
	case 2:
		return g.arrayOf(2+g.n(2), t)
	case 3:
		return g.arrayOf(2, g.arrayOf(2, t))
	case 4:
		return g.mapOf(g.keyType(), t)
	case 5:
		if len(g.structs) > 0 {
			return g.pointerTo(g.structs[g.n(len(g.structs))])
		}
	case 6:
		if g.chance(20) {
			// Go's library has functions of these types.
			f := g.byName["float64"]
			switch g.n(4) {
			case 0:
				return g.funcOf([]*typ{g.string}, []*typ{g.string})
			case 1:
				return g.funcOf([]*typ{g.string, g.string}, []*typ{g.bool})
			case 2:
				return g.funcOf([]*typ{g.int}, []*typ{g.string})
			}
			return g.funcOf([]*typ{f}, []*typ{f})
		}
		in := []*typ{}
		for range g.n(3) {
			in = append(in, g.types[g.n(len(g.types))])
		}
		return g.funcOf(in, []*typ{t})
	case 7:
		return g.sliceOf(g.arrayOf(2, t))
	}
	return t
}

func (g *gen) keyType() *typ {
	for {
		if t := g.types[g.n(len(g.types))]; t.kind == text || t.kind == integer || t.kind == boolean {
			return t
		}
	}
}
