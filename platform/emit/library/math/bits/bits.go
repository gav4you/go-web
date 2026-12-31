//go:build goweb

// Package bits has the errors that belong to Go's runtime, and what Go does with tables
// whose bytes are no text.
package bits

// fault is an error of Go's runtime.
type fault string

func (f fault) Error() string { return "runtime error: " + string(f) }

func (f fault) RuntimeError() {}

var (
	overflowError error = fault("integer overflow")
	divideError   error = fault("integer divide by zero")
)

func Len8(x uint8) int   { return Len32(uint32(x)) }
func Len16(x uint16) int { return Len32(uint32(x)) }
func Len32(x uint32) int

func Len64(x uint64) int {
	if h := high(x); h != 0 {
		return 32 + Len32(h)
	}
	return Len32(uint32(x))
}

func Reverse8(x uint8) uint8 {
	x = x>>1&0x55 | x&0x55<<1
	x = x>>2&0x33 | x&0x33<<2
	return x>>4 | x<<4
}

func Reverse16(x uint16) uint16 { return uint16(Reverse8(uint8(x)))<<8 | uint16(Reverse8(uint8(x>>8))) }

// JavaScript takes about a hundred times as long for a number with more than 53 bits as for
// another one. So what follows takes few steps with these, or none.

func Add64(x, y, carry uint64) (sum, carryOut uint64)
func Sub64(x, y, borrow uint64) (diff, borrowOut uint64)
func Mul64(x, y uint64) (hi, lo uint64)
func quoRem(hi, lo, y uint64) (quo, rem uint64)

func Div64(hi, lo, y uint64) (quo, rem uint64) {
	if y == 0 {
		panic(divideError)
	}
	if y <= hi {
		panic(overflowError)
	}
	if hi == 0 {
		return lo / y, lo % y
	}
	return quoRem(hi, lo, y)
}

func Rem64(hi, lo, y uint64) uint64 {
	if y == 0 {
		panic(divideError)
	}
	_, rem := quoRem(hi, lo, y)
	return rem
}

func RotateLeft64(x uint64, k int) uint64

// high returns the upper half of x.
func high(x uint64) uint32

func OnesCount64(x uint64) int { return OnesCount32(high(x)) + OnesCount32(uint32(x)) }

func TrailingZeros64(x uint64) int {
	if low := uint32(x); low != 0 {
		return TrailingZeros32(low)
	}
	return 32 + TrailingZeros32(high(x))
}

func Reverse64(x uint64) uint64 {
	return uint64(Reverse32(uint32(x)))<<32 | uint64(Reverse32(high(x)))
}

func ReverseBytes64(x uint64) uint64 {
	return uint64(ReverseBytes32(uint32(x)))<<32 | uint64(ReverseBytes32(high(x)))
}
