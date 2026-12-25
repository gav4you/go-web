package page

import (
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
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
	order := ""
	say := func(name string, n int) int { order += name; return n }

	// Literals run their calls in the order of the source.
	list := []int{2: say("a", 1), 0: say("b", 2), 4: 5}
	s.Int(list...)
	array := [...]int{3: say("c", 3), say("d", 4), 1: say("e", 5)}
	s.Int(array[1], array[3], array[4], len(array))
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
	_ = gaps{A: 1}
	_ = [3]int{}
	_, _ = 5, say("j", 1)
	var _ = say("k", 1)
	var _ int
	var _, n = 1, 2
	const c = 'z'
	var zero [20]int
	s.Int(n, len([12]string{}), zero[19], [20]int{}[3])
	for i, c := range [3]rune{'a', c} {
		s.Int(i, int(c))
	}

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
