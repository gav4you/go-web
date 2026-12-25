// Go reads n after the call, and call runs a function that it gets, which changes n. Go Web may refuse this.
package page

import "example.test/note"

var n = 1

func call(f func() int) int { return f() }

func body() {
	f := func() int { n = 5; return 0 }
	a, b := n, call(f)
	note.Int(a)
	note.Int(b)
}
