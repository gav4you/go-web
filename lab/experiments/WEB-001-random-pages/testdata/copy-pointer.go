// A pointer to a struct in a slice, and copy.
package page

import "example.test/note"

type T struct{ N int }

func body() {
	list := make([]T, 3)
	p := &list[1]
	copy(list, []T{{N: 7}, {N: 8}})
	note.Int(p.N)
	p.N = 3
	note.Int(list[1].N)
}
