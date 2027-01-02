// Package other is imported by the refused page.
package other

// Total is changed by start-up code.
var Total = count(1)

func count(n int) int { return n }

// List is generic.
type List[T any] struct{ Items []T }

// First returns the first item.
func (l *List[T]) First() T { return l.Items[0] }

// Last returns the last item.
func (l *List[T]) Last() T { return l.Items[len(l.Items)-1] } // refused: unsafe.Pointer (in other.List[unsafe.Pointer].Last, which testdata/refused/page.go:<var l2> needs)
