// The method gets a copy of what q points to, and Go makes it after the call. Go Web may refuse this.
package page

import "example.test/note"

type T struct{ n int }

func (t T) plus(k int) int { return t.n + k }

var q = &T{1}

func change() int { q.n = 5; return 0 }

func body() { note.Int(q.plus(change())) }
