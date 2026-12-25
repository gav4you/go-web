package page

import (
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// What stands on the left of = is found before anything is stored, and from
// left to right with the calls on the right.
type box struct {
	I    int
	Next *box
}

func numbers2() (int, int)            { return 7, 1 }
func numberAndBox(x *box) (int, *box) { return 5, x }
func partAndWhole() (int, item)       { return 4, item{N: 6} }
func wholeAndPart() (item, int)       { return item{N: 6}, 4 }
func numberAndItem(n int) (int, item) { return n, item{n, "two"} }

func targets(s *conform.State, b *web.Browser, e web.Event) {
	list := []int{0, 0, 0}
	i := 2
	list[i], i = numbers2()
	s.Int(append(list, i)...)
	i, list[i] = 2, 8
	s.Int(append(list, i)...)
	list[i], i, list[i-1] = 7, 0, 9
	s.Int(append(list, i)...)

	other := &box{I: 1}
	p := &box{I: 2}
	first := p
	p.I, p = numberAndBox(other)
	s.Int(first.I, other.I, p.I)
	p = &box{I: 1, Next: &box{I: 2}}
	old, q := p.Next, &box{I: 3}
	p.Next, p.Next.I = q, 9
	s.Int(old.I, q.I)
	p, i = &box{I: 4}, 3
	p.I, p = 8, &box{I: 1}
	s.Int(p.I)

	v := box{I: 1}
	v.I, list[v.I] = 2, 17
	s.Int(append(list, v.I)...)
	v, v.I = box{I: 5}, 9
	s.Int(v.I)
	x := item{N: 1}
	x.N, x = partAndWhole()
	s.Int(x.N)
	x, x.N = wholeAndPart()
	s.Int(x.N)
	x, i = item{x.N + 1, x.S + "t"}, x.N
	s.Int(x.N, i)
	s.Text(x.S)

	// Of the variables on the left of :=, some may be old.
	a := 5
	get := func() int { return a }
	a, c := 1, get()
	s.Int(a, c)
	at := &x
	x, d := item{N: 4}, at.N
	s.Int(x.N, d)

	var order string
	say := func(name string, n int) int { order += name; return n }
	both := func(name string) (int, int) { order += name; return 1, 2 }
	list[say("a", 1)], i = say("b", 2), say("c", 3)
	s.Int(append(list, i)...)
	list[say("d", 1)] = say("e", 4)
	list[say("f", 2)], i = both("g")
	s.Int(append(list, i)...)
	s.Text(order)

	items := []item{{1, "a"}, {2, "b"}}
	items[0], items[1] = items[1], items[0]
	s.Text(items[0].S + items[1].S)
	n := 0
	n, items[n] = numberAndItem(1)
	_, items[n] = numberAndItem(5)
	s.Int(items[0].N, items[1].N, n)
	at = &items[0]
	_, *at = numberAndItem(8)
	s.Int(items[0].N)
	table := map[int]item{}
	n, table[n] = numberAndItem(9)
	s.Int(table[1].N, n)
	items[0], _ = table[1]
	items[0].N = 11
	s.Int(table[1].N)
	counts := map[string]int{}
	k := "a"
	k, counts[k] = "b", 3
	s.Int(counts["a"], counts["b"])
	grid := [3][2]int{}
	n = 1
	n, grid[n][n] = 2, 5
	grid[0], grid[1] = grid[1], grid[0]
	s.Int(grid[0][1], grid[1][1], grid[2][1])
}
