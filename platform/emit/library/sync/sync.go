//go:build goweb

// Package sync has the locks. Page code does one thing after the other, so there is nobody
// to wait for: what waits in Go until somebody else has unlocked something would wait for
// good here, and stops the page with the words of Go's runtime.
package sync

// limit stops the page with a text. Nothing in the page can recover from it, and in Go
// nothing can recover from what it stands for here.
func limit(text string)

func deadlock() { limit("all goroutines are asleep - deadlock!") }

type Locker interface {
	Lock()
	Unlock()
}

type Mutex struct{ locked bool }

func (m *Mutex) Lock() {
	if !m.TryLock() {
		deadlock()
	}
}

func (m *Mutex) TryLock() bool {
	free := !m.locked
	m.locked = true
	return free
}

func (m *Mutex) Unlock() {
	if !m.locked {
		limit("sync: unlock of unlocked mutex")
	}
	m.locked = false
}

type RWMutex struct {
	locked  bool
	readers int
}

func (rw *RWMutex) Lock() {
	if !rw.TryLock() {
		deadlock()
	}
}

func (rw *RWMutex) TryLock() bool {
	if rw.locked || rw.readers > 0 {
		return false
	}
	rw.locked = true
	return true
}

func (rw *RWMutex) Unlock() {
	if !rw.locked {
		limit("sync: Unlock of unlocked RWMutex")
	}
	rw.locked = false
}

func (rw *RWMutex) RLock() {
	if !rw.TryRLock() {
		deadlock()
	}
}

func (rw *RWMutex) TryRLock() bool {
	if rw.locked {
		return false
	}
	rw.readers++
	return true
}

func (rw *RWMutex) RUnlock() {
	if rw.readers == 0 {
		limit("sync: RUnlock of unlocked RWMutex")
	}
	rw.readers--
}

func (rw *RWMutex) RLocker() Locker { return rlocker{rw} }

type rlocker struct{ rw *RWMutex }

func (r rlocker) Lock()   { r.rw.RLock() }
func (r rlocker) Unlock() { r.rw.RUnlock() }

type Once struct{ begun, done bool }

func (o *Once) Do(f func()) {
	if o.done {
		return
	}
	if o.begun {
		deadlock() // f calls Do
	}
	o.begun = true
	again := attempt(f)
	o.done = true
	if again != nil {
		again()
	}
}

// attempt calls f. If f panics, the result is a function that goes on with this panic, and
// otherwise nil.
func attempt(f func()) func()

func OnceFunc(f func()) func() {
	o := new(Once)
	var again func()
	return func() {
		o.Do(func() { again = attempt(f) })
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
type WaitGroup struct{ n int }

func (wg *WaitGroup) Add(delta int) {
	wg.n += delta
	if wg.n < 0 {
		panic("sync: negative WaitGroup counter")
	}
}

func (wg *WaitGroup) Done() { wg.Add(-1) }

func (wg *WaitGroup) Wait() {
	if wg.n > 0 {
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
