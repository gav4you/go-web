// Package pruned has code that never runs. TestPrune compares what page code leaves of it with
// what Go's compiler leaves: which of the function literals.
package pruned

const (
	debug  = false
	system = "js"
	size   = 8
)

func do(f func()) { f() }

func ifs(n int, b bool) int {
	if debug {
		do(func() { n = 1 })
	}
	if !debug {
		do(func() { n = 2 })
	} else {
		do(func() { n = 3 })
	}
	if debug && b {
		do(func() { n = 4 })
	}
	if b && debug {
		do(func() { n = 5 })
	} else {
		do(func() { n = 6 })
	}
	if debug || b {
		do(func() { n = 7 })
	}
	if b || !debug {
		do(func() { n = 8 })
	} else {
		do(func() { n = 9 })
	}
	if (debug && b) || debug {
		do(func() { n = 10 })
	}
	if (debug) && b {
		do(func() { n = 11 })
	}
	if (debug && b) && b {
		do(func() { n = 12 })
	}
	if !(debug && b) {
		do(func() { n = 13 })
	} else {
		do(func() { n = 14 })
	}
	if b {
		do(func() { n = 15 })
	} else if debug {
		do(func() { n = 16 })
	} else {
		do(func() { n = 17 })
	}
	if b {
		do(func() { n = 18 })
	} else if debug {
		do(func() { n = 19 })
	}
	if b {
		do(func() { n = 20 })
	} else if !debug {
		do(func() { n = 21 })
	} else if b {
		do(func() { n = 22 })
	}
	if n := n + 1; debug {
		do(func() { n = 23 })
	} else if m := n; size == 8 {
		do(func() { n = m })
	} else {
		do(func() { n = 24 })
	}
	if do(func() { n = 25 }); debug {
		do(func() { n = 26 })
	}
	if b && (func() bool { n = 27; return false })() && debug {
		do(func() { n = 28 })
	}
	if debug && (func() bool { n = 29; return false })() {
		do(func() { n = 30 })
	}
	if !debug || (func() bool { n = 31; return false })() {
		do(func() { n = 32 })
	}
	if !debug && (func() bool { n = 33; return false })() {
		do(func() { n = 34 })
	}
	if size > 4 && size < 16 {
		if size < 8 {
			do(func() { n = 35 })
		}
		do(func() { n = 36 })
	}
	return n
}

func loops(n int, b bool) int {
	for debug {
		do(func() { n = 1 })
	}
	for i := 0; debug && i < n; i++ {
		do(func() { n = 2 })
	}
	for do(func() { n = 3 }); b && debug; do(func() { n = 4 }) {
		do(func() { n = 5 })
	}
	for !debug {
		do(func() { n = 6 })
		break
		do(func() { n = 7 }) // nothing comes after break, but the compiler only looks for return, goto and panic
	}
	for i := range 3 {
		if i > 1 {
			continue
			do(func() { n = 8 })
		}
		return n
		do(func() { n = 9 })
	}
	for {
		if debug {
			do(func() { n = 10 })
			break
		}
		if n++; n > 10 {
			return n
		}
	}
	do(func() { n = 11 })
	return n
}

func switches(n int, b bool) int {
	switch system {
	case "windows":
		do(func() { n = 1 })
	case "darwin", "js":
		do(func() { n = 2 })
	case "linux":
		do(func() { n = 3 })
	default:
		do(func() { n = 4 })
	}
	switch system {
	default:
		do(func() { n = 5 })
	case "windows", "linux":
		do(func() { n = 6 })
	}
	switch system {
	case "windows":
		do(func() { n = 7 })
	}
	switch m := n; system {
	case "windows":
		do(func() { n = m })
	}
	switch system {
	case "js":
		do(func() { n = 8 })
		fallthrough
	case "linux":
		do(func() { n = 9 })
	default:
		do(func() { n = 10 })
	}
	switch system {
	case "linux":
		do(func() { n = 11 })
		fallthrough
	case "js":
		do(func() { n = 12 })
	}
	switch name := "js"; system {
	case name:
		do(func() { n = 13 })
	case "js":
		do(func() { n = 14 })
	}
	switch {
	case debug:
		do(func() { n = 15 })
	case size == 8:
		do(func() { n = 16 })
	default:
		do(func() { n = 17 })
	}
	switch {
	case debug:
		do(func() { n = 18 })
	case b:
		do(func() { n = 19 })
	}
	switch n {
	case 1:
		do(func() { n = 20 })
	case 2:
		return n
		do(func() { n = 21 })
	}
	switch size {
	case 4:
		do(func() { n = 22 })
	case 8:
		if b {
			break
		}
		do(func() { n = 23 })
	}
here:
	switch size {
	case 8:
		for range n {
			break here
		}
		do(func() { n = 24 })
	default:
		do(func() { n = 25 })
	}
	switch x := any(n).(type) {
	case int:
		panic(x)
		do(func() { n = 26 })
	case string:
		do(func() { n = 27 })
	}
	return n
}

func after(n int, c chan int) int {
	var f func() int
	if n == 1 {
		return n
		do(func() { n = 1 })
	}
	if n == 2 {
		panic("two")
		do(func() { n = 2 })
	}
	if n == 3 {
		goto end
		do(func() { n = 3 })
	}
	if n == 4 {
		{
			return n
		}
		do(func() { n = 4 })
	}
	if n == 5 {
		if c == nil {
			return n
		} else {
			panic("five")
		}
		do(func() { n = 5 })
	}
	if n == 6 {
		if c == nil {
			return n
		}
		do(func() { n = 6 })
	}
	if n == 7 {
		if !debug {
			return n
		}
		do(func() { n = 7 })
	}
	if n == 8 {
		if debug {
			return n
		}
		do(func() { n = 8 })
	}
	if n == 9 {
		return n
		do(func() { n = 9 })
	again:
		do(func() { n = 10 })
		if n < 20 {
			goto again
		}
		return n
		do(func() { n = 11 })
	}
	if n == 10 {
		if c == nil {
			return n
			do(func() { n = 12 }) // the last statement of the block counts, and this isn't a return
		} else {
			return n
		}
		do(func() { n = 13 })
	}
	if n == 11 {
		{
			return n

		}
		do(func() { n = 14 })
	}
	if n == 12 {
		for {
			do(func() { n = 15 })
			return n
		}
		do(func() { n = 16 })
	}
	if n == 13 {
		select {
		case <-c:
			return n
			do(func() { n = 17 })
		default:
			do(func() { n = 18 })
		}
	}
	if n == 14 {
		println("fourteen")
		do(func() { n = 24 })
	}
	if n == 15 {
		panic := func(string) {}
		panic("fifteen")
		do(func() { n = 25 })
	}
	f = func() int {
		return n
		do(func() { n = 19 })
		return n
	}
	func() {
		defer func() { recover() }()
		panic("done")
		defer func() { n = 20 }()
	}()
	{
		return f()
	}
	do(func() { n = 21 })
end:
	do(func() { n = 22 })
	return n
	do(func() { n = 23 })
	return n
}

// For the compiler, the body of a loop over a function is a function of its own, and what leaves it is a return.
func over(n int, b bool, all func(func(int) bool), c chan int) int {
	for x := range all {
		if x == 1 {
			break
			do(func() { n = 1 })
		}
		if x == 2 {
			continue
			do(func() { n = 2 })
		}
		for range 3 {
			if b {
				break
				do(func() { n = 3 })
			}
			continue
			do(func() { n = 4 })
		}
		switch x {
		case 3:
			break
			do(func() { n = 5 })
		case 4:
			continue
			do(func() { n = 6 })
		}
		select {
		case <-c:
			break
			do(func() { n = 7 })
		default:
			if b {
				continue
				do(func() { n = 8 })
			}
		}
		switch any(x).(type) {
		case int:
			break
			do(func() { n = 9 })
		}
		if x == 5 {
			return n
			do(func() { n = 10 })
		}
		if x == 6 {
			if b {
				break
			} else {
				continue
			}
			do(func() { n = 11 })
		}
		func() {
			for {
				break
				do(func() { n = 12 })
			}
		}()
		for do(func() { n = 13 }); b; {
			break
		}
	}
outer:
	for x := range all {
		for y := range all {
			if y == 1 {
				break outer
				do(func() { n = 14 })
			}
			if y == 2 {
				continue outer
				do(func() { n = 15 })
			}
			if y == 3 {
				break
				do(func() { n = 16 })
			}
		inner:
			for range x {
				for range y {
					if b {
						break inner
						do(func() { n = 17 })
					}
					continue inner
					do(func() { n = 18 })
				}
				continue outer
				do(func() { n = 19 })
			}
		}
	here:
		for range 2 {
			if b {
				break here
				do(func() { n = 20 })
			}
			if n == 1 {
				break outer
				do(func() { n = 21 })
			}
			goto there
			do(func() { n = 22 })
		}
	there:
		do(func() { n = 23 })
	}
plain:
	for range 2 {
		for range all {
			if b {
				break plain
				do(func() { n = 24 })
			}
			continue plain
			do(func() { n = 25 })
		}
		break plain
		do(func() { n = 26 })
	}
	each(all, func() { n = 27 })
	each2[int](all, func() { n = 28 })
	return n
}

func each[F ~func(func(int) bool)](all F, f func()) {
	for range all {
		break
		do(func() { f() })
	}
	for range 2 {
		break
		do(func() { f() })
	}
	if debug {
		do(func() { f() })
	}
}

func each2[T any, F interface{ func(func(T) bool) }](all F, f func()) {
	for range all {
		continue
		do(func() { f() })
	}
}

type list []int

func (l list) each(n int) {
	if debug {
		do(func() { n = 1 })
	}
	do(func() { n = 2 })
}

var set = func(n int) int {
	if debug {
		do(func() { n = 1 })
	}
	return n
	do(func() { n = 2 })
	return n
}

func init() {
	if debug {
		do(func() {})
	}
}
