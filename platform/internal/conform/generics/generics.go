// Package generics is the part of the test page that uses generic code of another
// package, with types that this one doesn't know.
package generics

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/kit"
	odd "github.com/gav4you/go-web/platform/internal/conform/kit/odd.v3"
	"github.com/gav4you/go-web/platform/web"
)

type (
	cents  int32
	name   string
	person struct {
		Name name
		Age  uint8
		Tags []string
	}
	people []person
	// level reads itself from a text.
	level struct{ N, Read_ int }
	// temperature shows itself only through a pointer.
	temperature struct{ degrees float32 }
	// logged brings the methods of what is embedded in it.
	logged[T any] struct {
		kit.Stack[T]
		*kit.Queue[T]
		Log []string
	}
)

func (c cents) Show() string { return fmt.Sprintf("%d.%02d", c/100, c%100) }
func (p person) Show() string {
	p.Tags = append(p.Tags, "shown")
	return string(p.Name) + strconv.Itoa(len(p.Tags))
}
func (p person) Equal(q person) bool { return p.Name == q.Name }
func (t *temperature) Show() string  { t.degrees++; return fmt.Sprint(t.degrees) }
func (l *level) Read(text string) error {
	l.Read_++
	n, err := strconv.Atoi(text)
	if err != nil {
		return fmt.Errorf("level %w", err)
	}
	l.N = n
	return nil
}

// Push hides that of the stack.
func (l *logged[T]) Push(x ...T) {
	l.Log = append(l.Log, fmt.Sprintf("push %v", x))
	l.Stack.Push(x...)
}

func family() people {
	return people{{"Ann", 41, nil}, {"Bob", 7, []string{"small"}}, {"Cy", 41, []string{"a", "b"}}, {"Di", 255, nil}}
}

// Lists works with the functions for lists.
func Lists(s *conform.State, b *web.Browser, e web.Event) {
	all := family()
	ages := kit.Map(all, func(p person) uint8 { return p.Age })
	s.Keep(ages, kit.Sum(ages...), kit.Average(ages...), kit.Sum(kit.Map(ages, kit.Whole[int, uint8])...), kit.Sum[int8](100, 100), kit.Sum(.1, .2), kit.Sum[float32](.1, .2), kit.Sum[cents]())
	old := kit.Filter(all, func(p person) bool { return p.Age > 40 })
	old[0].Tags = append(old[0].Tags, "old")
	old[1].Tags[0] = "changed"
	s.Keep(old, all, kit.Filter(old, func(person) bool { return false }))
	s.Text(kit.Reduce(all, "names", func(text string, p person) string { return text + " " + string(p.Name) }))
	s.Int(kit.Reduce(ages, 0, func(n int, a uint8) int { return n*2 + int(a) }))
	s.Keep(kit.Scale([]int8{1, 50, 100}, 3), kit.Scale(kit.Scale([]cents{5}, 1<<30), 2), kit.Scale([]float32{.1}, .1))
	s.Keep(kit.Largest(3, 9, 2))
	s.Keep(kit.Largest[name]())
	s.Keep(kit.Largest("b", "é", "a"))
	s.Keep(kit.Clamp(5, 7, 9), kit.Clamp("m", "a", "k"), kit.Clamp(2.5, -1, 1), kit.Clamp[int8](-7, -128, 127))
	s.Keep(kit.Sort(family(), func(p person) uint8 { return p.Age }), kit.Sort([]string{"b", "a", "é", "B"}, strings.ToLower))
	s.Int(kit.Index([]string{"a", "b"}, "b"), kit.Index([]any{1, "1", 1.0}, any(1.0)), kit.Index([]conform.Point{{X: 1}, {Y: 1}}, conform.Point{Y: 1}), kit.Index([]error{errors.New("a")}, errors.New("a")), kit.Index([]*person{&all[0], &all[1]}, &all[1]))
	s.Keep(kit.Zip([]int{1, 2, 3}, all[1:3]), kit.Zip[int, any](nil, nil), kit.MakePair(cents(5), all).Swap())
	s.Int(kit.Length("né"), kit.Length([]byte("né")), kit.Length([]rune("né")), kit.Length([3]int{}), kit.Length(map[string]int{"a": 1}))
	asked := 0
	s.Int(kit.Size(func() [3]int { asked++; return [3]int{} }))
	s.Int(asked)
	s.Int(kit.Bytes("hallo né"), kit.Bytes([]byte{1, 2, 125}), kit.Bytes(name("x")))
	s.Keep(kit.Whole[uint8](200.9), kit.Whole[int8](200), kit.Whole[float32](1<<24+1), kit.Whole[uint64](-1), kit.Whole[int](-2.9), kit.Whole[cents](int64(1<<40+5)))
	s.Bool(kit.Even(10), kit.Odd(uint8(7)), kit.Even(2.5-.5), kit.Find(all, person{Name: "Cy"}) == 2, kit.Find(all, person{}) < 0)
	twice, more := kit.Times(2), kit.Times[uint8](7)
	s.Keep(twice(5), twice(5), more(3), more(3), more(3), more(3))
}

// Stores keeps things in the types of the other package.
func Stores(s *conform.State, b *web.Browser, e web.Event) {
	set, more := kit.SetOf("a", "b", "c"), kit.SetOf("c", "d", "a")
	s.Keep(kit.Keys(set.Common(more)), len(set), set.Has("d"), kit.SetOf[bool]().Has(false), kit.Keys(kit.By[int]{"z": 1, "y": 2}))
	s.Keep(kit.Group(family(), func(p person) int { return int(p.Age) }), kit.Group([]int{1, 2, 3, 4, 5}, func(n int) bool { return n%2 == 0 }))

	half := func(n int) kit.Maybe[string] {
		if n%2 != 0 {
			return kit.None[string]()
		}
		return kit.Some("half " + strconv.Itoa(n/2))
	}
	s.Text(kit.Then(kit.Some(8), half).Or("none"), kit.Then(kit.Some(7), half).Or("none"), kit.Then(kit.None[int](), half).Or("nothing"))
	s.Keep(kit.Some(family()[1]), kit.None[*person](), kit.Must(strconv.Atoi("12")))

	var lines kit.Lines
	lines.Push("a", "b")
	x, ok := lines.Pop()
	s.Keep(x, ok, lines.Len(), lines)
	lines.Pop()
	x, ok = lines.Pop()
	s.Keep(x, ok)
	points := kit.Stack[conform.Point]{}
	points.Push(conform.Point{X: 1, Y: 2})
	copied := points
	top, _ := points.Pop()
	top.X++
	s.Keep(top, points, copied)

	q := kit.Queue[[2]int]{}
	for i := range 6 {
		q.Put([2]int{i, i * i})
	}
	ring := q.All()
	ring[0][0] = 100
	s.Keep(q.Take(), q, ring)

	h := kit.Heap[person]{Less: func(a, b person) bool { return a.Age < b.Age || a.Age == b.Age && a.Name > b.Name }}
	for _, p := range family() {
		h.Push(p)
	}
	s.Keep(h.Pop(), h.Pop(), h.Pop(), h.Pop())
	numbers := kit.Heap[int]{Less: func(a, b int) bool { return a < b }}
	for i := range 40 {
		numbers.Push(i * 7919 % 41)
	}
	for range 40 {
		s.Int(numbers.Pop())
	}

	var tree kit.Tree[string, int]
	for i, word := range strings.Fields("the quick brown fox jumps over the lazy dog") {
		tree.Set(word, i)
	}
	tree.Walk(func(k string, v int) bool { s.Text(k); s.Int(v); return k != "over" })
	s.Keep(tree)

	var forgotten []string
	made := 0
	c := kit.NewCache[string, *conform.Point](2)
	c.Forgets = func(k string, p *conform.Point) { forgotten = append(forgotten, k+p.String()) }
	for _, k := range strings.Split("a b a c a b", " ") {
		p := c.Get(k, func(k string) *conform.Point { made++; return &conform.Point{X: made, Y: len(k)} })
		p.X += 10
		s.Text(k + p.String())
	}
	s.Keep(forgotten, made)

	var topic kit.Topic[kit.Pair[string, int]]
	heard := 0
	stop := topic.Listen(func(p kit.Pair[string, int]) { heard += p.Second })
	topic.Listen(func(p kit.Pair[string, int]) { p.Second = 100; s.Text(p.First) })
	s.Int(topic.Tell(kit.MakePair("one", 1)), topic.Tell(kit.MakePair("two", 2)), heard)
	stop()
	s.Int(topic.Tell(kit.Pair[string, int]{First: "three", Second: 3}), heard)

	l := logged[cents]{Queue: new(kit.Queue[cents])}
	l.Push(1, 2)
	l.Put(3)
	l.Stack.Push(4)
	var pusher interface{ Push(...cents) } = &l
	pusher.Push(5)
	s.Keep(l.Log, l.Len(), l.Stack, l.Take(), l.All())
}

// Rules is about methods, constraints and types.
func Rules(s *conform.State, b *web.Browser, e web.Event) {
	all := family()
	s.Text(kit.Join([]cents{5, 1999, -250}, ", "), kit.Join(all, "+"), kit.Join([]*temperature{{1.5}, {-1}}, " "), kit.Join([]kit.Shower{cents(7), all[1]}, "|"))
	levels, err := kit.ReadAll[level]("1", "22", "x", "4")
	s.Keep(levels, err.Error(), errors.Is(err, strconv.ErrSyntax))
	s.Text(kit.Kind[int](), kit.Kind[int64](), kit.Kind[string](), kit.Kind[error](), kit.Kind[cents](), kit.Kind[temperature](), kit.Kind[*temperature](), kit.Kind[any](), kit.Kind[func() int](), kit.Kind[person](), kit.Kind[[]int]())
	s.Text(kit.Count(1), kit.Count(int8(1)), kit.Count("a"), kit.Count(person{}), kit.Count(2))
	s.Keep(kit.Keys(kit.Counter), kit.Shows[temperature](), kit.Shows[person](), kit.Shows[level]())

	short := kit.Rule[string](func(t string) (string, bool) { return strings.TrimSpace(t), len(t) < 9 })
	loud := short.All(func(t string) (string, bool) { return strings.ToUpper(t), t != "" })
	for _, t := range []string{" a ", "too long for this", "  "} {
		x, ok := loud(t)
		s.Text(x)
		s.Bool(ok)
	}
	g := kit.Grid[name]{{"a", "b"}, {"c", "d"}}
	turned := g.Turn().Turn()
	s.Keep(g, turned, g.Turn() == turned.Turn().Turn().Turn(), g.Turn().Turn().Turn().Turn() == g)

	// The same type from two places, and two that only look the same.
	type own struct{ N int }
	var boxes []any
	boxes = append(boxes, kit.Some(own{1}), kit.Some(own{1}), local(), kit.Some(1), kit.Some[any](1), kit.Some(int8(1)), kit.Some(cents(1)), kit.Some(struct{ N int }{1}))
	for i, a := range boxes {
		for _, b := range boxes[:i] {
			s.Bool(a == b)
		}
		switch a.(type) {
		case kit.Maybe[own]:
			s.Int(1)
		case kit.Maybe[int], kit.Maybe[int8]:
			s.Int(2)
		case kit.Maybe[any]:
			s.Int(3)
		case fmt.Stringer:
			s.Int(4)
		}
		_, ok := a.(interface{ Or(int) int })
		s.Bool(ok)
	}
	s.Keep(boxes...)
}

func local() any {
	type own struct{ N int }
	return kit.Some(own{1})
}

// These have the names of their own type parameters.
func same[same any](x same) same { return x }

type holder[E any] struct{ v E }

func (h holder[get]) get() get { return h.v }

// Names prints types with names that need care.
func Names(s *conform.State, b *web.Browser, e web.Event) {
	s.Text(same("a"), holder[string]{"b"}.get(), fmt.Sprintf("%T %T", same(holder[any]{}), same[error]))
	for _, x := range odd.Values() {
		s.Text(fmt.Sprintf("%T", x), fmt.Sprintf("%#v", x), fmt.Sprint(x))
		s.Keep(x)
	}
}

// Chosen is an action for any type.
func Chosen[T any](s *conform.State, b *web.Browser, e web.Event) {
	s.Text(kit.Kind[T](), fmt.Sprintf("%T", *new(T)))
	s.Keep(kit.Some(*new(T)))
}
