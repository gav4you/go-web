package main

import (
	"fmt"
	"slices"
	"strings"
)

// block returns some statements. What they declare is gone afterwards.
func (g *gen) block(n int) string {
	scope, here, consts := len(g.scope), g.here, len(g.consts)
	g.depth++
	if g.here = scope; g.params >= 0 {
		g.here, g.params = g.params, -1
	}
	var b strings.Builder
	for range n {
		b.WriteString(g.statement() + "\n")
	}
	if g.depth > 1 && g.chance(40) {
		b.WriteString(g.note() + "\n")
	}
	g.depth--
	g.scope, g.here, g.consts = g.scope[:scope], here, g.consts[:consts]
	return b.String()
}

// guarded returns a statement that only runs when it can't stop the page.
func (g *gen) guarded(make func() string) string {
	g.begin()
	s := make()
	if s == "" {
		return ""
	}
	fix := g.fix(g.conditions(g.guards))
	if cond := g.guard(); cond != "" {
		return fix + "if " + cond + " {\n" + s + "\n}"
	}
	return fix + s
}

// conditions returns each of them once.
func (g *gen) conditions(list []string) []string {
	var once []string
	for _, x := range list {
		if !slices.Contains(once, x) {
			once = append(once, x)
		}
	}
	return once
}

// guard returns the condition for what was read since the statement began.
func (g *gen) guard() string {
	guards := g.guards
	if g.risky() {
		guards = nil
	}
	list := g.conditions(slices.Concat(guards, g.limits))
	g.begin()
	return strings.Join(list, " && ")
}

func (g *gen) statement() string {
	g.begin()
	simple := []func() string{g.declare, g.declare, g.declare, g.assign, g.assign, g.assign, g.operate, g.operate, g.parallel, g.parallel, g.several, g.receive, g.list, g.list, g.callOne, g.note, g.remove, g.write, g.parse, g.two, g.pair, g.ignore, g.constant, g.copied, g.copied, g.room, g.bytes, g.local}
	nested := []func() string{g.ifs, g.count, g.count, g.each, g.each, g.eachKey, g.choose, g.inside, g.turns, g.jump}
	for {
		s := ""
		if g.depth < 4 && g.chance(35) {
			s = nested[g.n(len(nested))]()
		} else {
			s = simple[g.n(len(simple))]()
		}
		if s != "" {
			return s
		}
	}
}

// add declares a variable for the statements that follow.
func (g *gen) add(t *typ) string {
	name := g.name()
	g.scope = append(g.scope, variable{name: name, t: t})
	return name
}

func (g *gen) declare() string {
	t := g.anyType()
	e := g.expr(t, 2)
	fix := g.fix(g.conditions(g.guards))
	cond := g.guard()
	if cond != "" {
		v := g.add(t)
		return fmt.Sprintf("%svar %s %s\nif %s {\n%s = %s\n}\n_ = %s", fix, v, t.name, cond, v, e, v)
	}
	switch g.n(6) {
	case 0, 2, 3:
		v := g.add(t)
		return fmt.Sprintf("var %s %s = %s\n_ = %s", v, t.name, e, v)
	case 1:
		v := g.add(t)
		return fmt.Sprintf("var %s %s\n_ = %s", v, t.name, v)
	}
	if t.basic() || e == "nil" {
		e = t.name + "(" + e + ")"
		if t.kind == pointer || t.kind == function {
			e = "(" + t.name + ")(nil)"
		}
	}
	v := g.add(t)
	return fmt.Sprintf("%s := %s\n_ = %s", v, e, v)
}

// two declares two variables at once. The first can exist already, and then it is only set.
func (g *gen) two() string {
	t, u := g.anyType(), g.anyType()
	old := ""
	if n := len(g.scope) - g.here; n > 0 && g.chance(50) {
		if v := g.scope[g.here+g.n(n)]; !v.fixed {
			t, old = v.t, v.name
		}
	}
	a, b := g.certain(t, 1), g.certain(u, 1)
	if old == "" {
		old = g.add(t)
	}
	v := g.add(u)
	if v == old {
		return ""
	}
	return fmt.Sprintf("%s, %s := %s, %s\n_, _ = %s, %s", old, v, a, b, old, v)
}

// copied makes a copy of something that can be changed in place, changes one of the two, and shows both.
func (g *gen) copied() string {
	var t *typ
	for t == nil || t.basic() || t.kind == failure || t.kind == function {
		t = g.anyType()
	}
	p, ok := g.find(func(p place) bool { return p.t == t })
	if !ok || !g.free() {
		return ""
	}
	v := g.add(t)
	s := fmt.Sprintf("%s := %s\n", v, p.text)
	if g.chance(30) {
		s = fmt.Sprintf("%s := %s\n", v, g.hearing(t, p.text))
	}
	from := place{text: v, t: t, set: true, addr: true}
	if p.set && g.chance(50) {
		from = p
	}
	return s + g.poke(from) + "\n" + g.show(t, v, "0") + "\n" + g.show(t, p.text, "0")
}

// poke changes something inside of p, if there is anything.
func (g *gen) poke(p place) string {
	var list []place
	g.places(p, 3, func(x place) {
		if x.set && x.t.kind <= text {
			list = append(list, x)
		}
	})
	if len(list) == 0 {
		return "_ = " + p.text
	}
	x := list[g.n(len(list))]
	g.guards = append(g.guards, x.guards...)
	g.mapGuard(x)
	s := x.text + g.one("++", " += 3", " -= 1")
	switch x.t.kind {
	case boolean:
		s = x.text + " = !" + x.text
	case text:
		g.limits = append(g.limits, "len("+x.text+") < 30")
		s = x.text + ` += "z"`
	}
	if cond := g.guard(); cond != "" {
		return "if " + cond + " {\n" + s + "\n}"
	}
	return s
}

// room extends the same list twice. If it has room for more, the second element replaces the first. That is up
// to Go for a list of up to 32 bytes that append made, so the lists here are others.
func (g *gen) room() string {
	return g.guarded(func() string {
		p, ok := g.find(func(p place) bool { return p.t.kind == slice })
		if !ok {
			return ""
		}
		i, elem := g.n(3), p.t.elem
		from, last := fmt.Sprintf("%s[:%d]", p.text, i), fmt.Sprint(i)
		g.last++
		a, b, c, at := fmt.Sprint("list", g.last), fmt.Sprint("one", g.last), fmt.Sprint("two", g.last), fmt.Sprint("at", g.last)
		count := ""
		if n := 33 + g.n(300); g.chance(40) {
			from, last = fmt.Sprintf("append(%s(nil), make(%s, %d)...)", p.t.name, p.t.name, n), fmt.Sprint(n)
			if g.chance(50) {
				from = fmt.Sprintf("append(append(%s(nil), make(%s, %d)...), %s)", p.t.name, p.t.name, n-1, g.sure(elem, 0))
			}
			count = g.spare(a, elem)
		} else if g.chance(30) {
			from = fmt.Sprintf("make(%s, %d, %d)", p.t.name, i, i+g.n(3))
		} else {
			g.fixable(p, fmt.Sprintf("len(%s) > %d", p.text, i))
			g.guards = append(g.guards, fmt.Sprintf("len(%s) > %d", p.text, i))
		}
		x, y := g.sure(elem, 1), g.sure(elem, 1)
		show := g.show(elem, b+"["+last+"]", "0") + "\n" + g.show(elem, c+"["+last+"]", "0") + "\n"
		s := fmt.Sprintf("{\n%s := %s\n%s", a, from, count)
		if elem.kind != structure || g.chance(50) {
			return s + fmt.Sprintf("%s, %s := append(%s, %s), append(%s, %s)\n%s}", b, c, a, x, a, y, show)
		}
		// Somebody still points to the element when the second one takes its place.
		s += fmt.Sprintf("%s := append(%s, %s)\n%s := &%s[%s]\n%s := append(%s, %s)\n%s", b, a, x, at, b, last, c, a, y, show)
		guards, limits := g.guards, g.limits
		g.guards, g.limits = nil, nil
		s += g.poke(place{text: "(*" + at + ")", t: elem, set: true, addr: true}) + "\n" + show + g.show(elem, "*"+at, "0") + "\n}"
		g.guards, g.limits = guards, limits
		return s
	})
}

// spare counts for how many more elements the list has room. Go Web refuses cap, which would say so. Above 32
// bytes the room only depends on how large an element is, and whether it holds pointers.
func (g *gen) spare(list string, elem *typ) string {
	x, y, one := elem.zero(), "", ""
	switch {
	case elem.kind == structure && !elem.empty():
		x, y, one = elem.name+"{}", elem.name+"{}", "&"
	case elem.kind == boolean:
		y = "true"
	case elem.kind == text:
		y = `"x"`
	case elem.basic():
		y = "1"
	default:
		return ""
	}
	return fmt.Sprintf("for l, n := %s, 0; ; n++ {\nx, y := append(l, %s), append(l, %s)\nif %sx[len(l)] != %sy[len(l)] || n > 999 {\nnote.Int(n)\nbreak\n}\nl = x\n}\n", list, x, y, one, one)
}

// bytes looks into a long text. Go counts bytes there, which JavaScript doesn't.
func (g *gen) bytes() string {
	g.last++
	s, t, size := fmt.Sprint("s", g.last), fmt.Sprint("t", g.last), 7+g.n(30)
	from := g.n(size)
	to := from + g.n(size-from+1)
	text := fmt.Sprintf("{\n%s := strings.Repeat(%q, %d)\n%s := %s[%d:%d]\n_ = %s\n", s, long, size, t, s, from*len(long), to*len(long), t)
	for range 1 + g.n(4) {
		of, n := s, size
		if g.chance(60) {
			of, n = t, to-from
		}
		if n == 0 {
			text += "note.Int(len(" + of + "))\n"
			continue
		}
		switch g.n(6) {
		case 0:
			text += fmt.Sprintf("note.Int(int(%s[%d]))\n", of, g.n(n*len(long)))
		case 1:
			text += fmt.Sprintf("for i := %d; i < len(%s); i += %d {\nnote.Int(int(%s[i]))\n}\n", g.n(9), of, 7+g.n(50), of)
		case 2:
			i := g.n(n)
			text += fmt.Sprintf("note.Text(%s[%d:%d])\n", of, i*len(long), (i+g.n(n-i+1))*len(long))
		case 3:
			text += fmt.Sprintf("note.Int(strings.Index(%s[%d:], %s))\n", of, g.n(n)*len(long), g.one(`"👍"`, `"漢"`, `"👍a"`, `"x"`))
		case 4:
			text += fmt.Sprintf("for i, c := range %s {\nif i%%%d == 0 {\nnote.Int(int(c))\n}\n}\n", of, 10*(1+g.n(9))+g.one2(0, 1, 3, 6))
		case 5:
			text += fmt.Sprintf("note.Int(len(%s) + utf8.RuneCountInString(%s))\n", of, of)
		}
	}
	return text + "}"
}

// local declares a type in the middle of a function. Others can have the same name.
func (g *gen) local() string {
	name := g.one("T", "T0", "V", "N0", "item")
	fields, values := "", []string{}
	var list []field
	for i := range 1 + g.n(3) {
		f := field{name: fmt.Sprintf("%c", 'P'+i), t: g.anyType()}
		if f.t.name == name || strings.Contains(f.t.name, name) {
			f.t = g.int // the new type isn't declared yet
		}
		list = append(list, f)
		fields += f.name + " " + f.t.name + "\n"
		values = append(values, f.name+": "+g.sure(f.t, 1))
	}
	g.last++
	v, w, all := fmt.Sprint("one", g.last), fmt.Sprint("two", g.last), fmt.Sprint("all", g.last)
	s := fmt.Sprintf("{\ntype %s struct {\n%sNext *%s\n}\n%s := %s{%s}\n%s := %s\n%s.Next = &%s\n", name, fields, name, v, name, strings.Join(values, ", "), w, v, w, v)
	f := list[g.n(len(list))]
	g.begin()
	s += g.poke(place{text: g.one(v, w) + "." + f.name, t: f.t, set: true, addr: true}) + "\n"
	s += fmt.Sprintf("%s := []%s{%s, %s, *%s.Next}\nfor _, x := range %s {\n", all, name, v, w, w, all)
	for _, f := range list {
		s += g.show(f.t, "x."+f.name, "0") + "\n"
	}
	return s + "}\n}"
}

// ignore calculates something for nothing. It can still stop the page.
func (g *gen) ignore() string {
	return g.guarded(func() string { return "_ = " + g.typed(g.anyType(), 2) })
}

// target returns something that can stand on the left of =.
func (g *gen) target() (place, bool) {
	return g.find(func(p place) bool { return p.set })
}

func (g *gen) assign() string {
	return g.guarded(func() string {
		p, ok := g.target()
		if !ok {
			return ""
		}
		g.mapGuard(p)
		return p.text + " = " + g.expr(p.t, 3)
	})
}

// mapGuard makes sure that a map exists before something is put into it.
func (g *gen) mapGuard(p place) {
	if p.set && !p.addr {
		g.guards = append(g.guards, p.text[:strings.LastIndex(p.text, "[")]+" != nil")
	}
}

func (g *gen) operate() string {
	return g.guarded(func() string {
		p, ok := g.find(func(p place) bool { return p.set && (p.t.kind == integer || p.t.kind == float || p.t.kind == text) })
		if !ok {
			return ""
		}
		g.mapGuard(p)
		switch {
		case p.t.kind == text:
			g.limits = append(g.limits, "len("+p.text+") < 30")
			return p.text + " += " + g.expr(p.t, 1)
		case g.chance(35):
			return p.text + g.one("++", "--")
		case p.t.kind == float:
			return p.text + " " + g.one("+=", "-=", "*=", "/=") + " " + g.expr(p.t, 1)
		case g.chance(20):
			return p.text + " " + g.one("<<=", ">>=") + " " + g.typed(g.other(integer), 1) + " & 7"
		case g.chance(20):
			return p.text + " " + g.one("/=", "%=") + " " + g.expr(p.t, 1) + " | 1"
		case p.t.bits == 64 && !p.t.signed:
			return p.text + " " + g.one("+=", "|=", "&=", "^=") + " " + g.expr(p.t, 1)
		}
		return p.text + " " + g.one("+=", "-=", "*=", "|=", "&=", "^=", "&^=") + " " + g.expr(p.t, 1)
	})
}

// dependent sets a place together with something inside of it, or a counter together with the element that it
// names. Go finds both places before it sets the first one.
func (g *gen) dependent() string {
	return g.guarded(func() string {
		p, ok := g.target()
		if !ok {
			return ""
		}
		g.mapGuard(p)
		var list []place
		g.places(place{text: p.text, t: p.t, set: true, addr: p.addr}, 2, func(q place) {
			if q.set && q.text != p.text {
				list = append(list, q)
			}
		})
		if i := g.counter(); i != "" && i != "start" && (p.t.kind == slice || p.t.kind == array && p.t.size > 0) {
			// The counter is the first place, and the list keeps its value.
			q := place{text: p.text + "[" + i + "]", t: p.t.elem, set: true, guards: []string{i + " >= 0", i + " < len(" + p.text + ")"}}
			if v, ok := g.find(func(p place) bool { return p.text == i && p.set }); ok && g.chance(50) {
				p, list = v, []place{q}
			}
		}
		if len(list) == 0 {
			return ""
		}
		q := list[g.n(len(list))]
		g.guards = append(g.guards, q.guards...)
		if !q.addr {
			g.mapGuard(q)
		}
		left, right := []string{p.text, q.text}, []string{g.one(g.expr(p.t, 1), g.expr(p.t, 1), g.rich(p.t, 0)), g.expr(q.t, 1)}
		if g.chance(30) {
			slices.Reverse(left)
			slices.Reverse(right)
		}
		return strings.Join(left, ", ") + " = " + strings.Join(right, ", ")
	})
}

// parallel sets several places at once.
func (g *gen) parallel() string {
	if g.chance(30) {
		return g.dependent()
	}
	return g.guarded(func() string {
		var left, right []string
		var places []place
		for range 2 + g.n(2) {
			p, ok := g.target()
			if !ok {
				return ""
			}
			g.mapGuard(p)
			places = append(places, p)
			left = append(left, p.text)
		}
		for i, p := range places {
			if q := places[(i+1)%len(places)]; q.t == p.t && g.chance(80) {
				right = append(right, q.text)
			} else {
				right = append(right, g.expr(p.t, 1))
			}
		}
		if g.chance(10) {
			i := g.n(len(left) + 1)
			left = slices.Insert(left, i, "_")
			right = slices.Insert(right, i, g.typed(g.anyType(), 1))
		}
		return strings.Join(left, ", ") + " = " + strings.Join(right, ", ")
	})
}

// several uses a function with more than one result, or asks a map whether it has a key.
func (g *gen) several() string {
	if g.chance(15) {
		text := g.one("clip("+g.certain(g.string, 1)+")", `"12"`, `"-7"`, `"+3"`, `"1_0"`, `"0x1"`, `"99999999999999999999"`, `"9007199254740993"`)
		n, err := g.add(g.int), g.add(g.byName["error"])
		if n == err {
			return ""
		}
		return fmt.Sprintf("%s, %s := strconv.Atoi(%s)\n_, _ = %s, %s", n, err, text, n, err)
	}
	if g.chance(50) {
		var from place
		s := g.guarded(func() string {
			p, ok := g.find(func(p place) bool { return p.t.kind == table })
			if !ok {
				return ""
			}
			from = p
			q, ok := g.find(func(q place) bool { return q.t == p.t.elem && q.set })
			if !ok {
				return ""
			}
			g.mapGuard(q)
			r, ok := g.find(func(r place) bool { return r.t == g.bool && r.set })
			if !ok {
				return ""
			}
			g.mapGuard(r)
			return q.text + ", " + r.text + " = " + p.text + "[" + g.keyOf(p.t.key) + "]"
		})
		if s != "" || from.t == nil {
			return s
		}
		g.guards = from.guards
		cond := g.guard()
		m := from.text
		before := ""
		if cond != "" {
			m = g.add(from.t)
			before = fmt.Sprintf("var %s %s\nif %s {\n%s = %s\n}\n", m, from.t.name, cond, m, from.text)
		}
		key := g.keyOf(from.t.key)
		v, ok := g.add(from.t.elem), g.add(g.bool)
		if v == ok {
			return ""
		}
		return fmt.Sprintf("%s%s, %s := %s[%s]\n_, _ = %s, %s", before, v, ok, m, key, v, ok)
	}
	return g.guarded(func() string {
		var out []*typ
		e := g.callAny(func(list []*typ) bool { out = list; return len(list) > 1 }, 1)
		if e == "" {
			return ""
		}
		var left []string
		for _, t := range out {
			p, ok := g.find(func(p place) bool { return p.t == t && p.set })
			if !ok {
				left = append(left, "_")
				continue
			}
			g.mapGuard(p)
			left = append(left, p.text)
		}
		return strings.Join(left, ", ") + " = " + e
	})
}

// receive declares variables for all that a function returns.
func (g *gen) receive() string {
	var out []*typ
	e := g.callAny(func(list []*typ) bool { out = list; return len(list) > 1 }, 1)
	if e == "" || !g.free() {
		return ""
	}
	scope := len(g.scope)
	var list []string
	for _, t := range out {
		name := g.add(t)
		if slices.Contains(list, name) {
			g.scope = g.scope[:scope]
			return ""
		}
		list = append(list, name)
	}
	names := strings.Join(list, ", ")
	text := names + " := " + e
	if g.chance(30) {
		text = "var " + names + " = " + e
	}
	return text + "\n" + strings.Repeat("_, ", len(list)-1) + "_ = " + names
}

// list changes a slice or map.
func (g *gen) list() string {
	return g.guarded(func() string {
		p, ok := g.find(func(p place) bool { return p.set && p.t.kind == slice })
		if !ok {
			return ""
		}
		if g.mapGuard(p); g.chance(30) {
			g.limits = append(g.limits, "len("+p.text+") < 90") // Go makes more room at once when a list is long
		} else {
			g.limits = append(g.limits, "len("+p.text+") < 12")
		}
		if g.chance(20) {
			if p.t.elem == g.byName["uint8"] && g.chance(50) {
				return "copy(" + p.text + ", " + g.text(1) + ")"
			}
			return "copy(" + p.text + ", " + g.typed(p.t, 1) + ")"
		}
		if g.chance(30) {
			return p.text + " = append(" + p.text + ", " + g.typed(p.t, 1) + "...)"
		}
		var list []string
		for range 1 + g.n(3) {
			list = append(list, g.expr(p.t.elem, 1))
		}
		return p.text + " = append(" + g.one(p.text, p.text, g.typed(p.t, 1)) + ", " + strings.Join(list, ", ") + ")"
	})
}

func (g *gen) remove() string {
	return g.guarded(func() string {
		p, ok := g.find(func(p place) bool { return p.t.kind == table })
		if !ok {
			return ""
		}
		if g.chance(20) {
			return "clear(" + p.text + ")"
		}
		return "delete(" + p.text + ", " + g.keyOf(p.t.key) + ")"
	})
}

func (g *gen) callOne() string {
	if g.chance(10) {
		return "func" + g.body(nil, nil, false, 1+g.n(3)) + "()"
	}
	return g.guarded(func() string { return g.callAny(func([]*typ) bool { return true }, 2) })
}

// note writes down something that the page sees.
func (g *gen) note() string {
	return g.guarded(func() string {
		if g.chance(50) {
			v := g.scope[g.n(len(g.scope))]
			return g.show(v.t, v.name, "0")
		}
		t := g.anyType()
		return g.show(t, g.typed(t, 3), "0")
	})
}

// write turns something into JSON.
func (g *gen) write() string {
	return g.guarded(func() string {
		t := g.anyType()
		if !t.inJSON() && !g.chance(3) {
			return ""
		}
		e, v := g.typed(t, 2), g.name()
		return fmt.Sprintf("{\n%s := %s\nif %s < 1000 {\ntext, err := json.Marshal(%s)\nnote.Text(string(text))\nnote.Bool(err == nil)\n}\n}", v, e, g.weigh(t, v, "0", "0"), v)
	})
}

// parse reads JSON into something that may hold values already.
func (g *gen) parse() string {
	return g.guarded(func() string {
		p, ok := g.find(func(p place) bool {
			t := p.t
			if t.kind == pointer {
				t = t.elem
			}
			return t.kind == structure && (p.addr || t != p.t) && (t.inJSON() || g.chance(3))
		})
		if !ok {
			return ""
		}
		t, to := p.t, "&"+p.text
		if t.kind == pointer {
			t, to = t.elem, p.text
			g.fixable(p, to+" != nil")
			g.guards = append(g.guards, to+" != nil")
		}
		text := g.json(t, 3)
		if g.chance(5) {
			text += g.one("}", " x", ",")
		}
		return fmt.Sprintf("note.Bool(json.Unmarshal(%s(%q), %s) == nil)\n%s", g.one("[]byte", "bytes"), text, to, g.show(p.t, p.text, "0"))
	})
}

// json returns a text that could be a value of type t, or nearly.
func (g *gen) json(t *typ, depth int) string {
	space := g.one("", "", "", " ", "\n\t")
	if depth < 0 || g.chance(8) {
		return space + g.one("null", "0", "1", "-1.5", `""`, `"x"`, "true", "[]", "{}", "[1,2]", `{"A0":1}`, "1e2", "300", "-1", "1E400", "{\"a\":")
	}
	switch t.kind {
	case boolean:
		return space + g.one("true", "false")
	case integer:
		if g.wide && g.chance(30) {
			return space + g.one("9007199254740993", "9223372036854775807", "-9223372036854775808", "18446744073709551615", "18446744073709551616", "1e19")
		}
		return space + g.one("0", "1", "7", "100", "127", "-1", "255", "65536", "-0", "1e1", "2.0")
	case float:
		return space + g.one("0", "1", "0.5", "-1.5", "1e10", "1E-7", "0.1", "-0", "123456789.125")
	case text:
		return space + g.one(`""`, `"a"`, `"é"`, `"\u00e9"`, `"\ud83d\udc4d"`, `"\ud83d"`, `"\n\/\\"`, `"👍"`, `"a\u0000b"`)
	case pointer:
		return g.json(t.elem, depth)
	case structure:
		var list []string
		for _, f := range t.visible() {
			if g.chance(75) {
				key := f.key
				if g.chance(10) {
					key = g.one(strings.ToLower(key), strings.ToUpper(key))
				}
				list = append(list, fmt.Sprintf("%q:%s", key, g.json(f.t, depth-1)))
			}
		}
		if g.chance(10) {
			list = append(list, `"other":`+g.json(g.anyType(), depth-1))
		}
		if len(list) > 1 && g.chance(30) {
			list[0], list[len(list)-1] = list[len(list)-1], list[0]
		}
		if fields := t.visible(); len(fields) > 0 && g.chance(5) {
			f := fields[g.n(len(fields))]
			list = append(list, fmt.Sprintf("%q:%s", f.key, g.json(f.t, depth-1))) // the same key twice
		}
		return space + "{" + strings.Join(list, g.one(",", " ,\n")) + "}"
	case array, slice:
		var list []string
		for range g.n(4) {
			list = append(list, g.json(t.elem, depth-1))
		}
		return space + "[" + strings.Join(list, ",") + "]"
	case table:
		var list []string
		for _, k := range keysOf(t.key) {
			if g.chance(30) {
				list = append(list, `"`+strings.Trim(k, `"`)+`":`+g.json(t.elem, depth-1))
			}
		}
		return space + "{" + strings.Join(list, ",") + "}"
	}
	return "null"
}

func (g *gen) ifs() string {
	scope := len(g.scope)
	defer func() { g.scope = g.scope[:scope] }()
	g.begin()
	head := ""
	if g.chance(15) {
		p, ok := g.find(func(p place) bool { return len(p.guards) == 0 && p.t.kind == table })
		if !ok {
			return ""
		}
		key := g.keyOf(p.t.key)
		v, has := g.add(p.t.elem), g.add(g.bool)
		if v == has {
			return ""
		}
		s := fmt.Sprintf("if %s, %s := %s[%s]; %s {\n_ = %s\n%s}", v, has, p.text, key, g.one(has, has, "!"+has), v, g.block(1+g.n(3)))
		if g.chance(30) {
			s += " else {\n" + g.block(1+g.n(2)) + "}"
		}
		return s
	}
	if g.chance(25) {
		t := g.anyType()
		if e := g.typed(t, 1); g.free() && !strings.Contains(e, "{") {
			v := g.add(t)
			head = v + " := " + e + "; "
			if t.kind != integer {
				g.begin()
			}
			return "if " + head + g.use(v, t) + " {\n" + g.block(2) + "}"
		}
	}
	g.begin()
	cond := g.condition(g.bool, 2)
	if cond == "" {
		return ""
	}
	if x := g.guard(); x != "" {
		cond = x + " && " + cond
	}
	s := "if " + cond + " {\n" + g.block(1+g.n(3)) + "}"
	for g.chance(25) {
		g.begin()
		head := ""
		if g.chance(30) {
			t := g.anyType()
			e := g.certain(t, 1)
			v := g.add(t)
			head = fmt.Sprintf("%s := (%s); %s && ", v, e, g.use(v, t))
		}
		g.begin()
		cond := g.condition(g.bool, 1)
		if x := g.guard(); x != "" {
			cond = x + " && " + cond
		}
		if cond != "" {
			s += " else if " + head + cond + " {\n" + g.block(1+g.n(2)) + "}"
		}
	}
	if g.chance(40) {
		s += " else {\n" + g.block(1+g.n(3)) + "}"
	}
	return s
}

// use is a condition that needs v.
func (g *gen) use(v string, t *typ) string {
	switch {
	case t.nilable():
		return v + " != nil"
	case t.kind == boolean:
		return "bool(" + v + ")"
	case t.kind == text:
		return v + ` != ""`
	case t.basic():
		return v + " != 0"
	case t.comparable():
		return v + " != (" + t.zero() + ")"
	}
	return "func() bool { _ = " + v + "; return true }()"
}

// turn begins what a loop does. Some of them would go on for ever.
const turn = "if enough() {\nbreak\n}\n"

// around returns a loop with the statements that make returns.
func (g *gen) around(breaks bool, make func() string) string {
	l := &loop{label: fmt.Sprint("loop", g.last), breaks: breaks}
	g.last++
	g.loops = append(g.loops, l)
	s := make()
	g.loops = g.loops[:len(g.loops)-1]
	if l.used && s != "" {
		return l.label + ":\n" + s
	}
	if (strings.HasPrefix(s, "for ") || strings.HasPrefix(s, "switch ")) && g.chance(1) {
		return "_:\n" + s // nothing can jump there
	}
	return s
}

// inner returns what a loop does that has declared these variables.
func (g *gen) inner(heads ...variable) string {
	first := ""
	if keep := g.keep; keep != nil {
		g.keep = nil
		first = keep(heads)
	}
	return first + g.block(1+g.n(3))
}

// count is a loop with a counter, and now and then with a second variable.
func (g *gen) count() string {
	scope := len(g.scope)
	defer func() { g.scope = g.scope[:scope] }()
	return g.around(false, func() string {
		end, t := []int{0, 1, 2, 2, 3, 3}[g.n(6)], g.int
		if g.chance(20) {
			t = g.other(integer)
		}
		switch g.n(14) {
		case 13:
			// Around the largest number whose neighbours are all exact in JavaScript.
			if t = g.other(integer); t.bits < 64 || !g.wide {
				return ""
			}
			i := g.add(t)
			return fmt.Sprintf("for %s := %s(1<<53 - %d); %s < 1<<53+%d; %s {\n%s%s}", i, t.name, g.n(3), i, g.n(3), i+g.one("++", " += 1", " += 2"), turn, g.inner(variable{name: i, t: t}))
		case 12:
			s := g.structs[g.n(len(g.structs))]
			e := g.one(s.name+"{}", g.certain(s, 1))
			v := g.add(s)
			var list []string
			g.places(place{text: v, t: s, set: true, addr: true}, 2, func(p place) {
				if p.t.kind == integer && p.set && len(p.guards) == 0 {
					list = append(list, p.text)
				}
			})
			if len(list) == 0 {
				return ""
			}
			at := g.one(list...)
			return fmt.Sprintf("for %s := (%s); %s < %d; %s {\n%s%s}", v, e, at, end, at+g.one("++", " += 2"), turn, g.inner(variable{name: v, t: s}))
		case 10:
			p, ok := g.find(func(p place) bool { return len(p.guards) == 0 && p.t.kind == slice })
			if !ok {
				return ""
			}
			i := g.add(g.int)
			return fmt.Sprintf("for %s := len(%s) - 1; %s >= 0; %s-- {\n%s%s}", i, p.text, i, i, turn, g.inner(variable{name: i, t: g.int}))
		case 11:
			p, ok := g.find(func(p place) bool { return len(p.guards) == 0 && p.set && p.t.kind == integer })
			ours := func(v variable) bool { return v.name == p.text }
			if !ok || slices.ContainsFunc(g.scope[:g.global], ours) && !g.chance(5) {
				return "" // a variable of the package is rare here
			}
			return fmt.Sprintf("for %s = %s; %s < %d; %s {\n%s%s}", p.text, g.one("0", "1"), p.text, end, p.text+g.one("++", " += 2"), turn, g.inner())
		case 9:
			p, ok := g.find(func(p place) bool {
				return len(p.guards) == 0 && (p.t.kind == slice || p.t.kind == array || p.t.kind == text)
			})
			if !ok {
				return ""
			}
			i := g.add(g.int)
			head := fmt.Sprintf("for %s := range len(%s)", i, p.text)
			if g.chance(70) {
				head = fmt.Sprintf("for %s := 0; %s < len(%s); %s++", i, i, p.text, i)
			}
			return head + " {\n" + turn + "_ = " + i + "\n" + g.inner(variable{name: i, t: g.int}) + "}"
		case 0:
			i := g.add(g.int)
			return fmt.Sprintf("for %s := range %d {\n_ = %s\n%s}", i, end, i, g.inner(variable{name: i, t: g.int}))
		case 1:
			t := g.anyType()
			next, e := g.sure(t, 1), g.certain(t, 1)
			i, v := g.add(g.int), g.add(t)
			if i == v {
				return ""
			}
			step := fmt.Sprintf("%s, %s = %s+1, (%s)", i, v, i, next)
			return fmt.Sprintf("for %s, %s := 0, (%s); %s < %d; %s {\n%s_ = %s\n%s}", i, v, e, i, end, step, turn, v, g.inner(variable{name: i, t: g.int}, variable{name: v, t: t}))
		case 2:
			e := g.certain(t, 1)
			if g.chance(30) {
				return "for range " + e + " & 3 {\n" + g.inner() + "}"
			}
			i := g.add(t)
			return fmt.Sprintf("for %s := range %s & 3 {\n_ = %s\n%s}", i, e, i, g.inner(variable{name: i, t: t}))
		case 3:
			g.begin()
			cond := g.condition(g.bool, 1)
			if x := g.guard(); x != "" {
				cond = x + " && " + cond
			}
			if cond == "" {
				return ""
			}
			return "for " + cond + " {\n" + turn + g.inner() + "}"
		case 4, 5:
			e := fmt.Sprint(end)
			if g.chance(40) {
				e = g.certain(t, 1) + " & 3"
			}
			i := g.add(t)
			return fmt.Sprintf("for %s := %s(%s); %s %s 0; %s {\n%s%s}", i, t.name, e, i, g.one(">", ">=", "!="), i+g.one("--", "--", " -= 1", " /= 2"), turn, g.inner(variable{name: i, t: t}))
		}
		e := fmt.Sprint(end)
		if g.chance(40) {
			e = g.certain(t, 1) + "&3"
		}
		i := g.add(t)
		return fmt.Sprintf("for %s := %s(0); %s %s %s; %s {\n%s%s}", i, t.name, i, g.one("<", "<", "<=", "!="), e, i+g.one("++", "++", " += 1", " += 2"), turn, g.inner(variable{name: i, t: t}))
	})
}

// each goes through a list or a text.
func (g *gen) each() string {
	scope := len(g.scope)
	defer func() { g.scope = g.scope[:scope] }()
	return g.around(false, func() string {
		g.begin()
		good := func(t *typ) bool { return t.kind == slice || t.kind == array || t.kind == text }
		p, ok := g.find(func(p place) bool { return good(p.t) })
		if t := g.anyType(); good(t) && g.chance(50) {
			p, ok = place{t: t, text: "(" + g.typed(t, 1) + ")"}, true
		}
		if !ok {
			return ""
		}
		cond := g.guard()
		elem := p.t.elem
		if p.t.kind == text {
			elem = g.byName["int32"]
		}
		head, used := "", ""
		heads := []variable{}
		switch g.n(5) {
		case 0:
			i := g.add(g.int)
			head, used = i+" := ", "_ = "+i
			heads = append(heads, variable{name: i, t: g.int})
		case 1:
			v := g.add(elem)
			head, used = "_, "+v+" := ", "_ = "+v
			heads = append(heads, variable{name: v, t: elem})
		case 2:
			// Only how often it goes round matters.
		default:
			i, v := g.add(g.int), g.add(elem)
			if i == v {
				return ""
			}
			head, used = i+", "+v+" := ", "_, _ = "+i+", "+v
			heads = append(heads, variable{name: i, t: g.int}, variable{name: v, t: elem})
		}
		if p.t.kind == array && !strings.Contains(used, ",") && !strings.HasPrefix(head, "_") && !strings.Contains(p.text, "(") && g.chance(50) {
			cond = "" // Go knows how often, and doesn't look at the array
		}
		change := ""
		none := p.t.kind == array && p.t.size == 0 // Go 1.27.5's compiler can't put a list into one of these
		if i := strings.TrimSuffix(strings.Split(head, ",")[0], " := "); p.set && !p.calls && !none && g.chance(30) {
			guards, limits := g.guards, g.limits
			switch {
			case p.t.kind == text:
				change = p.text + ` = "z"`
			case head != "" && i != "_" && (p.addr || p.t.kind == slice) && g.chance(70):
				change = fmt.Sprintf("if %s+1 < len(%s) {\n%s[%s+1] = %s\n}", i, p.text, p.text, i, g.sure(elem, 1))
			case p.t.kind == slice:
				change = p.text + " = " + g.one("nil", p.text+"[:0]", g.sure(p.t, 1))
			case p.addr:
				change = p.text + " = " + g.sure(p.t, 1)
			}
			g.guards, g.limits = guards, limits
		}
		s := fmt.Sprintf("for %srange %s {\n%s%s\n%s\n%s}", head, p.text, turn, used, change, g.inner(heads...))
		if cond != "" {
			s = "if " + cond + " {\n" + s + "\n}"
			if g.loops[len(g.loops)-1].used {
				return "" // the label would be in the wrong place
			}
		}
		return s
	})
}

// eachKey goes through a map. Go does that in a random order, so the result must not depend on it.
func (g *gen) eachKey() string {
	return g.guarded(func() string {
		p, ok := g.find(func(p place) bool { return p.t.kind == table })
		if !ok {
			return ""
		}
		k, v := fmt.Sprint("k", g.last), fmt.Sprint("m", g.last)
		g.last++
		s := fmt.Sprintf("for %s, %s := range %s {\n", k, v, p.text)
		if q, ok := g.find(func(q place) bool { return q.t.kind == table && q.t == p.t }); ok && g.chance(50) {
			g.guards = append(g.guards, q.text+" != nil")
			if p.t.elem.kind == integer && g.chance(60) {
				return s + fmt.Sprintf("%s[%s] %s\n_ = %s\n}", q.text, k, g.one("++", "+= "+v, "^= "+v+" + 1"), v)
			}
			return s + fmt.Sprintf("%s[%s] = %s\n}", q.text, k, v)
		}
		if p.t.elem.kind == integer && g.chance(60) {
			sum := "sum" + k
			return fmt.Sprintf("{\nvar %s %s\n%s_ = %s\n%s %s %s\n}\n%s\n}", sum, p.t.elem.name, s, k, sum, g.one("+=", "^=", "-="), v, g.show(p.t.elem, sum, "0"))
		}
		if p.t.elem.kind == pointer && g.chance(60) {
			for _, f := range p.t.elem.elem.visible() {
				if f.t.kind == integer {
					return s + fmt.Sprintf("if _ = %s; %s != nil {\n%s.%s += 3\n}\n}", k, v, v, f.name)
				}
			}
		}
		return s + fmt.Sprintf("if %s != %s {\ndelete(%s, %s)\n}\n_ = %s\n}", k, g.keyOf(p.t.key), p.text, k, v)
	})
}

func (g *gen) choose() string {
	scope := len(g.scope)
	defer func() { g.scope = g.scope[:scope] }()
	return g.around(true, func() string {
		g.begin()
		t := g.other([]kind{integer, text, integer, integer, text, float, boolean, failure}[g.n(8)])
		if g.chance(10) {
			t = g.pointerTo(g.structs[g.n(len(g.structs))])
		}
		e := g.typed(t, 2)
		head := "switch (" + e + ") {\n"
		cond := g.guard()
		if g.chance(30) {
			head, t = "switch {\n", nil
		} else if g.chance(20) && cond == "" {
			v := g.add(t)
			head = fmt.Sprintf("switch %s := (%s); %s {\n", v, e, v)
		}
		var seen []string
		s, other := "", -1 // where the default case stands
		cases := 1 + g.n(3)
		if g.chance(50) {
			other = cases
			if g.chance(30) {
				other = g.n(cases)
			}
			cases++
		} else if g.chance(5) {
			cases = 0
		}
		for i := range cases {
			g.begin()
			if i == other {
				s += "default:\n"
			} else if t == nil {
				c := g.condition(g.bool, 1)
				if x := g.guard(); x != "" {
					c = x + " && " + c
				}
				if c == "" {
					c = "true"
				}
				if g.chance(20) {
					c += ", " + g.certain(g.bool, 1)
				}
				s += "case " + c + ":\n"
			} else {
				a, b := g.literal(t, 0), g.read(t)
				if slices.Contains(seen, a) || g.chance(15) {
					a = g.hear(t, 0)
				}
				seen = append(seen, a)
				if x := g.guard(); x == "" && b != "" && g.chance(50) {
					a += ", " + b
				}
				s += "case " + a + ":\n"
			}
			s += g.block(1 + g.n(2))
			if i < cases-1 && g.chance(15) {
				s += "fallthrough\n"
			}
		}
		s = head + s + "}"
		if cond != "" {
			if g.loops[len(g.loops)-1].used {
				return ""
			}
			s = "if " + cond + " {\n" + s + "\n}"
		}
		return s
	})
}

// inside is a block of its own.
func (g *gen) inside() string { return "{\n" + g.block(1+g.n(3)) + "}" }

// jump leaves a loop or the function, if something is true.
func (g *gen) jump() string {
	g.begin()
	cond := g.condition(g.bool, 1)
	if cond == "" {
		return ""
	}
	if x := g.guard(); x != "" {
		cond = x + " && " + cond
	}
	what := ""
	if len(g.loops) == 0 || g.chance(20) {
		if g.depth < 2 || g.main && g.chance(90) {
			return ""
		}
		what = g.leave()
		if g.stops && !g.safe && g.chance(15) {
			what = g.one(`panic("x")`, `panic(errors.New("x"))`)
		}
	} else {
		l := g.loops[g.n(len(g.loops))]
		what = g.one("break", "continue")
		if l.breaks {
			what = "break"
		}
		if l != g.loops[len(g.loops)-1] || g.chance(20) {
			what += " " + l.label
			l.used = true
		}
	}
	return "if " + cond + " {\n" + what + "\n}"
}

// turns keeps functions from every turn of a loop and calls them afterwards. They change the variables of
// their turn.
func (g *gen) turns() string {
	t := g.anyType()
	f := g.funcOf(nil, []*typ{t})
	list := fmt.Sprint("later", g.last)
	g.last++
	kept := false
	g.keep = func(heads []variable) string {
		kept = true
		s := fmt.Sprintf("%s = append(%s, func() %s {\n", list, list, t.name)
		for _, v := range heads {
			g.begin()
			s += g.poke(place{text: v.name, t: v.t, set: true, addr: true}) + "\n" + g.show(v.t, v.name, "0") + "\n"
		}
		return s + "return " + g.sure(t, 1) + "\n})\n"
	}
	loop := g.count
	if g.chance(30) {
		loop = g.each
	}
	s := loop()
	if g.keep = nil; s == "" || !kept {
		return ""
	}
	return fmt.Sprintf("{\nvar %s []%s\n%s\nfor _, f := range %s {\n%s%s\n%s\n}\n}", list, f.name, s, list, turn, g.show(t, "f()", "0"), g.show(t, "f()", "0"))
}

// show returns a statement that writes down everything in e.
func (g *gen) show(t *typ, e, depth string) string {
	switch t.kind {
	case boolean:
		return "note.Bool(bool(" + e + "))"
	case integer:
		return "note.Int(int(" + e + "))"
	case float:
		return "note.Float(float64(" + e + "))"
	case text:
		return "note.Text(string(" + e + "))"
	}
	if g.shown[t] == "" {
		name := fmt.Sprint("show", len(g.shown))
		g.shown[t] = name
		body := ""
		switch t.kind {
		case failure:
			body = "note.Bool(v == nil)\nif v != nil {\nnote.Text(v.Error())\n}\n"
		case structure:
			for _, f := range t.visible() {
				body += g.show(f.t, "v."+f.name, "d+1") + "\n"
			}
		case array:
			body = "for _, x := range v {\n" + g.show(t.elem, "x", "d+1") + "\n}\n"
		case slice:
			body = "note.Bool(v == nil)\nnote.Int(len(v))\nfor _, x := range v {\n" + g.show(t.elem, "x", "d+1") + "\n}\n"
		case table:
			body = "note.Bool(v == nil)\nnote.Int(len(v))\nfor _, k := range []" + t.key.name + "{" + strings.Join(keysOf(t.key), ", ") + "} {\nif x, ok := v[k]; ok {\n" + g.show(g.typ(t.key.name, *t.key), "k", "d+1") + "\n" + g.show(t.elem, "x", "d+1") + "\n}\n}\n"
		case pointer:
			body = "note.Bool(v == nil)\nif v != nil {\n" + g.show(t.elem, "*v", "d+1") + "\n}\n"
		case function:
			body = "note.Bool(v == nil)\n"
			body += "if v != nil && d < 2 && !spent() {\n" + g.called(t) + "}\n"
		}
		fmt.Fprintf(&g.top, "func %s(v %s, d int) {\nif d > 4 || full() {\nreturn\n}\n%s}\n\n", name, t.name, body)
	}
	return g.shown[t] + "(" + e + ", " + depth + ")"
}

// called calls v, which is a function, and shows what it returns.
func (g *gen) called(t *typ) string {
	scope, funcs, guards, limits, calls, risk := g.scope, g.funcs, g.guards, g.limits, g.calls, g.risk
	consts, global := g.consts, g.global
	defer func() {
		g.scope, g.funcs, g.guards, g.limits, g.calls, g.risk, g.consts, g.global = scope, funcs, guards, limits, calls, risk, consts, global
	}()
	g.scope, g.funcs, g.consts, g.global = scope[:1:1], nil, nil, 1 // start is all that every package has
	var in, out []string
	for _, t := range t.in {
		in = append(in, g.rich(t, 0))
	}
	s := ""
	for i := range t.out {
		out = append(out, fmt.Sprint("x", i))
	}
	if len(out) > 0 {
		s = strings.Join(out, ", ") + " := "
	}
	s += "v(" + strings.Join(in, ", ") + ")\n"
	for i, t := range t.out {
		s += g.show(t, out[i], "d+1") + "\n"
	}
	return s
}

// weigh returns an expression that adds to n how many parts e has. The sum is at least 1000 if there are so
// many: a list that holds itself twice, again and again, would become a text without an end.
func (g *gen) weigh(t *typ, e, depth, n string) string {
	if t.basic() || t.kind == failure || t.kind == function {
		return n + "+1"
	}
	if g.weighed[t] == "" {
		name := fmt.Sprint("weigh", len(g.weighed))
		g.weighed[t] = name
		body := ""
		switch t.kind {
		case structure:
			for _, f := range t.visible() {
				body += "n = " + g.weigh(f.t, "v."+f.name, "d+1", "n") + "\n"
			}
		case array, slice, table:
			body = "for _, x := range v {\n_ = x\nn = " + g.weigh(t.elem, "x", "d+1", "n") + "\n}\n"
		case pointer:
			body = "if v != nil {\nn = " + g.weigh(t.elem, "*v", "d+1", "n") + "\n}\n"
		}
		fmt.Fprintf(&g.top, "func %s(v %s, d, n int) int {\nif d > 12 || n > 999 {\nreturn 1000\n}\n%sreturn n + 1\n}\n\n", name, t.name, body)
	}
	return g.weighed[t] + "(" + e + ", " + depth + ", " + n + ")"
}
