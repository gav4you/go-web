// The call takes the element out of the map, and then its field reads as zero. Go Web may refuse this.
package page

import "example.test/note"

type T struct{ n int }

var m = map[string]T{"a": {1}}

func change() int { delete(m, "a"); return 0 }

func body() {
	a, b := m["a"].n, change()
	note.Int(a)
	note.Int(b)
}
