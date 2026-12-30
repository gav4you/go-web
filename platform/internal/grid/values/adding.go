package values

// Adder has a method with an argument, for the question when Go looks at this argument and when at
// what is in the interface. Each of the types here keeps its value in another way.
type Adder interface{ Plus(n int) int }

type (
	Coin struct {
		X int
		Y string
	}
	Dot    int
	Trio   [3]int
	Rows   []int
	Tally  struct{ X int }
	Adds   func(int) int
	Weight float64
	Sums   map[string]int
	Lent   struct{ *Coin } // and the method of *Coin
	Duo    struct {
		*Coin
		N int
	}
	Only  struct{ Adder } // and the method of what is in it
	Cover struct {
		Adder
		N int
	}
)

func (c Coin) Plus(n int) int   { return c.X + n }
func (d Dot) Plus(n int) int    { return int(d) + n }
func (t Trio) Plus(n int) int   { return t[0] + n }
func (r Rows) Plus(n int) int   { return r[0] + n }
func (a Adds) Plus(n int) int   { return a(n) }
func (w Weight) Plus(n int) int { return int(w) + n }
func (s Sums) Plus(n int) int   { return s["a"] + n }

// Plus changes t, and can do without one.
func (t *Tally) Plus(n int) int {
	if t == nil {
		return -n
	}
	t.X += n
	return t.X
}

// Stored is a value and a number.
type Stored[T any] struct {
	F T
	K int
}
