// No mistake: Go stops this page while it starts, and Go Web has to stop it, too.
package page

import "example.test/note"

var m map[string]int

func init() { m["a"] = 1 }

func body() {
	note.Int(len(m))
}
