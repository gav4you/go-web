package webtest_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/webtest"
)

type office struct {
	Log     string
	Answers chan web.Event
	Desk    sync.Mutex
	Orders  chan int
	Sum     int
}

// waiting is a page whose functions wait for others.
var waiting = web.Page[office]{
	Open: func(s *office, b *web.Browser, start web.Start) {
		s.Answers, s.Orders = make(chan web.Event), make(chan int)
		go func() {
			for evening := time.After(8 * time.Hour); ; {
				select {
				case x, ok := <-s.Orders:
					if !ok {
						b.SetText("sum", "closed")
						return
					}
					s.Sum += x
					b.SetText("sum", fmt.Sprint(s.Sum))
				case <-evening:
					return
				}
			}
		}()
	},
	Actions: []web.Action[office]{
		{Name: "load", Do: func(s *office, b *web.Browser, e web.Event) {
			s.Desk.Lock()
			defer s.Desk.Unlock()
			b.Fetch("loaded", "/data", 5000)
			b.SetText("out", "waiting")
			b.SetText("out", (<-s.Answers).Body)
		}},
		{Name: "loaded", Do: func(s *office, b *web.Browser, e web.Event) { s.Answers <- e }},
		{Name: "next", Do: func(s *office, b *web.Browser, e web.Event) {
			s.Desk.Lock()
			defer s.Desk.Unlock()
			s.Log += "next "
		}},
		{Name: "order", Do: func(s *office, b *web.Browser, e web.Event) {
			for i := range e.Num {
				s.Orders <- int(i)
			}
		}},
		{Name: "close", Do: func(s *office, b *web.Browser, e web.Event) { close(s.Orders) }},
		{Name: "blink", Do: func(s *office, b *web.Browser, e web.Event) {
			for i := range 3 {
				time.Sleep(20 * time.Millisecond)
				b.SetText("light", fmt.Sprint(i))
			}
			s.Log += "dark "
		}},
		{Name: "print", Do: func(s *office, b *web.Browser, e web.Event) {
			null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
			for range 300 {
				fmt.Fprintln(null, strings.Repeat("x", 1<<16))
			}
			s.Log += fmt.Sprint(err, null.Close())
		}},
		{Name: "fall", Do: func(s *office, b *web.Browser, e web.Event) { panic("no " + e.Value) }},
		{Name: "leave", Do: func(s *office, b *web.Browser, e web.Event) { runtime.Goexit() }},
	},
}

func texts(list []web.Effect) string {
	var all []string
	for _, e := range list {
		if e.Op == "text" {
			all = append(all, e.ID+" "+e.Text)
		} else {
			all = append(all, e.Op)
		}
	}
	return strings.Join(all, ", ")
}

func same(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got  %.300s\nwant %.300s", got, want)
	}
}

// An action can wait while others run. What it asks for afterwards belongs to the event that let
// it go on, as in a browser.
func TestWaiting(t *testing.T) {
	if race {
		t.Skip("the race detector needs synctest.Test, which can't wait for a lock")
	}
	for range 200 {
		s := webtest.Open(waiting, web.Start{})
		same(t, texts(s.Fire("load", web.Event{})), "fetch, out waiting")
		same(t, texts(s.Fire("next", web.Event{})), "") // waits for the desk
		same(t, s.State.Log, "")
		same(t, texts(s.Fire("loaded", web.Event{Body: "hello"})), "out hello")
		same(t, s.State.Log, "next ")
		if t.Failed() {
			break
		}
	}
	// A goroutine gets as many turns as it needs.
	s := webtest.Open(waiting, web.Start{})
	if n := len(s.Fire("order", web.Event{Num: 20000})); n != 20000 || s.State.Sum != 199990000 {
		t.Errorf("%d texts, and the sum %d", n, s.State.Sum)
	}
	same(t, texts(s.Fire("close", web.Event{})), "sum closed")
	s.Fire("print", web.Event{})
	same(t, s.State.Log, "<nil> <nil>")
}

// An action goes on after it has printed something, also when whoever reads that takes some time.
func TestSlowReader(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan bool)
	go func() {
		time.Sleep(3 * time.Second)
		io.Copy(io.Discard, r)
		done <- true
	}()
	s := webtest.Open(web.Page[office]{
		Open: func(s *office, b *web.Browser, start web.Start) {},
		Actions: []web.Action[office]{{Name: "print", Do: func(s *office, b *web.Browser, e web.Event) {
			fmt.Fprint(w, strings.Repeat("x", 1<<20))
			s.Sum++
		}}},
	}, web.Start{})
	s.Fire("print", web.Event{})
	same(t, fmt.Sprint(s.State.Sum), "1")
	w.Close()
	<-done
}

// Inside of synctest.Test, the race detector knows what comes after what.
func TestRace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := webtest.Open(waiting, web.Start{})
		same(t, texts(s.Fire("load", web.Event{})), "fetch, out waiting")
		same(t, texts(s.Fire("loaded", web.Event{Body: "hello"})), "out hello")
		same(t, texts(s.Fire("order", web.Event{Num: 3})), "sum 0, sum 1, sum 3")
		s.State.Sum = 10
		same(t, texts(s.Fire("order", web.Event{Num: 2})), "sum 10, sum 11")
		same(t, texts(s.Fire("close", web.Event{})), "sum closed")
	})
}

func TestSleep(t *testing.T) {
	blink := func(t *testing.T) {
		s := webtest.Open(waiting, web.Start{})
		same(t, texts(s.Fire("blink", web.Event{})), "")
		same(t, texts(s.Sleep(5*time.Second)), "light 0, light 1, light 2")
		same(t, s.State.Log, "dark ")
		s.Fire("close", web.Event{})
		if last := s.Steps[2]; last.Name != webtest.Goroutines || last.Input != nil || len(last.Effects) != 3 {
			t.Errorf("the step is %+v", last)
		}
	}
	t.Run("without waiting for it", func(t *testing.T) { synctest.Test(t, blink) })
	if !testing.Short() && !race {
		t.Run("with the clock", func(t *testing.T) {
			s := webtest.Open(waiting, web.Start{})
			s.Fire("blink", web.Event{})
			var list []web.Effect
			for begin := time.Now(); len(list) < 3 && time.Since(begin) < 10*time.Second; {
				list = append(list, s.Sleep(time.Millisecond)...)
			}
			same(t, texts(list), "light 0, light 1, light 2")
		})
	}
}

// What stops a function of the page stops the test, too.
func TestStops(t *testing.T) {
	stderr := os.Stderr
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = null
	defer func() { os.Stderr = stderr; null.Close() }()
	func() {
		defer func() { same(t, fmt.Sprint(recover()), "no reason") }()
		webtest.Open(waiting, web.Start{}).Fire("fall", web.Event{Value: "reason"})
		t.Error("the test went on after a panic")
	}()
	done := make(chan bool)
	go func() {
		defer close(done)
		webtest.Open(waiting, web.Start{}).Fire("leave", web.Event{})
		t.Error("the test went on after Goexit")
	}()
	<-done
}

// When goroutines go on depends on the browser's clock, and what they do doesn't.
func TestReplayGoroutines(t *testing.T) {
	replay := func(want string, steps []json.RawMessage) {
		synctest.Test(t, func(t *testing.T) {
			if err := webtest.Replay(waiting, steps); fmt.Sprint(err) != want {
				t.Errorf("got  %v\nwant %s", err, want)
			}
			time.Sleep(24 * time.Hour) // all goroutines of a bubble have to end
		})
	}
	step := func(name string, input any, effects []web.Effect, state string) json.RawMessage {
		return json.RawMessage(`["` + name + `",` + webtest.Dump(input) + "," + webtest.Dump(append([]web.Effect{}, effects...)) + "," + state + "]")
	}
	text := func(id, text string) web.Effect { return web.Effect{Op: "text", ID: id, Text: text} }
	state := func(log string) string {
		return `{"Log":"` + log + `","Answers":{"$chan":[0,0]},"Desk":` + webtest.Dump(sync.Mutex{}) + `,"Orders":{"$chan":[0,0]},"Sum":0}`
	}
	steps := func(last string) []json.RawMessage {
		return []json.RawMessage{
			step("open", web.Start{}, nil, state("")),
			step("blink", web.Event{Name: "blink"}, nil, state("")),
			step(webtest.Goroutines, nil, []web.Effect{text("light", "0"), text("light", "1")}, state("")),
			step(webtest.Goroutines, nil, []web.Effect{text("light", last)}, state("dark ")),
			step("close", web.Event{Name: "close"}, []web.Effect{text("sum", "closed")}, state("dark ")),
		}
	}
	replay("<nil>", steps("2"))
	// A browser that takes its time can do a part of that in the same step.
	replay("<nil>", []json.RawMessage{
		step("open", web.Start{}, nil, state("")),
		step("blink", web.Event{Name: "blink"}, []web.Effect{text("light", "0")}, state("")),
		step(webtest.Goroutines, nil, []web.Effect{text("light", "1"), text("light", "2")}, state("dark ")),
		step("blink", web.Event{Name: "blink"}, []web.Effect{text("light", "0"), text("light", "1"), text("light", "2")}, state("dark dark ")),
		step("close", web.Event{Name: "close"}, []web.Effect{text("sum", "closed")}, state("dark dark ")),
	})
	replay(`step 1 (blink): the requests differ: [2].Text is "3" in the browser and "2" in Go`, steps("3"))
	if !race {
		if err := webtest.Replay(waiting, steps("2")); err != nil {
			t.Error(err)
		}
	}
}

type person struct {
	Name   string
	Friend *person
	Others []*person
	Table  map[string]*person
	Any    any
	Free   [2]struct{}
}

// Something can lead back to a thing that it is a part of.
func TestCircles(t *testing.T) {
	a := &person{Name: "a"}
	b := &person{Name: "b", Friend: a, Any: a}
	a.Others, a.Table = []*person{b, a}, map[string]*person{"me": a}
	const none = `"Free":[{},{}]}`
	first := `{"Name":"b","Friend":{"$up":3},"Others":null,"Table":null,"Any":{"$type":"*webtest_test.person","$":{"$up":3}},` + none
	want := `{"Name":"a","Friend":null,"Others":[` + first + `,{"$up":2}],"Table":{"me":{"$up":2}},"Any":null,` + none
	same(t, webtest.Dump(a), want)
	type list []any
	l := list{1, nil}
	l[1] = l
	same(t, webtest.Dump(&l), `[{"$type":"int","$":1},{"$type":"webtest_test.list","$":{"$up":1}}]`)
	c := make(chan int, 3)
	c <- 1
	same(t, webtest.Dump([]chan int{c, nil}), `[{"$chan":[1,3]},null]`)
}

// Several goroutines of a test can use one Browser at the same time.
func TestBrowser(t *testing.T) {
	var b web.Browser
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 1000 {
				b.SetText("x", fmt.Sprint(i))
			}
		})
	}
	wg.Wait()
	if n := len(b.Take()); n != 8000 || !reflect.DeepEqual(b.Take(), []web.Effect(nil)) {
		t.Errorf("%d texts of 8000", n)
	}
}

// talkative has jobs with several goroutines that tell something.
var talkative = web.Page[struct{}]{
	Open:    func(s *struct{}, b *web.Browser, start web.Start) { b.Work("said", "endless", "") },
	Actions: []web.Action[struct{}]{{Name: "said", Do: func(s *struct{}, b *web.Browser, e web.Event) {}}},
	Jobs: []web.Job{
		{Name: "order", Do: func(input string, tell func(string)) (string, error) {
			var g sync.WaitGroup
			for i := range 3 {
				g.Go(func() {
					tell("begin " + strconv.Itoa(i))
					runtime.Gosched()
					tell("end " + strconv.Itoa(i))
				})
			}
			g.Wait()
			return input, nil
		}},
		{Name: "again", Do: func(input string, tell func(string)) (string, error) {
			for range 3 {
				tell(input)
				time.Sleep(time.Millisecond)
			}
			return input, nil
		}},
		{Name: "endless", Do: func(input string, tell func(string)) (string, error) {
			for i := range 2 {
				go func() {
					for k := 0; ; k++ {
						tell(strconv.Itoa(2*k + i))
					}
				}()
			}
			select {}
		}},
	},
}

func TestJobGoroutines(t *testing.T) {
	s := webtest.Open(talkative, web.Start{})
	for name, want := range map[string]string{
		"order": "begin 2, begin 0, begin 1, end 2, end 0, end 1, x", // as in a browser: see the page Pooled in package waits
		"again": "x, x",
	} {
		var list []string
		for _, x := range s.Work(web.Effect{Op: "work", ID: "said", Name: name, Text: "x"}) {
			list = append(list, x.Body)
		}
		if got := strings.Join(list, ", "); got != want {
			t.Errorf("the job %s says %s, want %s", name, got, want)
		}
	}
	// In a browser, nobody takes the turn away from the goroutine that began last.
	steps := []json.RawMessage{json.RawMessage(`["open",` + webtest.Dump(web.Start{}) + `,` + webtest.Dump([]web.Effect{{Op: "work", ID: "said", Name: "endless"}}) + `,{}]`)}
	for _, said := range []string{"1", "3", "5"} {
		e := web.Event{Name: "said", ID: "endless", OK: true, Part: true, Status: 200, Body: said}
		steps = append(steps, json.RawMessage(`["said",`+webtest.Dump(e)+`,[],{}]`))
	}
	if err := webtest.Replay(talkative, steps); err != nil {
		t.Error(err)
	}
}
