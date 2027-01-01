// Package page uses most of what package web offers, so that its promises can be tried one after the other.
package page

import (
	"strconv"
	"strings"

	"PLATFORM/web"
	"example.test/site/bell"
	"example.test/site/page/letter"
)

// say writes down what has happened, for the test to read.
func say(s *letter.State, b *web.Browser, text string) {
	s.Said = append(s.Said, text)
	b.SetText("out", strings.Join(s.Said, ", "))
}

func open(s *letter.State, b *web.Browser, start web.Start) {
	if start.Blocked {
		say(s, b, "nothing can be stored")
	}
}

func loading(s *letter.State, b *web.Browser, load web.Load) {
	switch {
	case load.Failed && load.Gone:
		say(s, b, "gone")
	case load.Failed:
		say(s, b, "failed")
		if s.Text == "once more" {
			s.Text = ""
			b.Fire("read")
		}
	case load.Gone:
		say(s, b, "gone before it failed")
	case load.Slow:
		say(s, b, "slow")
	default:
		say(s, b, "starts")
	}
}

func typed(s *letter.State, b *web.Browser, e web.Event) {
	s.Text = e.Value
	s.Typed++
	b.SetText("typed", s.Text+", heard "+strconv.Itoa(s.Typed))
}

func ask(s *letter.State, b *web.Browser, e web.Event) { b.Fetch("answer", s.Text, 1500) }

func answer(s *letter.State, b *web.Browser, e web.Event) {
	if e.OK {
		say(s, b, "yes: "+e.Body)
		return
	}
	say(s, b, "no: "+strconv.Itoa(e.Status)+" "+e.Body)
}

func stop(s *letter.State, b *web.Browser, e web.Event) { b.Cancel("answer") }

// These two get the name of an action from somebody else, so goweb build can't check it.
func cancel(s *letter.State, b *web.Browser, e web.Event) { b.Cancel(s.Text) }
func fire(s *letter.State, b *web.Browser, e web.Event)   { b.Fire(s.Text) }

func long(s *letter.State, b *web.Browser, e web.Event) {
	b.Post("answer", "take", strings.Repeat("a", 65700), 5000)
}

func two(s *letter.State, b *web.Browser, e web.Event) {
	b.Post("answer", "take", strings.Repeat("a", 40000), 5000)
	b.Post("answer", "take", strings.Repeat("a", 40000), 5000)
}

func one(s *letter.State, b *web.Browser, e web.Event) {
	b.Post("answer", "take", strings.Repeat("a", 40000), 5000)
}

func order(s *letter.State, b *web.Browser, e web.Event) {
	say(s, b, "order of "+e.Form().Get("thing"))
}

func cleared(s *letter.State, b *web.Browser, e web.Event) { say(s, b, "cleared") }

func key(s *letter.State, b *web.Browser, e web.Event) { say(s, b, e.Value) }

func seen(s *letter.State, b *web.Browser, e web.Event) { s.Seen = e.Value }

func line(s *letter.State, b *web.Browser, e web.Event) { say(s, b, "line "+e.Value) }

func many(s *letter.State, b *web.Browser, e web.Event) { say(s, b, "now "+e.Value) }

func later(s *letter.State, b *web.Browser, e web.Event) { b.After("write", 300) }

func write(s *letter.State, b *web.Browser, e web.Event) {
	b.SetValue("amount", "25")
	say(s, b, "written")
}

func again(s *letter.State, b *web.Browser, e web.Event) { b.SetText("same", "the same") }

func press(s *letter.State, b *web.Browser, e web.Event) { say(s, b, "pressed") }

func moves(s *letter.State, b *web.Browser, e web.Event) { say(s, b, "at "+strconv.Itoa(e.Num)) }

func ring(s *letter.State, b *web.Browser, e web.Event) {
	bell.Ring(b, "ring")
	say(s, b, "rang")
}

func wrong(s *letter.State, b *web.Browser, e web.Event) {
	b.SetText("out", s.Said[len(s.Said)+9]) // a mistake, on purpose
}

// leave does what somebody has written into the first field.
func leave(s *letter.State, b *web.Browser, e web.Event) {
	switch s.Text {
	case "wrong":
		wrong(s, b, e)
	case "long":
		one(s, b, e)
	}
}

var Page = web.Page[letter.State]{Open: open, Loading: loading, Actions: []web.Action[letter.State]{
	{Name: "text", On: "input", ID: "text", Do: typed},
	{Name: "ask", On: "click", ID: "ask", Do: ask},
	{Name: "answer", Do: answer},
	{Name: "stop", On: "click", ID: "stop", Do: stop},
	{Name: "cancel", On: "click", ID: "cancel", Do: cancel},
	{Name: "fire", On: "click", ID: "fire", Do: fire},
	{Name: "long", On: "click", ID: "long", Do: long},
	{Name: "two", On: "click", ID: "two", Do: two},
	{Name: "one", Do: one},
	{Name: "letter", On: "submit", Form: "letter", Native: true, Do: letter.Send},
	{Name: "note", On: "submit", Form: "note", Do: letter.Note},
	{Name: "read", On: "click", ID: "read", Do: letter.Read},
	{Name: "order", On: "submit", Form: "order", Do: order},
	{Name: "clear", On: "reset", Form: "order", Do: cleared},
	{Name: "key", On: "keydown", Keys: "k ArrowLeft", Do: key},
	{Name: "seen", On: "visibilitychange", Do: seen},
	{Name: "line", On: "change", ID: "line", Do: line},
	{Name: "many", On: "change", ID: "many", Do: many},
	{Name: "later", On: "click", ID: "later", Do: later},
	{Name: "write", Do: write},
	{Name: "again", On: "click", ID: "again", Do: again},
	{Name: "press", On: "click", ID: "press", Do: press},
	{Name: "moves", On: "timeupdate", ID: "clip", Do: moves},
	{Name: "ring", On: "click", ID: "ring", Do: ring},
	{Name: "wrong", On: "click", ID: "wrong", Do: wrong},
	{Name: "leave", On: "pagehide", Do: leave},
}}
