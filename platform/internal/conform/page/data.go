package page

import (
	"strconv"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

func slices(s *conform.State, b *web.Browser, e web.Event) {
	var none []int
	s.Bool(none == nil, none != nil, len(none) == 0)
	for range none {
		s.Int(-1)
	}
	none = append(none, none...)
	s.Bool(none == nil)
	empty := []int{}
	s.Bool(empty == nil)
	a := make([]int, 3, 10)
	x := append(a, 1)
	y := append(a, 2) // the same place, because there is room
	s.Int(x[3], y[3], len(a), len(x))
	y[0] = 9
	s.Int(a[0], x[0])
	c := a[1:3]
	c[0] = 7
	s.Int(a...)
	c = append(c, 5, 6)
	s.Int(x[3])
	s.Int(c...)
	full := []int{1, 2, 3}
	grown := append(full, 4)
	grown[0] = 100
	s.Int(full[0], grown[0])
	both := append([]int{}, append(full, grown...)...)
	s.Int(both...)
	n := copy(both[1:], both)
	s.Int(n)
	s.Int(both...)
	at := map[int]string{}
	words := []string{2: "c", 0: "a", 5: "f"}
	for i, w := range words {
		at[i] = w
	}
	s.Text(words...)
	s.Int(len(words), len(at))
	matrix := [][]int{{1, 2}, {3}, nil, {}}
	matrix[2] = append(matrix[2], 8)
	matrix[0][1]++
	for _, row := range matrix {
		s.Int(len(row))
		s.Int(row...)
	}
	// Slices of structs hold values.
	notes := []conform.Note{{ID: 1, Tags: []string{"x"}}, {ID: 2}}
	for _, n := range notes {
		n.ID = 50
		s.Int(n.ID)
	}
	first := notes[0]
	first.ID = 60
	notes[1].At.X = 3
	notes[1].Sizes[2] = 4
	more := append(notes, first)
	more[0].Title = "moved"
	notes[0].Title = "kept"
	s.Notes = append(s.Notes, notes...)
	s.Notes = append(s.Notes, more...)
	s.Notes = append(s.Notes, first)
	// Removing from the middle, and filtering in place.
	l := []int{0, 1, 2, 3, 4, 5, 6}
	l = append(l[:2], l[3:]...)
	s.Int(l...)
	kept := l[:0]
	for _, v := range l {
		if v%2 == 0 {
			kept = append(kept, v)
		}
	}
	s.Int(kept...)
	for i, j := 0, len(l)-1; i < j; i, j = i+1, j-1 {
		l[i], l[j] = l[j], l[i]
	}
	s.Int(l...)
	// The length is fixed when the loop starts.
	for i, v := range l {
		if i < 3 {
			l = append(l, v)
		}
		l[len(l)-1] = v
	}
	s.Int(l...)
	bubble(l)
	s.Int(l...)
}

func bubble(l []int) {
	for i := range l {
		for j := len(l) - 1; j > i; j-- {
			if l[j] < l[j-1] {
				l[j], l[j-1] = l[j-1], l[j]
			}
		}
	}
}

func arrays(s *conform.State, b *web.Browser, e web.Event) {
	a := [3]int{1, 2, 3}
	c := a
	c[1] = 20
	s.Int(a[1], c[1], len(a))
	s.Bool(a == c, a != c, a == [3]int{1, 2, 3})
	for i, v := range a {
		a[2] = 100 // the loop works on a copy
		s.Int(i, v)
	}
	i := 2
	a[i] = 5
	a[i]++
	a[i] *= 2
	s.Int(a[i])
	var zero [4]string
	zero[3] = "x"
	s.Text(zero[0], zero[3])
	s.Grid[1][2] = 6
	row := s.Grid[1]
	row[0] = 1
	s.Int(s.Grid[1][0], row[0], row[2])
	points := [2]conform.Point{{X: 1}, {Y: 2}}
	other := points
	other[0].X = 9
	s.Int(points[0].X, other[0].X)
	s.Bool(points == other)
	s.Int(sum(a))
	s.Int(a[0])
	sparse := [...]int{4: 1, 2}
	s.Int(len(sparse), sparse[4], sparse[5])
	var notes [2]conform.Note
	notes[1].Title = "in place"
	s.Notes = append(s.Notes, notes[1])
	for i := range a {
		s.Int(i)
	}
	for range 3 {
		s.Count++
	}
}

func sum(a [3]int) int {
	n := 0
	for _, v := range a {
		n += v
	}
	a[0] = 1000
	return n
}

func maps(s *conform.State, b *web.Browser, e web.Event) {
	var none map[string]int
	s.Int(none["x"], len(none))
	v, ok := none["x"]
	s.Int(v)
	s.Bool(ok, none == nil)
	delete(none, "x")
	asked := 0
	ask := func() string { asked++; return "x" }
	delete(none, ask()) // Go works out the key also when there is no map
	s.Int(asked)
	for range none {
		s.Int(-1)
	}
	m := map[string]int{"a": 1, "é": 2, "__proto__": 3, "constructor": 4}
	m["a"]++
	m["new"] += 5
	m["b"] = m["a"] * 10
	delete(m, "é")
	total := 0
	for k, v := range m {
		total += v*len(k) + 1
	}
	s.Int(total, len(m), m["missing"], m["__proto__"])
	if _, ok := m["é"]; !ok {
		s.Text("gone")
	}
	s.Table = m
	keys := map[int]bool{3: true, -4: true}
	s.Bool(keys[3], keys[4], keys[-4])
	for k := range keys {
		total += k
	}
	s.Int(total)
	points := map[string]conform.Point{"a": {X: 1, Y: 2}}
	p := points["a"]
	p.X = 50
	s.Int(points["a"].X, points["none"].Y)
	points["a"] = p
	p.X = 60
	q, ok := points["a"]
	q.Y = 70
	s.Int(points["a"].X, points["a"].Y, q.Y)
	s.Bool(ok)
	lists := map[bool][]string{}
	lists[true] = append(lists[true], "x", "y")
	s.Int(len(lists[true]), len(lists[false]))
	nested := map[string]map[string]int{"o": {"i": 1}}
	nested["o"]["j"] = 2
	s.Int(len(nested["o"]), nested["none"]["i"])
	pointers := map[string]*conform.Point{"p": {X: 1}}
	pointers["p"].X++
	s.Int(pointers["p"].X)
	for k := range m {
		delete(m, k)
	}
	s.Int(len(m))
	type key int
	named := map[key]string{1: "one"}
	s.Text(named[1], named[2])
}

func structs(s *conform.State, b *web.Browser, e web.Event) {
	a := conform.Note{ID: 1, Title: "a", Tags: []string{"t"}, At: conform.Point{X: 1, Y: 2}}
	c := a
	c.At.X = 100
	c.Tags[0] = "shared"
	c.Sizes[1] = 8
	s.Notes = append(s.Notes, a, c)
	change(c)
	s.Int(c.ID)
	c = conform.Note{ID: 5}
	s.Notes = append(s.Notes, c)
	p := conform.Point{X: 1, Y: 2}
	s.Bool(p == conform.Point{X: 1, Y: 2}, p != conform.Point{X: 2, Y: 1}, p == a.At)
	moved := p.Moved(3, 4)
	s.Text(p.String(), moved.String())
	p.Shift(1, 1)
	s.Text(p.String(), p.Moved(1, 0).Moved(0, 1).String())
	anonymous := struct {
		A int
		B []string
	}{3, nil}
	again := anonymous
	again.A++
	s.Int(anonymous.A, again.A)
	s.Bool(anonymous.B == nil)
	plain := size{3, 4}
	s.Int(plain.W, plain.H)
	s.Bool(plain == size{3, 4}, plain == size{4, 3})
	pair := [2]conform.Point{p, p.Moved(5, 5)}
	pair[0].Shift(10, 10)
	s.Text(p.String(), pair[0].String(), pair[1].String())
	s.Int(area(conform.Point{X: 3, Y: 4}), made().X)
	var empty struct{}
	_ = empty
	type inner struct{ Deep conform.Note }
	in := inner{}
	in.Deep.At.Y = 4
	out := in
	out.Deep.At.Y = 5
	s.Int(in.Deep.At.Y, out.Deep.At.Y)
	next := a
	a.Next = &next
	a.Next.ID = 77
	s.Int(next.ID, a.ID)
	s.Notes = append(s.Notes, a)
}

type size struct{ W, H int }

func change(n conform.Note) {
	n.ID = 1000
	n.At.X = 1000
}

func area(p conform.Point) int { return p.X * p.Y }

func made() conform.Point {
	p := conform.Point{X: 5}
	return p
}

func pointers(s *conform.State, b *web.Browser, e web.Event) {
	p := conform.Point{X: 1, Y: 1}
	q := &p
	q.X = 5
	p.Y = 6
	s.Int(p.X, q.Y)
	*q = conform.Point{X: 7, Y: 8}
	s.Int(p.X, p.Y)
	p = conform.Point{X: 9, Y: 10}
	s.Int(q.X, q.Y)
	r := *q
	r.X = 0
	s.Int(q.X)
	s.Bool(q == &p, q != nil, *q == p)
	shift := (*conform.Point).Shift
	shift(q, 1, 0)
	s.Int(p.X)
	var none *conform.Point
	s.Bool(none == nil)
	fresh := new(conform.Point)
	fresh.X++
	same := fresh
	same.X++
	*fresh = *q
	s.Int(fresh.X, same.X)
	for _, v := range []int{5, 2, 8, 1, 9, 2} {
		s.Tree = s.Tree.Add(v)
	}
	s.Tree.Walk(func(v int) { s.Int(v) })
	// Elements of a slice have an address, too.
	list := []conform.Point{{X: 1, Y: 1}, {X: 2, Y: 2}}
	e0 := &list[0]
	e0.X = 40
	list[0].Y = 41
	list[1] = *e0
	e0.X = 42
	list[0] = conform.Point{Y: 43}
	s.Int(list[0].X, list[0].Y, list[1].X, list[1].Y, e0.X, e0.Y)
	note := conform.Note{ID: 1}
	inside := &note.At
	inside.X = 12
	copied := note
	inside.X = 13
	note.At = conform.Point{Y: 14}
	s.Int(note.At.X, note.At.Y, copied.At.X, inside.Y)
	chain := &conform.Note{ID: 1, Next: &conform.Note{ID: 2}}
	for n := chain; n != nil; n = n.Next {
		s.Int(n.ID)
	}
	for i := range list {
		list[i].Shift(i, 1)
	}
	s.Notes = append(s.Notes, *chain, copied)
	s.Text(list[0].String(), list[1].String())
}

type base struct {
	Name string
	n    int
}

func (b *base) Count() int       { b.n++; return b.n }
func (b base) Label() string     { return b.Name + strconv.Itoa(b.n) }
func (b *base) Rename(to string) { b.Name = to }

type middle struct {
	base
	Extra int
}

type outer struct {
	*middle
	Own string
}

func embedded(s *conform.State, b *web.Browser, e web.Event) {
	m := middle{base: base{Name: "m"}, Extra: 1}
	s.Int(m.Count(), m.Count(), m.n)
	s.Text(m.Label(), m.Name, m.base.Name)
	k := m
	k.Rename("k")
	s.Text(m.Label(), k.Label())
	o := outer{middle: &m, Own: "o"}
	o.Rename("through")
	s.Int(o.Count(), m.n, o.Extra)
	s.Text(o.Label(), m.Name, o.Own)
}
