// s stands after the call, so its new value counts, with every comparison.
package page

import "example.test/note"

var s = "b"

func next() string { s = "a"; return "b" }

func body() {
	note.Bool(next() <= s)
	s = "b"
	note.Bool(next() > s)
}
