// The call on the right replaces the array that the left side is in.
package page

import "example.test/note"

type board struct{ cells [2]int }

func (b *board) reset() int {
	*b = board{}
	return 5
}

func body() {
	var b board
	b.cells[1] = b.reset()
	note.Int(b.cells[1])
}
