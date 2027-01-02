//go:build goweb

// Package constanttime has what Go's compiler replaces with instructions of the processor that take
// the same time for all values. A browser promises that for nothing.
package constanttime

func Select(v, x, y int) int {
	if v != 0 {
		return x
	}
	return y
}

func ByteEq(x, y uint8) int { return one(x == y) }
func Eq(x, y int32) int     { return one(x == y) }
func LessOrEq(x, y int) int { return one(x <= y) }

func one(yes bool) int {
	if yes {
		return 1
	}
	return 0
}
