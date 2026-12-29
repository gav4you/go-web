package page

import (
	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Every struct and array that a function hands out is a copy, however the
// function got hold of it.
type item struct {
	N int
	S string
}

func find(list []item, n int) item {
	for _, x := range list {
		if x.N == n {
			return x
		}
	}
	return item{}
}

func any1(m map[string]item) item {
	for _, x := range m {
		return x
	}
	return item{}
}

func nth(list []item, n int) (v item, ok bool) {
	for i, x := range list {
		if i == n {
			v, ok = x, true
			return
		}
	}
	return
}

func twice() (item, item) {
	var v item
	v.N = 1
	return v, v
}

// The second round returns v while a function from the first one can still
// change it.
func watched() (item, func()) {
	var v item
	var hook func()
	for i := 0; i < 2; i++ {
		if i == 1 {
			return v, hook
		}
		hook = func() { v.N++ }
	}
	return v, hook
}

func (v item) with(n int) item {
	v.N = n
	return v
}

func (v *item) inc() *item {
	v.N++
	return v
}

func (v item) number() int { return v.N }

func (v item) next() int {
	v.N++
	return v.N
}

type items [2]item

func (v items) next() int {
	v[1].N++
	return v[1].N
}

func grown(v item) item {
	v.N++
	return v
}

type line struct{ P [2]item }

func copies(s *conform.State, b *web.Browser, e web.Event) {
	list := []item{{1, "a"}, {2, "b"}}
	x := find(list, 2)
	x.N = 99
	s.Int(list[1].N, x.N)
	x, ok := nth(list, 0)
	x.N = 98
	s.Int(list[0].N, x.N)
	s.Bool(ok)

	m := map[string]item{"a": {1, "a"}}
	x = any1(m)
	x.N = 97
	s.Int(m["a"].N, x.N)
	x, ok = m["a"]
	x.N = 96
	s.Int(m["a"].N, x.N)
	s.Bool(ok)

	x, y := twice()
	x.N = 5
	s.Int(x.N, y.N)
	x, hook := watched()
	hook()
	hook()
	s.Int(x.N)

	p2 := items{{}, {N: 7}}
	v := item{N: 1}
	w := grown(v)
	s.Int(v.N, w.N)
	w.N = 10
	x = grown(w)
	x.N = 0
	s.Int(w.N)
	w = v.with(2)
	x = w.with(3).with(4)
	s.Int(v.N, w.N, x.N)
	f := w.with // keeps the w of now
	w.N = 50
	s.Int(f(9).N, w.N)
	// Each call gets a copy of its own.
	for _, next := range []func() int{w.next, item{N: 4}.next, p2.next, items{{N: 1}, {N: 2}}.next, (&w).next} {
		s.Int(next(), next())
	}

	p := &item{N: 1}
	w = *p.inc().inc()
	w.N = 100
	s.Int(p.N)
	g := p.inc
	p = &item{N: 7}
	g()
	s.Int(p.N)

	lines := []line{{}, {}}
	l := lines[0]
	l.P[1].N = 5
	s.Int(lines[0].P[1].N)
	more := append(lines, l)
	more[0].P[0].N = 6
	s.Int(lines[0].P[0].N, more[2].P[1].N)
	table := map[string]line{"a": l}
	l = table["a"]
	l.P[1].N = 7
	s.Int(table["a"].P[1].N)

	number := item.number
	inc := (*item).inc
	inc(&v)
	s.Int(number(v), item.number(v), (*item).inc(&v).N)

	// A pointer to an embedded struct still leads there when the struct is replaced.
	r := crate{parcel{item{N: 1}, 2}, 3}
	first, at, inside := r.inc, r.self(), &r.parcel.item
	r.parcel = parcel{item{N: 5}, 6}
	s.Int(first().N, at.N, inside.N, r.N)
	r.item = item{N: 10}
	s.Int(first().N, at.N, inside.N, r.N)
	r = crate{}
	s.Int(first().N, at.N, inside.N, r.N)
	crates := []crate{{}, {parcel{item{N: 7}, 8}, 9}}
	first, at = crates[1].inc, crates[1].self()
	crates[1].parcel = parcel{}
	s.Int(first().N, at.N, crates[1].N)
	crates[0], crates[1] = crates[1], crates[0]
	s.Int(first().N, at.N, crates[0].N, crates[1].N)

	// Two functions can each have a type of the same name.
	local1(s)
	local2(s)
}

// The fields and methods of the inner ones belong to the outer ones, too.
type parcel struct {
	item
	Size int
}

type crate struct {
	parcel
	Weight int
}

func (v *item) self() *item { return v }

func local1(s *conform.State) {
	type T struct{ A int }
	type U struct{ X T }
	var u U
	v := u
	v.X.A = 3
	s.Int(u.X.A, v.X.A)
	s.Bool(u == v)
}

func local2(s *conform.State) {
	type T struct{ B string }
	type U struct{ X T }
	var u U
	v := u
	v.X.B = "x"
	s.Text(u.X.B, v.X.B)
	s.Bool(u == v)
}
