// Package clock tells the server again and again that somebody looks at it, and which keys they press.
package clock

import "PLATFORM/web"

type State struct{}

func open(s *State, b *web.Browser, start web.Start) {
	b.SetText("clock", "It ticks")
	b.After("tick", 100)
}

func tick(s *State, b *web.Browser, e web.Event) {
	b.Post("answer", "log", `"tick"`, 5000)
	b.After("tick", 100)
}

func key(s *State, b *web.Browser, e web.Event) { b.Post("answer", "log", `"key `+e.Value+`"`, 5000) }

func answer(s *State, b *web.Browser, e web.Event) {}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "tick", Do: tick},
	{Name: "key", On: "keydown", Do: key},
	{Name: "answer", Do: answer},
}}
