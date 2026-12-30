// JSON with a number that a browser isn't exact for.
package page

import (
	"encoding/json"

	"example.test/note"
)

type T struct{ N uint64 }

func body() {
	var t T
	note.Bool(json.Unmarshal([]byte(`{"N":18446744073709551615}`), &t) == nil)
}
