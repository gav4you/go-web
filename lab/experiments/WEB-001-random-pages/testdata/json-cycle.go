// JSON of a value that contains itself.
package page

import (
	"encoding/json"

	"example.test/note"
)

type T struct {
	N    int
	Next *T
}

func body() {
	a := &T{N: 1}
	a.Next = a
	text, err := json.Marshal(a)
	note.Text(string(text))
	note.Bool(err == nil)
}
