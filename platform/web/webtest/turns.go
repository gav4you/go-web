package webtest

import (
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gav4you/go-web/platform/web"
)

// Goroutines is the name of a step in which goroutines of the page went on by themselves.
const Goroutines = "goroutines"

// Sleep lets some time go by, and the goroutines of the page do what they do then. It returns
// what they ask for. In a test inside of synctest.Test, this takes no time.
func (s *Session[S]) Sleep(d time.Duration) []web.Effect {
	list := s.pass(d)
	s.follow(list)
	return list
}

func (s *Session[S]) pass(d time.Duration) []web.Effect {
	s.turns.turn(d, func() {})
	return s.took(Goroutines, nil)
}

// turns is what a Session knows about the goroutines of its page.
type turns struct {
	several bool // there can be some beside the one that runs a function of the page
}

// one lets one Session at a time run something, because turn changes a setting of the whole program.
var one sync.Mutex

// turn runs f as a goroutine after some time, and all others of the page that can go on, until each
// of them has ended or waits. That is when a browser carries out what they asked for. If f panics
// or ends the goroutine, turn does so, too.
func (t *turns) turn(d time.Duration, f func()) {
	one.Lock()
	defer one.Unlock()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1)) // one at a time, and in the order of a page
	if d > 0 {
		time.Sleep(d)
	}
	var ended atomic.Bool
	var returned, more bool
	var fault any
	var trace []byte
	_, outside := others()
	before := runtime.NumGoroutine()
	go func() {
		defer func() {
			if fault = recover(); fault != nil {
				trace = debug.Stack()
			}
			// Unless f had to wait, nobody else has had a turn. So there is only one goroutine
			// more, or f has started some.
			more = runtime.NumGoroutine() > before+1
			ended.Store(true)
		}()
		f()
		returned = true
	}()
	runtime.Gosched()
	t.several = t.several || !ended.Load() || more
	if t.several {
		rest(outside, nil)
	}
	switch {
	case !ended.Load(): // it waits
	case fault != nil:
		os.Stderr.Write(trace) // the caller only knows where this function was
		panic(fault)
	case !returned:
		runtime.Goexit() // f has called a function such as FailNow of a test
	}
}

// rest lets all other goroutines go on until each of them has ended or waits, or until somebody
// has enough.
func rest(outside uint64, enough func() bool) {
	for n := 0; enough == nil || n&1023 < 1023 || !enough(); n++ {
		// One that prints something is outside of Go for a moment. Others can be there for good.
		if ready, now := others(); ready == 0 && (now <= outside || n > 1e7) {
			meet()
			return
		}
		runtime.Gosched()
	}
}

var counts = []metrics.Sample{{Name: "/sched/goroutines/runnable:goroutines"}, {Name: "/sched/goroutines/not-in-go:goroutines"}}

// others says how many other goroutines can go on now, and how many are in a call of the system.
// With one processor, Go knows this exactly.
func others() (ready, outside uint64) {
	metrics.Read(counts)
	return counts[0].Value.Uint64(), counts[1].Value.Uint64()
}
