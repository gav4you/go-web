//go:build goweb

// Package unique has handles that are equal if the values behind them are. Go keeps each value
// once for that, and a handle leads to it. Here a handle has the value inside.
package unique

type Handle[T comparable] struct {
	made  bool // false for the zero value, which stands for a nil pointer
	value T
}

func (h Handle[T]) Value() T {
	if !h.made {
		var none *T
		return *none
	}
	return h.value
}

func Make[T comparable](value T) Handle[T] { return Handle[T]{true, value} }
