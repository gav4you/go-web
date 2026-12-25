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
	g.here = scope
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
	if cond := g.guard(); cond != "" {
		return "if " + cond + " {\n" + s + "\n}"
	}
	return s
}

// guard returns the condition for what was read since the statement began.
func (g *gen) guard() string {
	var list []string
	for _, x := range g.guards {
		if !slices.Contains(list, x) {
			list = append(list, x)
		}
	}
	risky := g.risky()
	g.begin()
	if risky {
		return ""
	}
	return strings.Join(list, " && ")
}

func (g *gen) statement() string {
	g.begin()
	simple := []func() string{g.declare, g.declare, g.declare, g.assign, g.assign, g.assign, g.operate, g.operate, g.parallel, g.parallel, g.several, g.receive, g.list, g.list, g.callOne, g.note, g.remove, g.write, g.parse, g.two, g.pair, g.ignore, g.constant}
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
	cond := g.guard()
	if cond != "" {
		v := g.add(t)
		return fmt.Sprintf("var %s %s\nif %s {\n%s = %s\n}\n_ = %s", v, t.name, cond, v, e, v)
	}
	switch g.n(3) {
	case 0:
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
			g.guards = append(g.guards, "len("+p.text+") < 30")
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

// parallel sets several places at once.
func (g *gen) parallel() string {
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
	if e == "" || len(g.guards) > 0 {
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
		g.mapGuard(p)
		g.guards = append(g.guards, "len("+p.text+") < 12")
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
		for _, f := range t.fields {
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
		if len(t.fields) > 0 && g.chance(5) {
			f := t.fields[g.n(len(t.fields))]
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
		if e := g.typed(t, 1); len(g.guards) == 0 && !strings.Contains(e, "{") {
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
	return s
}

// count is a loop with a counter, and now and then with a second variable.
func (g *gen) count() string {
	scope := len(g.scope)
	defer func() { g.scope = g.scope[:scope] }()
	return g.around(false, func() string {
		end, t := g.n(4), g.int
		if g.chance(20) {
			t = g.other(integer)
		}
		switch g.n(12) {
		case 10:
			p, ok := g.find(func(p place) bool { return len(p.guards) == 0 && p.t.kind == slice })
			if !ok {
				return ""
			}
			i := g.add(g.int)
			return fmt.Sprintf("for %s := len(%s) - 1; %s >= 0; %s-- {\n%s%s}", i, p.text, i, i, turn, g.block(1+g.n(3)))
		case 11:
			p, ok := g.find(func(p place) bool { return len(p.guards) == 0 && p.set && p.t.kind == integer })
			ours := func(v variable) bool { return v.name == p.text }
			if !ok || slices.ContainsFunc(g.scope[:g.global], ours) && !g.chance(5) {
				return "" // a variable of the package is rare here
			}
			return fmt.Sprintf("for %s = %s; %s < %d; %s {\n%s%s}", p.text, g.one("0", "1"), p.text, end, p.text+g.one("++", " += 2"), turn, g.block(1+g.n(3)))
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
			return head + " {\n" + turn + "_ = " + i + "\n" + g.block(1+g.n(3)) + "}"
		case 0:
			i := g.add(g.int)
			return fmt.Sprintf("for %s := range %d {\n_ = %s\n%s}", i, end, i, g.block(1+g.n(3)))
		case 1:
			t := g.anyType()
			next, e := g.sure(t, 1), g.certain(t, 1)
			i, v := g.add(g.int), g.add(t)
			if i == v {
				return ""
			}
			step := fmt.Sprintf("%s, %s = %s+1, (%s)", i, v, i, next)
			return fmt.Sprintf("for %s, %s := 0, (%s); %s < %d; %s {\n%s_ = %s\n%s}", i, v, e, i, end, step, turn, v, g.block(1+g.n(3)))
		case 2:
			e := g.certain(t, 1)
			if g.chance(30) {
				return "for range " + e + " & 3 {\n" + g.block(1+g.n(3)) + "}"
			}
			i := g.add(t)
			return fmt.Sprintf("for %s := range %s & 3 {\n_ = %s\n%s}", i, e, i, g.block(1+g.n(3)))
		case 3:
			g.begin()
			cond := g.condition(g.bool, 1)
			if x := g.guard(); x != "" {
				cond = x + " && " + cond
			}
			if cond == "" {
				return ""
			}
			return "for " + cond + " {\n" + turn + g.block(1+g.n(3)) + "}"
		case 4, 5:
			e := fmt.Sprint(end)
			if g.chance(40) {
				e = g.certain(t, 1) + " & 3"
			}
			i := g.add(t)
			return fmt.Sprintf("for %s := %s(%s); %s %s 0; %s {\n%s%s}", i, t.name, e, i, g.one(">", ">=", "!="), i+g.one("--", "--", " -= 1", " /= 2"), turn, g.block(1+g.n(3)))
		}
		e := fmt.Sprint(end)
		if g.chance(40) {
			e = g.certain(t, 1) + "&3"
		}
		i := g.add(t)
		return fmt.Sprintf("for %s := %s(0); %s %s %s; %s {\n%s%s}", i, t.name, i, g.one("<", "<", "<=", "!="), e, i+g.one("++", "++", " += 1", " += 2"), turn, g.block(1+g.n(3)))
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
		switch g.n(5) {
		case 0:
			i := g.add(g.int)
			head, used = i+" := ", "_ = "+i
		case 1:
			v := g.add(elem)
			head, used = "_, "+v+" := ", "_ = "+v
		case 2:
			// Only how often it goes round matters.
		default:
			i, v := g.add(g.int), g.add(elem)
			if i == v {
				return ""
			}
			head, used = i+", "+v+" := ", "_, _ = "+i+", "+v
		}
		s := fmt.Sprintf("for %srange %s {\n%s%s\n%s}", head, p.text, turn, used, g.block(1+g.n(3)))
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
				return s + fmt.Sprintf("%s[%s] %s\n}", q.text, k, g.one("++", "+= "+v, "^= "+v+" + 1"))
			}
			return s + fmt.Sprintf("%s[%s] = %s\n}", q.text, k, v)
		}
		if p.t.elem.kind == integer && g.chance(60) {
			sum := g.add(p.t.elem)
			return fmt.Sprintf("var %s %s\n%s%s %s %s\n}\n_ = %s", sum, p.t.elem.name, s, sum, g.one("+=", "^=", "-="), v, sum)
		}
		if p.t.elem.kind == pointer && g.chance(60) {
			for _, f := range p.t.elem.elem.fields {
				if f.t.kind == integer {
					return s + fmt.Sprintf("if %s != nil {\n%s.%s += 3\n}\n}", v, v, f.name)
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
		if g.chance(20) && cond == "" {
			v := g.add(t)
			head = fmt.Sprintf("switch %s := (%s); %s {\n", v, e, v)
		}
		if g.chance(30) {
			head, t = "switch {\n", nil
		}
		s, other := "", -1 // where the default case stands
		cases := 1 + g.n(3)
		if g.chance(50) {
			other = cases
			if g.chance(30) {
				other = g.n(cases)
			}
			cases++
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
		if g.depth < 2 {
			return ""
		}
		what = g.leave()
		if !g.safe && g.chance(5) {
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

// turns keeps functions from every turn of a loop and calls them afterwards.
func (g *gen) turns() string {
	scope := len(g.scope)
	defer func() { g.scope = g.scope[:scope] }()
	g.begin()
	t := g.anyType()
	f := g.funcOf(nil, []*typ{t})
	list := fmt.Sprint("later", g.last)
	g.last++
	loop := g.count()
	head, rest, _ := strings.Cut(loop, "{\n")
	name, _, ok := strings.Cut(head, " := ")
	name, isLoop := strings.CutPrefix(name, "for ")
	if !ok || !isLoop {
		return ""
	}
	// The variables of the loop are gone from the scope, so the function changes them by name.
	name, _, _ = strings.Cut(name, ",")
	value := g.sure(t, 1)
	g.scope = append(g.scope, variable{name: list, t: g.sliceOf(f)})
	loop = fmt.Sprintf("%s{\n%s = append(%s, func() %s {\n%s += 2\nnote.Int(int(%s))\nreturn %s\n})\n%s", head, list, list, t.name, name, name, value, rest)
	return fmt.Sprintf("{\nvar %s []%s\n%s\nfor _, f := range %s {\n%s%s\n%s\n}\n}", list, f.name, loop, list, turn, g.show(t, "f()", "0"), g.show(t, "f()", "0"))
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
			for _, f := range t.fields {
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
			if len(t.in) == 0 && len(t.out) == 1 {
				body += "if v != nil && d < 2 {\n" + g.show(t.out[0], "v()", "d+1") + "\n}\n"
			}
		}
		fmt.Fprintf(&g.top, "func %s(v %s, d int) {\nif d > 4 || full() {\nreturn\n}\n%s}\n\n", name, t.name, body)
	}
	return g.shown[t] + "(" + e + ", " + depth + ")"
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
			for _, f := range t.fields {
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
