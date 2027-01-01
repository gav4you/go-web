// The same as constant-bytes.go, for a list of letters.
package page

import "example.test/note"

func body() {
	line := []rune("a constant text of more than 32 letters")
	first, second := append(line, '1'), append(line, '2')
	note.Text(string(first))
	note.Text(string(second))
}
