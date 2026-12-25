// Package form is a page that asks the browser for most of what page code can ask for: it reads a form, sends it,
// shows the answer in new elements, and remembers it.
package form

import (
	"encoding/json"
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct {
	Saved []string
	Keys  int
}

func open(s *State, b *web.Browser, start web.Start) {
	if json.Unmarshal([]byte(start.Saved), s) == nil {
		b.SetText("saved", strings.Join(s.Saved, "; "))
	}
}

func typed(s *State, b *web.Browser, e web.Event) {
	s.Keys++
	b.SetText("typed", strconv.Itoa(s.Keys)+" "+e.Form().Get("name"))
}

func send(s *State, b *web.Browser, e web.Event) {
	f := e.Form()
	line := f.Get("name") + ", " + f.Get("size") + ", " + f.Get("gift") + ", " + f.Get("button")
	s.Saved = append(s.Saved, line)
	text, err := json.Marshal(s)
	if err != nil {
		b.SetText("status", err.Error())
		return
	}
	b.Save(string(text))
	b.Post("answer", "/echo", string(text), 5000)
	b.SetValue("name", "")
	b.Focus("name")
	b.Enable("send", false)
	b.After("late", 100)
}

type answer struct{ Saved []string }

func answered(s *State, b *web.Browser, e web.Event) {
	var a answer
	if !e.OK || json.Unmarshal([]byte(e.Body), &a) != nil {
		b.SetText("status", "The server says "+strconv.Itoa(e.Status))
		return
	}
	b.Empty("list")
	for i, line := range a.Saved {
		id := "line" + strconv.Itoa(i)
		b.Add("list", "li", id)
		b.SetText(id, line)
		b.SetAttr(id, "title", "Line "+strconv.Itoa(i+1))
	}
	b.Show("done", true)
}

func late(s *State, b *web.Browser, e web.Event) { b.Enable("send", true) }

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "typed", On: "input", Form: "order", Do: typed},
	{Name: "send", On: "submit", Form: "order", Do: send},
	{Name: "answer", Do: answered},
	{Name: "late", Do: late},
}}
