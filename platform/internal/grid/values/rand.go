package values

import (
	"math/rand"
	"strings"
)

// steps is a source of our own, which isn't random at all.
type steps struct{ at int64 }

func (x *steps) Int63() int64    { x.at += 1<<62 + 12345678901; return x.at & (1<<63 - 1) }
func (x *steps) Seed(seed int64) { x.at = seed }

// Seeded asks for the numbers that come after a seed. These are always the same ones.
func Seeded(s *State, seed int) {
	r := rand.New(rand.NewSource(int64(seed-50) * 123456789012))
	switch seed % 4 {
	case 0:
		r = rand.New(&steps{int64(seed)})
	case 1:
		r.Seed(int64(seed))
	case 2:
		source, long := rand.NewSource(1).(rand.Source64)
		s.Show(long, source.Int63(), source.Uint64())
		source.Seed(int64(seed))
		r = rand.New(source)
	}
	for range 4 {
		s.Show(r.Int(), r.Intn(6), r.Intn(1<<40), r.Int31(), r.Int31n(100), r.Int31n(64), r.Int63(), r.Int63n(1e15), r.Int63n(1<<50), r.Uint32(), r.Uint64())
		for _, x := range []float64{r.Float64(), float64(r.Float32()), r.NormFloat64(), r.ExpFloat64()} {
			s.F(x)
		}
		for _, x := range r.Perm(seed % 12) {
			s.I(x)
		}
		list := strings.Split("abcdefghijk", "")
		r.Shuffle(seed%12, func(i, j int) { list[i], list[j] = list[j], list[i] })
		b := make([]byte, seed%20)
		n, err := r.Read(b)
		s.Show(strings.Join(list, ""), b, n, err)
	}
	z := rand.NewZipf(r, 1+float64(seed+1)/40, float64(seed%7+1), uint64(seed)*seed0(seed))
	for range 10 {
		s.Show(z.Uint64())
	}
}

func seed0(seed int) uint64 { return []uint64{1, 100, 1 << 40}[seed%3] }

// Unseeded asks for numbers that nobody knows before, so it only looks whether these are
// possible, and whether each side of a dice comes about as often as the others.
func Unseeded(s *State) {
	rand.Seed(1)
	var sides [6]int
	low, high, right := 1.0, 0.0, true
	for range 3000 {
		sides[rand.Intn(6)]++
		sides[rand.Int31n(6)]++
		sides[rand.Int63n(6)]++
		x := rand.Float64()
		low, high = min(low, x, float64(rand.Float32())), max(high, x)
		right = right && rand.Int() >= 0 && rand.Int31() >= 0 && rand.Int63() >= 0 && rand.ExpFloat64() >= 0 && rand.NormFloat64() < 40
	}
	for _, n := range sides {
		s.B(n > 1200 && n < 1800)
	}
	s.Show(right, low >= 0 && low < 0.1, high > 0.9 && high < 1, rand.Uint32() == rand.Uint32() && rand.Uint64() == rand.Uint64())
	sum := 0
	for _, x := range rand.Perm(20) {
		sum += 1 << x
	}
	list := []int{1, 2, 4}
	rand.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
	b := make([]byte, 40)
	n, err := rand.Read(b)
	s.Show(sum, list[0]+list[1]+list[2], n, err, strings.Trim(string(b), "\x00") == "")
}

// Unlikely asks for what no source can give.
func Unlikely(s *State, which int) {
	r := rand.New(rand.NewSource(1))
	switch which {
	case 0:
		s.I(r.Intn(0))
	case 1:
		s.Show(r.Int31n(-1))
	case 2:
		s.Show(r.Int63n(0))
	case 3:
		s.Show(rand.NewZipf(r, 1, 1, 5) == nil, rand.NewZipf(r, 2, 0.5, 5) == nil)
	case 4:
		r.Shuffle(-1, nil)
	case 5:
		s.I(len(r.Perm(-1)))
	case 6:
		s.I(rand.Intn(-5))
	case 7:
		var none *rand.Zipf
		s.Show(none.Uint64())
	case 8:
		s.Show(rand.New(nil).Uint32())
	}
}
