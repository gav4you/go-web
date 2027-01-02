package webtest

import (
	"runtime"
	"sync"
	"time"

	"github.com/gav4you/go-web/platform/web"
)

// running is a job. It only goes on while somebody asks for what it says, because one that a
// page has ended may go on for years.
type running struct {
	mu   sync.Mutex
	said []web.Event // what nobody has asked for yet
	last *string     // what it told last
	held []chan bool // goroutines of the job that wait in tell until somebody asks for more
	came chan bool   // there is something new in said or held
}

// many is how much a job with several goroutines can tell before one of them is held.
const many = 1000

// says begins the job j when somebody asks for what it says for the first time. e is the request
// for it. The last thing that it says isn't a Part.
func says(j web.Job, e web.Effect) (next func() web.Event) {
	r := &running{came: make(chan bool, 1)}
	event := func(text string, ok, part bool) {
		r.said = append(r.said, web.Event{Name: e.ID, ID: e.Name, Status: 200, Body: whole(text), OK: ok, Part: part})
	}
	news := func() {
		select {
		case r.came <- true:
		default:
		}
	}
	tell := func(text string) {
		r.mu.Lock()
		if r.last == nil || *r.last != text {
			r.last = &text
			event(text, true, true)
		}
		news()
		// In a browser, nobody waits here. So others of the job come first that can go on. One of
		// those who can is always the one that asks.
		if ready, _ := others(); ready > 1 && len(r.said) < many {
			r.mu.Unlock()
			return
		}
		more := make(chan bool)
		r.held = append(r.held, more)
		r.mu.Unlock()
		<-more
	}
	work := func() {
		room()
		result, err := j.Do(whole(e.Text), tell)
		r.mu.Lock()
		defer r.mu.Unlock()
		if err != nil {
			event(err.Error(), false, false)
		} else {
			event(result, true, false)
		}
		news()
	}
	begun := false
	return func() web.Event {
		one.Lock()
		defer one.Unlock()
		defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
		for {
			r.mu.Lock()
			if len(r.said) > 0 {
				x := r.said[0]
				r.said = r.said[1:]
				r.mu.Unlock()
				return x
			}
			var more chan bool
			if len(r.held) > 0 {
				more, r.held = r.held[0], r.held[1:]
			}
			r.mu.Unlock()
			known := look()
			switch {
			case !begun:
				begun = true
				go work()
			case more != nil:
				close(more)
			default:
				<-r.came // all of the job wait, for example for the clock
			}
			begin := time.Now()
			rest(known, func() bool {
				r.mu.Lock()
				defer r.mu.Unlock()
				return len(r.said) > 0 && time.Since(begin) > time.Second // others of the job calculate for long
			})
		}
	}
}
