package webtest

import (
	"bytes"
	"os"
	"regexp"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"slices"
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
	known := look()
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
		room()
		f()
		returned = true
	}()
	runtime.Gosched()
	t.several = t.several || !ended.Load() || more
	if t.several {
		rest(known, nil)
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

// room gives the stack of a goroutine some room. On some newer processors, Windows writes more below
// the stack than Go expects when a page uses nil or divides by 0, and a small stack has no place for
// that: https://go.dev/issue/81238. The whole test would end then, also if the page recovers. Go's
// garbage collector can take the room away again, unless GODEBUG has gcshrinkstackoff=1.
func room() {
	if runtime.GOOS == "windows" {
		large(0)
	}
}

//go:noinline
func large(i int) byte {
	var a [32 << 10]byte
	return a[i]
}

// rest lets all other goroutines go on until each of them has ended or waits, or until somebody
// has enough. known are those that were outside of Go before.
func rest(known outsiders, enough func() bool) {
	looks := 0
	for n := 0; enough == nil || n&1023 < 1023 || !enough(); n++ {
		if ready, outside := others(); ready == 0 && (outside <= known.count || n > 5e7) {
			// One that prints something is outside of Go for a moment, or for seconds when whoever
			// reads that is busy. Others can be there for good. So this looks for some ten seconds.
			looks++
			if list, back := away(); !back && (looks > 100000 || n > 5e7 || !slices.ContainsFunc(list, func(id string) bool { return !slices.Contains(known.names, id) })) {
				meet()
				return
			}
		}
		runtime.Gosched()
	}
}

// outsiders are the goroutines that are in a call of the system, and how many Go counts.
type outsiders struct {
	names []string
	count uint64
}

func look() (o outsiders) {
	if _, o.count = others(); o.count > 0 {
		o.names, _ = away()
	}
	return o
}

var heads = regexp.MustCompile(`(?m)^goroutine (\d+) .*?\[(runnable|running|syscall|IO wait)\b`)

// away returns the goroutines that are in a call of the system or write to a full pipe, and says
// whether another one is on its way back from there. For a moment, such a one is in none of the two
// numbers of others. Go stops all of them to write down how each one is, so this never misses it.
func away() (list []string, back bool) {
	for size := 1 << 16; ; size *= 4 {
		text := make([]byte, size)
		n := runtime.Stack(text, true)
		if n == size && size < 1<<26 {
			continue
		}
		for i, one := range bytes.Split(text[:n], []byte("\n\n")) {
			m := heads.FindSubmatch(one)
			switch {
			case m == nil:
			case string(m[2]) == "syscall":
				list = append(list, string(m[1]))
			case string(m[2]) == "IO wait":
				// Here, Go itself waits until a full pipe takes more.
				if bytes.Contains(one, []byte("\nos.(*File).Write(")) {
					list = append(list, string(m[1]))
				}
			case i > 0: // the first one is this one
				back = true
			}
		}
		return list, back
	}
}

var counts = []metrics.Sample{{Name: "/sched/goroutines/runnable:goroutines"}, {Name: "/sched/goroutines/not-in-go:goroutines"}}

// others says how many other goroutines can go on now, and how many are in a call of the system.
func others() (ready, outside uint64) {
	metrics.Read(counts)
	return counts[0].Value.Uint64(), counts[1].Value.Uint64()
}
