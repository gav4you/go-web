//go:build goweb

package big

// ProbablyPrime asks as Go does with n = 0, a Miller-Rabin test with base 2 and a Lucas test.
// Nobody knows a number that both take for a prime although it isn't one, and below 2**64 there is
// none. So n more tests with random bases, as in Go, have never changed an answer.
func (x *Int) ProbablyPrime(n int) bool {
	if n < 0 {
		panic("negative n for ProbablyPrime")
	}
	v := x.v
	if v < 2 || andBig(v, 1) == 0 {
		return v == 2
	}
	for p := whole(3); p < 60; p = addBig(p, 2) {
		if remBig(v, p) == 0 {
			return v == p
		}
	}
	return v < 61*61 || millerRabin(v) && lucas(v)
}

func millerRabin(n whole) bool {
	most := subBig(n, 1)
	k := zeros(most)
	y := modBig(2, shrBig(most, k), n)
	if y == 1 || y == most {
		return true
	}
	for ; k > 1; k-- {
		y = remBig(mulBig(y, y), n)
		if y == most {
			return true
		}
		if y == 1 {
			return false
		}
	}
	return false
}

// lucas is the "almost extra strong" test from Baillie and Wagstaff's paper, as Go has it: V(k) for
// the first p from 3 on with a Jacobi symbol (p*p-4/n) of -1.
func lucas(n whole) bool {
	p := whole(3)
	for ; ; p = addBig(p, 1) {
		if p > 10000 {
			panic("math/big: internal error: cannot find (D/n) = -1 for " + textBig(n, 10))
		}
		j := jacobi(subBig(mulBig(p, p), 4), n)
		if j == -1 {
			break
		}
		if j == 0 {
			return n == addBig(p, 2)
		}
		if p == 40 { // there is no such p for a square
			if r := rootBig(n); mulBig(r, r) == n {
				return false
			}
		}
	}
	s := addBig(n, 1)
	r := zeros(s)
	s = shrBig(s, r)
	less := subBig(n, 2)
	// v is V(k), and next V(k+1), modulo n.
	v, next := whole(2), p
	for i := bitsBig(s); i >= 0; i-- {
		both := modulo(subBig(mulBig(v, next), p), n)
		if andBig(shrBig(s, uint(i)), 1) != 0 {
			v, next = both, modulo(subBig(mulBig(next, next), 2), n)
		} else {
			v, next = modulo(subBig(mulBig(v, v), 2), n), both
		}
	}
	if v == 2 || v == less {
		// U(s) is 0 if P*V(s) and 2*V(s+1) are the same.
		if remBig(subBig(mulBig(v, p), shlBig(next, 1)), n) == 0 {
			return true
		}
	}
	for ; r > 1; r-- {
		if v == 0 {
			return true
		}
		if v == 2 {
			return false
		}
		v = modulo(subBig(mulBig(v, v), 2), n)
	}
	return false
}
