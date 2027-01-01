// Package notes stores what somebody writes, a moment after the last letter or when they leave.
package notes

import (
	"encoding/json"
	"strconv"

	"PLATFORM/web"
)

type State struct{ Text, Stored string }

func open(s *State, b *web.Browser, start web.Start) {
	s.Text, s.Stored = start.Saved, start.Saved
	b.SetValue("note", s.Text)
	b.SetText("letters", strconv.Itoa(len(s.Text)))
}

func typed(s *State, b *web.Browser, e web.Event) {
	s.Text = e.Value
	b.SetText("letters", strconv.Itoa(len(s.Text)))
	b.Cancel("store")
	if !e.Restored {
		b.After("store", 400)
	}
}

func store(s *State, b *web.Browser, e web.Event) { put(s, b, "stored ") }

func leave(s *State, b *web.Browser, e web.Event) { put(s, b, "left with ") }

func put(s *State, b *web.Browser, how string) {
	if s.Text == s.Stored {
		return
	}
	s.Stored = s.Text
	b.Save(s.Text)
	text, err := json.Marshal(how + s.Text)
	if err != nil {
		panic(err)
	}
	b.Post("answer", "log", string(text), 5000)
}

func answer(s *State, b *web.Browser, e web.Event) {
	if !e.OK {
		b.SetText("letters", "The server says "+strconv.Itoa(e.Status))
	}
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "typed", On: "input", ID: "note", Do: typed},
	{Name: "store", Do: store},
	{Name: "answer", Do: answer},
	{Name: "leave", On: "pagehide", Do: leave},
}}
