//go:build goweb

// Package alias says whether two slices share memory.
package alias

func AnyOverlap(x, y []byte) bool

func InexactOverlap(x, y []byte) bool {
	return len(x) > 0 && len(y) > 0 && &x[0] != &y[0] && AnyOverlap(x, y)
}
