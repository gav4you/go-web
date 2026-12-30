// A pointer to a struct in a slice, and append where the slice has room.
package page

import "example.test/note"

type T struct{ N int }

func body() {
	list := make([]T, 3)
	p := &list[1]
	list = append(list[:1], T{N: 6})
	note.Int(p.N)
	p.N = 3
	note.Int(list[1].N)
}
