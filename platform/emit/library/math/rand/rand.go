//go:build goweb

package rand

import "math"

const outside = "in JavaScript"

func runtime_rand() uint64 { return chance[uint64](0) }

// The functions that aren't methods get their numbers from the browser. Since Go 1.24, Seed
// changes nothing about that. For the ways without numbers of 64 bits, see math/rand/v2.
var numbers = &Rand{src: &runtimeSource{}, s64: &runtimeSource{}}

func globalRand() *Rand { return numbers }

func Seed(seed int64) {}

func word32() uint32

func chance[Int any](fewer int) Int { panic(outside) }

func unit() float64

func below[Int any](n Int) Int { panic(outside) }

func random(p []byte)

func Uint32() uint32 { return word32() }

func Uint64() uint64 { return chance[uint64](0) }

func Int63() int64 { return chance[int64](1) }

func Int() int { return chance[int](1) }

func Int31() int32 { return int32(word32() >> 1) }

func Int63n(n int64) int64 {
	if n <= 0 {
		panic("invalid argument to Int63n")
	}
	return below(n)
}

func Int31n(n int32) int32 {
	if n <= 0 {
		panic("invalid argument to Int31n")
	}
	return below(n)
}

func Intn(n int) int {
	if n <= 0 {
		panic("invalid argument to Intn")
	}
	return below(n)
}

func Float64() float64 { return unit() }

func Float32() float32 {
	for {
		if f := float32(unit()); f < 1 {
			return f
		}
	}
}

func Perm(n int) []int {
	m := make([]int, n)
	for i := range m {
		j := below(i + 1)
		m[i] = m[j]
		m[j] = i
	}
	return m
}

func Shuffle(n int, swap func(i, j int)) {
	if n < 0 {
		panic("invalid argument to Shuffle")
	}
	for i := n - 1; i > 0; i-- {
		swap(i, below(i+1))
	}
}

func Read(p []byte) (n int, err error) {
	random(p)
	return len(p), nil
}

func NormFloat64() float64 {
	for {
		x, y := 2*unit()-1, 2*unit()-1
		if s := x*x + y*y; 0 < s && s < 1 {
			return x * math.Sqrt(-2*math.Log(s)/s)
		}
	}
}

func ExpFloat64() float64 {
	for {
		if x := unit(); x > 0 {
			return -math.Log(x)
		}
	}
}
