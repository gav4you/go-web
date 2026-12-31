//go:build goweb

package rand

import "math"

const outside = "in JavaScript"

func runtime_rand() uint64 { return chance[uint64](0) }

// The functions that aren't methods give numbers that nobody can know before. So it counts how
// often each one comes, and not how Go finds them. These ways need no numbers of 64 bits, which
// are slow in JavaScript.

// word32 returns 32 bits by chance.
func word32() uint32

// chance returns 64 bits by chance, or fewer.
func chance[Int any](fewer int) Int { panic(outside) }

// unit returns k/(1<<53) for a k by chance.
func unit() float64

// below returns one of the whole numbers from 0 to n-1.
func below[Int any](n Int) Int { panic(outside) }

func Uint32() uint32 { return word32() }

func Uint64() uint64 { return chance[uint64](0) }

func Uint() uint { return chance[uint](0) }

func Int64() int64 { return chance[int64](1) }

func Int() int { return chance[int](1) }

func Int32() int32 { return int32(word32() >> 1) }

func Int64N(n int64) int64 {
	if n <= 0 {
		panic("invalid argument to Int64N")
	}
	return below(n)
}

func Uint64N(n uint64) uint64 {
	if n == 0 {
		panic("invalid argument to Uint64N")
	}
	return below(n)
}

func Int32N(n int32) int32 {
	if n <= 0 {
		panic("invalid argument to Int32N")
	}
	return below(n)
}

func Uint32N(n uint32) uint32 {
	if n == 0 {
		panic("invalid argument to Uint32N")
	}
	return below(n)
}

func IntN(n int) int {
	if n <= 0 {
		panic("invalid argument to IntN")
	}
	return below(n)
}

func UintN(n uint) uint {
	if n == 0 {
		panic("invalid argument to UintN")
	}
	return below(n)
}

func N[Int intType](n Int) Int {
	if n <= 0 {
		panic("invalid argument to N")
	}
	return below(n)
}

func Float64() float64 { return unit() }

func Float32() float32 { return float32(word32()>>8) / (1 << 24) }

func Perm(n int) []int {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	Shuffle(len(p), func(i, j int) { p[i], p[j] = p[j], p[i] })
	return p
}

func Shuffle(n int, swap func(i, j int)) {
	if n < 0 {
		panic("invalid argument to Shuffle")
	}
	for i := n - 1; i > 0; i-- {
		swap(i, below(i+1))
	}
}

// The way of George Marsaglia: a place by chance in a circle.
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
