// The same with a pointer.
package page

import "example.test/note"

type T struct {
	N    int
	Next *T
}

func body() {
	a, b := &T{N: 1}, &T{N: 2}
	t := &T{Next: a}
	t.Next, *t.Next = b, T{N: 5}
	note.Int(a.N)
	note.Int(b.N)
}
