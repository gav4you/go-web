// A variable of the package that says whether a map has something.
package page

import "example.test/note"

var value, found = map[string]int{"a": 5}["a"]

func body() {
	note.Int(value)
	note.Bool(found)
}
