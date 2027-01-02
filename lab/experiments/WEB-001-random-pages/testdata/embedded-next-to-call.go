// The call puts another struct behind the embedded pointer, which e.n doesn't show. Go Web may refuse this.
package page

import "example.test/note"

type T struct{ n int }

type E struct{ *T }

var e = E{&T{1}}

func change() int { e.T = &T{5}; return 0 }

func body() {
	a, b := e.n, change()
	note.Int(a)
	note.Int(b)
}
