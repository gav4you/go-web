package page

import (
	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Each round of a for loop has variables of its own, of whatever type.
func rounds(s *conform.State, b *web.Browser, e web.Event) {
	var fs []func() int
	var ps []*item
	keep := func(f func() int) { fs = append(fs, f) }

	for i, j := numbers2(); j < 4; j++ {
		keep(func() int { return i*10 + j })
	}
	for i := 0; i < 3; i++ {
		keep(func() int { i += 10; return i })
	}
	for i, v := numberAndItem(1); i < 4; i++ {
		v.N += i
		keep(func() int { return i*100 + v.N })
	}
	for v := (item{}); v.N < 3; v.N++ {
		ps = append(ps, &v)
		keep(func() int { return v.N })
	}
	for v := (item{}); v.N < 3; {
		v.N++
		ps = append(ps, &v)
	}
	for v := ([2]int{0, 5}); v[0] < 3; v[0]++ {
		keep(func() int { return v[0]*10 + v[1] })
	}
	for i, v := 0, (item{}); i < 4; i, v.N = i+1, v.N+2 {
		if i == 1 {
			continue
		}
		keep(func() int { return i*100 + v.N })
	}

	// Any assignment can stand in the head.
	i := 0
	for v := (item{}); i < 4; i, v = i+1, (item{N: v.N + 2}) {
		if i == 1 {
			continue
		}
		keep(func() int { return i*100 + v.N })
	}
	m := map[string]item{"a": {5, "b"}, "b": {6, "c"}}
	for v, ok := m["a"]; ok; v, ok = m[v.S] {
		v.N++
		keep(func() int { return v.N })
	}
	s.Int(m["a"].N, m["b"].N)
	n := 0
	next := func() (int, item) { n++; return n, item{N: n * 2} }
	for n, v := next(); n < 5; n, v = next() {
		keep(func() int { return n*1000 + v.N })
	}
	list := []int{0, 0, 0, 0}
	for j := 0; j < 3; j, list[j] = j+1, 7 {
		s.Int(list...)
	}
	s.Int(list...)
	for first = 0; first < 3; first, i = first+1, i+1 {
		s.Int(first, i)
	}
	x := item{}
	for x.N = 0; x.N < 3; x.N, x.S = x.N+1, x.S+"a" {
		s.Text(x.S)
	}
	n = 0
	for k := 0; k < 2; k, _ = next() {
		s.Int(k)
	}
	for k := 0; k < 2; _ = k {
		k++
		s.Int(k)
	}
	for f := func(n int) bool { return n < 2 }; f(i - 7); i++ {
		s.Int(i)
	}

	for _, f := range fs {
		s.Int(f(), f())
	}
	for _, p := range ps {
		s.Int(p.N)
	}

	// Functions of one round share its variables, and rounds don't share them.
	total := 0
	var add []func()
	for i := range 3 {
		x := i * 2
		add = append(add, func() { total += x; x++ })
	}
	for range 2 {
		for _, f := range add {
			f()
		}
	}
	s.Int(total)
}

// counters has loops whose variables can change behind their back, or start at
// a number that has no exact neighbour in JavaScript.
func counters(s *conform.State, b *web.Browser, e web.Event) {
	for first = 0; first < 3; first++ {
		s.Int(first)
	}
	for first = 3; first > 0; first-- {
		skip()
		s.Int(first)
	}
	for first = 1<<53 - 2; first < 1<<53+3; first++ {
		s.Int(first)
	}
	s.Int(first)

	i := 0
	jump := func() { i += 1<<53 - 3 }
	for i = 0; i < 1<<53+2; i++ {
		s.Int(i)
		if i == 1 {
			jump()
		}
	}
	s.Int(i)
	i = 1<<53 - 1
	for n := 0; i < 1<<53+2; i++ {
		n++
		s.Int(i, n)
	}
	i = 1<<53 - 2
	for i += 1; i <= 1<<53+1; i++ {
		s.Int(i)
	}
	i = -1<<53 + 1
	for n := 5; i > -1<<53-3; i-- {
		n--
		s.Int(i, n)
	}
	for i, n := 0, 1<<53-1; n < 1<<53+2; n++ {
		i++
		s.Int(i, n)
	}
	for i := 0; i < 1<<53+1; i++ {
		s.Int(i)
		if i == 2 {
			i = 1<<53 - 2
		}
	}
	for i := 0; func() int { i *= 2; return i }() < 9; i++ {
		s.Int(i)
	}
	var u uint
	for u = 1<<53 - 1; u < 1<<53+2; u++ {
		s.Int(int(u))
	}
	for u = 2; u > 0; u-- {
		s.Int(int(u))
	}
}

func skip() {
	if first == 2 {
		first--
	}
}
