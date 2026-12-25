// JSON of a list of itself.
package page

import (
	"encoding/json"

	"example.test/note"
)

type R []R

type T struct{ A R }

func body() {
	text, err := json.Marshal(T{A: R{nil, {}}})
	note.Text(string(text))
	note.Bool(err == nil)
}
