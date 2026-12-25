package page

import (
	"strconv"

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
	recursion(s)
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

type branch struct {
	N           int
	Left, Right *branch
	Kids        []branch
}

// Functions that add up what they get from themselves. Each call has variables
// of its own, so it doesn't matter when Go reads them.
func (t *branch) total() int {
	if t == nil {
		return 0
	}
	n := t.N
	n += t.Left.total()
	n = n*2 + t.Right.total()
	for i := range t.Kids {
		n = t.Kids[i].total() + n
	}
	return n
}

func outline(t *branch, depth int) string {
	out := strconv.Itoa(depth) + ":" + strconv.Itoa(t.N) + " "
	for i := range t.Kids {
		depth++
		out += outline(&t.Kids[i], depth)
		depth--
	}
	return out
}

func evens(n int) int {
	sum := n
	if n > 0 {
		sum = sum*2 + odder(n-1)
	}
	return sum
}

func odder(n int) (sum int) {
	sum = 1
	if n > 0 {
		sum += evens(n - 1)
	}
	return
}

func stepping(n int) conform.Point {
	p := conform.Point{X: n}
	if n > 0 {
		p.X += stepping(n - 1).X
		p.Y = p.X + stepping(n-1).Y
	}
	own := func(k int) int {
		k++
		if n > 0 && k < 5 {
			k += stepping(0).X
		}
		return k
	}
	return conform.Point{X: p.X + own(n), Y: p.Y}
}

func recursion(s *conform.State) {
	t := &branch{1, &branch{N: 2, Right: &branch{N: 3}}, &branch{N: 4}, []branch{{N: 5, Kids: []branch{{N: 6}}}, {N: 7}}}
	s.Int(t.total(), evens(9), odder(8), stepping(5).X, stepping(5).Y)
	s.Text(outline(t, 0))
}
