//go:build goweb

// Package reflectlite has what package context asks about types.
package reflectlite

// A Type is the type of a value that was in an interface.
type Type interface {
	String() string
	Comparable() bool
}

type rtype struct{ value any }

func TypeOf(x any) Type {
	if x == nil {
		return nil
	}
	return rtype{x}
}

func (t rtype) String() string   { return typeOf(t.value) }
func (t rtype) Comparable() bool { return canCompare(t.value) }

func typeOf(x any) string
func canCompare(x any) bool
