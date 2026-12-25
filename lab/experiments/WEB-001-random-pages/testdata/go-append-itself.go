// A mistake of Go's compiler: the copy in the slice has the new length already, unless it doesn't
// optimize. A tree or an undo list can do this.
package page

import "example.test/note"

type T struct{ Kids []T }

var g T

func body() {
	g.Kids = append(g.Kids, g)
	note.Int(len(g.Kids[0].Kids))
}
