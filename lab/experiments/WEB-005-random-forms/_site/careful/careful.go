// Package careful has page code that sends every form to the server as it gets it.
package careful

import (
	"strconv"

	"PLATFORM/web"
)

type State struct{ N int }

func open(s *State, b *web.Browser, start web.Start) { b.SetText("sent", "0") }

func send(s *State, b *web.Browser, e web.Event) {
	s.N++
	b.PostForm("sent", "/page/"+strconv.Itoa(s.N), e.Form(), 5000)
}

func sent(s *State, b *web.Browser, e web.Event) {
	if e.OK {
		b.SetText("sent", strconv.Itoa(s.N))
	}
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "send", On: "submit", Form: "form", Do: send},
	{Name: "sent", Do: sent},
}}
