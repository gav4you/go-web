// Go makes the text after the call, which changes what is in it. Go Web may refuse this.
package page

import "example.test/note"

var list = []byte("abc")

func change() int { list[0] = 'x'; return 1 }

func body() {
	s, n := string(list), change()
	note.Text(s)
	note.Int(n)
}
