// JSON of a list that is 3,000 elements long and linked.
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
	var first *T
	for i := range 3000 {
		first = &T{N: i, Next: first}
	}
	text, err := json.Marshal(first)
	note.Int(len(text))
	note.Bool(err == nil)
}
