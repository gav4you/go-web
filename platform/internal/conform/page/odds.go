package page

import (
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Forms that are rare, but allowed.
type gaps struct {
	A int
	_ int
	B string
	_ [2]int
}

func (g gaps) sum(n int) int { return g.A + n }
func (g *gaps) set(n int)    { g.A = n }

func handOn() (int, int)                 { return numbers2() }
func handOnFunc() (func() int, int)      { return func() int { return 3 }, 4 }
func handOnError(n int) (x int, _ error) { return named(n) }

func odds(s *conform.State, b *web.Browser, e web.Event) {
	atOnce(s)
	sameLine(s)
	order := ""
	say := func(name string, n int) int { order += name; return n }

	// Literals run their calls in the order of the source.
	list := []int{2: say("a", 1), 0: say("b", 2), 4: 5}
	s.Int(list...)
	array := [...]int{3: say("c", 3), say("d", 4), 1: say("e", 5)}
	s.Int(array[1], array[3], array[4], len(array))
	// One call is enough, because it can change what the others read.
	at := 0
	count := func() int { at++; return at }
	s.Int([]int{2: count(), 0: at, 1: at + 1}...)
	array = [...]int{4: count(), 1: at, 2: 7}
	s.Int(array[1], array[2], array[4])
	points := []conform.Point{1: {X: count()}, 0: {Y: at}}
	s.Int(points[0].Y, points[1].X)
	inner := [][]int{1: {1: count(), 0: at}, 0: {at}}
	s.Int(inner[0][0], inner[1][0], inner[1][1])
	texts := [2]string{1: "x"}
	s.Text(texts[0], texts[1])
	p := conform.Point{Y: say("f", 6), X: say("g", 7)}
	s.Int(p.X, p.Y)
	table := map[string]int{"z": say("h", 8), "a": say("i", 9)}
	s.Int(table["z"], table["a"])
	s.Text(order)
	g := gaps{1, 2, "b", [2]int{3, 4}}
	s.Int(g.A, g.sum(1))
	s.Text(g.B)
	h := gaps{B: "c"}
	s.Bool(g == h, h == gaps{B: "c"}, gaps{1, 9, "b", [2]int{}} == g)
	// A function in a comparison that changes a place which it also reads.
	s.Bool(func() conform.Point {
		points[0].X = 3*points[0].X + 5
		points[0].Y = 2 * points[0].Y
		return points[0]
	}() == conform.Point{X: say("", 5), Y: 2 * at})
	s.Int(points[0].X, points[0].Y)
	s.Bool(len(func() string { // only whether there is a letter
		points[0].X = 3*points[0].X + 5
		return strings.Repeat("a", points[0].X%2)
	}()) == 0)
	s.Int(points[0].X)
	_ = gaps{A: 1}
	_ = [3]int{}
	_, _ = 5, say("j", 1)
	var _ = say("k", 1)
	var _ int
	var _, n = 1, 2
	const c = 'z'
	var zero [20]int
	s.Int(n, len([12]string{}), zero[19], [20]int{}[3])
	s.Int(n<<(1+0i), n<<2.0, n>>(1+0i)) // a whole number in any form
	for i, c := range [3]rune{'a', c} {
		s.Int(i, int(c))
	}

	// Go doesn't look at an array when only its length matters.
	var nowhere *struct {
		List [3]int
		Next *struct{ Grid [2][4]int }
	}
	for i := range nowhere.List {
		s.Int(i)
	}
	for range nowhere.Next.Grid {
		s.Int(len(nowhere.List), len(nowhere.Next.Grid[1]))
	}
	for i := range nowhere.Next.Grid[len("ab")-1] {
		s.Int(i)
	}
	next := func() int { order += "l"; return 1 }
	for i := range [2][3]int{}[next()] {
		s.Int(i)
	}
	s.Int(len(order))

	// switch
	switch {
	default:
		s.Text("only")
	}
	switch {
	}
	switch n {
	}
	switch {
	default:
		s.Text("wrong")
	case n == 5, n == 2, say("l", 1) == 1:
		s.Text("list")
	}
	switch {
	case n > 5, n == 2:
		s.Text("chain")
	case n == 2:
		s.Text("wrong")
	}
	switch {
	case n == 2:
		for i := range 5 {
			if i == 2 {
				break // leaves the loop
			}
			s.Int(i)
		}
		s.Text("on")
		if n == 2 {
			break // leaves the switch
		}
		s.Text("wrong")
	}
	switch m := say("m", 3); {
	case m == 3:
		s.Text("start")
		fallthrough
	case m == 4:
		s.Text("through")
	}
pick:
	switch n {
	case 2:
		for i := 0; ; i++ {
			if i == 3 {
				break pick
			}
			s.Int(i)
		}
	}
outer:
	for i := 0; i < 3; i++ {
		for j := 0; ; j++ {
			switch {
			case j == 2:
				continue outer
			case i == 2:
				break outer
			}
			s.Int(i*10 + j)
		}
	}
_: // a label that nothing can jump to
	for i, _ := 0, 1; i < 2; i++ {
		s.Int(i)
	}
	for i := 0; i < 3; say("n", i) {
		i++
	}
	s.Text(order)

	// Values that are functions.
	fs := []func(int) int{func(x int) int { return x + 1 }, g.sum}
	g.A = 50
	s.Int(fs[0](1), fs[1](1))
	sum := gaps.sum
	set := (*gaps).set
	set(&g, 9)
	s.Int(sum(g, 1), gaps.sum(g, 2), (gaps).sum(h, 3))
	named := map[string]func() string{"a": func() string { return "b" }}
	s.Text(named["a"]())
	s.Int(func(n int) int { return n * 2 }(4))
	func() { s.Text("called") }()
	upper := strings.ToUpper
	s.Text(upper("x"))
	x, y := handOn()
	s.Int(x, y)
	f, y := handOnFunc()
	s.Int(f(), y)
	x, err := handOnError(-1)
	s.Int(x)
	s.Bool(err != nil, nil != err, err == nil, nil == f, f != nil)

	// Pointers in brackets, and variables of other packages.
	q := &g
	(*q).A += 5
	(*q).A++
	(*q).A, x = 30, (*q).A
	s.Int(g.A, x)
	conform.Level, x = 40, conform.Level
	x, conform.Level = conform.Level, x
	s.Int(x)
	s.Bool("a" < "b", 5 > n, 2 == n, 1.5 < float64(n))
	for _, r := range "aé😀" {
		s.Int(int(r))
	}
	for range "aé" {
		s.Int(1)
	}
	s.Text(string(rune(n+64)), string(c), string(rune('ä')))
	if w := conform.Limits; len(w) == 2 {
		s.Int(w[0])
	} else if v := 5; v > n {
		s.Int(v)
	}
}

// constants has groups of constants inside of functions, where a line without a value
// repeats the one before it.
func constants(s *conform.State) {
	const (
		small = 1 << iota
		middle
		large
	)
	var later func(int) int
	add := func(n int) int {
		const (
			a, b = iota + 5, "x"
			_, _
			c, d
		)
		return n + a + c + len(b+d)
	}
	s.Int(small, middle, large, add(small+middle+large))
	s.Bool(later == nil)
	later = add
	s.Int(later(middle))
}

// atOnce uses values in the expression that makes them.
func atOnce(s *conform.State) {
	constants(s)
	_, ok := map[string]bool{}["x"]
	s.Bool(ok, map[string]int{} == nil, make(map[string]int) != nil, (*conform.Point)(nil) == nil, *&conform.Point{X: 1} == conform.Point{X: 1})
	s.Int(len(map[string]int{}), len(make(map[string]int)), len(map[string]int(nil)), map[string]int{}["a"], map[string]int{"a": 1}["a"])
	s.Int(len([]int{}), len([]int(nil)), len([2]int{}), len(make([]int, 3)[1:]), len(append([]int{}, 1, 2)), copy([]int{1, 2, 3}, []int{4, 5}))
	s.Int([]int{1, 2}[1], [3]int{}[1], conform.Point{X: 1, Y: 2}.Y, (&conform.Point{X: 3}).X)
	s.Int(func() int { return 4 }())
	s.Int([]conform.Point{{X: 5}}[0].X, [2]conform.Point{{}, {X: 6}}[1].X, map[string]conform.Point{"a": {X: 7}}["a"].X, map[string]*conform.Point{"a": {X: 8}}["a"].X)
	s.Int(int([]byte("abc")[1]), int("abc"[2]), len("abc"[1:]))
	s.Text(string([]byte{65, 66}), "abc"[1:2], strings.Join([]string{"a", "b"}, "-"), strings.Split("c d", " ")[1])
	clear(map[string]int{})
	delete(map[string]int{}, "a")
	for k := range map[string]int{} {
		s.Text(k)
	}
	for k, v := range map[string]int{"z": 9} {
		s.Text(k)
		s.Int(v)
	}
}
