//go:build goweb

package time

// In Go, the runtime has the timers. Here they are in ../../../turns.go.

func Sleep(d Duration) {
	if d > 0 {
		sleep(d)
	}
}

func sleep(d Duration)

// outside marks generic functions that stand in a file of package emit, because Go wants a
// body for them.
const outside = "in JavaScript"

// The types have the same fields as in Go, because package fmt prints them.
type Timer struct {
	C         <-chan Time
	initTimer bool
}

type Ticker struct {
	C          <-chan Time
	initTicker bool
}

// rings makes the timer of t, which is a *Timer or a *Ticker. It sends the time through t.C.
func rings[T any](t *T) { panic(outside) }

// calls makes one that starts f as a goroutine.
func calls(t *Timer, f func())

// resets sets the timer of t, or stops it if d is less than 0. It reports whether it was set.
func resets[T any](t *T, d, period Duration) bool { panic(outside) }

// ago returns the time some nanoseconds ago, for a timer that comes too late.
func ago(ns int64) Time { return Now().Add(-Duration(ns)) }

func NewTimer(d Duration) *Timer {
	t := &Timer{make(chan Time), true}
	rings(t)
	resets(t, max(d, 0), 0)
	return t
}

func After(d Duration) <-chan Time { return NewTimer(d).C }

func AfterFunc(d Duration, f func()) *Timer {
	t := &Timer{initTimer: true}
	calls(t, f)
	resets(t, max(d, 0), 0)
	return t
}

func (t *Timer) Stop() bool {
	if !t.initTimer {
		panic("time: Stop called on uninitialized Timer")
	}
	return resets(t, -1, 0)
}

func (t *Timer) Reset(d Duration) bool {
	if !t.initTimer {
		panic("time: Reset called on uninitialized Timer")
	}
	return resets(t, max(d, 0), 0)
}

func NewTicker(d Duration) *Ticker {
	if d <= 0 {
		panic("non-positive interval for NewTicker")
	}
	t := &Ticker{make(chan Time), true}
	rings(t)
	resets(t, d, d)
	return t
}

func Tick(d Duration) <-chan Time {
	if d <= 0 {
		return nil
	}
	return NewTicker(d).C
}

func (t *Ticker) Stop() {
	if t.initTicker {
		resets(t, -1, 0)
	}
}

func (t *Ticker) Reset(d Duration) {
	if d <= 0 {
		panic("non-positive interval for Ticker.Reset")
	}
	if !t.initTicker {
		panic("time: Reset called on uninitialized Ticker")
	}
	resets(t, d, d)
}
