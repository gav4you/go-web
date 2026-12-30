// Package stops holds code that must stop the page. Go panics in some of these
// cases. In the others Go goes on: with bytes that are not text, with a number
// that it doesn't promise, or with more nested calls than a browser has room for.
package stops

import (
	"container/heap"
	"encoding/json"
	"errors"
	"iter"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Panics counts the cases in which Go panics, too. They come first. In the last
// two of them, Go 1.26 goes on.
const Panics = 76

// Cases counts all cases.
const Cases = 87

// Stop runs the case with the number in s.Count.
func Stop(s *conform.State, b *web.Browser, e web.Event) {
	run(s, s.Count)
}

func run(s *conform.State, n int) {
	list := []int{1, 2, 3}
	zero := s.Count - n
	three := zero + 3
	switch n {
	case 1:
		s.Int(list[three])
	case 2:
		s.Int(list[zero-1])
	case 3:
		list[three] = 1
	case 4:
		s.Int(5 / zero)
	case 5:
		s.Int(5 % zero)
	case 6:
		s.Int(list[three-1 : zero]...)
	case 7:
		var m map[string]int
		m["x"] = 1
	case 8:
		var p *conform.Point
		s.Int(p.X)
	case 9:
		var err error
		s.Text(err.Error())
	case 10:
		panic("on purpose")
	case 11:
		panic(errors.New("an error"))
	case 12:
		s.Int(int("abc"[three]))
	case 13:
		s.Text("abc"[three+1:])
	case 14:
		var f func()
		f()
	case 15:
		s.Int(make([]int, zero-1)...)
	case 16:
		_ = list[three]
	case 17:
		var p *conform.Point
		_ = p.X
	case 18:
		s.Text(strings.Repeat("x", zero-1))
	case 19:
		var p *conform.Point
		q := *p
		s.Int(q.X)
	case 20:
		var p *conform.Point
		s.Bool(*p == conform.Point{})
	case 21:
		var p *conform.Point
		s.Int(p.Moved(1, 2).X)
	case 22:
		var p *conform.Point
		f := p.Moved
		s.Int(f(1, 2).X)
	case 23:
		s.Text("abc"[zero-1:])
	case 24:
		var p *conform.Point
		_ = *p
	case 25:
		var p *conform.Point
		q := &*p
		s.Bool(q == nil)
	case 26:
		var p *struct{}
		*p = struct{}{}
	case 27:
		var p *conform.Point
		s.Bool((*p).Missing())
	case 28:
		var p *conform.Point
		f := (*p).Missing
		s.Bool(f())
	case 29:
		var p *struct{ Rows [2][2]int }
		for i, x := range p.Rows[zero] {
			s.Int(i, x)
		}
	case 30:
		s.Int(at(list, three))
	case 31:
		s.Int(half(list, zero))
	case 32:
		s.Int(origin(nil).X)
	case 33:
		s.Int(
			three,
			list[three],
		)
	case 34:
		each(list, func(x int) {
			s.Int(6 / (x - 2))
		})
	case 35:
		s.Int(held(three).(int))
	case 36:
		s.Int(held(zero).(int))
	case 37:
		_ = held(three).(conform.Shape)
	case 38:
		var shape conform.Shape
		s.Int(shape.Area())
	case 39:
		var shape conform.Shape
		f := shape.Area
		s.Int(f())
	case 40:
		s.Bool(held(1) == held(1))
	case 41:
		var p *conform.Point
		var x interface{ String() string } = p
		s.Text(x.String())
	case 42:
		s.Int(frame{}.Area())
	case 43:
		panic(conform.Point{X: 1})
	case 44:
		s.Int(conform.Shape.Area(nil))
	case 45:
		switch held(1) {
		case 1, "one":
			s.Int(1)
		case held(1):
			s.Int(2)
		}
	case 46:
		area := frame{}.Area
		s.Int(area())
	case 47:
		s.Int(first(list[:zero]))
	case 48:
		(&pile[*conform.Point]{}).pop(func(p *conform.Point) { s.Int(p.X) })
	case 49:
		s.Int(asked[int](held(three)))
	case 50:
		s.Int(int(share[int8]{5, int8(zero)}.each()))
	case 51:
		for i := range upTo(5) {
			s.Int(6 / (i - 2))
		}
	case 52:
		for x := range careless {
			if x == 1 {
				break
			}
		}
	case 53:
		var next func(int) bool
		for x := range func(yield func(int) bool) { next = yield; yield(1) } {
			s.Int(x)
		}
		next(2)
	case 54:
		var none func(func() bool)
		for range none {
		}
	case 55:
		s.Text(corner(list))
	case 56:
		s.Int(leaves(zero))
	case 57:
		for i := range upTo(3) {
			for x := range upTo(3) {
				func() {
					for range upTo(1) {
						s.Int(1 / (3*i + x - 4))
					}
				}()
			}
		}
	case 58:
		s.Int((*rows[[2]int])(nil).size())
	case 59:
		s.Int((*rows[[2]int])(nil).rounds())
	case 60:
		var none *int
		s.Int(*none)
	case 61:
		at := &s.Held.Name
		s.Text(***at)
	case 62:
		s.Held.Row = &[3]int{1, 2, 3}
		s.Int(s.Held.Row[:three+1]...)
	case 63:
		s.Int(list[:1][: 2 : three+1]...)
	case 64:
		s.Int(list[zero-1:]...)
	case 65:
		last := &list[three]
		s.Int(*last)
	case 66:
		s.Int([4]int(list)[zero])
	case 67:
		_ = pair(*(*conform.Point)(nil))
	case 68:
		// Go's own packages call page code, and page code fails.
		sort.Slice(list, func(i, j int) bool { return list[three+i] < list[j] })
	case 69:
		heap.Pop(new(heights))
	case 70:
		s.Int(slices.Insert(list, three+1, 5)...)
	case 71:
		s.Int(closes(s, list, three))
	case 72:
		endsBadly(s, list, three)
	case 73:
		repeats(zero - 1)
	case 74:
		s.Int(replaces(s, list, three))
	case 75:
		// An element makes the list shorter that it belongs to.
		kids := make([]branch, 3)
		kids[0].Kids = kids
		s.Bool(json.Unmarshal([]byte(`{"Kids":[{"Kids":[{}]},{}]}`), &kids[0]) == nil)
	case 76:
		kids := make([]branch, 3)
		kids[0].Kids = kids
		s.Bool(json.Unmarshal([]byte(`{"Kids":[{"Kids":[]}]}`), &kids[0]) == nil)

	case 77:
		s.Text("é"[:1])
	case 78:
		s.Text(string([]byte{0xff}))
	case 79:
		s.Int(append(list[:0:0], 1, 2, 3, 4, 5)[:6]...)
	case 80:
		s.Int(int(1e300 * float64(three)))
	case 81:
		s.Int(int(int8(127.5 + float64(three))))
	case 82:
		s.Int(int(uint32(float64(zero) - 1)))
	case 83:
		s.Int(int(int16(float64(zero) / float64(zero))))
	case 84:
		s.Int(int(uint64(float64(zero) - 1)))
	case 85:
		s.Int(int(-3.1e18 * float64(three)))
	case 86:
		s.Bool(saved("é") == nil)
	case 87:
		s.Int(depth(1_000_000))
	}
}

type branch struct{ Kids []branch }

// heights is a heap.
type heights struct{ sort.IntSlice }

func (h heights) Less(i, j int) bool { return h.IntSlice[i] < h.IntSlice[j] }
func (h heights) Swap(i, j int)      { h.IntSlice[i], h.IntSlice[j] = h.IntSlice[j], h.IntSlice[i] }
func (h *heights) Push(x any)        { h.IntSlice = append(h.IntSlice, x.(int)) }
func (h *heights) Pop() any          { h.IntSlice = h.IntSlice[:len(h.IntSlice)-1]; return nil }

// frame has the methods of a shape that is missing.
type frame struct{ conform.Shape }

// held returns values that are easy to take for something else.
func held(n int) any {
	switch n {
	case 0:
		return nil
	case 1:
		return []int{1}
	}
	return "three"
}

// Safari forgets a function whose last step is a call. The next three show that
// the message names them all the same.

func at(list []int, i int) int { return list[i] }

func half(list []int, n int) int {
	return at(list, n) / n
}

func origin(p *conform.Point) conform.Point { return *p }

func each(list []int, f func(int)) {
	for _, x := range list {
		f(x)
	}
}

// Go's messages leave out the types of generic code.

func first[T any](list []T) T { return list[0] }

type pile[T any] struct{ items [2]T }

func (p *pile[T]) pop(f func(T)) {
	for _, x := range p.items {
		func() { f(x) }()
	}
}

func asked[T any](x any) T { return x.(T) }

type share[T ~int | ~int8] struct{ all, by T }

func (s share[T]) each() T { return s.all / s.by }

// Go knows how long an array is without looking at it, but not in generic code.

type rows[A ~[2]int] struct{ all A }

func (r *rows[A]) size() int { return len(r.all) }

func (r *rows[A]) rounds() (n int) {
	for range r.all {
		n++
	}
	return n
}

// pair has the fields of a point.
type pair conform.Point

func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}

// Functions with deferred calls. What fails in one of these fails where the function ends.

func closes(s *conform.State, list []int, n int) int {
	defer s.Text("closed")
	return list[n]
}

func endsBadly(s *conform.State, list []int, n int) {
	defer func() {
		s.Int(list[n])
	}()
	s.Int(n)
}

func repeats(n int) {
	defer strings.Repeat("a", n)
	defer func() { recover() }()
	strings.Repeat("b", n)
}

// replaces fails, and so does what it still has to do then. Go lists the calls of both.
func replaces(s *conform.State, list []int, n int) int {
	defer func() { s.Int(1 / len(list[n:])) }()
	defer func() { panic(failure(n)) }()
	return list[n]
}

// failure has a text that only counts when nobody recovers.
type failure int

func (f failure) Error() string { return "failure number " + strconv.Itoa(int(f)) }

// saved recovers. But nothing can go on when a browser can't do what Go does.
func saved(text string) (err any) {
	defer func() { err = recover() }()
	text = text[:1]
	return nil
}

// Loops over functions.

func upTo(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

// careless doesn't look at what yield returns.
func careless(yield func(int) bool) {
	yield(1)
	yield(2)
}

func corner(list []int) string {
	for i := range upTo(5) {
		for range upTo(1) {
			if i == 3 {
				return "abc"[:list[i]]
			}
		}
	}
	return ""
}

func leaves(zero int) int {
	for x := range func(yield func(int) bool) { yield(1); zero = 1 / zero } {
		return x
	}
	return 0
}
