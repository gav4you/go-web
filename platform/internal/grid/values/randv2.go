package values

import (
	v1 "math/rand"
	"math/rand/v2"
	"strings"
)

// key makes a key for ChaCha8.
func key(roll func(int) int) (k [32]byte) {
	for i := range k {
		k[i] = byte(roll(256))
	}
	return k
}

// SeededV2 asks math/rand/v2 for the numbers that come after a seed.
func SeededV2(s *State, seed int) {
	roll := Dice(seed)
	word := func() uint64 { return uint64(roll(1<<28))<<40 ^ uint64(roll(1<<28))<<20 ^ uint64(roll(1<<28)) }
	p, c := rand.NewPCG(word(), word()), rand.NewChaCha8(key(roll))
	r := rand.New(p)
	switch seed % 3 {
	case 0:
		p.Seed(uint64(seed), 1<<63)
	case 1:
		if seed%2 == 0 {
			c.Seed(key(roll))
		}
		r = rand.New(c)
	}
	for range 4 {
		s.Show(r.Int(), r.IntN(6), r.IntN(1<<40), r.Int32(), r.Int32N(100), r.Int32N(64), r.Int64(), r.Int64N(1e15), r.Int64N(1<<50), r.Uint32(), r.Uint32N(77), r.Uint64(), r.Uint64N(1<<63+5), r.UintN(1000), r.Uint())
		for _, x := range []float64{r.Float64(), float64(r.Float32()), r.NormFloat64(), r.ExpFloat64()} {
			s.F(x)
		}
		for _, x := range r.Perm(seed % 12) {
			s.I(x)
		}
		list := strings.Split("abcdefghijk", "")
		r.Shuffle(seed%12, func(i, j int) { list[i], list[j] = list[j], list[i] })
		s.T(strings.Join(list, ""))
	}
	z := rand.NewZipf(r, 1+float64(seed+1)/40, float64(seed%7+1), uint64(seed)*seed0(seed))
	for range 10 {
		s.Show(z.Uint64())
	}
}

// Sources asks the two sources themselves, keeps where they are, and goes on from there.
func Sources(s *State, seed int) {
	roll := Dice(seed)
	p, c := rand.NewPCG(uint64(seed), 7), rand.NewChaCha8(key(roll))
	for range roll(700) {
		c.Uint64()
	}
	b := make([]byte, roll(100))
	n, err := c.Read(b)
	s.Show(b, n, err, c.Uint64(), p.Uint64())
	n, err = c.Read(b[:min(len(b), roll(20))])
	s.Show(b, n, err, c.Uint64(), p.Uint64())
	ofP, err := p.MarshalBinary()
	s.Show(ofP, err)
	ofC, err := c.MarshalBinary()
	s.Show(ofC, err)
	ofP, err = p.AppendBinary([]byte("p"))
	s.Show(ofP, err)
	ofC, err = c.AppendBinary(nil)
	s.Show(len(ofC), err)
	p2, c2 := rand.NewPCG(0, 0), new(rand.ChaCha8)
	s.Show(p2.UnmarshalBinary(ofP), p2.UnmarshalBinary(ofP[1:]), c2.UnmarshalBinary(ofC))
	for range 40 {
		s.B(p.Uint64() == p2.Uint64() && c.Uint64() == c2.Uint64())
	}
	s.Show(c.Uint64(), p.Uint64())
	ofC[roll(len(ofC))]++
	s.Show(c2.UnmarshalBinary(ofC), c2.UnmarshalBinary(ofC[:roll(len(ofC))]), p2.UnmarshalBinary(nil))
}

// UnseededV2 does for math/rand/v2 what Unseeded does for math/rand.
func UnseededV2(s *State) {
	var sides [6]int
	low, high, right := 1.0, 0.0, true
	for range 1500 {
		sides[rand.IntN(6)]++
		sides[rand.Int32N(6)]++
		sides[rand.Int64N(6)]++
		sides[rand.UintN(6)]++
		sides[rand.Uint32N(6)]++
		sides[rand.Uint64N(6)]++
		sides[rand.N(6)]++
		sides[rand.N(uint8(6))]++
		sides[rand.N(XNum[8])%6]++ // from 0 to 6
		sides[rand.N(uint64(6))]++
		x := rand.Float64()
		low, high = min(low, x, float64(rand.Float32())), max(high, x)
		right = right && rand.Int() >= 0 && rand.Int32() >= 0 && rand.Int64() >= 0 && rand.ExpFloat64() >= 0 && rand.NormFloat64() < 40
	}
	for i, n := range sides {
		if i == 0 {
			n -= 200
		}
		s.B(n > 2000 && n < 3000)
	}
	s.Show(right, low >= 0 && low < 0.1, high > 0.9 && high < 1, rand.Uint32() == rand.Uint32() && rand.Uint64() == rand.Uint64() && rand.Uint() == rand.Uint())
	sum := 0
	for _, x := range rand.Perm(20) {
		sum += 1 << x
	}
	list := []int{1, 2, 4}
	rand.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
	s.Show(sum, list[0]+list[1]+list[2])
}

// Thirds asks for numbers below limits that need up to 64 bits, and counts how many come from
// each third of what is possible.
func Thirds(s *State) {
	count := func(limit uint64, next func() uint64) {
		var thirds [3]int
		for range 900 {
			thirds[next()/((limit-1)/3+1)]++
		}
		for _, n := range thirds {
			s.B(n > 180 && n < 420)
		}
	}
	for _, n := range []uint64{3, 3_000_000_000, 1<<32 - 1, 1 << 32, 1<<53 - 1, 1 << 53, 1<<53 + 1, 3 << 60, 3 << 62, 1<<64 - 1} {
		count(n, func() uint64 { return rand.Uint64N(n) })
		count(n, func() uint64 { return rand.N(n) })
		if n < 1<<63 {
			count(n, func() uint64 { return uint64(rand.Int64N(int64(n))) })
			count(n, func() uint64 { return uint64(rand.IntN(int(n))) })
			count(n, func() uint64 { return uint64(v1.Int63n(int64(n))) })
			count(n, func() uint64 { return uint64(v1.Intn(int(n))) })
		}
		if n < 1<<32 {
			count(n, func() uint64 { return uint64(rand.Uint32N(uint32(n))) })
		}
	}
	count(1<<31-1, func() uint64 { return uint64(rand.Int32N(1<<31 - 1)) })
	count(1<<31-1, func() uint64 { return uint64(v1.Int31n(1<<31 - 1)) })
	// All numbers that a source without a limit gives.
	count(1<<64-1, rand.Uint64)
	count(1<<64-1, v1.Uint64)
	count(1<<63, func() uint64 { return uint64(rand.Int64()) })
	count(1<<63, func() uint64 { return uint64(v1.Int63()) })
	count(1<<63, func() uint64 { return uint64(rand.Int()) })
	count(1<<32, func() uint64 { return uint64(rand.Uint32()) })
	count(1<<31, func() uint64 { return uint64(rand.Int32()) })
	count(1<<53, func() uint64 { return uint64(rand.Float64() * (1 << 53)) })
	count(1<<24, func() uint64 { return uint64(rand.Float32() * (1 << 24)) })
}

// UnlikelyV2 asks for what no source can give.
func UnlikelyV2(s *State, which int) {
	r := rand.New(rand.NewPCG(1, 2))
	switch which {
	case 0:
		s.I(r.IntN(0))
	case 1:
		s.Show(r.Int32N(-1))
	case 2:
		s.Show(r.Int64N(0))
	case 3:
		s.Show(r.Uint32N(0))
	case 4:
		s.Show(r.Uint64N(0))
	case 5:
		s.Show(r.UintN(0))
	case 6:
		s.I(rand.N(0))
	case 7:
		s.Show(rand.NewZipf(r, 1, 1, 5) == nil, rand.NewZipf(r, 2, 0.5, 5) == nil)
	case 8:
		r.Shuffle(-1, nil)
	case 9:
		s.I(len(r.Perm(-1)))
	case 10:
		s.Show(rand.N(XNum[0]))
	case 11:
		s.Show(rand.New(nil).Uint32())
	case 12:
		var none *rand.PCG
		s.Show(none.Uint64())
	}
}
