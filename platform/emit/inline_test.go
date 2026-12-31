package emit

import (
	"fmt"
	"go/token"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

// JavaScript calculates an index without looking whether there is a place for all digits. This
// compares what comes out with package math/big: it's right, or as far from 0 as guess says.
func TestGuesses(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	limits := []float64{0, 1, 2, 3, 255, 1 << 20, 1<<31 - 1, 1 << 31, 1 << 32, longest, 1 << 40, ages, 1 << 52, safe}
	one := func() float64 {
		n := limits[r.IntN(len(limits))]
		if r.IntN(3) == 0 {
			n = -n
		}
		return n
	}
	type number struct {
		guess
		value float64  // what JavaScript has
		exact *big.Int // what it should be
		code  string
	}
	var any func(depth int) number
	any = func(depth int) number {
		if depth == 0 || r.IntN(5) == 0 {
			a, b := one(), one()
			s := span{min(a, b), max(a, b)}
			v := min(max(one()+float64(r.IntN(3)-1), s.lo), s.hi)
			exact, _ := big.NewFloat(v).Int(nil)
			return number{guess{is: s, off: math.Inf(1)}, v, exact, fmt.Sprintf("%.0f", v)}
		}
		a, b := any(depth-1), any(depth-1)
		op := []token.Token{token.ADD, token.SUB, token.MUL}[r.IntN(3)]
		n := number{guess{is: exactly(op, a.is, b.is), off: off(op, a.guess, b.guess)}, 0, new(big.Int), "(" + a.code + op.String() + b.code + ")"}
		switch op {
		case token.ADD:
			n.value = a.value + b.value
			n.exact.Add(a.exact, b.exact)
		case token.SUB:
			n.value = a.value - b.value
			n.exact.Sub(a.exact, b.exact)
		case token.MUL:
			n.value = a.value * b.value
			n.exact.Mul(a.exact, b.exact)
		}
		return n
	}
	wrong := 0
	for range 1_000_000 {
		n := any(1 + r.IntN(4))
		if n.value < n.is.lo || n.value > n.is.hi {
			t.Fatalf("%s is %.0f in JavaScript, and not between %.0f and %.0f", n.code, n.value, n.is.lo, n.is.hi)
		}
		if big.NewFloat(n.value).Cmp(new(big.Float).SetInt(n.exact)) == 0 {
			continue
		}
		wrong++
		if math.Abs(n.value) < n.off {
			t.Fatalf("%s is %.0f in JavaScript, and should be %s. That is nearer to 0 than %.0f", n.code, n.value, n.exact, n.off)
		}
	}
	if wrong < 1000 {
		t.Errorf("only %d numbers were wrong, so this shows little", wrong)
	}
}
