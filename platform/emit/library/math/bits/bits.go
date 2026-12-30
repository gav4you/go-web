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
	if x >= 1<<32 {
		return 32 + Len32(uint32(x>>32))
	}
	return Len32(uint32(x))
}

func Reverse8(x uint8) uint8 {
	x = x>>1&0x55 | x&0x55<<1
	x = x>>2&0x33 | x&0x33<<2
	return x>>4 | x<<4
}

func Reverse16(x uint16) uint16 { return uint16(Reverse8(uint8(x)))<<8 | uint16(Reverse8(uint8(x>>8))) }
