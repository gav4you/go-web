package page

import (
	"encoding/json"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// How much room append makes shows when a slice is extended twice: with room,
// both results share it, and the second value replaces the first. The slices
// here are too large for Go's compiler to keep them in the function itself,
// where it can choose other steps.
type large struct {
	A int
	B string
	C []int
}

func room(s *conform.State, b *web.Browser, e web.Event) {
	note := func(same bool) string {
		if same {
			return "1"
		}
		return "0"
	}
	shared := ""
	for n := 33; n < 900; n += 1 + n/9 {
		a := append([]int(nil), make([]int, n)...)
		x, y := append(a, 1), append(a, 2)
		shared += note(x[n] == y[n])
		c := append([]string(nil), make([]string, n)...)
		v, w := append(c, "1"), append(c, "2")
		shared += note(v[n] == w[n])
		v[0] = "z"
		shared += note(c[0] == "z")
		d := append([]large(nil), make([]large, n)...)
		p, q := append(d, large{A: 1}), append(d, large{A: 2})
		p[0].A = 7
		shared += note(p[n].A == q[n].A) + note(d[0].A == 7)
		t := []byte(strings.Repeat("a", n))
		g, h := append(t, 'x'), append(t, 'y')
		shared += note(g[n] == h[n])
		r := []rune(strings.Repeat("a", n))
		i, j := append(r, 'x'), append(r, 'y')
		shared += note(i[n] == j[n])
	}
	s.Text(shared)

	// There is no room behind a list that is made from a constant.
	const long = "a text of more than 32 letters, and so one"
	t, r, l := []byte(long), []rune(long+"é"), []byte(string(raw))
	x, y := append(t, 'x'), append(t, 'y')
	i, j := append(r, 'x'), append(r, 'y')
	g, h := append(raw, 'x'), append(raw, 'y')
	v, w := append(l, 'x'), append(l, 'y')
	s.Bool(x[len(t)] == y[len(t)], i[len(r)] == j[len(r)], g[len(raw)] == h[len(raw)], v[len(l)] == w[len(l)])

	shared = ""
	var bytes []uint8
	var words []string
	var items []item
	for n := range 900 {
		bytes = append(bytes, uint8(n))
		words = append(words, "a")
		items = append(items, item{N: n})
		if n > 32 && n%13 == 0 {
			x, y := append(bytes, 1), append(bytes, 2)
			v, w := append(words, "1"), append(words, "2")
			p, q := append(items, item{N: 1}), append(items, item{N: 2})
			shared += note(x[n+1] == y[n+1]) + note(v[n+1] == w[n+1]) + note(p[n+1].N == q[n+1].N)
		}
	}
	s.Text(shared)

	shared = ""
	for n := 33; n < 70; n += 3 {
		var l struct {
			A []int
			C []item
		}
		text := `{"A":[1` + strings.Repeat(",1", n-1) + `],"C":[{"N":1}` + strings.Repeat(`,{"N":1}`, n-1) + `]}`
		s.Bool(json.Unmarshal([]byte(text), &l) == nil)
		x, y := append(l.A, 2), append(l.A, 3)
		v, w := append(l.C, item{N: 2}), append(l.C, item{N: 3})
		out, _ := json.Marshal(l.A)
		p, q := append(out, 'x'), append(out, 'y')
		shared += note(x[n] == y[n]) + note(v[n].N == w[n].N) + note(p[len(out)] == q[len(out)])
	}
	s.Text(shared)

	// The usual ways to use it don't depend on the room.
	list := []int{1, 2, 3, 4, 5}
	list = append(list[:1], list[2:]...)
	s.Int(list...)
	list = append(list, list...)
	s.Int(list...)
	parts := [][]int{{1, 2}, {3}}
	other := append([][]int(nil), parts...)
	other[0][0] = 9
	other[1] = nil
	s.Int(parts[0][0], len(parts[1]))
	target := make([]item, 2)
	copy(target, []item{{N: 1}, {N: 2}, {N: 3}})
	same := target
	same[0].N = 5
	s.Int(target[0].N, len(target))
}

func empties(s *conform.State, b *web.Browser, e web.Event) {
	var list []int
	list = append(list, []int{}...)
	s.Bool(list == nil, list[:] == nil, list[0:0] == nil)
	list = append([]int{}, list...)
	s.Bool(list == nil, list[:] == nil)
	var bytes []byte
	bytes = append(bytes, "abc"...)
	s.Text(string(bytes))
	s.Int(copy(bytes, "xy"))
	bytes = append(bytes[:1], bytes[2:]...)
	s.Text(string(bytes))
	s.Bool([]byte(nil) == nil, []byte("") == nil, []rune("") == nil)
	s.Bool(strings.Split("", ",") == nil, strings.Split("", "") == nil, strings.Fields("") == nil)

	var none [0]item
	same := none
	s.Bool(same == none)
	s.Int(len(none))
	for range none {
		s.Int(1)
	}
	type nothing struct{}
	marks := append([]nothing{{}, {}}, nothing{})
	s.Int(len(marks))
	set := map[string]nothing{"a": {}}
	_, in := set["a"]
	_, out := set["b"]
	mark := marks[0]
	same2 := mark
	s.Bool(in, out, nothing{} == nothing{}, mark == same2)

	three := func() [3]int { s.Text("three"); return [3]int{1, 2, 3} }
	s.Int(len(three()))
	for i := range three() {
		s.Int(i)
	}

	x, y, n, u := 1.5, 2.0, 5, uint8(3)
	s.Float(- -x, y - -x, -(-x - y), +x)
	s.Int(- -n, n - -n, ^^n, -(-7), int(-u), int(^u))
}
