//go:build goweb

// Package slices has what Go does with unsafe, Sort, and Grow.
package slices

import (
	"cmp"
	"math/bits"
)

// Go's type checker wants a body for each generic function. This one says that there is
// none, and that ../../texts.go or facts in ../../print.go has the function.
const outside = "in JavaScript"

// overlaps reports whether a and b have an element in common.
func overlaps[E any](a, b []E) bool { panic(outside) }

// startIdx returns the place in haystack at which needle begins, which is a part of it.
func startIdx[E any](haystack, needle []E) int { panic(outside) }

// integers and texts say what the type E is.
func integers[E any]() bool { panic(outside) }
func texts[E any]() bool    { panic(outside) }

// Integers that are equal can't be told apart, and strings neither. So it doesn't matter
// how they get in order, and a browser has something for it. Of the numbers with a
// fraction, 0 and -0 are equal and not the same, and where NaN goes is up to Go.
func Sort[S ~[]E, E cmp.Ordered](x S) {
	if integers[E]() {
		sortIntegers(x)
	} else if texts[E]() {
		sortTexts(x)
	} else {
		n := len(x)
		pdqsortOrdered(x, 0, n, bits.Len(uint(n)))
	}
}

func sortIntegers[E any](x []E) { panic(outside) }
func sortTexts[E any](x []E)    { panic(outside) }

// Grow promises room for n more elements. So nobody has to ask then how much there is, and
// the elements are made at once.
func Grow[S ~[]E, E any](s S, n int) S {
	if n < 0 {
		panic("cannot be negative")
	}
	if m := n - (cap(s) - len(s)); m > 0 {
		s = append(s[:cap(s)], make([]E, m)...)[:len(s)]
	}
	return s[:len(s)+n][:len(s)]
}
