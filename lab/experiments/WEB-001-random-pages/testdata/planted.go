// Small mistakes that were put into Go Web on purpose, and that no other page noticed. Each part of this one notices
// one of them, see WEB-007.
package page

import "example.test/note"

type point struct{ x, y int }

type outer struct {
	in point
	z  int
}

type two [2]int

type nothing struct{}

var place outer

func body() {
	left()
	elements()
	counters()
	third()
	note.Int(second(1, 2))
	empty()
}

func swap() int   { place = outer{point{100, 200}, 300}; return 7 }
func swapIn() int { place.in = point{1000, 2000}; return 8 }

// The call on the right replaces the struct that the left side is in.
func left() {
	place.in.x = swap()
	note.Int(place.in.x)
	place.in.y = 1 + swap()
	note.Int(place.in.y)
	place.in.y = 1 + swapIn()
	note.Int(place.in.x)
	note.Int(place.in.y)
}

// The elements of a list are arrays, and their type has a name.
func elements() {
	list := []two{{1, 2}, {3, 4}}
	for i, v := range list {
		list[i][0] = 50
		note.Int(v[0])
	}
}

// A counter gets larger than what JavaScript's ordinary numbers can hold.
func counters() {
	i := 1<<53 - 3
	for j := 0; i < 1<<60; i++ { // it isn't the variable of the loop
		if j++; j > 6 {
			break
		}
		note.Int(i)
	}
	many, n := make([]bool, 1<<22), 0
	for i := len(many)*(1<<31-1) - -4194300; i < 1<<60; i++ { // it starts with a product, 2⁵³ - 4
		if n++; n > 7 {
			break
		}
		note.Int(i)
	}
}

// The third part of a loop is a call.
func third() {
	n, next := 0, 0
	more := func() { next += 2 }
	for ; next < 5 && n < 9; more() {
		n++
		note.Int(next)
	}
	note.Int(n)
}

// A parameter has no name.
func second(_, b int) int { return b }

// A pointer to a struct without fields is nil.
func empty() {
	var p *nothing
	*p = nothing{}
	note.Text("not here")
}
