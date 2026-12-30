// Go leaves no room after a list of bytes that is made from a constant text, so each append makes a list of its own.
package page

import "example.test/note"

func body() {
	line := []byte("a constant text of more than 32 letters")
	first, second := append(line, '1'), append(line, '2')
	note.Text(string(first))
	note.Text(string(second))
}
