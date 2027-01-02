package values

// Larger returns a or b.
func Larger[T any](a, b T, larger func(a, b T) bool) T {
	if larger(a, b) {
		return a
	}
	return b
}

// PointerTo and NewOf return a pointer to a place of its own that has the value v.
func PointerTo[T any](v T) *T { return &v }
func NewOf[T any](v T) *T     { return new(v) }

// PutAt gives the place that p leads to the value v.
func PutAt[T any](p *T, v T) { *p = v }
