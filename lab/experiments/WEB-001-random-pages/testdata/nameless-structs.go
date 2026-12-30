// The type struct{ x int } stands twice in the source, and it is one type. A change behind a pointer to one counts for the other. Go Web may refuse this.
package page

import "example.test/note"

type S struct{ in struct{ x int } }

func set(p *struct{ x int }) int { p.x = 7; return 1 }

func body() {
	s := &S{}
	a, c := s.in.x, set(&s.in)
	note.Int(a)
	note.Int(c)
}
