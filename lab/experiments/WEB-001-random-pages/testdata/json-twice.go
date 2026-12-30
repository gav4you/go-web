// JSON that has an array twice, the second time with a wrong element.
package page

import (
	"encoding/json"

	"example.test/note"
)

type T struct{ List [2]int }

func body() {
	var t T
	err := json.Unmarshal([]byte(`{"List":[1,2],"List":[3,{}]}`), &t)
	note.Bool(err == nil)
	note.Int(t.List[0])
	note.Int(t.List[1])
}
