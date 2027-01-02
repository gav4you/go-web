package generics

import (
	"errors"
	"fmt"
	"iter"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/kit"
	"github.com/gav4you/go-web/platform/web"
)

// Sequences goes over functions of another package.
func Sequences(s *conform.State, b *web.Browser, e web.Event) {
	even := func(n int) bool { return n%2 == 0 }
	for n := range kit.First(10, kit.Fibonacci) {
		s.Int(n)
	}
	s.Keep(kit.Listed(kit.First(5, kit.Where(kit.Fibonacci, even))), kit.Listed(kit.Turned(kit.Upto[cents](4), cents.Show)), kit.Listed(kit.Upto[float32](2.5)))
	s.Keep(kit.Listed(kit.Joined(kit.Upto[uint8](2), kit.Each[uint8](), kit.Each[uint8](7, 8))), kit.Listed(kit.First(0, kit.Upto(3))))
	s.Text(kit.Folded(kit.Upto(5), "", func(text string, n int) string { return text + strconv.Itoa(n) }))
	at, x, ok := kit.Search(kit.Fibonacci, func(n int) bool { return n > 1000 })
	s.Keep(at, x, ok)
	where, who, ok := kit.Search(kit.Each(family()...), func(p person) bool { return p.Age == 0 })
	s.Keep(where, who, ok)
	for word, n := range kit.Runs(kit.Each("a", "a", "b", "a", "c", "c", "c")) {
		if word == "c" && n == 3 {
			break
		}
		s.Text(word + strconv.Itoa(n))
	}
	for p := range kit.Pairs(kit.Beside(family(), kit.Fibonacci)) {
		p.First.Age++
		p.Second *= 100
		s.Keep(p)
	}

	var stack kit.Stack[string]
	stack.Push("a", "b", "c")
	for i, text := range stack.Items() {
		if stack.Len() < 6 {
			stack.Push(text + strconv.Itoa(i))
		}
	}
	for text := range stack.Popped() {
		if s.Text(text); text == "b" {
			break
		}
	}
	s.Keep(stack)
	var tree kit.Tree[string, int]
	for i, word := range strings.Fields("the quick brown fox jumps over the lazy dog") {
		tree.Set(word, i)
	}
	for word, i := range tree.All() {
		switch {
		case i == 3:
			continue
		case word > "p":
			break
		default:
			s.Text(word)
			continue
		}
		s.Int(i)
		break
	}
	var chain kit.Chain[person]
	for _, p := range family() {
		chain.Add(p)
	}
	for l := range chain.Links {
		if l.Value.Age > 40 {
			l.Value.Age = 0
			chain.Remove(l)
		}
	}
	for l := range chain.Links {
		s.Keep(l.Value)
	}

	home := &kit.Folder{Name: "home", Files: []string{"a.txt"}, In: []*kit.Folder{
		{Name: "go", Files: []string{"go.mod", "main.go"}, In: []*kit.Folder{{Name: "web", Files: []string{"page.go"}}, {Name: "empty"}}},
		{Name: "docs", Files: []string{"b.txt"}},
	}}
	for path, f := range home.All() {
		s.Text(path, f.Name)
	}
	for path := range home.All() {
		if strings.HasSuffix(path, "main.go") {
			break
		}
		s.Text(path)
	}
	list := []int{1, 2, 3}
	for order := range kit.Orders(list) {
		s.Int(order...)
		if order[0] == 3 {
			break
		}
	}
	s.Int(list...)
}

// Exits leaves such loops in every way.
func Exits(s *conform.State, b *web.Browser, e web.Event) {
	board := [][]string{{"a", "b"}, {}, {"c", "d", "e"}}
	for _, word := range []string{"d", "x", "a", "e"} {
		at, ok := place2(board, word)
		s.Int(at.X, at.Y)
		s.Bool(ok)
		s.Text(triangle(len(board[2])+at.X, word))
	}
	for n := range 5 {
		x, err := divided(n)
		s.Int(x)
		s.Text(fmt.Sprint(err))
	}
	s.Keep(primes(30), sums(s, 6), kinds(1, "a", nil, 2.5, errors.New("stop"), 3))

	// Functions keep the variables of their round.
	var later []func() string
	for i, name := range kit.Numbered(kit.Each("x", "y", "z")) {
		if i == 2 {
			later = append(later, func() string { return "last " + name })
			break
		}
		later = append(later, func() string { i += 10; name += "!"; return name + strconv.Itoa(i) })
	}
	for _, f := range later {
		s.Text(f(), f())
	}

	// These variables are there before and after the loop.
	var i int
	var word string
	for i, word = range kit.Numbered(kit.Each("p", "q", "r")) {
		if word == "q" {
			break
		}
	}
	s.Int(i)
	s.Text(word)
	var any1 any
	for any1 = range kit.Upto[cents](3) {
	}
	var shower kit.Shower
	for _, shower = range family() {
	}
	list, places := make([]int, 5), map[string]conform.Point{}
	for i, list[i] = range []int{5, 6, 7} {
	}
	for i, list[i+1] = range kit.Numbered(kit.Each(8, 9)) {
	}
	var p conform.Point
	for p.X = range 4 {
		for p.Y = range p.X {
			places[strconv.Itoa(p.X)] = p
		}
	}
	s.Keep(any1, shower, i, list, places, p)
	for places["key"], list[0] = range kit.Beside([]conform.Point{{X: 7}, {Y: 7}}, kit.Fibonacci) {
		s.Keep(places["key"], list[0])
	}
}

func rows[T any](board [][]T) iter.Seq2[int, iter.Seq2[int, T]] {
	return func(yield func(int, iter.Seq2[int, T]) bool) {
		for y, row := range board {
			if !yield(y, kit.Numbered(kit.Each(row...))) {
				return
			}
		}
	}
}

func place2(board [][]string, word string) (at conform.Point, ok bool) {
	for y, row := range rows(board) {
		for x, w := range row {
			if at.X, at.Y = x, y; w == word {
				return at, true
			}
		}
	}
	return
}

func triangle(size int, mark string) string {
	var out string
rows:
	for y := range kit.Upto(size) {
		for x := range kit.Fibonacci {
			switch {
			case x > y:
				out += "/"
				continue rows
			case y == 4:
				break rows
			case x == 2:
				continue
			case len(out) > 20:
				return out + "..."
			}
			out += mark
		}
	}
	return out
}

func divided(n int) (sum int, err error) {
	for x := range kit.Each(12, 7, 3, 0) {
		if n == 0 {
			return sum, errors.New("nothing to divide by")
		}
		if x%n != 0 {
			err = fmt.Errorf("%d is left of %d", x%n, x)
			return
		}
		sum += x / n
	}
	return
}

func primes(n int) (list []int) {
next:
	for i := range kit.Upto(n) {
		if i < 2 {
			continue
		}
		for _, p := range list {
			if i%p == 0 {
				continue next
			}
		}
		list = append(list, i)
	}
	return list
}

// sums calls itself in the body of a loop.
func sums(s *conform.State, n int) int {
	total := 0
	for i := range kit.Upto(n) {
		if i%2 == 0 {
			total += sums(s, i)
			continue
		}
		s.Count++
		total += i
	}
	return total
}

func kinds(list ...any) (out []string) {
	for i, x := range kit.Numbered(kit.Each(list...)) {
		switch x := x.(type) {
		case nil:
			continue
		case int:
			if i > 3 {
				break
			}
			out = append(out, "number "+strconv.Itoa(x))
		case error:
			out = append(out, x.Error())
			return out
		default:
			out = append(out, fmt.Sprintf("%T", x))
		}
	}
	return nil
}
