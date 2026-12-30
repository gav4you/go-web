// JSON for the first element of a list whose own list is the same one. Go goes on in the list that the JSON has
// just made shorter.
package page

import (
	"encoding/json"

	"example.test/note"
)

type T struct{ Kids []T }

func body() {
	list := []T{{}, {}}
	list[0].Kids = list
	note.Bool(json.Unmarshal([]byte(`{"Kids":[{"Kids":[{},{}]}]}`), &list[0]) == nil)
	note.Int(len(list[0].Kids))
}
