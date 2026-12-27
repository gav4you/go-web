// The address of what a nil pointer points to.
package page

import "example.test/note"

type T struct{ N int }

func body() {
	var p *T
	q := &*p
	note.Bool(q == nil)
}
