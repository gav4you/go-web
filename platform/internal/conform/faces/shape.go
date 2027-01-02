// Package faces is the part of the test page that puts values into interfaces, as
// ordinary programs do.
package faces

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Types of every kind with the same methods.
type (
	square struct{ Side int }
	circle struct {
		R     int
		Label string
	}
	// tile gives another name to any shape.
	tile struct {
		conform.Shape
		Color string
	}
	meters int
	amount float64
	word   string
	steps  []int
	ring   [2]int
	prices map[string]int
	rule   func(int) int
	// house has the methods of the square, and those that need its address.
	house struct {
		*circle
		square
		Rooms []string
	}
)

func (s square) Area() int    { s.Side *= s.Side; return s.Side }
func (s square) Name() string { return "square" }

// Area changes the circle, and Name works without one.
func (c *circle) Area() int { c.R++; return 3 * (c.R - 1) * (c.R - 1) }
func (c *circle) Name() string {
	if c == nil {
		return "no circle"
	}
	return "circle " + c.Label
}

func (t tile) Name() string { return t.Color + " " + t.Shape.Name() }

func (m meters) Area() int    { return int(m) }
func (m meters) Name() string { return strconv.Itoa(int(m)) + " m" }
func (a amount) Area() int    { return int(a * 100) }
func (a amount) Name() string { return "amount" }
func (w word) Area() int      { return len(w) }
func (w word) Name() string   { return string(w) }

func (l steps) Area() int { l[0]++; return l[0] + len(l) }
func (l steps) Name() string {
	l = append(l, 1)
	return "steps " + strconv.Itoa(len(l))
}
func (r ring) Area() int      { r[0]++; return r[0] * r[1] }
func (r ring) Name() string   { return "ring" }
func (p prices) Area() int    { p["area"]++; return p["area"] }
func (p prices) Name() string { return "prices" }
func (r rule) Area() int      { return r(10) }
func (r rule) Name() string   { return "rule" }
func (h house) Area() int     { return h.square.Area() + h.circle.Area() }
func (h *house) Name() string {
	h.Rooms = append(h.Rooms, "one more")
	return strings.Join(h.Rooms, "+")
}
func (h house) String() string { return "house with " + h.circle.Name() }

type stringer interface{ String() string }

func total(all ...conform.Shape) (n int) {
	for _, s := range all {
		n += s.Area()
	}
	return n
}

// Shapes calls methods of values whose types only show when the page runs.
func Shapes(s *conform.State, b *web.Browser, e web.Event) {
	side := square{3}
	round := &circle{R: 2, Label: "small"}
	list := steps{5, 6}
	all := []conform.Shape{side, &side, round, tile{round, "red"}, &tile{side, "blue"}, meters(7), amount(1.25),
		word("héllo"), list, ring{2, 3}, &knot{ring{4, 5}}, prices{"area": 8}, rule(func(n int) int { return n + side.Side }),
		&house{circle: round, square: side}, tile{tile{&house{round, side, []string{"hall"}}, "old"}, "big"}}
	side.Side = 10 // only the pointer sees it
	for range 2 {
		for i, shape := range all {
			s.Text(shape.Name())
			s.Int(i, shape.Area())
		}
	}
	s.Int(total(all...), total(), total(nil...), total(side, round))
	s.Int(round.R, list[0], len(all[13].(*house).Rooms))
	s.Shape = all[14]

	// A nil pointer in an interface is not nil, and its methods run.
	var none *circle
	var shape conform.Shape
	s.Bool(shape == nil, none == nil)
	shape = none
	s.Bool(shape == nil, shape != nil, shape == (*circle)(nil), shape == conform.Shape(none))
	s.Text(shape.Name())
	shape = nil
	s.Bool(shape == nil)

	// The method and its receiver are looked up when it is named, not when it runs.
	shape = square{2}
	area, name := shape.Area, conform.Shape.Name
	shape = meters(1)
	s.Int(area(), shape.Area())
	s.Text(name(shape), name(round))
	area = round.Area
	s.Int(area(), area())
	f := conform.Shape.Area
	s.Int(f(round), f(square{4}))
	g := (*circle).Name
	s.Text(g(nil), g(round))

	// Assigning copies a struct, and changing the variable doesn't change the shape.
	one := square{5}
	shape = one
	one.Side++
	again := shape
	s.Int(shape.Area(), one.Area(), again.Area())
	s.Bool(shape == again, shape == square{5}, shape == one, one != shape)
	copied := shape.(square)
	copied.Side = 1
	s.Int(shape.(square).Side, copied.Side)

	// One interface in another, and functions that take and return them.
	var text stringer = &house{circle: round}
	s.Text(text.String())
	if named, ok := text.(conform.Shape); ok {
		s.Text(named.Name(), named.Name())
	}
	_, ok := conform.Shape(square{}).(stringer)
	s.Bool(ok)
	s.Text(bigger(square{2}, meters(5)).Name(), bigger(round, nil).Name())
	pick := func(n int) (conform.Shape, bool) {
		if n < 0 {
			return nil, false
		}
		return meters(n), true
	}
	if m, ok := pick(4); ok {
		s.Int(m.Area())
	}
	m, ok := pick(-1)
	s.Bool(m == nil, ok)
}

type knot struct{ ring }

func (k *knot) Area() int { k.ring[1]++; return k.ring[1] + k.ring.Area() }

func bigger(a, b conform.Shape) conform.Shape {
	if b == nil || a.Area() > b.Area() {
		return a
	}
	return b
}

// The tree of a calculation, as many first programs have one.
type (
	expr interface {
		eval(vars map[string]int) (int, error)
		stringer
	}
	num    int
	name   string
	binary struct {
		op   byte
		a, b expr
	}
	unknown struct{ name string }
)

func (u unknown) Error() string { return "no variable " + u.name }

var errDivide = errors.New("division by zero")

func (n num) eval(vars map[string]int) (int, error) { return int(n), nil }
func (n name) eval(vars map[string]int) (int, error) {
	if v, ok := vars[string(n)]; ok {
		return v, nil
	}
	return 0, unknown{string(n)}
}
func (b *binary) eval(vars map[string]int) (int, error) {
	x, err := b.a.eval(vars)
	if err != nil {
		return 0, err
	}
	y, err := b.b.eval(vars)
	if err != nil {
		return 0, err
	}
	switch b.op {
	case '+':
		return x + y, nil
	case '-':
		return x - y, nil
	case '*':
		return x * y, nil
	}
	if y == 0 {
		return 0, &failed{b, errDivide}
	}
	return x / y, nil
}

func (n num) String() string     { return strconv.Itoa(int(n)) }
func (n name) String() string    { return string(n) }
func (b *binary) String() string { return "(" + b.a.String() + string(rune(b.op)) + b.b.String() + ")" }

// failed wraps another error.
type failed struct {
	in  stringer
	err error
}

func (f *failed) Error() string { return f.in.String() + ": " + f.err.Error() }
func (f *failed) Unwrap() error { return f.err }

// simpler folds what has only numbers in it.
func simpler(e expr) expr {
	b, ok := e.(*binary)
	if !ok {
		return e
	}
	l, r := simpler(b.a), simpler(b.b)
	switch x := l.(type) {
	case num:
		switch y := r.(type) {
		case num:
			if v, err := (&binary{b.op, x, y}).eval(nil); err == nil {
				return num(v)
			}
		case name:
			if x == 0 && b.op == '*' {
				return x
			}
		}
	}
	return &binary{b.op, l, r}
}

func parse(words []string) (e expr, rest []string) {
	first, rest := words[0], words[1:]
	switch first {
	case "+", "-", "*", "/":
		node := &binary{op: first[0]}
		node.a, rest = parse(rest)
		node.b, rest = parse(rest)
		return node, rest
	}
	if n, err := strconv.Atoi(first); err == nil {
		return num(n), rest
	}
	return name(first), rest
}

// Calculations reads and evaluates some.
func Calculations(s *conform.State, b *web.Browser, e web.Event) {
	vars := map[string]int{"x": 7, "zero": 0}
	for _, text := range []string{"5", "x", "+ 1 2", "* + 1 2 - x 3", "/ x zero", "+ y 1", "/ 1 - 2 2", "* 0 x", "+ * 2 3 / x 2", "* + 0 0 y"} {
		tree, _ := parse(strings.Fields(text))
		s.Text(tree.String(), simpler(tree).String())
		v, err := tree.eval(vars)
		s.Int(v)
		s.Bool(err == nil, errors.Is(err, errDivide), err == unknown{"y"})
		if err != nil {
			s.Text(err.Error())
		}
		var f *failed
		if errors.As(err, &f) {
			s.Text(f.in.String(), f.err.Error())
			_, both := f.in.(expr)
			s.Bool(both, f.Unwrap() == errDivide)
		}
		var u unknown
		if errors.As(err, &u) {
			s.Text("unknown " + u.name)
		}
		s.Keep(tree)
	}
}
