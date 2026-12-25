// A function that adds up what it gets from itself.
package page

import "example.test/note"

type T struct{ Next *T }

func count(v *T) int {
	n := 1
	if v.Next != nil {
		n += count(v.Next)
	}
	return n
}

func body() {
	note.Int(count(&T{Next: &T{}}))
}
