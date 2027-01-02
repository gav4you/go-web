package values

import "iter"

// Upto gives the numbers below n. It takes a note when nobody wants more of them, and
// when it has no more.
func Upto(s *State, n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				s.T("stopped")
				s.I(i)
				return
			}
		}
		s.T("end")
	}
}

// Careless gives n numbers, also when nobody wants more.
func Careless(s *State, n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			s.B(yield(i))
		}
	}
}

// Kept gives one number, and leaves the function that takes it in next.
func Kept(next *struct{ F func(int) bool }) iter.Seq[int] {
	return func(yield func(int) bool) {
		next.F = yield
		yield(1)
	}
}

func Split(p Pair) (int, string) { return p.X, p.Y }

// Rounds has v and w in all kinds of loops, with variables of the loop and with others.
func Rounds[T any](s *State, v, w T, change func(T) T) {
	type box struct {
		N int
		V T
	}
	list, fixed, one := []T{v, w}, [2]T{v, w}, map[int]T{7: v}
	pairs := func(yield func(int, T) bool) {
		for i, x := range list {
			if !yield(i, x) {
				return
			}
		}
	}
	both := func(yield func(T) bool) { _ = yield(v) && yield(w) }
	for i, x := range list {
		x = change(x)
		s.I(i)
		s.A(x)
	}
	for i, x := range fixed {
		x = change(x)
		s.I(i)
		s.A(x)
	}
	for i, x := range one {
		x = change(x)
		s.I(i)
		s.A(x)
	}
	for i, x := range pairs {
		x = change(x)
		s.I(i)
		s.A(x)
	}
	for x := range both {
		x = change(x)
		s.A(x)
	}
	for i := range pairs {
		s.I(i)
	}
	for _, x := range pairs {
		s.A(x)
	}
	for range both {
		s.I(1)
	}

	// The list and the others are as before, apart from what is behind a pointer.
	for _, x := range list {
		s.A(x)
	}
	for _, x := range fixed {
		s.A(x)
	}
	s.A(one[7])
	s.A(v)
	s.A(w)

	i, x := 9, v
	for i, x = range list {
		s.I(i)
		s.A(x)
		x = change(x)
	}
	s.I(i)
	s.A(x)
	for i, x = range fixed {
		s.I(i)
		s.A(x)
		x = change(x)
	}
	s.I(i)
	s.A(x)
	for i, x = range one {
		x = change(x)
	}
	s.I(i)
	s.A(x)
	for i, x = range pairs {
		s.I(i)
		s.A(x)
		x = change(x)
	}
	s.I(i)
	s.A(x)
	for x = range both {
		s.A(x)
		x = change(x)
	}
	s.A(x)
	for _, x = range list {
	}
	for i = range list {
	}
	s.I(i)
	s.A(x)

	// Places that are no variables of their own.
	var b box
	p := &b
	for b.N, p.V = range pairs {
		s.I(p.N)
		s.A(b.V)
		b.V = change(b.V)
	}
	for p.N, b.V = range list {
	}
	s.I(b.N)
	s.A(p.V)
	for b.N, b.V = range fixed {
	}
	s.I(b.N)
	s.A(p.V)
	var any1, any2 any
	for any1, any2 = range pairs {
		s.A(any1)
		s.A(any2)
	}
	for any1, any2 = range list {
	}
	s.A(any1)
	s.A(any2)
	for any1, any2 = range one {
	}
	s.A(any1)
	s.A(any2)
	for any2 = range both {
	}
	s.A(any2)
	out, rows, m := make([]T, 2), [2][2]T{}, map[int]T{}
	i = 0
	for i, out[1-i] = range list {
	}
	for i, rows[i][1-i] = range pairs {
	}
	for i, m[i] = range fixed {
	}
	for out[0] = range both {
	}
	for _, x := range out {
		s.A(x)
	}
	for _, row := range rows {
		for _, x := range row {
			s.A(x)
		}
	}
	s.I(len(m))
	s.A(m[0])
	s.A(m[1])

	// Each round has variables of its own, which functions keep.
	var later []func() T
	for i, x := range pairs {
		later = append(later, func() T {
			i++
			x = change(x)
			s.I(i)
			return x
		})
	}
	for _, x := range list {
		later = append(later, func() T {
			x = change(x)
			return x
		})
	}
	for _, f := range later {
		s.A(f())
		s.A(f())
	}
	for _, x := range list {
		s.A(x)
	}
}
