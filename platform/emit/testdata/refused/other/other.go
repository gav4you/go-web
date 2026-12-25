// Package other is imported by the refused page.
package other

// Total is changed by start-up code.
var Total = count(1)

func count(n int) int { return n }

// List is generic.
type List[T any] struct{ Items []T }
