//go:build goweb

// Package sync has the locks. Page code does one thing after the other, so there is nobody
// to wait for: what waits in Go until somebody else has unlocked something would wait for
// good here, and stops the page with the words of Go's runtime.
package sync

import (
	isync "internal/sync"
	"sync/atomic"
)

// limit stops the page with a text. Nothing in the page can recover from it, and in Go
// nothing can recover from what it stands for here.
func limit(text string)

func deadlock() { limit("all goroutines are asleep - deadlock!") }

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
	if !rw.TryLock() {
		deadlock()
	}
}

func (rw *RWMutex) TryLock() bool {
	if rw.readerCount.Load() != 0 {
		return false
	}
	rw.w.Lock()
	rw.readerCount.Store(-maxReaders)
	return true
}

func (rw *RWMutex) Unlock() {
	if rw.readerCount.Load() >= 0 {
		limit("sync: Unlock of unlocked RWMutex")
	}
	rw.readerCount.Store(0)
	rw.w.Unlock()
}

func (rw *RWMutex) RLock() {
	if !rw.TryRLock() {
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
	if rw.readerCount.Load() <= 0 {
		limit("sync: RUnlock of unlocked RWMutex")
	}
	rw.readerCount.Add(-1)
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
	again := attempt(f)
	o.done.Store(true)
	o.m.Unlock()
	if again != nil {
		again()
	}
}

// attempt calls f. If f panics, the result is a function that goes on with this panic, and
// otherwise nil.
func attempt(f func()) func()

func OnceFunc(f func()) func() {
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

// A WaitGroup can't have anything to wait for, because Go is not here.
type WaitGroup struct {
	noCopy noCopy
	state  atomic.Uint64 // its upper half counts
	sema   uint32
}

func (wg *WaitGroup) count() int32 { return int32(wg.state.Load() >> 32) }

func (wg *WaitGroup) Add(delta int) {
	n := wg.count() + int32(delta)
	wg.state.Store(uint64(uint32(n)) << 32)
	if n < 0 {
		panic("sync: negative WaitGroup counter")
	}
}

func (wg *WaitGroup) Done() { wg.Add(-1) }

func (wg *WaitGroup) Wait() {
	if wg.count() != 0 {
		deadlock()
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
