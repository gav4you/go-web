// A pointer to an embedded struct still points to it after somebody puts other values into it.
package page

import "example.test/note"

type T struct{ n int }

func (t *T) get() int { return t.n }

func (t *T) self() *T { return t }

type E struct{ T }

func body() {
	e := E{T{1}}
	get, t := e.get, e.self()
	e.T = T{5}
	note.Int(get())
	note.Int(t.n)
}
