package emit

import "go/types"

// A quickSizes says the same as the types.Sizes in it. Those of go/types ask twice about the
// last field of a struct, and so they need twice as long for each struct inside of another one.
type quickSizes struct{ types.Sizes }

func (s quickSizes) Sizeof(t types.Type) int64 {
	switch u := t.Underlying().(type) {
	case *types.Array:
		if n := s.Sizeof(u.Elem()); u.Len() <= 0 || n == 0 {
			return 0
		} else if whole := n * u.Len(); n > 0 && whole/u.Len() == n {
			return whole
		}
		return -1 // too large
	case *types.Struct:
		at, last := s.fields(u)
		if at < 0 || last < 0 {
			return -1
		}
		if last == 0 && at > 0 {
			last = 1 // so that a pointer to the last field stays in the struct
		}
		return roundUp(at+last, s.Alignof(u))
	}
	return s.Sizes.Sizeof(t)
}

// fields returns where the last field begins, and its size.
func (s quickSizes) fields(u *types.Struct) (at, size int64) {
	for f := range u.Fields() {
		if at < 0 || size < 0 {
			return -1, -1
		}
		at = roundUp(at+size, s.Alignof(f.Type()))
		size = s.Sizeof(f.Type())
	}
	return at, size
}

func (s quickSizes) Offsetsof(fields []*types.Var) []int64 {
	all := make([]int64, len(fields))
	end := int64(0)
	for i, f := range fields {
		if end < 0 {
			all[i] = -1
			continue
		}
		all[i] = roundUp(end, s.Alignof(f.Type()))
		if n := s.Sizeof(f.Type()); n < 0 || all[i] < 0 {
			end = -1
		} else {
			end = all[i] + n
		}
	}
	return all
}

// roundUp returns the next number after n that a divides, or n itself. Below zero, it is too large.
func roundUp(n, a int64) int64 {
	if n < 0 {
		return -1
	}
	return (n + a - 1) &^ (a - 1)
}
