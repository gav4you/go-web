package page

import (
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// Nothing in this program points to a two, or changes one inside a list. The
// translation can leave out copies then, but only those that nobody could
// notice.
type two struct{ A, B int }

// A cell is changed inside lists and arrays.
type cell struct{ A, B int }

type wide struct {
	T    cell
	List []cell
	Fix  [2]cell
}

func findTwo(list []two, a int) two {
	for _, x := range list {
		if x.A == a {
			return x
		}
	}
	return two{}
}

func nthTwo(list [2]two, n int) (v two) {
	for i, x := range list {
		v = x
		if i == n {
			return
		}
	}
	return v
}

func anyTwo(m map[string]two) (two, bool) {
	for _, x := range m {
		return x, true
	}
	return two{}, false
}

func changedTwo(list []two) two {
	for _, x := range list {
		x.A++
		return x
	}
	return two{}
}

func twiceTwo() (two, two) {
	var v two
	v.A = 1
	return v, v
}

func madeTwo(n int) two {
	v := two{A: n}
	v.B = n + 1
	return v
}

func watchedTwo() (two, func()) {
	var v two
	hook := func() { v.A++ }
	return v, hook
}

func givenTwo(v two) two { return v }

func pairs(s *conform.State, b *web.Browser, e web.Event) {
	list := []two{{1, 2}, {3, 4}}
	x := findTwo(list, 3)
	x.A = 99
	s.Int(list[1].A, x.A)
	x = changedTwo(list)
	s.Int(list[0].A, x.A)
	m := map[string]two{"a": {5, 6}}
	x, ok := anyTwo(m)
	x.B = 98
	s.Int(m["a"].B, x.B)
	s.Bool(ok)
	x, y := twiceTwo()
	x.A = 5
	s.Int(x.A, y.A)
	x, hook := watchedTwo()
	hook()
	s.Int(x.A)
	x = madeTwo(7)
	y = x
	y.B = 0
	s.Int(x.A, x.B, y.B)
	x = nthTwo([2]two{{1, 1}, {2, 2}}, 1)
	s.Int(x.A)
	y = givenTwo(x)
	y.A = 97
	s.Int(x.A)

	other := []two{list[0], x}
	x.A = 16
	s.Int(other[1].A)
	other[0], other[1] = other[1], other[0]
	other = append(other, other[0], list[1])
	x = other[2]
	x.B = 96
	s.Int(other[0].B, other[2].B, other[3].A)
	more := map[string]two{"b": x}
	x.A = 18
	more["c"] = x
	x.A = 19
	s.Int(more["b"].A, more["c"].A)
	for _, x := range list {
		x.A *= 2
		s.Int(x.A)
	}
	for _, x := range list {
		y = x
		y.A = 20
		s.Int(x.A)
	}
	for i, x := range list {
		list[i] = two{x.A + 100, x.B}
		if i == 0 {
			list[1] = two{B: 1}
		}
		s.Int(x.A, list[i].A)
	}
	var kept []two
	for _, x := range list {
		kept = append(kept, x)
	}
	y = kept[0]
	y.A++
	s.Int(kept[0].A, y.A)
	var fs []func() int
	for _, x := range list {
		fs = append(fs, func() int { x.A++; return x.A })
	}
	for _, f := range fs {
		s.Int(f(), f())
	}
	s.Int(list[0].A)
	s.Bool(list[1] == two{100, 1}, list[0] != two{}, x == y)
	links := []link{{&cell{A: 1}, 1}, {&cell{A: 2}, 2}}
	for _, l := range links {
		l.To.A += 10
		conform.Level = l.N
		s.Int(l.To.A)
	}
	s.Int(links[0].To.A, conform.Level)
	conform.Level = 0
	cells(s)
}

// A link stays the same when the cell behind it changes.
type link struct {
	To *cell
	N  int
}

func cells(s *conform.State) {
	list := []cell{{1, 2}, {3, 4}}
	w := wide{T: cell{1, 2}, List: list}
	z := w
	z.T.A = 10
	z.List[0].B = 11
	z.Fix[1].A = 12
	s.Int(w.T.A, w.List[0].B, w.Fix[1].A, z.Fix[1].A)
	x := w.T
	x.A = 13
	f := w.Fix
	f[0].A = 14
	s.Int(w.T.A, w.Fix[0].A)
	w.Fix[0], w.Fix[1] = z.Fix[1], z.Fix[0]
	w.Fix[0].A++
	s.Int(z.Fix[1].A, w.Fix[0].A)
	list = append(list, list[0], x)
	list[2].A = 15
	x.A = 16
	s.Int(list[0].A, list[3].A)
	other := make([]cell, 3)
	copy(other, list)
	other[0].A = 17
	s.Int(list[0].A)
	for i, x := range list {
		list[i].A += 100
		if i == 0 {
			list[0] = cell{B: 1}
		}
		s.Int(x.A, list[i].A)
	}
	var kept []cell
	for _, x := range w.Fix {
		kept = append(kept, x)
		x.A = 21
	}
	kept[0].A++
	s.Int(w.Fix[0].A, kept[0].A)
	s.Bool(list[0] == cell{B: 1}, list[0] != cell{}, w.Fix == z.Fix)
}
