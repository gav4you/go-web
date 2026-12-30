//go:build goweb

// Package sort has the functions that take a slice of any type. In Go, they use reflection.
package sort

import "math/bits"

// swapper returns a function that swaps two elements of the slice in x. Each type of
// slices has its own, see $swap in ../../interfaces.go.
func swapper(x any) func(i, j int)

// lengthOf returns the length of the slice in x.
func lengthOf(x any) int

// anyLength does the same, and Go also takes a text, an array or a map there.
func anyLength(x any) int

func Slice(x any, less func(i, j int) bool) {
	n := lengthOf(x)
	pdqsort_func(lessSwap{less, swapper(x)}, 0, n, bits.Len(uint(n)))
}

func SliceStable(x any, less func(i, j int) bool) {
	stable_func(lessSwap{less, swapper(x)}, lengthOf(x))
}

func SliceIsSorted(x any, less func(i, j int) bool) bool {
	for i := anyLength(x) - 1; i > 0; i-- {
		if less(i, i-1) {
			return false
		}
	}
	return true
}
