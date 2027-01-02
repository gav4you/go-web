package values

import (
	"fmt"
	"sync/atomic"
)

// whole is what the types for whole numbers in package atomic have.
type whole[T any] interface {
	Load() T
	Store(T)
	Swap(T) T
	CompareAndSwap(old, new T) bool
	Add(T) T
	And(T) T
	Or(T) T
}

// atoms does the same things with a type of package atomic and with its functions.
func atoms[T int32 | int64 | uint32 | uint64 | uintptr](s *State, roll func(int) int, list []T, x whole[T], load func(*T) T, store func(*T, T), swap, add, and, or func(*T, T) T, exchange func(*T, T, T) bool) {
	places := make([]T, 3)
	p := &places[roll(3)]
	for range 8 {
		n := list[roll(len(list))]
		switch roll(7) {
		case 0:
			x.Store(n)
			store(p, n)
		case 1:
			s.Show(x.Swap(n), swap(p, n))
		case 2:
			old := n
			if roll(2) == 0 {
				old = x.Load()
			}
			s.Show(x.CompareAndSwap(old, n), exchange(p, old, n))
		case 3, 4:
			s.Show(x.Add(n), add(p, n))
		case 5:
			s.Show(x.And(n), and(p, n))
		case 6:
			s.Show(x.Or(n), or(p, n))
		}
		s.Show(x.Load(), load(p))
	}
	s.T(fmt.Sprint(places, x))
}

// Atoms has everything of package atomic.
func Atoms(s *State, roll func(int) int) {
	switch roll(8) {
	case 0:
		atoms(s, roll, Xint32, new(atomic.Int32), atomic.LoadInt32, atomic.StoreInt32, atomic.SwapInt32, atomic.AddInt32, atomic.AndInt32, atomic.OrInt32, atomic.CompareAndSwapInt32)
	case 1:
		atoms(s, roll, Xint64, new(atomic.Int64), atomic.LoadInt64, atomic.StoreInt64, atomic.SwapInt64, atomic.AddInt64, atomic.AndInt64, atomic.OrInt64, atomic.CompareAndSwapInt64)
	case 2:
		atoms(s, roll, Xuint32, new(atomic.Uint32), atomic.LoadUint32, atomic.StoreUint32, atomic.SwapUint32, atomic.AddUint32, atomic.AndUint32, atomic.OrUint32, atomic.CompareAndSwapUint32)
	case 3:
		atoms(s, roll, Xuint64, new(atomic.Uint64), atomic.LoadUint64, atomic.StoreUint64, atomic.SwapUint64, atomic.AddUint64, atomic.AndUint64, atomic.OrUint64, atomic.CompareAndSwapUint64)
	case 7:
		atoms(s, roll, Xuintptr, new(atomic.Uintptr), atomic.LoadUintptr, atomic.StoreUintptr, atomic.SwapUintptr, atomic.AddUintptr, atomic.AndUintptr, atomic.OrUintptr, atomic.CompareAndSwapUintptr)
	case 4:
		var x atomic.Bool
		for range 5 {
			a, b := roll(2) == 0, roll(2) == 0
			s.Show(x.Swap(a), x.CompareAndSwap(a, b), x.CompareAndSwap(b, a))
			x.Store(b)
			s.Show(x.Load())
		}
		s.T(fmt.Sprintf("%v %#[1]v", &x))
	case 5:
		var x atomic.Pointer[int]
		places := []int{1, 2, 3}
		at := func() *int {
			if i := roll(4); i < 3 {
				return &places[i]
			}
			return nil
		}
		for range 5 {
			a, b := at(), at()
			s.Show(x.CompareAndSwap(a, b), x.Load() == a, x.Swap(a) == b, x.CompareAndSwap(a, b))
			x.Store(b)
			if p := x.Load(); p != nil {
				*p += 10
			}
		}
		s.T(fmt.Sprint(places))
	case 6:
		var x atomic.Value
		list := []any{1, 2, "a", "b", Num(1), nil, []int{1}, Tag("a"), struct{ N int }{1}, struct{ N int }{2}}
		one := func() any { return list[roll(4)*roll(4)%len(list)] }
		s.Show(x.CompareAndSwap(one(), one()))
		for range 6 {
			switch a, b := one(), one(); roll(4) {
			case 0:
				x.Store(a)
			case 1:
				s.T(fmt.Sprint(x.Swap(a)))
			case 2:
				s.Show(x.CompareAndSwap(a, b))
			case 3:
				s.Show(x.CompareAndSwap(x.Load(), b))
			}
			s.T(fmt.Sprintf("%T %[1]v", x.Load()))
		}
	}
}
