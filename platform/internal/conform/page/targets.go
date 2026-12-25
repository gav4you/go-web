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
	updates(s)
}

// steps writes down what is called.
type steps struct{ text string }

func (o *steps) say(name string, n int) int { o.text += name; return n }

func (o *steps) name(text string) string { o.text += text; return text }

// updates changes places that are found once, although they are read and
// stored.
func updates(s *conform.State) {
	order := &steps{}
	list := []int{10, 20, 30, 40}
	list[order.say("a", 1)] += order.say("b", 5)
	list[order.say("c", 2)]++
	list[order.say("d", 1)+order.say("e", 2)] <<= order.say("f", 2)
	list[len(list)-4]--
	i := 7
	list[i%4] -= i
	list[i/4]++
	list[-i+8] *= 3
	s.Int(list...)

	counts := map[string]int{}
	for _, word := range []string{"b", "a", "b"} {
		counts[order.name(word)+"!"]++
		counts[word+word] += order.say("g", 2)
	}
	s.Int(counts["a!"], counts["b!"], counts["aa"], counts["bb"], len(counts))
	groups := map[int][]string{}
	texts := map[int]string{}
	for n := range 7 {
		groups[n%3] = append(groups[n%3], order.name("h"))
		texts[n%3] += "x"
	}
	s.Int(len(groups[0]), len(groups[1]), len(groups[2]))
	s.Text(texts[0], texts[1], texts[2])

	first, second := &box{I: 1}, &box{I: 2}
	first.Next = second
	pick := func(p *box) *box { return p.Next }
	pick(first).I += order.say("i", 10)
	pick(first).I++
	pick(first).Next = &box{I: 5}
	pick(first).Next.I *= 7
	s.Int(first.I, second.I, second.Next.I)
	grid := [][]float64{{1, 2}, {3, 4}}
	small := [2][3]int8{{100, 1, 2}, {3, 4, 5}}
	for i := range 4 {
		grid[i/2][i%2] += 0.5
		grid[(i+1)%2][i/2] /= 2
		small[i%2][i/2] += 60
		small[1-i%2][2]++
	}
	s.Float(grid[0][0], grid[0][1], grid[1][0], grid[1][1])
	for _, row := range small {
		for _, x := range row {
			s.Int(int(x))
		}
	}
	items := map[string]*item{"a": {N: 1, S: "s"}}
	items[order.name("a")].N += 2
	items[order.name("a")].S += order.name("t")
	s.Int(items["a"].N)
	s.Text(items["a"].S)
	deep := map[string]map[int]int{"x": {}}
	for i := 0; i < 5; deep[order.name("x")][i%2] += i {
		i++
	}
	for i := 0; i < 5; list[order.say("j", i)%4]++ {
		i++
	}
	s.Int(deep["x"][0], deep["x"][1])
	s.Int(list...)
	s.Text(order.text)
}
