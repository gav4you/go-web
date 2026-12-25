package page

import (
	"strconv"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// Names that mean something else in JavaScript.
type class struct {
	constructor, prototype, toString, length int
	this                                     *class
	name                                     string
}

func (class class) valueOf(arguments int) int { return class.constructor + arguments }

func function(let, static, yield int) (await int) {
	await = let + static*yield
	return
}

func names(s *conform.State, b *web.Browser, e web.Event) {
	var this, super, void, typeof, in, instanceof, delete, enum, export, extends = 1, 2, 3, 4, 5, 6, 7, 8, 9, 10
	throw, try, catch, finally, with, debugger, new, null, undefined, eval := 11, 12, 13, 14, 15, 16, 17, 18, 19, 20
	s.Int(this, super, void, typeof, in, instanceof, delete, enum, export, extends)
	s.Int(throw, try, catch, finally, with, debugger, new, null, undefined, eval)
	Object, Number, Math, Array, Map, Error, String, Symbol, document, window := 21, 22, 23, 24, 25, 26, 27, 28, 29, 30
	s.Int(Object, Number, Math, Array, Map, Error, String, Symbol, document, window)
	s.Int(Number/7, Math%4, Object<<Array)
	list := make([]int, 2, 3)
	list = append(list, Array)
	s.Int(list...)
	c := class{constructor: 1, prototype: 2, toString: 3, length: 4, name: "c"}
	c.this = &c
	c.this.length++
	s.Int(c.constructor, c.prototype, c.toString, c.length, c.valueOf(5), function(1, 2, 3))
	s.Bool(c.this == &c)
	d := c
	d.name = "d"
	s.Text(c.name, d.name)
	s.Bool(c == d, d.this == c.this)
	été, δ, 世界 := 31, 32, 33
	s.Int(été, δ, 世界)
	fields := map[string]int{"toString": 1, "hasOwnProperty": 2}
	s.Int(fields["toString"], fields["valueOf"], len(fields))
	var S, B, state, browser = 1, 2, 3, 4
	s.Int(S, B, state, browser)
}

// Named types that are not structs.
type celsius float64

func (c celsius) fahrenheit() float64 { return float64(c)*9/5 + 32 }

type weekday int

const (
	monday weekday = iota
	tuesday
	_
	thursday
)

const (
	kilo = 1 << (10 * (iota + 1))
	mega
)

func (d weekday) String() string {
	switch d {
	case monday:
		return "Monday"
	case tuesday:
		return "Tuesday"
	}
	return "day " + strconv.Itoa(int(d))
}

func (d weekday) next() weekday { return (d + 1) % 7 }

type names2 []string

func (n names2) join() string { return strings.Join(n, "&") }

type counts map[string]int

func (c counts) add(name string) { c[name]++ }

type small8 uint8

type operation func(int, int) int

func (o operation) twice(a, b int) int { return o(o(a, b), b) }

type rename conform.Point

func kinds(s *conform.State, b *web.Browser, e web.Event) {
	s.Float(celsius(100).fahrenheit(), celsius(-40).fahrenheit())
	for d := monday; d <= thursday+3; d++ {
		s.Text(d.String(), d.next().String())
	}
	s.Int(kilo, mega, int(thursday))
	n := names2{"a", "b"}
	n = append(n, "c")
	s.Text(n.join(), n[1:].join(), names2(strings.Fields("x y")).join())
	c := counts{}
	c.add("x")
	c.add("x")
	s.Int(c["x"], len(c))
	v := small8(250)
	v += 10
	s.Int(int(v))
	s.Int(operation(add).twice(1, 5), operation(func(a, b int) int { return a * b }).twice(2, 3))
	p := rename(conform.Point{X: 1, Y: 2})
	q := conform.Point(p)
	q.X = 5
	s.Int(p.X, q.X)
	type local struct {
		op   func(string) string
		list []func() int
	}
	l := local{op: strings.ToUpper}
	x := 0
	l.list = append(l.list, func() int { x++; return x }, func() int { x *= 10; return x })
	s.Text(l.op("up"))
	s.Bool(l.list[0]() == 1, l.op != nil)
	s.Int(l.list[1](), l.list[0]())
	l.op = strings.TrimSpace
	s.Text(l.op("  trimmed "))
	const typed uint8 = 200
	s.Int(int(typed), int(typed>>3))
	var i8 int8 = -128
	i8--
	s.Int(int(i8), int(-i8))
	w := []string{"b", "a", "c", "é", "\uffff", "\U00010000"}
	s.Text(min(w[0], w[1], w[2]), max(w[0], w[3], w[2]), min(w[4], w[5]), max(w[4], w[5]), max(w[0], "bb"))
	pick := map[string]func(string) string{"lower": strings.ToLower, "upper": strings.ToUpper}
	s.Text(pick["lower"]("LOW"), pick["upper"]("up"))
	repeat, number, has := strings.Repeat, strconv.Itoa, strings.HasPrefix
	s.Text(repeat("ab", 2), number(-5))
	s.Bool(has("abc", "ab"), has("abc", "b"))
	fresh := new(conform.Point{X: 3})
	fresh.Y = 4
	s.Text(fresh.String())
	m := map[string]int{"a": 1}
	clear(m)
	s.Int(len(m))
}

func nested(s *conform.State, b *web.Browser, e web.Event) {
	grid := [3][2]conform.Point{{{X: 1}, {Y: 2}}, {{X: 3}}}
	other := grid
	other[0][1].Y = 20
	row := other[1]
	row[0].X = 30
	s.Bool(grid == other, grid[0] == other[0], grid[2] == other[2])
	s.Int(grid[0][1].Y, other[0][1].Y, other[1][0].X, row[0].X)
	for i, r := range grid {
		for j, p := range r {
			p.X += 100
			grid[i][j].Y += i*10 + j
			s.Int(p.X, p.Y, grid[i][j].X, grid[i][j].Y)
		}
	}
	list := [][2]int{{1, 2}, {3, 4}}
	first := list[0]
	first[0] = 9
	list = append(list, first)
	list[1][1]++
	for _, a := range list {
		a[0] = 1000
		s.Int(a[0], a[1])
	}
	s.Int(list[0][0], list[1][1], list[2][0])
	table := map[string][2]int{"a": {1, 2}}
	a := table["a"]
	a[0] = 5
	s.Int(table["a"][0], a[0], table["b"][1])
	table["a"] = a
	a[0] = 6
	s.Int(table["a"][0])
	deep := map[string][]map[int]conform.Note{"x": {{1: {Title: "deep", Tags: []string{"t"}}}}}
	deep["x"][0][2] = conform.Note{Title: "two"}
	note := deep["x"][0][1]
	note.Title = "copy"
	note.Tags[0] = "shared"
	s.Text(deep["x"][0][1].Title, note.Title, deep["x"][0][1].Tags[0])
	s.Int(len(deep["x"][0]), len(deep["y"]))
	// Functions get copies.
	sum := func(g [3][2]conform.Point) int {
		n := 0
		for i := range g {
			for j := range g[i] {
				n += g[i][j].X + g[i][j].Y
				g[i][j] = conform.Point{}
			}
		}
		return n
	}
	s.Int(sum(grid), sum(grid))
	pp := &grid[1][1]
	pp.X = 77
	s.Int(grid[1][1].X)
	grid[1] = [2]conform.Point{{X: 1}, {X: 2}}
	s.Int(pp.X)
	back := grid
	grid = [3][2]conform.Point{}
	s.Int(back[1][1].X, pp.X, grid[1][1].X)
	cells, edge := corner()
	edge.X = 40
	s.Int(cells[1].X, edge.X)
	kept, field, where := board()
	where.X = 50
	field.Y = 60
	s.Int(kept.Cells[1].X, kept.At.Y, where.X)
	kept.Cells = [2]conform.Point{{X: 1}, {X: 2}}
	own := &kept.Cells[0]
	kept = square{}
	s.Int(own.X, where.X)
	rows := [][2]conform.Point{{{X: 1}, {X: 2}}, {{X: 3}, {X: 4}}}
	inner := &rows[0][1]
	rows[0] = rows[1]
	s.Int(inner.X, rows[0][1].X)
	inner.X = 9
	s.Int(rows[0][1].X, rows[1][1].X)
	rows[0], rows[1] = rows[1], rows[0]
	s.Int(inner.X, rows[0][1].X, rows[1][1].X)
}

type square struct {
	Cells [2]conform.Point
	At    conform.Point
}

func board() (square, *conform.Point, *conform.Point) {
	b := square{Cells: [2]conform.Point{{X: 7}, {X: 8}}}
	cells := b.Cells
	return b, &b.At, &cells[1]
}

func corner() ([2]conform.Point, *conform.Point) {
	cells := [2]conform.Point{{X: 7}, {X: 8}}
	return cells, &cells[1]
}

func variadic(s *conform.State, b *web.Browser, e web.Event) {
	count := func(list ...int) (int, bool) { return len(list), list == nil }
	n, none := count()
	s.Int(n)
	s.Bool(none)
	n, none = count(nil...)
	s.Int(n)
	s.Bool(none)
	n, none = count([]int{}...)
	s.Int(n)
	s.Bool(none)
	change := func(list ...int) { list[0] = 9 }
	mine := []int{1, 2}
	change(mine...)
	change(mine[1], mine[0])
	s.Int(mine...)
	s.Text(join(","), join(",", "one"))
}

// Every character once: what counts as a space, and its other case.
func unicode(s *conform.State, b *web.Browser, e web.Event) {
	hash := uint32(0)
	add := func(t string) {
		for _, r := range t {
			hash = hash*31 + uint32(r)
		}
		hash = hash*31 + uint32(len(t))
	}
	for c := rune(0); c <= 0x10ffff; c++ {
		t := string(c)
		add(strings.ToLower(t))
		add(strings.ToUpper(t))
		if strings.TrimSpace(t) == "" {
			s.Int(int(c))
		}
		if len(strings.Fields("a"+t+"b")) == 2 {
			s.Int(-int(c))
		}
		if c&0xfff == 0xfff {
			s.Int(int(hash))
			hash = 0
		}
	}
}
