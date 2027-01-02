package values

import (
	"errors"
	"fmt"
	"strconv"
)

// Generic types, with methods.
type (
	Row[T any]    []T
	Two[A, B any] struct {
		First  A
		Second B
	}
	Maybe[T any] struct { // with fields that nobody else can use
		value T
		ok    bool
	}
	Chain[T any] struct {
		Value T
		Next  *Chain[T]
	}
	Index[K comparable, V any] map[K]V
	Change[T any]              func(T) T
	Fixed[T any]               [2]T
	Whole[T any]               struct { // has the methods of both
		Maybe[T]
		*Chain[T]
		N int
	}
	Getter[T any] interface{ Get() T }
	Holder[T any] interface {
		Getter[T]
		Set(T)
	}
	Name[T any] string // T is only in its type
)

func (r Row[T]) Get() T  { return r[len(r)-1] }
func (r Row[T]) Set(v T) { r[0] = v }
func (r Row[T]) Each(f func(T)) {
	for _, v := range r {
		f(v)
	}
}
func (t Two[A, B]) Swap() Two[B, A] { return Two[B, A]{t.Second, t.First} }
func (t *Two[A, B]) Put(a A, b B)   { t.First, t.Second = a, b }
func (t Two[A, B]) Get() A          { return t.First }
func Some1[T any](v T) Maybe[T]     { return Maybe[T]{v, true} }
func (m Maybe[T]) Get() T           { return m.value }
func (m *Maybe[T]) Set(v T)         { m.value, m.ok = v, true }
func (m Maybe[T]) Or(v T) T {
	if m.ok {
		return m.value
	}
	return v
}
func (c *Chain[T]) Add(v T) *Chain[T] { return &Chain[T]{v, c} }
func (c *Chain[T]) Len() int {
	if c == nil {
		return 0
	}
	return 1 + c.Next.Len()
}
func (m Index[K, V]) Put(k K, v V) Index[K, V] {
	if m == nil {
		m = Index[K, V]{}
	}
	m[k] = v
	return m
}
func (f Change[T]) Twice(v T) T      { return f(f(v)) }
func (f Fixed[T]) Get() T            { return f[0] }
func (f Fixed[T]) With(v T) Fixed[T] { f[1] = v; return f }
func (n Name[T]) Error() string      { return fmt.Sprintf("%s of %T", string(n), *new(T)) }

// Made has values of types that are made with T.
func Made[T any](v T) []any {
	type local struct {
		V T
		N int
	}
	type other[U any] struct{ A, B U }
	type again = local
	return []any{
		v, []T{v}, Row[T]{v, v}, Row[T](nil), [2]T{v, v}, Fixed[T]{v}, map[string]T{"a": v}, Index[string, T]{"a": v},
		Two[T, int]{v, 1}, Two[int, T]{1, v}, &Two[T, T]{v, v}, Some1(v), Maybe[T]{}, &Chain[T]{Value: v}, (*Chain[T])(nil),
		Whole[T]{Some1(v), &Chain[T]{Value: v}, 1}, Name[T]("name"), Name[Row[T]]("name"), struct{ V T }{v}, struct{ v T }{v},
		local{v, 1}, &local{v, 1}, again{v, 2}, []local{{v, 3}}, other[T]{v, v}, other[local]{B: local{v, 4}}, Row[local]{{v, 5}}, Maybe[*Two[T, local]]{},
		(func(T) T)(nil), Change[T](nil), (func(...T) (T, error))(nil), Two[Getter[T], error]{Some1(v), Name[T]("x")},
	}
}

// Asks asks a value for types that are made with T.
func Asks[T any](s *State, x any) {
	switch x := x.(type) {
	case nil:
		s.I(0)
	case T:
		s.I(1)
		s.A(x)
	case []T:
		s.I(2)
		s.I(len(x))
	case Row[T]:
		s.I(3)
		s.I(len(x))
	case [2]T, map[string]T:
		s.I(4)
	case Two[T, int], Two[int, T], *Two[T, T]:
		s.I(5)
	case Maybe[T]:
		s.I(6)
		s.B(x.ok)
		s.A(x.value)
	case *Chain[T]:
		s.I(7)
		s.I(x.Len())
	case struct{ V T }, struct{ v T }:
		s.I(8)
	case func(T) T, Change[T], func(...T) (T, error):
		s.I(9)
	case Name[T]:
		s.I(10)
		s.T(x.Error())
	case Holder[T]:
		s.I(11)
	case Getter[T]:
		s.I(12)
		s.A(x.Get())
	case error:
		s.I(13)
		s.T(x.Error())
	default:
		s.I(14)
	}
	_, is := x.(T)
	s.B(is)
	_, is = x.(Getter[T])
	s.B(is)
	_, is = x.(interface{ Or(T) T })
	s.B(is)
	_, is = x.(interface{ Swap() Two[int, T] })
	s.B(is)
	if err, ok := x.(error); ok {
		var name Name[T]
		s.B(errors.As(fmt.Errorf("around: %w", err), &name))
		s.T(string(name))
	}
	s.A(x.(T))
}

// Keeps puts a value through generic code in many ways. change changes a value, or what
// it leads to.
func Keeps[T any](s *State, v, w T, change func(T) T) {
	var zero T
	s.All(zero, *new(T), v)
	a := v
	a = change(a)
	s.All(v, a)
	a, b := w, v
	a, b = b, a
	s.All(a, b)
	r := Row[T]{v, w, zero}
	changed := change(r[1])
	r.Set(changed)
	last := r.Get()
	r = append(r, v, last)
	s.All(r[0], r[1], r[3], r.Get(), len(r))
	r[1] = change(r[1])
	k := make(Row[T], 2)
	copy(k, r)
	k[0] = change(k[0])
	s.All(k[0], r[0], k[1])
	r.Each(func(v T) { s.A(change(v)) })
	clear(k)
	s.All(k[0], w)
	t := Two[T, int]{v, 1}
	u := t.Swap()
	u.Second = change(u.Second)
	s.All(t.First, u.First, u.Second)
	t.Put(w, 2)
	s.All(t.Get(), t.Second, Two[T, int].Get(t))
	f := t.Put
	f(v, 3)
	g := t.Get
	t.First = change(t.First)
	before := g()
	s.All(t.First, before, t.Second)
	var m Maybe[T]
	s.A(m.Or(w))
	m.Set(v)
	n := m
	n.value = change(n.value)
	s.All(m.Get(), n.Or(w), n.ok)
	var c *Chain[T]
	s.I(c.Len())
	c = c.Add(v).Add(w)
	d := *c
	d.Value = change(d.Value)
	c.Next.Value = change(c.Next.Value)
	s.All(c.Value, d.Value, d.Next.Value, c.Len())
	var i Index[string, T]
	i = i.Put("a", v)
	i.Put("b", w)
	i["a"] = change(i["a"])
	s.All(i["a"], i["b"], i["c"], len(i))
	h := Change[T](change)
	s.A(h.Twice(v))
	x := Fixed[T]{v, w}
	y := x.With(v)
	y[0] = change(y[0])
	s.All(x[0], x[1], y[0], y[1], x.Get())
	z := Whole[T]{Maybe: m, Chain: c}
	z.Set(w)
	z.Chain = z.Add(v)
	s.All(z.Get(), m.Get(), z.Len(), z.Value, z.Next.Value)
	var hold Holder[T] = &m
	hold.Set(w)
	var get Getter[T] = hold
	s.All(get.Get(), m.value)
	get = z
	z.Set(v)
	s.All(get.Get(), z.Get())
	inner := func() (T, error) { return change(v), nil }
	p, err := inner()
	s.All(p, err)
	list := func(more ...T) int { return len(more) }
	s.I(list() + list(v)*10 + list(r...)*100)
	for j, v := range [2]T{v, w} {
		v = change(v)
		s.All(j, v)
	}
	if o := (struct {
		In T
		N  [1]T
	}{In: v}); true {
		o.In, o.N[0] = o.N[0], change(o.In)
		s.All(o.In, o.N[0])
	}
}

// Same compares.
func Same[T comparable](s *State, v, w T) {
	s.B(v == w)
	s.B(v != w)
	s.B(v == *new(T))
	s.B(any(v) == any(w))
	s.B(Two[T, T]{v, w} == Two[T, T]{w, v})
	s.B(Fixed[T]{v} == Fixed[T]{v})
	s.B(Some1(v) == Some1(w))
	s.B(any(Some1(v)) == any(Some1(v)))
	s.B([1]T{v} != [1]T{w})
	switch v {
	case w:
		s.I(1)
	case *new(T), v:
		s.I(2)
	default:
		s.I(3)
	}
	var err error = Name[T]("a")
	s.B(errors.Is(err, Name[T]("a")))
	s.B(errors.Is(err, Name[Two[T, T]]("a")))
	s.B(err == error(Name[T]("b")))
}

// Keyed uses values as the keys of maps.
func Keyed[K comparable](s *State, v, w K) {
	m := map[K]int{v: 1}
	m[w] += 2
	s.I(m[v])
	s.I(len(m))
	n := Index[K, K]{w: v}.Put(v, w)
	s.All(n[v], n[w])
	delete(n, v)
	_, ok := n[w]
	s.B(ok)
	for k := range m {
		s.B(k == v || k == w)
	}
}

// Sum is for all types that can be added.
func Sum[T ~int8 | ~int16 | ~int32 | ~int64 | ~int | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uint | ~uintptr | ~float32 | ~float64 | ~string](s *State, v, w T) {
	x := v + w + v
	x += w
	s.A(x)
	s.A(max(v, w, x))
	s.A(min(v, x))
	s.B(v < w)
	s.B(x >= v)
	type pair struct{ A, B T }
	p := pair{v, w}
	p.A += p.B
	s.A(p.A)
	s.T(fmt.Sprint(p, p.A, []T{p.B}))
}

// Numbers1 turns whole numbers into texts, and back.
func Numbers1[T ~int8 | ~int16 | ~int32 | ~int64 | ~int | ~uint8 | ~uint16 | ~uint32](s *State, v T) {
	text := strconv.Itoa(int(v))
	n, err := strconv.Atoi(text)
	s.B(err == nil && T(n) == v)
	s.T(fmt.Sprintf("%d %v %x %T", v, v, v, v) + text)
}
