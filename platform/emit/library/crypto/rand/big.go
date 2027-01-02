//go:build goweb

package rand

import (
	"errors"
	"io"
	"math/big"
)

func Prime(r io.Reader, bits int) (*big.Int, error) {
	if bits < 2 {
		return nil, errors.New("crypto/rand: prime size must be at least 2-bit")
	}
	b := make([]byte, (bits+7)/8)
	for {
		random(b) // Go doesn't read from r either, since 1.26
		p := new(big.Int).SetBytes(b)
		for i := p.BitLen() - 1; i >= bits; i-- {
			p.SetBit(p, i, 0)
		}
		p.SetBit(p, 0, 1)
		// With its first two bits set, the product of two such numbers has twice as many bits.
		p.SetBit(p, bits-1, 1)
		p.SetBit(p, bits-2, 1)
		if p.ProbablyPrime(20) {
			return p, nil
		}
	}
}

func Int(rand io.Reader, max *big.Int) (n *big.Int, err error) {
	if max.Sign() <= 0 {
		panic("crypto/rand: argument to Int is <= 0")
	}
	n = new(big.Int)
	bits := n.Sub(max, big.NewInt(1)).BitLen()
	b := make([]byte, (bits+7)/8)
	for bits > 0 {
		if _, err := io.ReadFull(rand, b); err != nil {
			return nil, err
		}
		b[0] &= 0xff >> (-bits & 7)
		if n.SetBytes(b).Cmp(max) < 0 {
			break
		}
	}
	return n, nil
}
