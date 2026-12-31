// Package captured has variables that function literals use. TestCaptured asks Go's compiler
// which of them are in memory, and page code has to say the same.
package captured

type P struct{ x, y int }

func (p P) sum() int { return p.x + p.y }

func (p *P) up() { p.x++ }

type large struct {
	x, y int
	more [20]int
}

var list = []int{1, 2, 3}

func use(...any) {}

func seq(yield func(int) bool) { _ = yield(1) && yield(2) }

func calledAtOnce() {
	var v P
	v.x, v.y = 1, 2
	use(func() int { return v.x + v.y }())
}

func calledLater() {
	var v P
	v.x, v.y = 1, 2
	f := func() int { return v.x }
	use(f())
}

func changedAfterwards() {
	var v P
	f := func() int { return v.x }
	v.x, v.y = 1, 2
	use(f())
}

func changedBefore() {
	v := P{}
	v = P{1, 2}
	v.x++
	use(func() int { return v.x })
}

func changedOnBothSides() {
	var v P
	v.x = 1
	use(func() int { return v.x })
	v.x = 2
}

func changedInside() {
	var v P
	v.x, v.y = 1, 2
	f := func() { v.x++ }
	f()
	use(v.x)
}

func changedByTheSecond() {
	var v, w P
	f := func() int { return v.x + w.x }
	g := func() { v.y = 1 }
	g()
	use(f())
}

func declaredInALoop() {
	for i := range 3 {
		var v P
		v.x, v.y = i, 2
		use(func() int { return v.x + i })
	}
}

func declaredBeforeALoop() {
	var v P
	for i := range 3 {
		v.x, v.y = i, 2
		use(func() int { return v.x + i })
	}
}

func usedBehindALoop() {
	var v P
	for i := range 3 {
		v.x, v.y = i, 2
	}
	use(func() int { return v.x })
}

func usedInALoop() {
	var v P
	v.x, v.y = 1, 2
	for range 3 {
		use(func() int { return v.x })
	}
}

func deeper() {
	for i := range 3 {
		v := i
		v++
		for j := range list {
			w := j
			w++
			use(func() int { return v + w + i + j })
		}
		u := i
		u++
		use(func() int { return u })
	}
}

func ownVariable() {
	for v := (P{}); v.x < 3; v.x++ {
		v.y = 2
		use(func() int { return v.x })
	}
}

func ownVariableChangedAfterwards() {
	for v := (P{}); v.x < 3; v.x++ {
		use(func() int { return v.x })
		v.y = 3
	}
}

func ownVariableInTheCondition() {
	for v := (P{}); func() bool { return v.x < 3 }(); v.x++ {
		use(v)
	}
}

func ownVariableInTheLastPart() {
	for v, n := (P{}), 0; n < 3; func() { use(v.x) }() {
		n++
		v.x = 2
	}
}

func setByALoop() {
	var v P
	for v.y = 0; v.y < 3; v.y++ {
		use(func() int { return v.x })
	}
}

func setByRange() {
	var v P
	for v.x = range list {
		use(func() int { return v.x })
	}
}

func setByRangeBefore() {
	var v P
	for v.x = range list {
	}
	use(func() int { return v.x })
}

func rangeVariables() {
	for i, v := range []P{{1, 2}} {
		v.x = 3
		use(func() int { return v.x + i })
	}
}

func rangeVariablesChangedAfterwards() {
	for i, v := range []P{{1, 2}} {
		use(func() int { return v.x + i })
		v.x = 3
	}
}

func overAFunction() {
	var v, w, u P
	v.x, w.x = 1, 1
	for i := range seq {
		w.x += i
		use(v.x)
	}
	for u.x = range seq {
	}
}

func inTheBodyOverAFunction() {
	for i := range seq {
		var v P
		v.x = 1
		use(func() int { return v.x + i })
	}
}

func jumpBack() {
	n := 0
again:
	var v P
	v.x = n
	n++
	use(func() int { return v.x })
	if n < 3 {
		goto again
	}
}

func jumpBackOver() {
	n, v := 0, P{}
again:
	v.x = n
	n++
	use(func() int { return v.x })
	if n < 3 {
		goto again
	}
}

func jumpForward() {
	n, v := 0, P{}
	if n > 0 {
		goto on
	}
	n++
on:
	v.x = n
	use(func() int { return v.x })
}

func jumpBackInABlock() {
	n, v := 0, P{}
	{
	again:
		if n++; n < 3 {
			goto again
		}
	}
	v.x = n
	use(func() int { return v.x })
}

func deferred() {
	var v, w P
	defer func() { use(v.x) }()
	v.x = 1
	w.x = 1
	defer func() { use(w.x) }()
}

func insideOfEachOther() {
	var v, w P
	v.x, w.x = 1, 1
	f := func() func() int {
		u := 1
		u++
		return func() int { w.x++; return v.x + w.x + u }
	}
	use(f()())
}

func tooLarge() {
	var v large
	v.x = 1
	use(func() int { return v.x })
}

func parameters(v, w P) {
	v.x = 1
	use(func() int { return v.x + w.x })
	w.x = 1
}

func (p P) receiver() {
	p.x = 1
	use(func() int { return p.x })
}

func results() (v, w P) {
	v.x = 1
	use(func() int { return v.x })
	return
}

func typeSwitch(a any) {
	for range 3 {
		switch v := a.(type) {
		case P:
			v.x = 1
			use(func() int { return v.x })
		case int:
			use(func() int { return v })
			v++
		}
	}
}

func inBlocks(n int) {
	var v, w P
	if u := (P{}); n > 0 {
		v.x, u.x = 1, 1
		use(func() int { return u.x })
	} else {
		use(func() int { return w.x })
	}
	switch {
	case n > 1:
		w.x = 1
	}
	use(func() int { return v.x + w.x })
}

func pointers() {
	var v, w, u P
	p := &v
	p.x = 1
	w.up()
	use(func() int { return v.x + w.x + u.sum() })
}

func arrays() {
	var v, w [3]int
	v[1] = 1
	part := w[:]
	part[0] = 1
	use(func() int { return v[1] + w[1] })
}

func inTheSameStatement() {
	var v P
	var f func() int
	v.x, f = 1, func() int { return v.x }
	use(f)
	g := func() int { return 0 }
	n := 0
	n, g = 1, func() int { return n }
	use(g)
}

func received(c chan int) {
	var v, w P
	select {
	case v.x = <-c:
		use(func() int { return v.x + w.x })
	case w.x = <-c:
	}
}

func started() {
	var v, w P
	v.x = 1
	go func() { use(v.x + w.x) }()
	w.x = 1
}

func generic[T any](a T) {
	v, w := a, a
	v = a
	use(func() T { return v }, func() T { return w })
	w = a
}

var _ = func() int { generic(1); return 0 }()

func returned() func() int {
	for v := (P{}); v.x < 3; v.x++ {
		v.y = 2
		return func() int { return v.x }
	}
	return nil
}

func returnedAndUsed() func() int {
	for v := (P{}); v.x < 3; v.x++ {
		v.y = 2
		if v.x > 1 {
			return func() int { return v.x }
		}
		use(func() int { return v.y })
	}
	return nil
}

func returnedNextToAnother() func() int {
	for v, w := (P{}), (P{}); v.x < 3; v.x, w.x = v.x+1, w.x+1 {
		v.y, w.y = 2, 2
		if v.x > 1 {
			return func() int { return v.x + w.x }
		}
		use(func() int { return w.y })
	}
	return nil
}

func returnedFromRange() func() int {
	for i, v := range []P{{1, 2}} {
		return func() int { return v.x + i }
	}
	return nil
}

func returnedValue() int {
	for v := (P{}); v.x < 3; v.x++ {
		return func() int { return v.x }()
	}
	for i := range list {
		return func() int { return i }()
	}
	return 0
}

func returnedUnchanged() func() int {
	for v := 1; ; {
		return func() int { return v }
	}
}

func returnedDeeper() func() int {
	for v := 1; v < 3; v++ {
		for w := v; w < 3; w++ {
			for i := range w {
				u := i
				u++
				return func() int { return u + v + w + i }
			}
			use(func() int { return w })
		}
	}
	return nil
}

func returnedByALiteral() {
	use(func() func() int {
		for v := (P{}); v.x < 3; v.x++ {
			v.y = 2
			return func() int { return v.x }
		}
		return nil
	})
}

func returnedWithAnother() func() int {
	for v := (P{}); v.x < 3; v.x++ {
		return func() int {
			for w := v; w.x < 3; w.x++ {
				f := func() int { return v.x + w.x }
				if w.x > 1 {
					return func() int { return w.x }()
				}
				use(f)
			}
			return 0
		}
	}
	return nil
}

func returnedOverAFunction() func() int {
	for range seq {
		for v := (P{}); v.x < 3; v.x++ {
			v.y = 2
			return func() int { return v.x }
		}
	}
	return nil
}

func returnedFromTheBody() func() int {
	for v := (P{}); v.x < 3; v.x++ {
		v.y = 2
		for range seq {
			return func() int { return v.x }
		}
	}
	return nil
}

func returnedPointer() *P {
	for v := (P{}); v.x < 3; v.x++ {
		return &v
	}
	return nil
}

func deferredInALoop() {
	for v := (P{}); v.x < 3; v.x++ {
		v.y = 2
		defer func() { use(v.x) }()
	}
}

func inBothParts() func() int {
	for v, w := 1, 1; func() bool { return v < 3 }(); func() { w++ }() {
		v += w
		return func() int { return v + w }
	}
	return nil
}
