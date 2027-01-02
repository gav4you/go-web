// Package waits has small pages whose functions wait: for each other, for the clock, for a lock
// or for a reply. Meanwhile the page does everything else that somebody asks for.
package waits

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gav4you/go-web/platform/internal/conform/waits/kit"
	"github.com/gav4you/go-web/platform/internal/conform/waits/later"
	"github.com/gav4you/go-web/platform/web"
)

type (
	state  = kit.State
	page   = web.Page[state]
	action = web.Action[state]
)

func open(s *state, b *web.Browser, start web.Start) {
	s.Answers = make(chan bool)
	kit.Say(s, b, "open")
}

// Answered asks before it deletes something. Its action waits until another one has the answer.
var Answered = page{Open: open, Actions: []action{
	{Name: "delete", On: "click", ID: "button", Do: remove},
	{Name: "yes", On: "click", ID: "press", Do: yes},
	{Name: "no", On: "click", ID: "counted", Do: no},
}}

func remove(s *state, b *web.Browser, e web.Event) {
	s.Count++
	item := "item " + strconv.Itoa(s.Count)
	kit.Say(s, b, "delete", item+"?")
	if <-s.Answers {
		kit.Say(s, b, item, "deleted")
	} else {
		kit.Say(s, b, item, "kept")
	}
}

func yes(s *state, b *web.Browser, e web.Event) {
	s.Answers <- true
	kit.Say(s, b, "yes")
}

func no(s *state, b *web.Browser, e web.Event) {
	select {
	case s.Answers <- false:
		kit.Say(s, b, "no")
	default:
		kit.Say(s, b, "nobody asks")
	}
}

// Guarded has a lock that one action holds while it waits. Others come in their turn.
var Guarded = page{Open: open, Actions: []action{
	{Name: "hold", On: "click", ID: "button", Do: hold},
	{Name: "next", On: "click", ID: "counted", Do: next},
	{Name: "yes", On: "click", ID: "press", Do: yes},
}}

func hold(s *state, b *web.Browser, e web.Event) {
	s.Lock.Lock()
	defer s.Lock.Unlock()
	kit.Say(s, b, "locked")
	<-s.Answers
	kit.Say(s, b, "unlocked")
}

func next(s *state, b *web.Browser, e web.Event) {
	s.Count++
	n := s.Count
	s.Lock.Lock()
	kit.Say(s, b, "turn", strconv.Itoa(n))
	s.Lock.Unlock()
}

// Ticked counts the turns of a quick clock until somebody stops it.
var Ticked = page{Open: ticked, Actions: []action{{Name: "stop", On: "click", ID: "button", Do: stop}}}

func ticked(s *state, b *web.Browser, start web.Start) {
	s.Stop = make(chan struct{})
	ticker := time.NewTicker(20 * time.Millisecond)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if s.Count < 3 {
					s.Count++
					kit.Say(s, b, "tick", strconv.Itoa(s.Count))
				}
			case <-s.Stop:
				kit.Say(s, b, "stopped")
				return
			}
		}
	}()
	kit.Say(s, b, "open")
}

func stop(s *state, b *web.Browser, e web.Event) {
	close(s.Stop)
	kit.Say(s, b, "stop")
}

// Typed saves what somebody types, a moment after the last letter.
var Typed = page{Open: open, Actions: []action{{Name: "type", On: "input", ID: "field", Do: typed}}}

func typed(s *state, b *web.Browser, e web.Event) {
	if s.Timer != nil && s.Timer.Stop() {
		kit.Say(s, b, "not", strconv.Itoa(s.Count))
	}
	s.Count++
	s.Timer = time.AfterFunc(500*time.Millisecond, func() { kit.Say(s, b, "saved", e.Value) })
}

// Timed waits for the clock in several ways, never too short.
var Timed = page{Open: timed, Actions: []action{{Name: "yes", On: "click", ID: "press", Do: yes}}}

func timed(s *state, b *web.Browser, start web.Start) {
	open(s, b, start)
	for i := range 20 {
		long := time.Duration(i*i) * 100 * time.Microsecond
		begin := time.Now()
		time.Sleep(long)
		if short := long - time.Since(begin); short > 0 {
			kit.Say(s, b, "too short by", short.String())
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	begin := time.Now()
	for range 2 {
		select {
		case <-ctx.Done():
			end, _ := ctx.Deadline()
			kit.Say(s, b, ctx.Err().Error(), strconv.FormatBool(time.Now().Before(end)), strconv.FormatBool(errors.Is(ctx.Err(), context.DeadlineExceeded)))
		case <-s.Answers:
			kit.Say(s, b, "an answer")
		}
	}
	timer := time.NewTimer(time.Hour)
	kit.Say(s, b, strconv.FormatBool(timer.Reset(5*time.Millisecond)))
	at := <-timer.C
	kit.Say(s, b, strconv.FormatBool(at.Before(begin.Add(30*time.Millisecond))))
}

// Served has a goroutine that alone knows how often each word came. Actions ask it.
var Served = page{Open: served, Actions: []action{
	{Name: "ask", On: "input", ID: "field", Do: ask},
	{Name: "end", On: "click", ID: "button", Do: end},
}}

func served(s *state, b *web.Browser, start web.Start) {
	s.Asks = make(chan kit.Ask)
	go func() {
		words := map[string]int{}
		for ask := range s.Asks {
			words[ask.Word]++
			ask.Reply <- words[ask.Word]
		}
		kit.Say(s, b, strconv.Itoa(len(words)), "words")
	}()
	kit.Say(s, b, "open")
}

func ask(s *state, b *web.Browser, e web.Event) {
	for word := range strings.FieldsSeq(e.Value) {
		reply := make(chan int)
		s.Asks <- kit.Ask{Word: word, Reply: reply}
		kit.Say(s, b, word, strconv.Itoa(<-reply))
	}
}

func end(s *state, b *web.Browser, e web.Event) { close(s.Asks) }

// Loaded asks a server for one thing after the other in one function, and then for several at
// the same time.
var Loaded = page{Open: open, Actions: []action{
	{Name: "load", On: "click", ID: "button", Do: load},
	{Name: "reply", Do: replied},
}}

// text returns what a server has under an address.
func text(s *state, b *web.Browser, address string) string {
	if s.Replies == nil {
		s.Replies = map[string]chan string{}
	}
	reply := make(chan string)
	s.Replies[address] = reply
	b.Fetch("reply", address, 10000)
	return <-reply
}

func replied(s *state, b *web.Browser, e web.Event) {
	reply := s.Replies[e.ID]
	delete(s.Replies, e.ID)
	if !e.OK {
		e.Body = "status " + strconv.Itoa(e.Status)
	}
	reply <- e.Body
}

func load(s *state, b *web.Browser, e web.Event) {
	for name := "one.json"; name != "end" && !strings.HasPrefix(name, "status"); name = text(s, b, name) {
		kit.Say(s, b, name)
	}
	names := []string{"one.json", "two.json", "three.json", "missing.json"}
	var all sync.WaitGroup
	for i, name := range names {
		all.Go(func() { names[i] = text(s, b, name) })
	}
	all.Wait()
	kit.Say(s, b, strings.Join(names, ","))
}

// Delayed isn't done with opening before somebody clicks. All else works already.
var Delayed = page{Open: delayed, Actions: []action{
	{Name: "yes", On: "click", ID: "press", Do: yes},
	{Name: "no", On: "click", ID: "counted", Do: no},
}}

func delayed(s *state, b *web.Browser, start web.Start) {
	open(s, b, start)
	for range 2 {
		if <-s.Answers {
			kit.Say(s, b, "one more")
		}
	}
	kit.Say(s, b, "ready")
}

// Apart has actions in another package, whose code comes later.
var Apart = page{Open: open, Actions: []action{
	{Name: "ask", On: "click", ID: "button", Do: later.Ask},
	{Name: "no", On: "click", ID: "counted", Do: later.No},
	{Name: "yes", On: "click", ID: "press", Do: yes},
	{Name: "add", On: "input", ID: "field", Do: add},
	{Name: "added", Do: result},
}, Jobs: []web.Job{{Name: "sum", Do: later.Add}}}

func add(s *state, b *web.Browser, e web.Event) { b.Work("added", "sum", e.Value) }

func result(s *state, b *web.Browser, e web.Event) {
	how := "failed"
	if e.Part {
		how = "says"
	} else if e.OK {
		how = "done"
	}
	kit.Say(s, b, e.ID, how, e.Body)
}

// Crowded has very many goroutines, and each waits for the next one.
var Crowded = page{Open: crowded}

func crowded(s *state, b *web.Browser, start web.Start) {
	first := make(chan int)
	left := first
	for range 10_000 {
		right := make(chan int)
		go func(left, right chan int) { left <- 1 + <-right }(left, right)
		left = right
	}
	go func() { left <- 1 }()
	kit.Say(s, b, strconv.Itoa(<-first))
	var lock sync.Mutex
	var all sync.WaitGroup
	for i := range 1000 {
		all.Go(func() {
			for range i % 10 {
				lock.Lock()
				s.Count++
				lock.Unlock()
			}
		})
	}
	all.Wait()
	kit.Say(s, b, strconv.Itoa(s.Count))
}

// Busy calculates for as long as nobody has clicked three times.
var Busy = page{Open: busy, Actions: []action{{Name: "click", On: "click", ID: "button", Do: clicked}}}

func busy(s *state, b *web.Browser, start web.Start) {
	numbers := make(chan int)
	var all sync.WaitGroup
	for range 3 {
		all.Go(func() {
			for i := 0; s.Count < 3; i++ {
				numbers <- i
			}
		})
	}
	go func() {
		all.Wait()
		close(numbers)
	}()
	go func() {
		n := 0
		for range numbers {
			n++
		}
		kit.Say(s, b, "done", strconv.FormatBool(n > 1000))
	}()
	kit.Say(s, b, "open")
}

func clicked(s *state, b *web.Browser, e web.Event) {
	s.Count++
	kit.Say(s, b, "click", strconv.Itoa(s.Count))
}

// Pooled has jobs with goroutines of their own.
var Pooled = page{Open: pooled, Actions: []action{{Name: "result", Do: pool}}, Jobs: []web.Job{
	{Name: "share", Do: share},
	{Name: "sleep", Do: sleep},
	{Name: "first", Do: first},
	{Name: "sum", Do: later.Add},
}}

func pooled(s *state, b *web.Browser, start web.Start) { b.Work("result", "share", "4 10") }

func pool(s *state, b *web.Browser, e web.Event) {
	result(s, b, e)
	if !e.Part {
		switch e.ID {
		case "share":
			b.Work("result", "sleep", "x")
		case "sleep":
			b.Work("result", "first", "")
		case "first":
			b.Work("result", "sum", "7")
		}
	}
}

// share does work with several goroutines that all tell how far they are.
func share(input string, tell func(string)) (string, error) {
	a, z, _ := strings.Cut(input, " ")
	workers, err := strconv.Atoi(a)
	tasks, err2 := strconv.Atoi(z)
	todo, done := make(chan int), make(chan int, tasks)
	var all sync.WaitGroup
	for i := range workers {
		all.Go(func() {
			for n := range todo {
				tell("worker " + strconv.Itoa(i) + " task " + strconv.Itoa(n))
				if n%3 == 0 {
					kit.Turns()
				}
				done <- n * n
			}
			tell("worker " + strconv.Itoa(i) + " ends")
		})
	}
	for n := range tasks {
		todo <- n
	}
	close(todo)
	all.Wait()
	close(done)
	sum := 0
	for n := range done {
		sum += n
	}
	return strconv.Itoa(sum), errors.Join(err, err2)
}

// sleep waits for the clock beside the page.
func sleep(input string, tell func(string)) (string, error) {
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	end := time.After(28 * time.Millisecond)
	for n := range 2 {
		<-ticker.C
		tell(input + strconv.Itoa(n))
	}
	<-end
	return "slept", nil
}

// first is done as soon as one of its goroutines is. What the others say after that is lost.
func first(input string, tell func(string)) (string, error) {
	won := make(chan string)
	for i := range 3 {
		go func() {
			time.Sleep(time.Duration(5+300*i) * time.Millisecond)
			tell("goroutine " + strconv.Itoa(i))
			won <- strconv.Itoa(i)
		}()
	}
	return "first was " + <-won, nil
}

// Crashed has goroutines that stop the page. Its field says what goes wrong.
var Crashed = page{Open: ticked, Actions: []action{
	{Name: "crash", On: "input", ID: "field", Do: crash},
	{Name: "result", Do: result},
}, Jobs: []web.Job{{Name: "asleep", Do: asleep}, {Name: "falls", Do: falls}}}

type odd struct{ N int }

func (o odd) Error() string { return "odd " + strconv.Itoa(o.N) }

func crash(s *state, b *web.Browser, e web.Event) {
	list, c := []int{1}, make(chan int)
	switch e.Value {
	case "goroutine":
		go outer(list, 5)
	case "waited":
		go func() { c <- 6 }()
		s.Count = list[<-c] // waited
	case "timer":
		time.AfterFunc(time.Millisecond, func() { outer(list, 7) })
	case "closed":
		go func() { close(c) }()
		c <- 1 // closed
	case "deferred":
		defer func() {
			kit.Turns()
			panic(odd{2}) // deferred
		}()
		kit.Turns()
		panic(odd{1})
	case "deep":
		go func() { c <- deep(1) }()
		s.Count = <-c
	case "opened":
		closer := func() { close(c) }
		closer()
		kit.Turns()
		closer() // opened
	default:
		b.Work("result", e.Value, "")
	}
}

func outer(list []int, i int) {
	kit.Turns()
	inner(list, i) // outer
}

func inner(list []int, i int) {
	kit.Turns()
	list[i]++ // inner
}

func deep(n int) int {
	if n == 1 {
		kit.Turns()
	}
	return deep(n+1) + 1 // deep
}

// asleep waits for somebody who doesn't come.
func asleep(input string, tell func(string)) (string, error) {
	c := make(chan int)
	go func() { <-c }()
	select {}
}

func falls(input string, tell func(string)) (string, error) {
	c := make(chan int)
	go func() {
		outer(nil, 1)
		c <- 1
	}()
	return strconv.Itoa(<-c), nil
}
