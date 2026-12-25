// JSON that is read into a pointer that is nil.
package page

import (
	"encoding/json"

	"example.test/note"
)

type T struct{ N int }

func body() {
	var p *T
	err := json.Unmarshal([]byte(`{"N":1}`), p)
	note.Bool(err == nil)
}
