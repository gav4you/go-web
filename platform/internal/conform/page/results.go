package page

import (
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// A return statement stores into results that have a name. Functions and
// pointers made before can see that.
func seen() (n int, get func() int) {
	get = func() int { return n }
	return 7, get
}

func pointed() (v item, p *item) {
	p = &v
	return item{N: 5}, p
}

func bare() (v item, p *item) {
	p = &v
	v.N = 3
	return
}

func swapped() (x, y int) {
	x, y = 1, 2
	return y, x
}

func replaced() (v item) {
	f := func() { v.N++ }
	f()
	return item{N: 1}
}

func handedOn() (n int, v item) {
	f := func() { v.N++ }
	f()
	return numberAndItem(4)
}

func listed() (list []func() int, n int) {
	list = append(list, func() int { return n })
	n = 5
	return list, n + 1
}

func unnamed(_ int, _ string, x bool) (_ int, ok bool) { ok = x; return }

func results(s *conform.State, b *web.Browser, e web.Event) {
	n, get := seen()
	s.Int(n, get())
	v, p := pointed()
	s.Int(v.N, p.N)
	v.N = 8
	s.Int(p.N)
	v, p = bare()
	v.N = 8
	s.Int(p.N)
	x, y := swapped()
	s.Int(x, y, replaced().N)
	n, v = handedOn()
	s.Int(n, v.N)
	list, n := listed()
	s.Int(list[0](), n)
	n, ok := unnamed(1, "", true)
	s.Int(n)
	s.Bool(ok)
}
