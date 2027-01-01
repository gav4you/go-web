// E.sum is a function that gets the whole E. It has to go on to the T in it, because sum is a method of T.
package page

import "example.test/note"

type T struct{ a, b int }

func (t T) sum() int { return t.a + t.b }

func (t *T) add(n int) { t.a += n }

type E struct{ T }

type P struct{ *T }

func body() {
	e := E{T{1, 2}}
	(*E).add(&e, 5)
	note.Int(E.sum(e))
	sum := (*E).sum
	note.Int(sum(&e))
	p := P{&T{3, 4}}
	P.add(p, 5)
	note.Int(P.sum(p))
}
