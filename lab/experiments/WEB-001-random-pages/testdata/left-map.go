// Both places on the left are found before anything is stored.
package page

import "example.test/note"

type T struct{ M map[string]int }

func body() {
	old := map[string]int{}
	t := &T{M: old}
	t.M, t.M["a"] = map[string]int{}, 1
	note.Int(len(t.M))
	note.Int(len(old))
}
