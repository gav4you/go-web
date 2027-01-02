// A number that is too large, and then something that is no digit. Go stops reading before it gets there.
package page

import (
	"strconv"

	"example.test/note"
)

func body() {
	for _, s := range []string{"99999999999999999999x", "-99999999999999999999 ", "18446744073709551616.5", "18446744073709551615.5"} {
		n, err := strconv.Atoi(s)
		note.Int(n)
		note.Text(err.Error())
	}
}
