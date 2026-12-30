package values

import (
	"cmp"
	"iter"
)

// Order has places that a statement can reach through a pointer.
type Order struct {
	*In
	X int
	L []int
	M map[int]int
	A [2]int
	Z [0]int
}

// In is behind a pointer in an Order.
type In struct{ Y []int }

func (in *In) Get(n int) int { return in.Y[0] + n }
func (in *In) Set(n int)     { in.Y[0] = n }

// Add changes o and gives it back.
func (o *Order) Add(n int) *Order { o.X += n; return o }

// Get needs an Order, and Nothing doesn't.
func (o *Order) Get(n int) int     { return o.X + n }
func (o *Order) Nothing(n int) int { return n }

// Line has a method that gets a copy.
type Line struct {
	X int
	Y string
}

func (l Line) Far(n int) int { return 100*l.X + n }

type Liner struct {
	Line
	Z float64
}

// Alphabet is a shape, too.
type Alphabet struct{ N int }

func (a Alphabet) Letters(n int) int { return a.N * n }

// Spelled is what Alphabet can do.
type Spelled interface{ Letters(n int) int }

// Called has a function and an interface to call.
type Called struct {
	F func(int) int
	S Spelled
}

// Greater is a function with a type parameter.
func Greater[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Counted gives the numbers below n, and Numbered each with its double.
func Counted(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < n && yield(i); i++ {
		}
	}
}

func Numbered(n int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := 0; i < n && yield(i, 2*i); i++ {
		}
	}
}

// Later calls f.
//
//go:noinline
func Later(f func()) { f() }
