// Package search has a form that only page code understands, and asks a server that takes its time.
package search

import (
	"strconv"

	"PLATFORM/web"
)

type State struct{ Asked int }

func open(s *State, b *web.Browser, start web.Start) { b.SetText("found", "Nothing yet") }

func typed(s *State, b *web.Browser, e web.Event) { b.SetText("typed", e.Value) }

func send(s *State, b *web.Browser, e web.Event) {
	s.Asked++
	b.SetText("found", "One moment")
	b.Cancel("found")
	b.Fetch("found", "words/"+e.Form().Get("q"), 5000)
}

func found(s *State, b *web.Browser, e web.Event) {
	b.SetText("found", e.Body+" "+strconv.Itoa(s.Asked))
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "typed", On: "input", ID: "q", Do: typed},
	{Name: "send", On: "submit", Form: "search", Do: send},
	{Name: "found", Do: found},
}}
