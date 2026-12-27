// JSON that is read into a value that contains itself.
package page

import (
	"encoding/json"

	"example.test/note"
)

type T struct{ Next *T }

func body() {
	a := &T{}
	a.Next = a
	err := json.Unmarshal([]byte(`{"Next":{"Next":{"Next":null}}}`), a)
	note.Bool(err == nil)
	note.Bool(a.Next == nil)
}
