// A method that is stored as a value gets the same receiver in every call, whatever the call before did to it.
package page

import "example.test/note"

type T struct{ n int }

func (t T) next() int { t.n++; return t.n }

func body() {
	t := T{4}
	next := t.next
	note.Int(next())
	note.Int(next())
}
