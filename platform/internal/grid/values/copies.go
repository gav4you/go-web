package values

// Larger returns a or b.
func Larger[T any](a, b T, larger func(a, b T) bool) T {
	if larger(a, b) {
		return a
	}
	return b
}

// PutAt gives the place that p leads to the value v.
func PutAt[T any](p *T, v T) { *p = v }
