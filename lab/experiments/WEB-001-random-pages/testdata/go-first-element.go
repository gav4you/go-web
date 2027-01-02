// A mistake of Go's compiler since Go 1.25: with n = 1, it says that &list[n-1] isn't &list[0], unless it doesn't
// optimize. It takes the distance between the two for an address, and an address is never 0. It only happens when an
// element has a size such as 24 bytes, for which it has to multiply.
package page

import "example.test/note"

type T struct{ a, b, c int }

var list [3]T
var n = 3

func body() {
	for ; n > 0; n-- {
		note.Bool(&list[n-1] == &list[0])
	}
}
