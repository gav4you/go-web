// Package odd has types whose names need care: its path has a point in it, and most of
// its types are declared inside of functions. In square brackets, Go writes the path of
// a type with %2e for the point, and the number of a type like that.
package odd

// Node is a type of the package.
type Node struct{ R int }

// Box holds anything.
type Box[T any] struct{ V T }

func fields() any {
	return Box[struct {
		a int
		Node
		B string `json:"b"`
	}]{}
}

func methods() any {
	return Box[interface {
		m()
		N() Node
	}]{}
}

func second() any {
	type alias = Node // it has no number of its own
	type first struct{ alias }
	return Box[first]{}
}

func several[K comparable, V any]() any {
	type entry struct {
		k K
		v V
	}
	return entry{}
}

func inside[K comparable, V any]() any {
	type entry struct{ k K }
	return Box[entry]{}
}

func list[T any](v T) any {
	type pointer = []*T
	type q []T
	return Box[Box[q]]{Box[q]{q{v}}}
}

// Literal has a type without a name in it.
func (b Box[T]) Literal() any { return struct{ X T }{b.V} }

// Named has one with a name.
func (b Box[T]) Named() any {
	type n struct{ Box[T] }
	return n{b}
}

var hidden = func() any {
	type z []int
	return Box[z]{z{1}}
}()
