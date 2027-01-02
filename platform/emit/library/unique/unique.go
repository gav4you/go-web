//go:build goweb

// Package unique has handles that are equal if the values behind them are. Go keeps each value
// once for that, and a handle leads to it.
package unique

type Handle[T comparable] struct {
	made  bool // false for the zero value, which stands for a nil pointer
	value T    // both are only used if exact, where the values say enough by themselves
	first *T   // otherwise the first one of all values that are equal
}

// exact reports whether two equal values of type T are always the same. A handle of NaN is equal
// to itself, although NaN isn't, and 0 and -0 have one handle.
func exact[T comparable]() bool { panic(outside) }

const outside = "in JavaScript"

// kept leads from a key[T] to the first value. A map without entries has other words for a key
// that can't be compared.
var kept = map[any]any{nil: nil}

type key[T comparable] struct{ value T }

func (h Handle[T]) Value() T {
	if exact[T]() {
		if !h.made {
			var none *T
			return *none
		}
		return h.value
	} else {
		return *h.first
	}
}

func Make[T comparable](value T) Handle[T] {
	if exact[T]() {
		return Handle[T]{made: true, value: value}
	} else {
		at, ok := kept[key[T]{value}]
		if !ok {
			at = &value
			kept[key[T]{value}] = at
		}
		return Handle[T]{first: at.(*T)}
	}
}
