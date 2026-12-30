// JSON of two types that contain each other.
package page

import (
	"encoding/json"

	"example.test/note"
)

type A struct{ Kids []B }

type B struct{ Up *A }

func body() {
	text, err := json.Marshal(B{Up: &A{Kids: []B{{}}}})
	note.Text(string(text))
	note.Bool(err == nil)
}
