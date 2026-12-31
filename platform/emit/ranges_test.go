package emit

import (
	"go/token"
	"math/big"
	"math/rand/v2"
	"testing"
)

// Whatever numbers an operation gets, its result lies between the bounds that exactly and fit
// say. This calculates with numbers near the limits of all types and of a float64, and compares
// with package math/big.
func TestSpans(t *testing.T) {
	one := big.NewInt(1)
	power := func(n uint) *big.Int { return new(big.Int).Lsh(one, n) }
	var numbers []*big.Int
	for _, n := range []uint{0, 1, 3, 6, 7, 8, 15, 16, 26, 30, 31, 32, 50, 52, 53, 54, 62, 63, 64} {
		for d := int64(-3); d <= 3; d++ {
			x := new(big.Int).Add(power(n), big.NewInt(d))
			numbers = append(numbers, x, new(big.Int).Neg(x))
		}
	}
	// The product of these two is one less than the lowest int64.
	numbers = append(numbers, big.NewInt(119537721), big.NewInt(-77158673929), big.NewInt(100), big.NewInt(-100))

	ops := []token.Token{token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.AND, token.OR, token.XOR, token.AND_NOT, token.SHL, token.SHR}
	r := rand.New(rand.NewPCG(1, 2))
	for _, bits := range []int{8, 16, 32, 64} {
		for _, signed := range []bool{false, true} {
			k := intKind{bits: bits, signed: signed}
			low, end := big.NewInt(0), power(uint(bits)) // the end is the first number that is too large
			if signed {
				low, end = new(big.Int).Neg(power(uint(bits-1))), power(uint(bits-1))
			}
			var fits []*big.Int
			for _, x := range numbers {
				if x.Cmp(low) >= 0 && x.Cmp(end) < 0 {
					fits = append(fits, x)
				}
			}
			between := func() (x *big.Int, s span) {
				a, b, x := fits[r.IntN(len(fits))], fits[r.IntN(len(fits))], fits[r.IntN(len(fits))]
				if a.Cmp(b) > 0 {
					a, b = b, a
				}
				if x.Cmp(a) < 0 {
					x = a
				} else if x.Cmp(b) > 0 {
					x = b
				}
				lo, _ := new(big.Float).SetInt(a).Float64()
				hi, _ := new(big.Float).SetInt(b).Float64()
				return x, k.fit(span{lo, hi})
			}
			for range 100_000 {
				x, a := between()
				y, b := between()
				op := ops[r.IntN(len(ops))]
				z := new(big.Int)
				switch op {
				case token.ADD:
					z.Add(x, y)
				case token.SUB:
					z.Sub(x, y)
				case token.MUL:
					z.Mul(x, y)
				case token.QUO, token.REM:
					if y.Sign() == 0 {
						continue
					}
					if z.Quo(x, y); op == token.REM {
						z.Rem(x, y)
					}
				case token.AND:
					z.And(x, y)
				case token.OR:
					z.Or(x, y)
				case token.XOR:
					z.Xor(x, y)
				case token.AND_NOT:
					z.AndNot(x, y)
				case token.SHL, token.SHR:
					if y.Sign() < 0 || y.Cmp(power(8)) > 0 {
						continue
					}
					if z.Lsh(x, uint(y.Uint64())); op == token.SHR {
						z.Rsh(x, uint(y.Uint64()))
					}
				}
				// Go keeps the lowest bits.
				z.And(z, new(big.Int).Sub(power(uint(bits)), one))
				if z.Cmp(end) >= 0 {
					z.Sub(z, power(uint(bits)))
				}
				s, got := k.fit(exactly(op, a, b)), new(big.Float).SetInt(z)
				if got.Cmp(big.NewFloat(s.lo)) < 0 || got.Cmp(big.NewFloat(s.hi)) > 0 {
					t.Fatalf("%d bits, signed %v: %v %s %v is %v, and not between %.0f and %.0f\nwith %.0f and %.0f", bits, signed, x, op, y, z, s.lo, s.hi, a, b)
				}
			}
		}
	}
}
