package links

import (
	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Left sides that lead through a value of their own, such as the result of a call, and
// from there through an embedded pointer.

type (
	tally struct {
		n    int
		text string
		list []int
	}
	view  struct{ *tally }
	outer struct{ view }
	inner struct{ *view }
	far   struct{ *inner }
)

func Sides(s *conform.State, b *web.Browser, e web.Event) {
	p, q, y := &tally{1, "p", []int{1}}, &tally{2, "q", []int{2}}, 0
	show := func() {
		for _, t := range []*tally{p, q} {
			s.Int(t.n, t.list[0])
			s.Text(t.text)
		}
		s.Int(y)
	}
	// Each call says when it runs: once, and before everything on the right side.
	of := func(t *tally, n int) view { s.Int(n); return view{t} }
	hear := func(n int) int { s.Int(n); return n }
	of(p, 20).n = hear(21)
	of(p, 22).n += hear(23)
	of(p, 24).n++
	of(p, 25).n, y = hear(26), hear(27)
	show()
	of(p, 28).n, of(q, 29).n = hear(30), hear(31)
	of(p, 32).text, of(q, 33).list[hear(0)] = of(q, 34).text, of(p, 35).n
	show()

	// A statement can begin with a struct, a list, a map or a function.
	view{p}.n = 5
	view{p}.n++
	view{p}.n -= 2
	view{p}.text += "c"
	view{p}.list[0] = 7
	view{p}.list[0]++
	(view{p}).tally.list = []int{8}
	outer{view{p}}.n -= 2
	view{p}.n, view{q}.n = 7, 8
	(*view{p}.tally).n *= 2
	show()
	*view{q}.tally = tally{4, "d", []int{9}}
	for (view{q}).n = range 3 {
	}
	for _, (view{p}).n = range []int{4, 5} {
		s.Int(p.n)
	}
	show()
	struct{ *tally }{p}.n = 11
	[]*tally{p, q}[1].n = 12
	[2]view{{p}, {q}}[1].text = "e"
	map[int]view{1: {q}}[1].list[0] = 13
	(&tally{n: 1}).n = 3
	show()
	func() *tally { return p }().n = 14
	func() view { return view{q} }().n++
	show()

	// Go finds all places before it changes the first one.
	var x any = view{p}
	x, x.(view).n = view{q}, 3
	s.Int(p.n, q.n)
	m := map[string]view{"a": {p}}
	m["a"], m["a"].n = view{q}, 4
	s.Int(p.n, q.n)
	list := []any{view{p}, view{q}}
	list[0], list[0].(view).n, list[1].(view).n = list[1], 5, 6
	s.Int(p.n, q.n)
	v, w := &view{p}, &view{q}
	x = inner{v}
	x, x.(inner).tally = inner{w}, &tally{n: 40}
	s.Int(v.n, w.n)
	i, j := &inner{v}, &inner{w}
	x = far{i}
	x, x.(far).view = far{j}, &view{&tally{n: 50}}
	s.Int(i.n, j.n, v.n, x.(far).n)
}
