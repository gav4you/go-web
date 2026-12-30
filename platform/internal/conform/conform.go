// Package conform holds the state of a page that checks the translation of page
// code. Its actions run the same Go code natively and in a browser, and leave
// their results in the state, where the two are compared.
package conform

import "strconv"

// State collects results.
type State struct {
	Ints   []int
	Floats []float64
	Texts  []string
	Bools  []bool
	Notes  []Note
	Table  map[string]int
	Tree   *Node
	Count  int
	Grid   [2][3]int
	Any    []any
	Shape  Shape
	Held   Held
	Keyed  Keyed
}

// Held has pointers to other things than structs.
type Held struct {
	Count, Same, Place *int
	Name               **string
	List               *[]int
	Row                *[3]int
	Table              *map[string]int
	Any                *any
	Do                 *func(int) int
	By                 map[*Point]string
}

// Keyed has maps with keys that are neither texts nor whole numbers.
type Keyed struct {
	Points map[Point]string
	Reals  map[float64]int
	Rows   map[[2]string][]int
	Any    map[any]string
	Shapes map[Shape]int
}

// Shape is anything that has a size.
type Shape interface {
	Area() int
	Name() string
}

// Marked has a method that only this package can write.
type Marked interface{ mark() string }

// Tag is marked, and page's own type tag isn't.
type Tag struct{ Text string }

func (t Tag) mark() string { return "tag " + t.Text }

// Mark returns what is written on x, if this package made its type.
func Mark(x any) string {
	if m, ok := x.(Marked); ok {
		return m.mark()
	}
	return "nothing"
}

// Note is a struct with parts of several kinds.
type Note struct {
	ID    int
	Title string
	Tags  []string
	At    Point
	Next  *Note
	Sizes [3]int
}

// Point is a small struct that can be compared.
type Point struct{ X, Y int }

// Node is a tree.
type Node struct {
	Value       int
	Left, Right *Node
}

// Add puts a value into the tree.
func (n *Node) Add(v int) *Node {
	if n == nil {
		return &Node{Value: v}
	}
	if v < n.Value {
		n.Left = n.Left.Add(v)
	} else if v > n.Value {
		n.Right = n.Right.Add(v)
	}
	return n
}

// Walk calls f for every value in order.
func (n *Node) Walk(f func(int)) {
	if n == nil {
		return
	}
	n.Left.Walk(f)
	f(n.Value)
	n.Right.Walk(f)
}

// Moved returns a point next to p.
func (p Point) Moved(dx, dy int) Point {
	p.X += dx
	p.Y += dy
	return p
}

// Shift moves p itself.
func (p *Point) Shift(dx, dy int) {
	p.X += dx
	p.Y += dy
}

// Missing reports whether there is no point.
func (p *Point) Missing() bool { return p == nil }

func (p Point) String() string { return "(" + strconv.Itoa(p.X) + "," + strconv.Itoa(p.Y) + ")" }

// Bad returns the point as an error.
func (p Point) Bad() error { return Lost(p) }

// Lost is a point that is nowhere.
type Lost Point

func (l Lost) Error() string { return "lost at " + Point(l).String() }

// Int, Float, Text and Bool record a result.
func (s *State) Int(n ...int)       { s.Ints = append(s.Ints, n...) }
func (s *State) Float(x ...float64) { s.Floats = append(s.Floats, x...) }
func (s *State) Text(t ...string)   { s.Texts = append(s.Texts, t...) }
func (s *State) Bool(b ...bool)     { s.Bools = append(s.Bools, b...) }

// Keep records values of any type, with their types.
func (s *State) Keep(v ...any) { s.Any = append(s.Any, v...) }

// Shared is changed by the opening code and by code that is downloaded later.
var Shared = 1

// Level and Label are only changed by other packages. Limits is never replaced,
// but its elements are.
var (
	Level  int
	Label  = "l"
	Limits = []int{1, 2}
)

// Next changes Shared.
func Next() int {
	Shared *= 3
	return Shared
}
