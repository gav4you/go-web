//go:build goweb

// Package sync has the Mutex that is inside of the one of Go's package sync.
package sync

// limit stops the page with a text. Nothing in the page can recover from it, and in Go
// nothing can recover from what it stands for here.
func limit(text string)

// waits: the page has goroutines. Without them, whoever finds something locked waits for good.
func waits() bool

// semacquire waits until the number behind p isn't 0, and takes 1 off. Of several who wait,
// the one that came first gets it, or the one that wants to be first. semrelease adds 1.
// If pass is set, nobody can take it before the next one of those who wait.
func semacquire(p *uint32, first bool)
func semrelease(p *uint32, pass bool)

// giveWay lets the others go on, and puts this one behind them.
func giveWay()

// nano returns the browser's clock in nanoseconds.
func nano() int64

type Mutex struct {
	state int32 // the flags, and how many wait
	sema  uint32
}

const (
	locked   = 1 << iota
	woken    // one of those who wait has been woken
	starving // the lock goes to those who wait, and nobody else gets it
	waiter
)

func (m *Mutex) Lock() {
	if waits() {
		if m.state == 0 {
			m.state = locked
		} else {
			m.wait()
		}
	} else if !m.TryLock() {
		limit("all goroutines are asleep - deadlock!")
	}
}

// wait does the same as lockSlow in Go's file mutex.go, which says why.
func (m *Mutex) wait() {
	var since int64
	hungry, awoke := false, false
	for {
		old := m.state
		if old&starving == 0 {
			m.state |= locked
		}
		if old&(locked|starving) != 0 {
			m.state += waiter
		}
		if hungry && old&locked != 0 {
			m.state |= starving
		}
		if awoke {
			m.state &^= woken
		}
		if old&(locked|starving) == 0 {
			return
		}
		again := since != 0
		if !again {
			since = nano()
		}
		semacquire(&m.sema, again)
		hungry = hungry || nano()-since > 1e6
		if m.state&starving != 0 {
			if !hungry || m.state/waiter == 1 {
				m.state -= starving
			}
			m.state += locked - waiter
			return
		}
		awoke = true
	}
}

func (m *Mutex) TryLock() bool {
	if waits() {
		if m.state&(locked|starving) != 0 {
			return false
		}
		m.state |= locked
		return true
	} else {
		free := m.state == 0
		m.state = 1
		return free
	}
}

func (m *Mutex) Unlock() {
	if waits() {
		if m.state&locked == 0 {
			limit("sync: unlock of unlocked mutex")
		}
		m.state -= locked
		if m.state&starving != 0 {
			semrelease(&m.sema, true)
			giveWay() // Go lets the one that gets the lock go on at once
		} else if m.state >= waiter && m.state&woken == 0 {
			m.state += woken - waiter
			semrelease(&m.sema, false)
		}
	} else {
		if m.state == 0 {
			limit("sync: unlock of unlocked mutex")
		}
		m.state = 0
	}
}
