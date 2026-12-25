// (*T).next is a function that gets a pointer, but next still works with a copy of what is there.
package page

import "example.test/note"

type T struct{ n int }

func (t T) next() int { t.n++; return t.n }

type E struct{ *T }

func body() {
	t := &T{1}
	next := (*T).next
	note.Int(next(t))
	note.Int((*T).next(t))
	note.Int(t.n)
	note.Int(E.next(E{t}))
	note.Int(t.n)
}
