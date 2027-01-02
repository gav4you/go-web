//go:build goweb

// Package sync has the locks. In a page without goroutines, there is nobody to wait for: what
// waits in Go until somebody else has unlocked something would wait for good, and stops the
// page with the words of Go's runtime.
package sync

import (
	isync "internal/sync"
	"sync/atomic"
)

// limit stops the page with a text. Nothing in the page can recover from it, and in Go
// nothing can recover from what it stands for here.
func limit(text string)

func deadlock() { limit("all goroutines are asleep - deadlock!") }

// See ../internal/sync/mutex.go.
func waits() bool
func semacquire(p *uint32, first bool)
func semrelease(p *uint32, pass bool)

type Locker interface {
	Lock()
	Unlock()
}

// The types have the same fields as in Go, because package fmt prints them.
type Mutex struct {
	_  noCopy
	mu isync.Mutex
}

type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

func (m *Mutex) Lock()         { m.mu.Lock() }
func (m *Mutex) TryLock() bool { return m.mu.TryLock() }
func (m *Mutex) Unlock()       { m.mu.Unlock() }

type RWMutex struct {
	w           Mutex
	writerSem   uint32
	readerSem   uint32
	readerCount atomic.Int32 // less than 0 is locked for writing
	readerWait  atomic.Int32
}

const maxReaders = 1 << 30

func (rw *RWMutex) Lock() {
	if waits() {
		rw.w.Lock()
		r := rw.readerCount.Add(-maxReaders) + maxReaders
		if r != 0 && rw.readerWait.Add(r) != 0 {
			semacquire(&rw.writerSem, false)
		}
	} else if !rw.TryLock() {
		deadlock()
	}
}

func (rw *RWMutex) TryLock() bool {
	if rw.readerCount.Load() != 0 {
		return false
	}
	if waits() {
		if !rw.w.TryLock() {
			return false
		}
	} else {
		rw.w.Lock()
	}
	rw.readerCount.Store(-maxReaders)
	return true
}

func (rw *RWMutex) Unlock() {
	if rw.readerCount.Load() >= 0 {
		limit("sync: Unlock of unlocked RWMutex")
	}
	if waits() {
		for r := rw.readerCount.Add(maxReaders); r > 0; r-- {
			semrelease(&rw.readerSem, false)
		}
	} else {
		rw.readerCount.Store(0)
	}
	rw.w.Unlock()
}

func (rw *RWMutex) RLock() {
	if waits() {
		if rw.readerCount.Add(1) < 0 {
			semacquire(&rw.readerSem, false)
		}
	} else if !rw.TryRLock() {
		deadlock()
	}
}

func (rw *RWMutex) TryRLock() bool {
	if rw.readerCount.Load() < 0 {
		return false
	}
	rw.readerCount.Add(1)
	return true
}

func (rw *RWMutex) RUnlock() {
	if waits() {
		if r := rw.readerCount.Add(-1); r == -1 || r == -1-maxReaders {
			limit("sync: RUnlock of unlocked RWMutex")
		} else if r < 0 && rw.readerWait.Add(-1) == 0 {
			semrelease(&rw.writerSem, false)
		}
	} else {
		if rw.readerCount.Load() <= 0 {
			limit("sync: RUnlock of unlocked RWMutex")
		}
		rw.readerCount.Add(-1)
	}
}

func (rw *RWMutex) RLocker() Locker { return &rlocker{rw} }

type rlocker struct{ rw *RWMutex }

func (r *rlocker) Lock()   { r.rw.RLock() }
func (r *rlocker) Unlock() { r.rw.RUnlock() }

type Once struct {
	_    noCopy
	done atomic.Bool
	m    Mutex
}

func (o *Once) Do(f func()) {
	if o.done.Load() {
		return
	}
	o.m.Lock() // it waits for good if f calls Do
	if waits() {
		o.do(f)
	} else {
		again := attempt(f)
		o.done.Store(true)
		o.m.Unlock()
		if again != nil {
			again()
		}
	}
}

// do is for a page with goroutines. Another one can have called f by now.
func (o *Once) do(f func()) {
	defer o.m.Unlock()
	if !o.done.Load() {
		defer o.done.Store(true)
		f()
	}
}

// attempt calls f. If f panics, the result is a function that goes on with this panic, and
// otherwise nil.
func attempt(f func()) func()

func OnceFunc(f func()) func() {
	if waits() {
		return onceFunc(f)
	} else {
		var again func()
		begun, done := false, false
		return func() {
			if !begun {
				begun = true
				again = attempt(f)
				done = true
			} else if !done {
				deadlock() // f calls it
			}
			if again != nil {
				again()
			}
		}
	}
}

func onceFunc(f func()) func() {
	var once Once
	var failed any
	done := false
	return func() {
		once.Do(func() {
			defer func() {
				if failed = recover(); !done {
					panic(failed)
				}
			}()
			f()
			done = true
		})
		if !done {
			panic(failed)
		}
	}
}

func OnceValue[T any](f func() T) func() T {
	var v T
	once := OnceFunc(func() { v = f() })
	return func() T {
		once()
		return v
	}
}

func OnceValues[T1, T2 any](f func() (T1, T2)) func() (T1, T2) {
	var v1 T1
	var v2 T2
	once := OnceFunc(func() { v1, v2 = f() })
	return func() (T1, T2) {
		once()
		return v1, v2
	}
}

// Map is an ordinary map here. As in Go, a Range that has begun goes on after Clear.
type Map struct{ m map[any]any }

// hashed panics if the key is one that no map can have. An ordinary map without entries does
// this with other words.
func hashed(key any)

func (m *Map) Load(key any) (value any, ok bool) {
	hashed(key)
	value, ok = m.m[key]
	return value, ok
}

func (m *Map) Store(key, value any) {
	hashed(key)
	if m.m == nil {
		m.m = map[any]any{}
	}
	m.m[key] = value
}

func (m *Map) Swap(key, value any) (previous any, loaded bool) {
	previous, loaded = m.Load(key)
	m.Store(key, value)
	return previous, loaded
}

func (m *Map) LoadOrStore(key, value any) (actual any, loaded bool) {
	if actual, loaded = m.Load(key); loaded {
		return actual, true
	}
	m.Store(key, value)
	return value, false
}

func (m *Map) LoadAndDelete(key any) (value any, loaded bool) {
	value, loaded = m.Load(key)
	delete(m.m, key)
	return value, loaded
}

func (m *Map) Delete(key any) {
	hashed(key)
	delete(m.m, key)
}

func (m *Map) has(key, value any) bool {
	v, ok := m.Load(key)
	return ok && v == value
}

func (m *Map) CompareAndSwap(key, old, new any) (swapped bool) {
	if !m.has(key, old) {
		return false
	}
	m.m[key] = new
	return true
}

func (m *Map) CompareAndDelete(key, old any) (deleted bool) {
	if !m.has(key, old) {
		return false
	}
	delete(m.m, key)
	return true
}

func (m *Map) Clear() { m.m = nil }

func (m *Map) Range(f func(key, value any) bool) {
	for k, v := range m.m {
		if !f(k, v) {
			return
		}
	}
}

type WaitGroup struct {
	noCopy noCopy
	state  atomic.Uint64 // its upper half counts, and the lower one has the number of those who wait
	sema   uint32
}

func (wg *WaitGroup) count() int32 { return int32(wg.state.Load() >> 32) }

func (wg *WaitGroup) Add(delta int) {
	n := wg.count() + int32(delta)
	if waits() {
		wait := uint32(wg.state.Load())
		wg.state.Store(uint64(uint32(n))<<32 | uint64(wait))
		if n < 0 {
			panic("sync: negative WaitGroup counter")
		}
		if wait != 0 && delta > 0 && n == int32(delta) {
			panic("sync: WaitGroup misuse: Add called concurrently with Wait")
		}
		if n == 0 {
			wg.state.Store(0)
			for ; wait != 0; wait-- {
				semrelease(&wg.sema, false)
			}
		}
		return
	}
	wg.state.Store(uint64(uint32(n)) << 32)
	if n < 0 {
		panic("sync: negative WaitGroup counter")
	}
}

func (wg *WaitGroup) Done() { wg.Add(-1) }

func (wg *WaitGroup) Wait() {
	if wg.count() == 0 {
		return
	}
	if waits() {
		wg.state.Add(1)
		semacquire(&wg.sema, false)
		if wg.state.Load() != 0 {
			panic("sync: WaitGroup is reused before previous Wait has returned")
		}
	} else {
		deadlock()
	}
}

func (wg *WaitGroup) Go(f func()) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		f()
	}()
}

// Each one who waits for a Cond has a semaphore of its own. Signal takes who called Wait first, and Broadcast begins with
// who came to the semaphore first. That can be somebody else, because Unlock can let others go on, see giveWay in
// ../internal/sync/mutex.go.
type Cond struct {
	noCopy noCopy
	L      Locker
	list   []*waiter // in the order in which they called Wait
	came   int       // how many came to their semaphores
	self   *Cond
}

type waiter struct {
	sema uint32
	came int // when it came to the semaphore, or 0
}

func NewCond(l Locker) *Cond { return &Cond{L: l} }

func (c *Cond) check() {
	if c.self == nil {
		c.self = c
	}
	if c.self != c {
		panic("sync.Cond is copied")
	}
}

func (c *Cond) Wait() {
	c.check()
	w := new(waiter)
	c.list = append(c.list, w)
	c.L.Unlock()
	c.came++
	w.came = c.came
	semacquire(&w.sema, false)
	c.L.Lock()
}

func (c *Cond) Signal() {
	c.check()
	if len(c.list) > 0 {
		next := c.list[0]
		c.list = c.list[1:]
		semrelease(&next.sema, false)
	}
}

func (c *Cond) Broadcast() {
	c.check()
	list := c.list
	c.list = nil
	for i := range list { // nearly always in order already
		for ; i > 0 && list[i].came < list[i-1].came; i-- {
			list[i], list[i-1] = list[i-1], list[i]
		}
	}
	for _, next := range list {
		semrelease(&next.sema, false)
	}
}

// A Pool gives things back in the order in which Go does it for one goroutine, as long as
// nothing collects garbage.
type Pool struct {
	New   func() any
	first any
	more  []any
}

func (p *Pool) Put(x any) {
	if x == nil {
		return
	}
	if p.first == nil {
		p.first = x
	} else {
		p.more = append(p.more, x)
	}
}

func (p *Pool) Get() any {
	if x := p.first; x != nil {
		p.first = nil
		return x
	}
	if n := len(p.more) - 1; n >= 0 {
		x := p.more[n]
		p.more = p.more[:n]
		return x
	}
	if p.New != nil {
		return p.New()
	}
	return nil
}
