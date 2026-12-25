// Go goes through a list in the order of the source, so next comes first.
package page

import "example.test/note"

var n = 1

func next() int { n = 5; return 7 }

func body() {
	for _, v := range []int{1: next(), 0: n} {
		note.Int(v)
	}
}
