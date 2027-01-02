package values

import (
	"fmt"
	"strconv"
	"strings"
)

// Types with methods that need a pointer, although they are no structs.
type (
	Counter int
	Stack   []string
	Set     map[string]int
	Flag    bool
	Word2   string
	Hook    func(int) int
	Board   [2][2]int
	Level   float32
	Card    struct {
		Name string
		L    []int
	}
)

func (c *Counter) Add(n int) string { *c += Counter(n); return c.Text() + "!" }
func (c Counter) Text() string      { return strconv.Itoa(int(c)) }
func (l *Stack) Push(x string) int  { *l = append(*l, x); return len(*l) }
func (l Stack) Text() string        { return strings.Join(l, "+") }
func (m *Set) Put(x string) int {
	if len(*m) > 2 {
		*m = nil // the next one gets a new map
	}
	if *m == nil {
		*m = Set{}
	}
	(*m)[x] += 5
	return len(*m)
}
func (m Set) Text() string      { return fmt.Sprint(len(m), m["a"], m["d"]) }
func (f *Flag) Flip() bool      { *f = !*f; return bool(*f) }
func (f Flag) Text() string     { return fmt.Sprint(bool(f)) }
func (t Word2) Text() string    { return string(t) + "." }
func (h *Hook) Twice()          { f := *h; *h = func(n int) int { return f(f(n)) } }
func (h Hook) Text() string     { return strconv.Itoa(h(3)) }
func (b Board) Text() string    { return fmt.Sprint([2][2]int(b)) }
func (x *Level) Raise() float32 { *x += 1; return float32(*x) }
func (x Level) Text() string    { return fmt.Sprint(float32(x)) }
func (c Card) Text() string     { return c.Name + fmt.Sprint(c.L) }

func (t *Word2) Append(more ...string) (string, int) {
	for _, x := range more {
		*t += Word2(x)
	}
	return string(*t), len(more)
}

func (b *Board) Turn(n int) *Board {
	b[0][0], b[1][1] = b[1][1], b[0][0]+n
	row := &b[1]
	row[0]++
	return b
}

func (c *Card) Next() *Card {
	c.Name += "x"
	c.L = append(c.L, len(c.Name))
	return c
}

// Addr returns a pointer to a new variable with v.
func Addr[T any](v T) *T { return &v }

// Kind gives the name of the type that p leads to.
func Kind[T any](p *T) string { return fmt.Sprintf("%T", *p) }

// Seconds returns a pointer to a field.
func (t *Two[A, B]) Seconds() *B { return &t.Second }

// swap changes what two pointers lead to.
func swap[T any](p, q *T) { *p, *q = *q, *p }

// Points puts values behind pointers in all kinds of places. change changes a value, or what
// it leads to.
func Points[T any](s *State, v, w T, change func(T) T) {
	type box struct {
		N int
		V T
		L []T
		A [2]T
		P *T
	}
	p, q := &v, &w
	swap(p, q)
	s.All(v, w, *p, p == &v)
	*p = change(*p)
	v = change(v)
	s.All(v, *p)
	r := new(T)
	s.A(*r)
	*r = v
	*r = change(*r)
	s.All(*r, v)
	r = new(v)
	*r = change(*r)
	s.All(*r, v)

	b := box{V: v, L: []T{v, w}, A: [2]T{w, v}, P: q}
	c := b
	for i, x := range []*T{&b.V, &b.L[0], &b.L[1], &b.A[0], &b.A[1], b.P, &c.V, &c.A[0]} {
		*x = change(*x)
		s.All(i, *x)
	}
	s.All(b.V, c.V, b.L[0], b.A[0], c.A[0], w)
	s.All(&b.V == &b.V, &b.L[0] == &c.L[0], b.P == c.P, &b.A[1] == &b.A[:][1])
	swap(&b.L[0], &b.L[1])
	swap(&b.V, &c.V)
	pb := &b
	swap(&pb.A[0], pb.P)
	s.All(c.L[0], c.L[1], b.V, c.V, b.A[0], w)

	// Arrays behind pointers, and slices of them.
	pa := &b.A
	l := pa[:]
	l[1] = change(l[1])
	pa[0] = v
	s.All(len(pa), l[0], b.A[1], len(l))
	l = append(l[:1], w)
	s.A(b.A[1])
	l = append(l, v)
	l[0] = change(w)
	s.All(b.A[0], l[0], [1]T(l)[0])
	*pa = [2]T{w, v}
	for i, x := range pa {
		pa[1] = change(w)
		s.All(i, x)
	}
	for i := range pa {
		x := &pa[i]
		*x = change(*x)
	}
	s.All(b.A[0], b.A[1])

	// Pointers to pointers, in interfaces, in maps and kept by functions.
	pp := &p
	**pp = w
	*pp = r
	**pp = change(w)
	s.All(v, *r, p == r)
	x := any(p)
	if y, ok := x.(*T); ok {
		*y = v
	}
	_, ok := x.(**T)
	s.All(*r, ok, x == any(r))
	m := map[*T]string{p: "p", &v: "v"}
	m[r] += "r"
	s.All(len(m), m[p], m[&v])
	var later []func() T
	for _, y := range []T{v, w} {
		z := &y
		later = append(later, func() T { *z = change(*z); return y })
	}
	for _, f := range later {
		f()
		s.A(f())
	}
	s.All(v, w)
	t := Two[T, *T]{v, &w}
	*t.Seconds() = &t.First
	*t.Second = change(w)
	u := t
	*u.Second = v
	s.All(t.First, u.First, w)
	var none *T
	s.B(none == nil)
	none = &c.A[1]
	*none = w
	s.A(c.A[1])
}

// Of notes the elements of a list.
func Of[T any](s *State, l []T) {
	s.I(len(l))
	for _, x := range l {
		s.A(x)
	}
}
