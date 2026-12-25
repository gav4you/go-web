// A return statement stores into a result that has a name.
package page

import "example.test/note"

type T struct {
	N    int
	Self *T
}

func make1() (v T) { return T{N: 1, Self: &v} }

func body() {
	v := make1()
	note.Bool(v.Self.Self == nil)
	note.Int(v.Self.N)
}
