//go:build goweb

// Package atomic has values that several goroutines can change in Go. Page code does one thing
// after the other, so every step is one that nobody can come between.
package atomic

// The fields without a name are those of Go, because fmt shows them.
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

type align64 struct{}

type Bool struct {
	_ noCopy
	v uint32
}

func (x *Bool) Load() bool               { return x.v != 0 }
func (x *Bool) Store(val bool)           { x.v = b32(val) }
func (x *Bool) Swap(new bool) (old bool) { return swap(&x.v, b32(new)) != 0 }
func (x *Bool) CompareAndSwap(old, new bool) (swapped bool) {
	return compareAndSwap(&x.v, b32(old), b32(new))
}

func b32(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}

type Pointer[T any] struct {
	_ [0]*T
	_ noCopy
	v *T
}

func (x *Pointer[T]) Load() *T             { return x.v }
func (x *Pointer[T]) Store(val *T)         { x.v = val }
func (x *Pointer[T]) Swap(new *T) (old *T) { return swap(&x.v, new) }
func (x *Pointer[T]) CompareAndSwap(old, new *T) (swapped bool) {
	return compareAndSwap(&x.v, old, new)
}

func swap[T any](addr *T, new T) (old T) {
	old = *addr
	*addr = new
	return old
}

func compareAndSwap[T comparable](addr *T, old, new T) (swapped bool) {
	if *addr != old {
		return false
	}
	*addr = new
	return true
}

func add[T int32 | int64 | uint32 | uint64 | uintptr](addr *T, delta T) (new T) {
	*addr += delta
	return *addr
}

func and[T int32 | int64 | uint32 | uint64 | uintptr](addr *T, mask T) (old T) {
	old = *addr
	*addr &= mask
	return old
}

func or[T int32 | int64 | uint32 | uint64 | uintptr](addr *T, mask T) (old T) {
	old = *addr
	*addr |= mask
	return old
}

type Int32 struct {
	_ noCopy
	v int32
}

func (x *Int32) Load() int32                                  { return x.v }
func (x *Int32) Store(val int32)                              { x.v = val }
func (x *Int32) Swap(new int32) (old int32)                   { return swap(&x.v, new) }
func (x *Int32) CompareAndSwap(old, new int32) (swapped bool) { return compareAndSwap(&x.v, old, new) }
func (x *Int32) Add(delta int32) (new int32)                  { x.v += delta; return x.v }
func (x *Int32) And(mask int32) (old int32)                   { return and(&x.v, mask) }
func (x *Int32) Or(mask int32) (old int32)                    { return or(&x.v, mask) }

func LoadInt32(addr *int32) (val int32)            { return *addr }
func StoreInt32(addr *int32, val int32)            { *addr = val }
func SwapInt32(addr *int32, new int32) (old int32) { return swap(addr, new) }
func CompareAndSwapInt32(addr *int32, old, new int32) (swapped bool) {
	return compareAndSwap(addr, old, new)
}
func AddInt32(addr *int32, delta int32) (new int32) { return add(addr, delta) }
func AndInt32(addr *int32, mask int32) (old int32)  { return and(addr, mask) }
func OrInt32(addr *int32, mask int32) (old int32)   { return or(addr, mask) }

type Int64 struct {
	_ noCopy
	_ align64
	v int64
}

func (x *Int64) Load() int64                                  { return x.v }
func (x *Int64) Store(val int64)                              { x.v = val }
func (x *Int64) Swap(new int64) (old int64)                   { return swap(&x.v, new) }
func (x *Int64) CompareAndSwap(old, new int64) (swapped bool) { return compareAndSwap(&x.v, old, new) }
func (x *Int64) Add(delta int64) (new int64)                  { x.v += delta; return x.v }
func (x *Int64) And(mask int64) (old int64)                   { return and(&x.v, mask) }
func (x *Int64) Or(mask int64) (old int64)                    { return or(&x.v, mask) }

func LoadInt64(addr *int64) (val int64)            { return *addr }
func StoreInt64(addr *int64, val int64)            { *addr = val }
func SwapInt64(addr *int64, new int64) (old int64) { return swap(addr, new) }
func CompareAndSwapInt64(addr *int64, old, new int64) (swapped bool) {
	return compareAndSwap(addr, old, new)
}
func AddInt64(addr *int64, delta int64) (new int64) { return add(addr, delta) }
func AndInt64(addr *int64, mask int64) (old int64)  { return and(addr, mask) }
func OrInt64(addr *int64, mask int64) (old int64)   { return or(addr, mask) }

type Uint32 struct {
	_ noCopy
	v uint32
}

func (x *Uint32) Load() uint32                 { return x.v }
func (x *Uint32) Store(val uint32)             { x.v = val }
func (x *Uint32) Swap(new uint32) (old uint32) { return swap(&x.v, new) }
func (x *Uint32) CompareAndSwap(old, new uint32) (swapped bool) {
	return compareAndSwap(&x.v, old, new)
}
func (x *Uint32) Add(delta uint32) (new uint32) { x.v += delta; return x.v }
func (x *Uint32) And(mask uint32) (old uint32)  { return and(&x.v, mask) }
func (x *Uint32) Or(mask uint32) (old uint32)   { return or(&x.v, mask) }

func LoadUint32(addr *uint32) (val uint32)             { return *addr }
func StoreUint32(addr *uint32, val uint32)             { *addr = val }
func SwapUint32(addr *uint32, new uint32) (old uint32) { return swap(addr, new) }
func CompareAndSwapUint32(addr *uint32, old, new uint32) (swapped bool) {
	return compareAndSwap(addr, old, new)
}
func AddUint32(addr *uint32, delta uint32) (new uint32) { return add(addr, delta) }
func AndUint32(addr *uint32, mask uint32) (old uint32)  { return and(addr, mask) }
func OrUint32(addr *uint32, mask uint32) (old uint32)   { return or(addr, mask) }

type Uint64 struct {
	_ noCopy
	_ align64
	v uint64
}

func (x *Uint64) Load() uint64                 { return x.v }
func (x *Uint64) Store(val uint64)             { x.v = val }
func (x *Uint64) Swap(new uint64) (old uint64) { return swap(&x.v, new) }
func (x *Uint64) CompareAndSwap(old, new uint64) (swapped bool) {
	return compareAndSwap(&x.v, old, new)
}
func (x *Uint64) Add(delta uint64) (new uint64) { x.v += delta; return x.v }
func (x *Uint64) And(mask uint64) (old uint64)  { return and(&x.v, mask) }
func (x *Uint64) Or(mask uint64) (old uint64)   { return or(&x.v, mask) }

func LoadUint64(addr *uint64) (val uint64)             { return *addr }
func StoreUint64(addr *uint64, val uint64)             { *addr = val }
func SwapUint64(addr *uint64, new uint64) (old uint64) { return swap(addr, new) }
func CompareAndSwapUint64(addr *uint64, old, new uint64) (swapped bool) {
	return compareAndSwap(addr, old, new)
}
func AddUint64(addr *uint64, delta uint64) (new uint64) { return add(addr, delta) }
func AndUint64(addr *uint64, mask uint64) (old uint64)  { return and(addr, mask) }
func OrUint64(addr *uint64, mask uint64) (old uint64)   { return or(addr, mask) }

type Uintptr struct {
	_ noCopy
	v uintptr
}

func (x *Uintptr) Load() uintptr                  { return x.v }
func (x *Uintptr) Store(val uintptr)              { x.v = val }
func (x *Uintptr) Swap(new uintptr) (old uintptr) { return swap(&x.v, new) }
func (x *Uintptr) CompareAndSwap(old, new uintptr) (swapped bool) {
	return compareAndSwap(&x.v, old, new)
}
func (x *Uintptr) Add(delta uintptr) (new uintptr) { x.v += delta; return x.v }
func (x *Uintptr) And(mask uintptr) (old uintptr)  { return and(&x.v, mask) }
func (x *Uintptr) Or(mask uintptr) (old uintptr)   { return or(&x.v, mask) }

func LoadUintptr(addr *uintptr) (val uintptr)              { return *addr }
func StoreUintptr(addr *uintptr, val uintptr)              { *addr = val }
func SwapUintptr(addr *uintptr, new uintptr) (old uintptr) { return swap(addr, new) }
func CompareAndSwapUintptr(addr *uintptr, old, new uintptr) (swapped bool) {
	return compareAndSwap(addr, old, new)
}
func AddUintptr(addr *uintptr, delta uintptr) (new uintptr) { return add(addr, delta) }
func AndUintptr(addr *uintptr, mask uintptr) (old uintptr)  { return and(addr, mask) }
func OrUintptr(addr *uintptr, mask uintptr) (old uintptr)   { return or(addr, mask) }

type Value struct{ v any }

// sameType reports whether there is the same type in two interfaces, neither of which is nil.
func sameType(a, b any) bool

func (v *Value) Load() (val any) { return v.v }

func (v *Value) Store(val any) {
	if val == nil {
		panic("sync/atomic: store of nil value into Value")
	}
	if v.v != nil && !sameType(v.v, val) {
		panic("sync/atomic: store of inconsistently typed value into Value")
	}
	v.v = val
}

func (v *Value) Swap(new any) (old any) {
	if new == nil {
		panic("sync/atomic: swap of nil value into Value")
	}
	if v.v != nil && !sameType(v.v, new) {
		panic("sync/atomic: swap of inconsistently typed value into Value")
	}
	return swap(&v.v, new)
}

func (v *Value) CompareAndSwap(old, new any) (swapped bool) {
	if new == nil {
		panic("sync/atomic: compare and swap of nil value into Value")
	}
	if old != nil && !sameType(old, new) {
		panic("sync/atomic: compare and swap of inconsistently typed values")
	}
	if v.v != nil && !sameType(v.v, new) {
		panic("sync/atomic: compare and swap of inconsistently typed value into Value")
	}
	if v.v != old {
		return false
	}
	v.v = new
	return true
}
