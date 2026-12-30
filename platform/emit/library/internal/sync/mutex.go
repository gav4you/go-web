//go:build goweb

// Package sync has the Mutex that is inside of the one of Go's package sync.
package sync

// limit stops the page with a text. Nothing in the page can recover from it, and in Go
// nothing can recover from what it stands for here.
func limit(text string)

type Mutex struct {
	state int32 // 1 is locked
	sema  uint32
}

func (m *Mutex) Lock() {
	if !m.TryLock() {
		limit("all goroutines are asleep - deadlock!")
	}
}

func (m *Mutex) TryLock() bool {
	free := m.state == 0
	m.state = 1
	return free
}

func (m *Mutex) Unlock() {
	if m.state == 0 {
		limit("sync: unlock of unlocked mutex")
	}
	m.state = 0
}
