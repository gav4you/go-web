// The same with a method that is stored as a value: it keeps a copy of the receiver from after the call.
// Go Web may refuse this.
package page

import "example.test/note"

type T struct{ n int }

func (t T) get() int { return t.n }

var q = &T{1}

func change() int { q.n = 5; return 0 }

func body() {
	get, n := q.get, change()
	note.Int(get())
	note.Int(n)
}
