// Package kit is a library of generic functions and types, as many programs have one.
// It is written for no type in particular, and imports nothing of the page.
package kit

import "strconv"

// Number is any type that can be added up.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

// Ordered is any type that has an order.
type Ordered interface{ Number | ~string }

// Map calls f for each item.
func Map[T, U any](list []T, f func(T) U) []U {
	out := make([]U, 0, len(list))
	for _, x := range list {
		out = append(out, f(x))
	}
	return out
}

// Filter leaves out what keep doesn't want.
func Filter[S ~[]T, T any](list S, keep func(T) bool) S {
	var out S
	for _, x := range list {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Reduce puts all items together.
func Reduce[T, A any](list []T, start A, f func(A, T) A) A {
	for _, x := range list {
		start = f(start, x)
	}
	return start
}

// Sum adds up. It goes round where the type does.
func Sum[T Number](list ...T) (sum T) {
	for _, x := range list {
		sum += x
	}
	return sum
}

// Sum0 does the same with texts, too.
func Sum0[T Ordered](list ...T) (sum T) {
	for _, x := range list {
		sum += x
	}
	return sum
}

// Average returns a T again, so whole numbers lose what is behind the point.
func Average[T Number](list ...T) T { return Sum(list...) / T(len(list)) }

// Scale multiplies all elements in their place.
func Scale[S ~[]T, T Number](list S, by T) S {
	for i := range list {
		list[i] *= by
	}
	return list
}

// Largest returns the largest item, and whether there is one.
func Largest[T Ordered](list ...T) (best T, ok bool) {
	for i, x := range list {
		if i == 0 || x > best {
			best, ok = x, true
		}
	}
	return
}

// Clamp keeps x between two limits.
func Clamp[T Ordered](x, low, high T) T { return max(low, min(x, high)) }

// Sort orders the list by what key says, and leaves equal items as they are.
func Sort[T any, K Ordered](list []T, key func(T) K) []T {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && key(list[j]) < key(list[j-1]); j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
	return list
}

// Index returns the first place of x.
func Index[T comparable](list []T, x T) int {
	for i, y := range list {
		if x == y {
			return i
		}
	}
	return -1
}

// Pair holds two values.
type Pair[A, B any] struct {
	First  A
	Second B
}

// MakePair spares its callers the types.
func MakePair[A, B any](a A, b B) Pair[A, B] { return Pair[A, B]{a, b} }

// Swap changes the places.
func (p Pair[A, B]) Swap() Pair[B, A] { return Pair[B, A]{p.Second, p.First} }

// Zip ends with the shorter list.
func Zip[A, B any](a []A, b []B) (out []Pair[A, B]) {
	for i := range min(len(a), len(b)) {
		out = append(out, Pair[A, B]{a[i], b[i]})
	}
	return out
}

// Keys returns the keys in order.
func Keys[M ~map[K]V, K Ordered, V any](m M) []K {
	var keys []K
	for k := range m {
		keys = append(keys, k)
	}
	return Sort(keys, func(k K) K { return k })
}

// Group puts items with the same key together.
func Group[K comparable, V any](list []V, key func(V) K) map[K][]V {
	out := map[K][]V{}
	for _, x := range list {
		k := key(x)
		out[k] = append(out[k], x)
	}
	return out
}

// Set is a table of what is in it.
type Set[T comparable] map[T]struct{}

// SetOf makes a set.
func SetOf[T comparable](items ...T) Set[T] {
	s := Set[T]{}
	s.Add(items...)
	return s
}

// Add puts items in.
func (s Set[T]) Add(items ...T) {
	for _, x := range items {
		s[x] = struct{}{}
	}
}

// Has reports whether x is in there.
func (s Set[T]) Has(x T) bool { _, ok := s[x]; return ok }

// Common returns what both sets have.
func (s Set[T]) Common(with Set[T]) Set[T] {
	out := Set[T]{}
	for x := range s {
		if with.Has(x) {
			out.Add(x)
		}
	}
	return out
}

// Maybe is a value, or none.
type Maybe[T any] struct {
	value T
	ok    bool
}

// Some and None make one.
func Some[T any](x T) Maybe[T] { return Maybe[T]{x, true} }
func None[T any]() Maybe[T]    { return Maybe[T]{} }

// Or gives another value if there is none.
func (m Maybe[T]) Or(other T) T {
	if m.ok {
		return m.value
	}
	return other
}

// Then goes on with a value. Before Go 1.27, no method could give another type.
func Then[T, U any](m Maybe[T], f func(T) Maybe[U]) Maybe[U] {
	if !m.ok {
		return None[U]()
	}
	return f(m.value)
}

// Must stops the program at an error.
func Must[T any](x T, err error) T {
	if err != nil {
		panic(err)
	}
	return x
}

// Stack and Queue grow as they need to.
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(x ...T) { s.items = append(s.items, x...) }
func (s *Stack[T]) Len() int    { return len(s.items) }

// Pop returns the zero value of an empty stack.
func (s *Stack[T]) Pop() (x T, ok bool) {
	if len(s.items) == 0 {
		return
	}
	x = s.items[len(s.items)-1]
	s.items[len(s.items)-1] = *new(T)
	s.items = s.items[:len(s.items)-1]
	return x, true
}

// Queue is a ring.
type Queue[T any] struct {
	ring  [4]T
	first int
	count int
}

// Put drops the oldest item if there is no room.
func (q *Queue[T]) Put(x T) {
	if q.count == len(q.ring) {
		q.Take()
	}
	q.ring[(q.first+q.count)%len(q.ring)] = x
	q.count++
}

// Take returns the oldest item.
func (q *Queue[T]) Take() T {
	var none T
	x := q.ring[q.first]
	q.ring[q.first] = none
	q.first = (q.first + 1) % len(q.ring)
	q.count--
	return x
}

// All returns a copy of the ring, whatever is in it.
func (q Queue[T]) All() [4]T { return q.ring }

// Heap gives the smallest item first.
type Heap[T any] struct {
	Less  func(a, b T) bool
	items []T
}

func (h *Heap[T]) Push(x T) {
	h.items = append(h.items, x)
	for i := len(h.items) - 1; i > 0; {
		up := (i - 1) / 2
		if !h.Less(h.items[i], h.items[up]) {
			break
		}
		h.items[i], h.items[up] = h.items[up], h.items[i]
		i = up
	}
}

func (h *Heap[T]) Pop() T {
	top, last := h.items[0], len(h.items)-1
	h.items[0] = h.items[last]
	h.items = h.items[:last]
	for i := 0; ; {
		least := i
		for _, c := range [...]int{2*i + 1, 2*i + 2} {
			if c < last && h.Less(h.items[c], h.items[least]) {
				least = c
			}
		}
		if least == i {
			return top
		}
		h.items[i], h.items[least] = h.items[least], h.items[i]
		i = least
	}
}

// Tree is a table in the order of its keys.
type Tree[K Ordered, V any] struct {
	root *branch[K, V]
	size int
}

type branch[K Ordered, V any] struct {
	Pair[K, V]
	left, right *branch[K, V]
}

func (t *Tree[K, V]) Set(k K, v V) {
	if t.root == nil {
		t.root = &branch[K, V]{Pair: Pair[K, V]{k, v}}
		t.size++
		return
	}
	b := t.root
	for {
		switch {
		case k < b.First:
			if b.left == nil {
				b.left = &branch[K, V]{Pair: MakePair(k, v)}
				t.size++
				return
			}
			b = b.left
		case k > b.First:
			if b.right == nil {
				b.right = &branch[K, V]{Pair: MakePair(k, v)}
				t.size++
				return
			}
			b = b.right
		default:
			b.Second = v
			return
		}
	}
}

func (b *branch[K, V]) walk(f func(K, V) bool) bool {
	return b == nil || b.left.walk(f) && f(b.First, b.Second) && b.right.walk(f)
}

// Walk stops when f says no.
func (t *Tree[K, V]) Walk(f func(K, V) bool) bool { return t.root.walk(f) }

// Chain is a list with two ends.
type Chain[T any] struct{ first, last *Link[T] }

// Link is one of its parts.
type Link[T any] struct {
	Value      T
	prev, next *Link[T]
}

func (c *Chain[T]) Add(x T) *Link[T] {
	l := &Link[T]{Value: x, prev: c.last}
	if c.last == nil {
		c.first = l
	} else {
		c.last.next = l
	}
	c.last = l
	return l
}

func (c *Chain[T]) Remove(l *Link[T]) {
	if l.prev == nil {
		c.first = l.next
	} else {
		l.prev.next = l.next
	}
	if l.next == nil {
		c.last = l.prev
	} else {
		l.next.prev = l.prev
	}
	l.prev, l.next = nil, nil
}

// Cache forgets what wasn't used for longest.
type Cache[K comparable, V any] struct {
	room    int
	order   Chain[Pair[K, V]]
	links   map[K]*Link[Pair[K, V]]
	Forgets func(K, V)
}

func NewCache[K comparable, V any](room int) *Cache[K, V] {
	return &Cache[K, V]{room: room, links: make(map[K]*Link[Pair[K, V]], room)}
}

func (c *Cache[K, V]) Get(k K, make func(K) V) V {
	if l, ok := c.links[k]; ok {
		c.order.Remove(l)
		c.links[k] = c.order.Add(l.Value)
		return l.Value.Second
	}
	v := make(k)
	if len(c.links) == c.room {
		old := c.order.first
		c.order.Remove(old)
		delete(c.links, old.Value.First)
		if c.Forgets != nil {
			c.Forgets(old.Value.First, old.Value.Second)
		}
	}
	c.links[k] = c.order.Add(Pair[K, V]{k, v})
	return v
}

// Topic tells everybody who listens.
type Topic[T any] struct{ heard []func(T) }

// Listen returns a function that ends it.
func (t *Topic[T]) Listen(f func(T)) (stop func()) {
	i := len(t.heard)
	t.heard = append(t.heard, f)
	return func() { t.heard[i] = nil }
}

func (t *Topic[T]) Tell(x T) (count int) {
	for _, f := range t.heard {
		if f != nil {
			f(x)
			count++
		}
	}
	return count
}

// Shower is what Join asks for.
type Shower interface{ Show() string }

// Join calls a method of each item.
func Join[T Shower](list []T, between string) (out string) {
	for i, x := range list {
		if i > 0 {
			out += between
		}
		out += x.Show()
	}
	return out
}

// Reader is a pointer to a T that can read itself from a text.
type Reader[T any] interface {
	*T
	Read(text string) error
}

// ReadAll makes a T of each text. P only stands there for its methods.
func ReadAll[T any, P Reader[T]](texts ...string) ([]T, error) {
	list := make([]T, len(texts))
	for i, text := range texts {
		if err := P(&list[i]).Read(text); err != nil {
			return list[:i], err
		}
	}
	return list, nil
}

// Tree of anything: a type that names itself in its own type parameter.
type Same[T any] interface{ Equal(T) bool }

// Find asks each item whether it is the same as x.
func Find[T Same[T]](list []T, x T) int {
	for i, y := range list {
		if y.Equal(x) {
			return i
		}
	}
	return -1
}

// Kind says what a T is.
func Kind[T any]() string {
	var x T
	switch x := any(x).(type) {
	case nil:
		return "interface"
	case int, int8:
		return "whole"
	case string:
		return "text" + x
	case error:
		return "error"
	case []T:
		return "never"
	case interface{ Show() string }:
		return "shower"
	case func() T:
		return "func"
	}
	return "other"
}

// Shows reports whether a pointer to a T has what a T lacks.
func Shows[T any]() bool {
	var x T
	_, value := any(x).(Shower)
	_, pointer := any(&x).(Shower)
	return pointer && !value
}

// Length works for whatever has one.
func Length[T ~string | ~[]byte | ~[]rune | ~[3]int | ~map[string]int](x T) int { return len(x) }

// Size asks for what it measures, although all of them have the same length.
func Size[T ~[2]int | ~[3]int](ask func() T) int { return len(ask()) }

// Bytes goes through a text or its bytes.
func Bytes[T ~string | ~[]byte](x T) (sum int) {
	for i := 0; i < len(x); i++ {
		sum += int(x[i]) << (i % 8)
	}
	return sum + len(string(x)) + len([]byte(x))
}

// Whole turns one kind of number into another.
func Whole[To, From Number](x From) To { return To(x) }

// Counter counts for each T by itself, but there is only one name for all.
var Counter = map[string]int{}

// Count names what it counts.
func Count[T any](x T) string {
	name := Kind[T]()
	Counter[name]++
	return name + strconv.Itoa(Counter[name])
}

// Even and Odd call each other.
func Even[T Number](n T) bool { return n == 0 || Odd(n-1) }
func Odd[T Number](n T) bool  { return n != 0 && Even(n-1) }

// Times returns a function that remembers.
func Times[T Number](by T) func(T) T {
	total := T(1)
	return func(x T) T {
		total *= by
		return x * total
	}
}

// Lines is generic only by its alias.
type (
	Lines         = Stack[string]
	By[V any]     = map[string]V
	Grid[T any]   [2][2]T
	Rule[T any]   func(T) (T, bool)
	Labels[T any] interface {
		Label(T) string
		Shower
	}
)

// All puts two rules together.
func (r Rule[T]) All(next Rule[T]) Rule[T] {
	return func(x T) (T, bool) {
		x, ok := r(x)
		if !ok {
			return x, false
		}
		return next(x)
	}
}

// Turn changes a copy.
func (g Grid[T]) Turn() Grid[T] {
	g[0][0], g[0][1], g[1][1], g[1][0] = g[1][0], g[0][0], g[0][1], g[1][1]
	return g
}
