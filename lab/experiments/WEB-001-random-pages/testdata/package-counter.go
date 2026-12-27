// A loop that counts with a variable of the package.
package page

import "example.test/note"

var i int

func body() {
	for i = 0; i < 2; i++ {
		note.Int(i)
	}
	note.Int(i)
}
