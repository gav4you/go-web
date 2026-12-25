// A method through a pointer that is nil: Go stops at (*p).look(), and not at p.look().
package page

import "example.test/note"

type T struct{ N int }

func (p *T) look() { note.Bool(p == nil) }

func body() {
	var p *T
	p.look()
	(*p).look()
}
