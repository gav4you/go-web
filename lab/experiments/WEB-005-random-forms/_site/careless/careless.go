// Package careless forgets the first value of every form, and the test has to notice that.
package careless

import (
	"strconv"

	"PLATFORM/web"
)

type State struct{ N int }

func open(s *State, b *web.Browser, start web.Start) { b.SetText("sent", "0") }

func send(s *State, b *web.Browser, e web.Event) {
	s.N++
	b.PostForm("sent", "/page/"+strconv.Itoa(s.N), forget(e.Form()), 5000)
}

func forget(form web.Form) web.Form {
	rest := web.Form{}
	first := true
	for name, values := range form {
		if first && len(values) > 0 {
			values = values[1:]
			first = false
		}
		rest[name] = values
	}
	return rest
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
