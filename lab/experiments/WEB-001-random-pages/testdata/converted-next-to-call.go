// The call changes q.n through a pointer to another type with the same fields. Go Web may refuse this.
package page

import "example.test/note"

type T struct{ n int }

type U struct{ n int }

var q = &T{1}

func change() int { (*U)(q).n = 5; return 0 }

func body() {
	a, b := q.n, change()
	note.Int(a)
	note.Int(b)
}
