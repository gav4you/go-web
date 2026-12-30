// What strconv.Atoi returns next to its error.
package page

import (
	"strconv"

	"example.test/note"
)

func body() {
	n, err := strconv.Atoi("99999999999999999999")
	note.Int(n)
	note.Bool(err == nil)
}
