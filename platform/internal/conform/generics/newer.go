//go:build go1.27

package generics

import (
	"fmt"
	"strconv"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/kit"
	"github.com/gav4you/go-web/platform/web"
)

// Since Go 1.27, methods can have type parameters of their own.
type list[T any] []T

func (l list[T]) to[U any](f func(T) U) list[U] { return kit.Map(l, f) }

func (l list[T]) fold[A any](a A, f func(A, T) A) A { return kit.Reduce(l, a, f) }

type box struct{ N int }

func (b box) keep[T any](x T) kit.Pair[box, T] { b.N++; return kit.MakePair(b, x) }

func (b *box) set[T kit.Number](n T) T {
	old := b.N
	b.N = int(n)
	return T(old)
}

// String has the name that fmt looks for, but it can't be the method of an interface.
func (b box) String[T any](x T) string { return "never" }

type (
	inner struct{ name, color string }
	place struct {
		inner
		X, Y int
	}
	route struct {
		place
		*box
		From, To place
		kit.Pair[string, int]
	}
	joiner func(...string) string
)

func say(s *conform.State, text string) string { s.Text(text); return text }

// Newer uses what is new in the language.
func Newer(s *conform.State, b *web.Browser, e web.Event) {
	l := list[int]{1, 2, 3}
	s.Keep(l.to(strconv.Itoa), l.to[float64](func(n int) float64 { return float64(n) / 2 }).to(func(x float64) bool { return x > 1 }))
	s.Text(l.fold("", func(a string, n int) string { return a + strconv.Itoa(n) }))
	b1 := box{1}
	s.Keep(b1.keep("a"), b1.keep[any](nil), b1.keep(b1), b1.set(300.5), b1.set[int8](-1), b1)
	keep, set := b1.keep[int], (*box).set[uint8]
	b1.N = 7
	s.Keep(keep(5), set(&b1, 9), b1, box.keep[string](b1, "b"))
	r := route{box: &b1, name: "r"}
	s.Keep(r.keep(1), r.set(2), b1)
	s.Text(fmt.Sprint(b1, r.place), fmt.Sprintf("%T", b1.keep(l)))
	_, ok := any(b1).(fmt.Stringer)
	s.Bool(ok)

	// A key in a literal can name a field of what is embedded.
	s.Keep(place{name: "a", Y: 5}, route{color: "red", To: place{X: 1, color: "blue"}, First: "f"})
	s.Keep(route{From: place{color: say(s, "one"), X: 4}, Second: len(say(s, "two")), name: say(s, "three"), Y: len(s.Texts)})
	s.Keep([]place{{X: 1}, {name: "b"}}, map[string]*place{"k": {color: "c"}}["k"])

	// The types of a function follow from where it goes. With the name of a package in
	// front, Go's own compiler crashes in some of these places.
	var sum joiner = kit.Sum0
	fs := []func(...int) int{add, add[int]}
	fs[0] = kit.Sum0
	s.Keep(sum("a", "b"), fs[0](1, 2), fs[1](3, 4), chosen()(1.5, 2), struct{ f func(...cents) cents }{add}.f(5, 6))
}

func add[T kit.Number](list ...T) T { return -kit.Sum(list...) }

func chosen() func(...float32) float32 { return kit.Sum }
