// Package links has page code with pointers to everything that has a place:
// variables of every type, fields, elements, and other pointers.
package links

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// stack, counter and set change themselves, so their methods need a pointer.

type stack []int

func (s *stack) push(x ...int) { *s = append(*s, x...) }

func (s *stack) pop() int {
	old := *s
	x := old[len(old)-1]
	*s = old[:len(old)-1]
	return x
}

func (s stack) size() int { return len(s) }

type counter int

func (c *counter) add(n int) *counter { *c += counter(n); return c }
func (c counter) String() string      { return fmt.Sprintf("<%d>", int(c)) }

type set map[string]bool

func (s *set) put(name string) {
	if *s == nil {
		*s = set{}
	}
	(*s)[name] = true
}

// box has places of several kinds.
type box struct {
	counter
	Name string
	Row  [3]int
	List []int
	In   struct{ X, Y int }
	Up   *box
	Last *int
}

type node struct {
	value       int
	left, right *node
}

// insert goes down the tree with a pointer to the pointer that has to change.
func insert(root **node, v int) bool {
	for *root != nil {
		switch n := *root; {
		case v < n.value:
			root = &n.left
		case v > n.value:
			root = &n.right
		default:
			return false
		}
	}
	*root = &node{value: v}
	return true
}

// remove takes a value out, wherever it hangs.
func remove(root **node, v int) {
	for *root != nil && (*root).value != v {
		if v < (*root).value {
			root = &(*root).left
		} else {
			root = &(*root).right
		}
	}
	n := *root
	switch {
	case n == nil:
	case n.left == nil:
		*root = n.right
	case n.right == nil:
		*root = n.left
	default:
		next := &n.right
		for (*next).left != nil {
			next = &(*next).left
		}
		n.value = (*next).value
		*next = (*next).right
	}
}

func (n *node) walk(f func(int)) {
	if n != nil {
		n.left.walk(f)
		f(n.value)
		n.right.walk(f)
	}
}

func swap[T any](a, b *T)     { *a, *b = *b, *a }
func to[T any](v T) *T        { return &v }
func put[T any](p *T, v T) *T { *p = v; return p }

func or[T any](p *T, other T) T {
	if p == nil {
		return other
	}
	return *p
}

var (
	total = 0
	first = &total
	grid  [2][3]int
	cell  = &grid[1][2]
	title = "title"
)

func bump() int { total++; return total }

// Results and parameters have a place like other variables.

func result() (n int, name *string) {
	p := &n
	*p = 7
	more := func() { *p += 10 }
	more()
	s := "s"
	return *p + n, &s
}

func parameters(x int, s string, a [3]int, b box) (int, string, [3]int, box) {
	p, q, r := &x, &s, &a
	*p++
	*q += "!"
	r[1] = 9
	last := &b.Row[2]
	*last = x
	b.Last = &b.Row[1]
	*b.Last += 5
	return x, s, a, b
}

// options is how many programs take what somebody may leave out.
type options struct {
	Size  *int    `json:",omitempty"`
	Name  *string `json:"name"`
	Tags  *[]string
	Wide  *bool
	Scale *float64
}

func (o options) String() string {
	return fmt.Sprintf("%d %q %q %t %g", or(o.Size, 10), or(o.Name, "none"), or(o.Tags, nil), or(o.Wide, true), or(o.Scale, 1.5))
}

// Links reads and changes things through pointers.
func Links(s *conform.State, b *web.Browser, e web.Event) {
	line := func(a ...any) { s.Text(fmt.Sprintln(a...)) }
	n := 1
	p := &n
	*p++
	*p += 5
	line(n, *p, p == &n, p != nil)

	var st stack
	st.push(1, 2, 3)
	line(st.pop(), st.size(), st)
	ps := &st
	ps.push(8)
	line(ps.size(), len(*ps), (*ps)[1], st)
	var names set
	names.put("a")
	names.put("b")
	names.put("a")
	line(len(names), names["a"], names["c"])

	var c counter
	c.add(1).add(2)
	pc := &c
	add := pc.add
	add(3).add(4)
	(*counter).add(&c, 5)
	line(c, *pc, pc.String(), counter.String(c))

	x := box{Name: "box"}
	x.add(1)
	x.counter.add(1)
	name, row, end, inside := &x.Name, &x.Row, &x.Row[2], &x.In.X
	*name, row[1], *end, *inside = "new", 5, 6, 3
	x.List = []int{1, 2, 3}
	second := &x.List[1]
	*second = 20
	x.List = append(x.List, 4) // the list has moved
	*second = 30
	line(x.counter, x.Name, x.Row, x.List, x.In)
	y := x
	*inside, *end = 4, 60
	line(y.In, y.Row, x.In, x.Row)
	x = box{Name: "again"}
	*end, *inside = 61, 5
	*name += "?"
	line(x.Name, x.Row, x.In, *second)
	line(&x.Row[1] == &x.Row[1], &x.Row[1] == &x.Row[2], end == &x.Row[2], &x.In.X == inside, &y.Name == name)

	var root *node
	for _, v := range []int{5, 2, 8, 1, 9, 3, 5, 7} {
		s.Bool(insert(&root, v))
	}
	root.walk(func(v int) { s.Int(v) })
	for _, v := range []int{5, 1, 9, 4, 2} {
		remove(&root, v)
		root.walk(func(v int) { s.Int(v) })
	}

	i, j, text, other := 1, 2, "a", "b"
	swap(&i, &j)
	swap(&text, &other)
	swap(&x, &y)
	line(i, j, text, other, x.Name, y.Name, *to(5), *to("t"), or(nil, 3), or(&i, 3), *put(to(1.5), 2.5))

	line(bump(), *first, total)
	*first = 50
	line(bump(), total)
	*cell = 7
	grid[1] = [3]int{1, 1, 1}
	*cell++
	middle := &grid[1]
	middle[0] = 8
	label := &title
	*label += "s"
	line(grid, *cell, *middle, title)
	number, letter := result()
	line(number, *letter)
	k, w, a, bx := parameters(1, "s", [3]int{1, 2, 3}, box{})
	line(k, w, a, bx.Row, *bx.Last)

	// Every round of a loop has variables of its own, and a literal shares them.
	var next []func() int
	for i := 0; i < 3; i++ {
		p := &i
		next = append(next, func() int { *p += 10; return *p + i })
	}
	for _, f := range next {
		s.Int(f(), f())
	}
	var each []*int
	for i, v := range []string{"a", "b"} {
		pi, pv := &i, &v
		*pi += 5
		*pv += "x"
		each = append(each, pi)
		line(i, v)
	}
	line(*each[0], *each[1])

	// Pointers to pointers, functions, maps and lists.
	pp := &p
	**pp = 77
	another := 5
	*pp = &another
	*p = 6
	line(n, another, **pp)
	double := func(x int) int { return x * 2 }
	pf := &double
	*pf = func(x int) int { return x * 3 }
	line((*pf)(4), double(5))
	pm := &map[string]int{"a": 1}
	(*pm)["b"] = 2
	pl := &[]int{1, 2}
	*pl = append(*pl, 3)
	lists := []*[]int{pl, {4}, {}}
	*lists[2] = append(*lists[2], *lists[0]...)
	(*pl)[0] = 9
	line(*pm, len(*pm), *pl, (*pl)[2], *lists[1], *lists[2])
	var any1 any = &another
	*any1.(*int) = 12
	pa := &any1
	*pa = "text"
	line(another, any1)

	// A pointer can be the key of a map.
	seen := map[*node]int{root: 1}
	seen[root.left]++
	seen[root.right] = 5
	seen[root]++
	var none *node
	line(len(seen), seen[root], seen[root.left], seen[root.right], seen[none])
	places := map[*int]string{&n: "n", &another: "another"}
	delete(places, &n)
	line(len(places), places[p], places[&n] == "")

	// JSON goes into every place, and makes new ones.
	var got []int
	err := json.Unmarshal([]byte(`[1, 2, 3]`), &got)
	line(err, got)
	err = json.Unmarshal([]byte(`"né"`), &text)
	line(err, text)
	err = json.Unmarshal([]byte(`5`), second)
	line(err, *second)
	err = json.Unmarshal([]byte(`"five"`), second)
	line(err != nil, *second)
	var o options
	line(o)
	err = json.Unmarshal([]byte(`{"Size": 5, "name": "né", "Tags": ["a", "b"], "Wide": false, "Scale": 1e-7}`), &o)
	line(err, o)
	size := o.Size
	err = json.Unmarshal([]byte(`{"Size": 6, "name": null, "Tags": []}`), &o)
	line(err, o, *size)
	data, err := json.Marshal(o)
	line(string(data), err)
	data, err = json.Marshal([]*int{size, nil, first})
	line(string(data), err)
	data, err = json.Marshal(options{})
	line(string(data), err)

	b.SetText("out", fmt.Sprint(*first))
}

// Errors of several kinds, and one that can become others.

type missing struct{ name string }

func (m *missing) Error() string { return m.name + " is missing" }

type code int

func (c code) Error() string { return fmt.Sprint("code ", int(c)) }

type pair struct{ a, b int }

func (p pair) Error() string { return fmt.Sprint("pair ", p.a, " ", p.b) }

type other struct{ n int }

func (o other) Error() string { return "other" }

func (o other) As(to any) bool {
	switch t := to.(type) {
	case *pair:
		*t = pair{o.n, o.n}
	case *code:
		*t = code(o.n)
	case **missing:
		if o.n > 5 {
			return false
		}
		*t = &missing{"other"}
	default:
		return false
	}
	return true
}

type several []error

func (l several) Error() string   { return "several" }
func (l several) Unwrap() []error { return l }

type report struct {
	err   *missing
	codes [2]code
}

func as(err error, to any) bool { return errors.As(err, to) }

func find[E error](err error) string {
	e, ok := errors.AsType[E](err)
	return fmt.Sprint(e, ok)
}

// Found looks for errors with every kind of target.
func Found(s *conform.State, b *web.Browser, e web.Event) {
	errs := []error{
		nil, &missing{"x"}, code(3), pair{1, 2}, other{4}, other{9}, io.EOF,
		fmt.Errorf("a: %w", &missing{"y"}), fmt.Errorf("a: %w, %w", code(1), pair{3, 4}),
		several{nil, io.EOF, several{other{7}}, code(1)}, errors.Join(io.EOF, code(8)),
	}
	r := &report{}
	for i, err := range errs {
		var m *missing
		var c code
		var p pair
		var str fmt.Stringer
		var a any
		note := func(ok bool) { s.Text(fmt.Sprintln(i, ok, m, c, p, str, a, r.err, r.codes)) }
		note(errors.As(err, &m))
		note(errors.As(err, &c))
		note(errors.As(err, &p))
		note(errors.As(err, &str))
		note(errors.As(err, &a))
		pm, pc, pp := &m, &c, &p
		m, c, p = nil, 0, pair{}
		note(errors.As(err, pm))
		note(errors.As(err, pc))
		note(errors.As(err, pp))
		note(errors.As(err, &r.err))
		note(errors.As(err, &r.codes[i%2]))
		m, c, p, a = nil, 0, pair{}, nil
		note(as(err, &m))
		note(as(err, pc))
		note(as(err, pp))
		note(as(err, &a))
		s.Text(find[*missing](err), find[code](err), find[pair](err), find[other](err))
	}
	try := errors.As
	var c code
	s.Bool(try(errs[2], &c))
	s.Int(int(c))
}

// ring keeps the newest values in an array that never grows.
type ring struct {
	all   [5]string
	start int
	n     int
}

func (r *ring) add(text string) {
	if r.n == len(r.all) {
		r.start = (r.start + 1) % len(r.all)
		r.n--
	}
	r.all[(r.start+r.n)%len(r.all)] = text
	r.n++
}

func (r *ring) list() (out []string) {
	end := r.start + r.n
	if end <= len(r.all) {
		return append(out, r.all[r.start:end]...)
	}
	out = append(out, r.all[r.start:]...)
	return append(out, r.all[:end-len(r.all)]...)
}

// matrix divides one list into rows that can't grow into each other.
func matrix(rows, columns int) [][]float64 {
	all := make([]float64, rows*columns)
	out := make([][]float64, rows)
	for i := range out {
		out[i] = all[i*columns : (i+1)*columns : (i+1)*columns]
	}
	return out
}

// digits writes a number from behind into an array.
func digits(n int) []byte {
	var buf [20]byte
	i := len(buf)
	for {
		i--
		buf[i] = byte('0' + n%10)
		if n /= 10; n == 0 {
			return buf[i:]
		}
	}
}

func keep[T any](list []T, f func(T) bool) []T {
	out := list[:0]
	for _, x := range list {
		if f(x) {
			out = append(out, x)
		}
	}
	return out
}

func insertAt[T any](list []T, i int, x T) []T {
	var zero T
	list = append(list, zero)
	copy(list[i+1:], list[i:])
	list[i] = x
	return list
}

// heap keeps the smallest value in front.
func sink(list []int, i int) {
	for {
		small := i
		for _, k := range [...]int{2*i + 1, 2*i + 2} {
			if k < len(list) && list[k] < list[small] {
				small = k
			}
		}
		if small == i {
			return
		}
		a, b := &list[i], &list[small]
		*a, *b = *b, *a
		i = small
	}
}

type tile struct {
	x, y int
	name string
}

// Windows looks at arrays and lists through slices.
func Windows(s *conform.State, b *web.Browser, e web.Event) {
	line := func(a ...any) { s.Text(fmt.Sprintln(a...)) }
	arr := [5]int{1, 2, 3, 4, 5}
	part := arr[1:4]
	part[0] = 20
	arr[2] = 30
	line(arr, part, len(part), len(arr[:]), arr[:2], arr[3:])
	part = append(part, 50)
	line(arr, part)
	part = append(part, 60) // no room any more
	part[0] = 0
	line(arr, part)
	pa := &arr
	for i := range pa {
		pa[i] *= 2
	}
	for i, v := range pa {
		if i < 4 {
			pa[i+1] = v
		}
	}
	line(arr, len(pa), *pa, [2]int(arr[1:]), arr == *pa)
	words := new([3]string)
	words[1] = "x"
	line(fmt.Sprintf("%q", *words), len(words))
	copy(words[:], []string{"a", "b", "c", "d"})
	clear(words[1:2])
	line(fmt.Sprintf("%q", words[:]))

	var r ring
	for i := range 9 {
		r.add(fmt.Sprint("m", i))
		if i%3 == 1 {
			line(r.list(), r.start, r.n)
		}
	}
	old := r
	r.add("new")
	line(old.list(), r.list())

	m := matrix(2, 3)
	m[0][2], m[1][0] = 1.5, 2.5
	m[0] = append(m[0], 9)
	m[0][0] = 7
	line(m, len(m[0]))
	line(string(digits(1234567890123)), string(digits(0)))

	list := []int{5, 3, 8, 1, 9, 2}
	small := keep(list, func(x int) bool { return x < 6 })
	line(small, list, list[:5])
	small = insertAt(small, 1, 7)
	line(small, list)
	for i := len(list)/2 - 1; i >= 0; i-- {
		sink(list, i)
	}
	line(list)
	for n := len(list) - 1; n > 0; n-- {
		list[0], list[n] = list[n], list[0]
		sink(list[:n], 0)
	}
	line(list)

	// A list with room for more grows in its place.
	room := make([]tile, 1, 4)
	room[0].name = "first"
	more := room[:3]
	more[1].x = 5
	room = append(room, tile{1, 2, "second"})
	line(more, room)
	last := &more[2]
	last.name = "third"
	room = room[:3]
	room = append(room[:1], room[2:]...)
	line(room, more, *last)
	free := room[len(room):len(room):4]
	free = append(free, tile{name: "a"}, tile{name: "b"}, tile{name: "c"})
	free[0].name = "d"
	line(free, more, room[:4])
	fixed := append(room[:1:1], tile{name: "e"})
	fixed[0].name = "f"
	line(fixed, room, len(room[:2:3]))
	var none []tile
	line(none[:0] == nil, none[0:0:0] == nil, room[:0:0] == nil, len(room[4:4]))
}

// Holds puts pointers into the state, and Moves changes what they lead to.
func Holds(s *conform.State, b *web.Browser, e web.Event) {
	n, name := 5, "né"
	p := &name
	s.Held = conform.Held{
		Count: &n, Name: &p, List: &[]int{1, 2}, Row: &[3]int{1, 2, 3},
		Table: &map[string]int{"a": 1}, Any: to[any](conform.Point{X: 1}),
		By: map[*conform.Point]string{{X: 1}: "one", {X: 2}: "two", nil: "none"},
	}
	s.Held.Same = s.Held.Count
	s.Held.Place = &s.Held.Row[1]
	s.Held.Do = to(func(n int) int { return n + *s.Held.Count })
	s.Int((*s.Held.Do)(1))
}

func Moves(s *conform.State, b *web.Browser, e web.Event) {
	h := &s.Held
	*h.Count++
	**h.Name += "!"
	*h.List = append(*h.List, *h.Same)
	*h.Place = 20
	(*h.Table)["b"] = h.Row[1]
	*h.Any = h.Count
	for at, name := range h.By {
		if at != nil {
			at.Y = len(name)
			h.By[at] += "."
		}
	}
	s.Int((*h.Do)(2), *h.Same, h.Row[1])
	*h.Name = to("other")
	s.Text(**h.Name)
}
