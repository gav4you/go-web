// JSON with more elements than a list has room for, and the list is in its own first element. Go copies that
// element to the new place while the list still has two.
package page

import (
	"encoding/json"

	"example.test/note"
)

type T struct{ Kids []T }

func body() {
	list := []T{{}, {}}
	list[0].Kids = list
	note.Bool(json.Unmarshal([]byte(`{"Kids":[{},{},{}]}`), &list[0]) == nil)
	note.Int(len(list[0].Kids[0].Kids))
}
