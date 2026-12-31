//go:build goweb

package rand

// Uint64 does the same as Go's own, which takes the 128 bits apart. JavaScript can calculate
// with all of them at once.
func (p *PCG) Uint64() (x uint64) {
	p.hi, p.lo, x = advance(p.hi, p.lo)
	return x
}

func advance(hi, lo uint64) (hi2, lo2, x uint64)
