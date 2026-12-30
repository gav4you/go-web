// Both stop, because p is nil. Go calls hear before it finds that out, and Go Web finds it out first. Go's
// specification allows both, and nobody sees a difference in a page that stops.
package page

import "example.test/note"

type T struct{ n int }

var p *T

func hear(n int) int {
	note.Int(n)
	return n
}

func add(a, b int) int { return a + b }

func body() {
	note.Int(add(p.n, hear(5)))
}
